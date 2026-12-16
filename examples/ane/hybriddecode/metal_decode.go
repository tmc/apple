//go:build darwin

package main

import (
	"fmt"
	"math"
	"runtime"
	"time"
	"unsafe"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/zerocopy"
)

const metalDecodeSource = `
#include <metal_stdlib>
using namespace metal;

struct DecodeParams {
	uint dim;
	uint heads;
	uint headDim;
	uint hidden;
	uint vocab;
	uint prefillLen;
	uint decodeStep;
	uint tokenID;
	uint outPlaneElems;
	uint kPlaneElems;
	uint vPlaneElems;
	uint pad0;
	float scale;
	float eps;
	uint pad1;
	uint pad2;
};

// Step 0 (prefill->decode boundary): read the last prefill hidden state directly
// from the zero-copy ANE output IOSurface and project through the LM head.
kernel void boundary_logits(
	device const half *aneOut [[buffer(0)]],
	device const float *wlm [[buffer(1)]],
	device float *logits [[buffer(2)]],
	constant DecodeParams &p [[buffer(3)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.vocab) {
		return;
	}
	uint lastPos = p.prefillLen - 1u;
	uint rowBase = gid * p.dim;
	float acc = 0.0f;
	for (uint c = 0u; c < p.dim; c++) {
		float h = float(aneOut[c * p.outPlaneElems + lastPos]);
		acc += wlm[rowBase + c] * h;
	}
	logits[gid] = acc;
}

kernel void decode_embed_norm(
	device const float *embed [[buffer(0)]],
	device const float *rms1 [[buffer(1)]],
	device float *xOut [[buffer(2)]],
	device float *xnOut [[buffer(3)]],
	constant DecodeParams &p [[buffer(4)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.dim) {
		return;
	}
	uint base = p.tokenID * p.dim;
	float ss = 0.0f;
	for (uint i = 0u; i < p.dim; i++) {
		float v = embed[base + i];
		ss += v * v;
	}
	float rrms = rsqrt(ss / float(p.dim) + p.eps);
	float x = embed[base + gid];
	xOut[gid] = x;
	xnOut[gid] = x * rrms * rms1[gid];
}

kernel void decode_qkv(
	device const float *xn [[buffer(0)]],
	device const float *wq [[buffer(1)]],
	device const float *wk [[buffer(2)]],
	device const float *wv [[buffer(3)]],
	device float *qOut [[buffer(4)]],
	device float *decodeK [[buffer(5)]],
	device float *decodeV [[buffer(6)]],
	constant DecodeParams &p [[buffer(7)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.dim) {
		return;
	}
	uint rowBase = gid * p.dim;
	float qAcc = 0.0f;
	float kAcc = 0.0f;
	float vAcc = 0.0f;
	for (uint i = 0u; i < p.dim; i++) {
		float v = xn[i];
		qAcc += wq[rowBase + i] * v;
		kAcc += wk[rowBase + i] * v;
		vAcc += wv[rowBase + i] * v;
	}
	qOut[gid] = qAcc;
	uint cacheOff = p.decodeStep * p.dim + gid;
	decodeK[cacheOff] = kAcc;
	decodeV[cacheOff] = vAcc;
}

// Multi-head attention over [0, prefillLen) read directly from the zero-copy
// ANE k_cache / v_cache IOSurfaces, plus [prefillLen, prefillLen + decodeStep]
// from the Metal decode KV cache.
kernel void decode_attn(
	device const float *q [[buffer(0)]],
	device const half *aneK [[buffer(1)]],
	device const half *aneV [[buffer(2)]],
	device const float *decodeK [[buffer(3)]],
	device const float *decodeV [[buffer(4)]],
	device float *attnOut [[buffer(5)]],
	constant DecodeParams &p [[buffer(6)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.dim) {
		return;
	}
	uint h = gid / p.headDim;
	uint d = gid % p.headDim;
	uint hOff = h * p.headDim;
	uint totalSeq = p.prefillLen + p.decodeStep + 1u;

	float maxScore = -INFINITY;
	for (uint t = 0u; t < totalSeq; t++) {
		float dot = 0.0f;
		if (t < p.prefillLen) {
			for (uint i = 0u; i < p.headDim; i++) {
				uint c = hOff + i;
				dot += q[c] * float(aneK[c * p.kPlaneElems + t]);
			}
		} else {
			uint dt = t - p.prefillLen;
			uint base = dt * p.dim + hOff;
			for (uint i = 0u; i < p.headDim; i++) {
				dot += q[hOff + i] * decodeK[base + i];
			}
		}
		float s = dot * p.scale;
		if (s > maxScore) {
			maxScore = s;
		}
	}

	float sumExp = 0.0f;
	float acc = 0.0f;
	uint vc = hOff + d;
	for (uint t = 0u; t < totalSeq; t++) {
		float dot = 0.0f;
		float vVal = 0.0f;
		if (t < p.prefillLen) {
			for (uint i = 0u; i < p.headDim; i++) {
				uint c = hOff + i;
				dot += q[c] * float(aneK[c * p.kPlaneElems + t]);
			}
			vVal = float(aneV[vc * p.vPlaneElems + t]);
		} else {
			uint dt = t - p.prefillLen;
			uint base = dt * p.dim + hOff;
			for (uint i = 0u; i < p.headDim; i++) {
				dot += q[hOff + i] * decodeK[base + i];
			}
			vVal = decodeV[dt * p.dim + vc];
		}
		float w = exp(dot * p.scale - maxScore);
		sumExp += w;
		acc += w * vVal;
	}
	attnOut[gid] = acc / sumExp;
}

kernel void decode_wo_res(
	device const float *x [[buffer(0)]],
	device const float *attnOut [[buffer(1)]],
	device const float *wo [[buffer(2)]],
	device float *x2Out [[buffer(3)]],
	constant DecodeParams &p [[buffer(4)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.dim) {
		return;
	}
	uint rowBase = gid * p.dim;
	float acc = 0.0f;
	for (uint i = 0u; i < p.dim; i++) {
		acc += wo[rowBase + i] * attnOut[i];
	}
	x2Out[gid] = x[gid] + acc;
}

kernel void decode_ffn_norm(
	device const float *x2 [[buffer(0)]],
	device const float *rms2 [[buffer(1)]],
	device float *xn2Out [[buffer(2)]],
	constant DecodeParams &p [[buffer(3)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.dim) {
		return;
	}
	float ss = 0.0f;
	for (uint i = 0u; i < p.dim; i++) {
		float v = x2[i];
		ss += v * v;
	}
	float rrms = rsqrt(ss / float(p.dim) + p.eps);
	xn2Out[gid] = x2[gid] * rrms * rms2[gid];
}

kernel void decode_ffn_w1(
	device const float *xn2 [[buffer(0)]],
	device const float *w1 [[buffer(1)]],
	device float *hOut [[buffer(2)]],
	constant DecodeParams &p [[buffer(3)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.hidden) {
		return;
	}
	uint rowBase = gid * p.dim;
	float acc = 0.0f;
	for (uint i = 0u; i < p.dim; i++) {
		acc += w1[rowBase + i] * xn2[i];
	}
	float r = max(acc, 0.0f);
	hOut[gid] = r * r;
}

kernel void decode_ffn_w2_res(
	device const float *x2 [[buffer(0)]],
	device const float *h [[buffer(1)]],
	device const float *w2 [[buffer(2)]],
	device float *out [[buffer(3)]],
	constant DecodeParams &p [[buffer(4)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.dim) {
		return;
	}
	uint rowBase = gid * p.hidden;
	float acc = 0.0f;
	for (uint i = 0u; i < p.hidden; i++) {
		acc += w2[rowBase + i] * h[i];
	}
	out[gid] = x2[gid] + acc;
}

kernel void decode_lm_head(
	device const float *out [[buffer(0)]],
	device const float *wlm [[buffer(1)]],
	device float *logits [[buffer(2)]],
	constant DecodeParams &p [[buffer(3)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.vocab) {
		return;
	}
	uint rowBase = gid * p.dim;
	float acc = 0.0f;
	for (uint i = 0u; i < p.dim; i++) {
		acc += wlm[rowBase + i] * out[i];
	}
	logits[gid] = acc;
}
`

type decodeParams struct {
	Dim           uint32
	Heads         uint32
	HeadDim       uint32
	Hidden        uint32
	Vocab         uint32
	PrefillLen    uint32
	DecodeStep    uint32
	TokenID       uint32
	OutPlaneElems uint32
	KPlaneElems   uint32
	VPlaneElems   uint32
	Pad0          uint32
	Scale         float32
	Eps           float32
	Pad1          uint32
	Pad2          uint32
}

type hybridEngine struct {
	cfg     modelConfig
	weights *modelWeights

	aneClient *ane.Client
	prefill   *ane.Model
	kIdx      int
	vIdx      int
	outIdx    int
	kLayout   ane.TensorLayout
	vLayout   ane.TensorLayout
	outLayout ane.TensorLayout

	pool    *zerocopy.SurfacePool
	kSlab   *zerocopy.SurfaceSlab
	vSlab   *zerocopy.SurfaceSlab
	outSlab *zerocopy.SurfaceSlab
	queue   metal.MTLCommandQueue
	devName string

	// Weight buffers on Metal.
	embedBuf metal.MTLBufferObject
	rms1Buf  metal.MTLBufferObject
	wqBuf    metal.MTLBufferObject
	wkBuf    metal.MTLBufferObject
	wvBuf    metal.MTLBufferObject
	woBuf    metal.MTLBufferObject
	rms2Buf  metal.MTLBufferObject
	w1Buf    metal.MTLBufferObject
	w2Buf    metal.MTLBufferObject
	wlmBuf   metal.MTLBufferObject

	// Scratch and decode KV cache buffers on Metal.
	xBuf       metal.MTLBufferObject
	xnBuf      metal.MTLBufferObject
	qBuf       metal.MTLBufferObject
	decodeKBuf metal.MTLBufferObject
	decodeVBuf metal.MTLBufferObject
	attnOutBuf metal.MTLBufferObject
	x2Buf      metal.MTLBufferObject
	xn2Buf     metal.MTLBufferObject
	hBuf       metal.MTLBufferObject
	outBuf     metal.MTLBufferObject
	logitsBuf  metal.MTLBufferObject

	// Compute pipelines.
	boundaryPipe metal.MTLComputePipelineState
	embedPipe    metal.MTLComputePipelineState
	qkvPipe      metal.MTLComputePipelineState
	attnPipe     metal.MTLComputePipelineState
	woPipe       metal.MTLComputePipelineState
	ffnNormPipe  metal.MTLComputePipelineState
	ffnW1Pipe    metal.MTLComputePipelineState
	ffnW2Pipe    metal.MTLComputePipelineState
	lmHeadPipe   metal.MTLComputePipelineState
}

func newHybridEngine(cfg modelConfig, w *modelWeights) (*hybridEngine, error) {
	blob, off, err := buildPrefillWeights(cfg, w)
	if err != nil {
		return nil, err
	}
	milText := genPrefillMIL(cfg, off)

	client, err := ane.Open()
	if err != nil {
		return nil, fmt.Errorf("ane open: %w", err)
	}
	prefill, err := client.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(milText),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/weights.bin", Blob: blob},
		},
	})
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("compile ANE prefill: %w", err)
	}

	kIdx, outIdx, vIdx, err := resolveOutputSlots(prefill)
	if err != nil {
		prefill.Close()
		client.Close()
		return nil, err
	}
	kLayout := prefill.OutputLayout(kIdx)
	outLayout := prefill.OutputLayout(outIdx)
	vLayout := prefill.OutputLayout(vIdx)
	for _, item := range []struct {
		name string
		l    ane.TensorLayout
	}{
		{"k_cache", kLayout},
		{"out", outLayout},
		{"v_cache", vLayout},
	} {
		if item.l.ElemSize != 2 || item.l.Channels != cfg.Dim || item.l.Width != cfg.PrefillLen || item.l.Height != 1 {
			prefill.Close()
			client.Close()
			return nil, fmt.Errorf("unexpected %s layout: C=%d H=%d W=%d elem=%d",
				item.name, item.l.Channels, item.l.Height, item.l.Width, item.l.ElemSize)
		}
	}

	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		prefill.Close()
		client.Close()
		return nil, fmt.Errorf("new zerocopy surface pool: %w", err)
	}

	kSlab, err := pool.Wrap(iosurface.IOSurfaceRef(prefill.OutputSurface(kIdx)))
	if err != nil {
		pool.Close()
		prefill.Close()
		client.Close()
		return nil, fmt.Errorf("wrap k_cache IOSurface: %w", err)
	}
	outSlab, err := pool.Wrap(iosurface.IOSurfaceRef(prefill.OutputSurface(outIdx)))
	if err != nil {
		kSlab.Close()
		pool.Close()
		prefill.Close()
		client.Close()
		return nil, fmt.Errorf("wrap out IOSurface: %w", err)
	}
	vSlab, err := pool.Wrap(iosurface.IOSurfaceRef(prefill.OutputSurface(vIdx)))
	if err != nil {
		outSlab.Close()
		kSlab.Close()
		pool.Close()
		prefill.Close()
		client.Close()
		return nil, fmt.Errorf("wrap v_cache IOSurface: %w", err)
	}

	dev := pool.Device()
	lib, err := dev.NewLibraryWithSourceOptionsError(metalDecodeSource, nil)
	if err != nil {
		vSlab.Close()
		outSlab.Close()
		kSlab.Close()
		pool.Close()
		prefill.Close()
		client.Close()
		return nil, fmt.Errorf("compile Metal decode shaders: %w", err)
	}

	mkPipe := func(name string) (metal.MTLComputePipelineState, error) {
		fn := lib.NewFunctionWithName(name)
		if fn.GetID() == 0 {
			return nil, fmt.Errorf("metal function %q not found", name)
		}
		return dev.NewComputePipelineStateWithFunctionError(fn)
	}

	h := &hybridEngine{
		cfg:       cfg,
		weights:   w,
		aneClient: client,
		prefill:   prefill,
		kIdx:      kIdx,
		vIdx:      vIdx,
		outIdx:    outIdx,
		kLayout:   kLayout,
		vLayout:   vLayout,
		outLayout: outLayout,
		pool:      pool,
		kSlab:     kSlab,
		vSlab:     vSlab,
		outSlab:   outSlab,
		queue:     dev.NewCommandQueue(),
		devName:   dev.Name(),
	}

	cleanupOnErr := func() { h.Close() }

	for _, p := range []struct {
		name string
		dst  *metal.MTLComputePipelineState
	}{
		{"boundary_logits", &h.boundaryPipe},
		{"decode_embed_norm", &h.embedPipe},
		{"decode_qkv", &h.qkvPipe},
		{"decode_attn", &h.attnPipe},
		{"decode_wo_res", &h.woPipe},
		{"decode_ffn_norm", &h.ffnNormPipe},
		{"decode_ffn_w1", &h.ffnW1Pipe},
		{"decode_ffn_w2_res", &h.ffnW2Pipe},
		{"decode_lm_head", &h.lmHeadPipe},
	} {
		pipe, err := mkPipe(p.name)
		if err != nil {
			cleanupOnErr()
			return nil, fmt.Errorf("pipeline %s: %w", p.name, err)
		}
		*p.dst = pipe
	}

	allocF32 := func(data []float32) (metal.MTLBufferObject, error) {
		buf := dev.NewBufferWithLengthOptions(uint(len(data)*4), metal.MTLResourceStorageModeShared)
		if buf.GetID() == 0 {
			return metal.MTLBufferObject{}, fmt.Errorf("failed to allocate Metal buffer (%d floats)", len(data))
		}
		obj := metal.MTLBufferObjectFromID(buf.GetID())
		dst := unsafe.Slice((*float32)(obj.Contents()), len(data))
		copy(dst, data)
		return obj, nil
	}
	allocZero := func(n int) (metal.MTLBufferObject, error) {
		buf := dev.NewBufferWithLengthOptions(uint(n*4), metal.MTLResourceStorageModeShared)
		if buf.GetID() == 0 {
			return metal.MTLBufferObject{}, fmt.Errorf("failed to allocate Metal scratch buffer (%d floats)", n)
		}
		obj := metal.MTLBufferObjectFromID(buf.GetID())
		clear(unsafe.Slice((*float32)(obj.Contents()), n))
		return obj, nil
	}

	for _, b := range []struct {
		data []float32
		dst  *metal.MTLBufferObject
	}{
		{w.Embed, &h.embedBuf},
		{w.RMS1, &h.rms1Buf},
		{w.Wq, &h.wqBuf},
		{w.Wk, &h.wkBuf},
		{w.Wv, &h.wvBuf},
		{w.Wo, &h.woBuf},
		{w.RMS2, &h.rms2Buf},
		{w.W1, &h.w1Buf},
		{w.W2, &h.w2Buf},
		{w.WLm, &h.wlmBuf},
	} {
		obj, err := allocF32(b.data)
		if err != nil {
			cleanupOnErr()
			return nil, err
		}
		*b.dst = obj
	}

	decodeSlots := max(cfg.DecodeLen, 1)
	for _, b := range []struct {
		n   int
		dst *metal.MTLBufferObject
	}{
		{cfg.Dim, &h.xBuf},
		{cfg.Dim, &h.xnBuf},
		{cfg.Dim, &h.qBuf},
		{decodeSlots * cfg.Dim, &h.decodeKBuf},
		{decodeSlots * cfg.Dim, &h.decodeVBuf},
		{cfg.Dim, &h.attnOutBuf},
		{cfg.Dim, &h.x2Buf},
		{cfg.Dim, &h.xn2Buf},
		{cfg.Hidden, &h.hBuf},
		{cfg.Dim, &h.outBuf},
		{cfg.Vocab, &h.logitsBuf},
	} {
		obj, err := allocZero(b.n)
		if err != nil {
			cleanupOnErr()
			return nil, err
		}
		*b.dst = obj
	}

	return h, nil
}

func resolveOutputSlots(m *ane.Model) (kIdx, outIdx, vIdx int, err error) {
	if m.NumOutputs() != 3 {
		return 0, 0, 0, fmt.Errorf("expected 3 ANE prefill outputs (k_cache, out, v_cache), got %d", m.NumOutputs())
	}
	kIdx, outIdx, vIdx = -1, -1, -1
	for i := 0; i < m.NumOutputs(); i++ {
		name := m.OutputName(i)
		switch {
		case name == "k_cache" || name == "k_cache@output":
			kIdx = i
		case name == "out" || name == "out@output":
			outIdx = i
		case name == "v_cache" || name == "v_cache@output":
			vIdx = i
		}
	}
	if kIdx < 0 || outIdx < 0 || vIdx < 0 {
		return 0, 0, 0, fmt.Errorf("could not resolve output slots by name: [0]=%q [1]=%q [2]=%q",
			m.OutputName(0), m.OutputName(1), m.OutputName(2))
	}
	return kIdx, outIdx, vIdx, nil
}

func (h *hybridEngine) Close() {
	if h.vSlab != nil {
		h.vSlab.Close()
	}
	if h.outSlab != nil {
		h.outSlab.Close()
	}
	if h.kSlab != nil {
		h.kSlab.Close()
	}
	if h.pool != nil {
		h.pool.Close()
	}
	if h.prefill != nil {
		h.prefill.Close()
	}
	if h.aneClient != nil {
		h.aneClient.Close()
	}
}

// verifyZeroCopyHandoff proves via x/zerocopy that the Metal decode buffers
// alias the exact physical pages of the ANE prefill output IOSurfaces.
func (h *hybridEngine) verifyZeroCopyHandoff() error {
	if err := h.kSlab.Verify(); err != nil {
		return fmt.Errorf("k_cache zero-copy: %w", err)
	}
	if err := h.vSlab.Verify(); err != nil {
		return fmt.Errorf("v_cache zero-copy: %w", err)
	}
	if err := h.outSlab.Verify(); err != nil {
		return fmt.Errorf("out zero-copy: %w", err)
	}
	return nil
}

// resetState explicitly clears all decode KV cache and scratch state so no
// warmup or prior run state can leak across iterations.
func (h *hybridEngine) resetState() error {
	for _, buf := range []metal.MTLBufferObject{
		h.decodeKBuf, h.decodeVBuf, h.xBuf, h.xnBuf, h.qBuf,
		h.attnOutBuf, h.x2Buf, h.xn2Buf, h.hBuf, h.outBuf, h.logitsBuf,
	} {
		clear(unsafe.Slice((*byte)(buf.Contents()), buf.Length()))
	}
	zeros := make([]float32, h.cfg.Dim*h.cfg.PrefillLen)
	if err := h.prefill.WriteInputFP16(0, zeros); err != nil {
		return fmt.Errorf("reset ANE input surface: %w", err)
	}
	return nil
}

func (h *hybridEngine) makeParams(step, tok int) decodeParams {
	return decodeParams{
		Dim:           uint32(h.cfg.Dim),
		Heads:         uint32(h.cfg.Heads),
		HeadDim:       uint32(h.cfg.headDim()),
		Hidden:        uint32(h.cfg.Hidden),
		Vocab:         uint32(h.cfg.Vocab),
		PrefillLen:    uint32(h.cfg.PrefillLen),
		DecodeStep:    uint32(step),
		TokenID:       uint32(tok),
		OutPlaneElems: uint32(h.outLayout.PlaneStride / h.outLayout.ElemSize),
		KPlaneElems:   uint32(h.kLayout.PlaneStride / h.kLayout.ElemSize),
		VPlaneElems:   uint32(h.vLayout.PlaneStride / h.vLayout.ElemSize),
		Scale:         float32(1.0 / math.Sqrt(float64(h.cfg.headDim()))),
		Eps:           1e-5,
	}
}

func dispatch1D(enc metal.MTLComputeCommandEncoder, n int) {
	tg := min(uint(n), 64)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(n), Height: 1, Depth: 1},
		metal.MTLSize{Width: tg, Height: 1, Depth: 1},
	)
}

func (h *hybridEngine) readLogits() []float32 {
	src := unsafe.Slice((*float32)(h.logitsBuf.Contents()), h.cfg.Vocab)
	out := make([]float32, h.cfg.Vocab)
	copy(out, src)
	return out
}

func (h *hybridEngine) runPrefill(prompt []int) (time.Duration, error) {
	start := time.Now()
	x := embedPromptChannelFirst(h.weights, h.cfg.Dim, prompt)
	if err := h.prefill.WriteInputFP16(0, x); err != nil {
		return 0, fmt.Errorf("write prefill input: %w", err)
	}
	if err := h.prefill.Eval(); err != nil {
		return 0, fmt.Errorf("ANE prefill eval: %w", err)
	}
	return time.Since(start), nil
}

// runDecodeFromCurrentCache runs the Metal boundary LM head (step 0) and all
// forced decode tokens (steps 1..len(forced)), reading prefill KV directly
// from the zero-copy ANE IOSurface Metal buffers.
func (h *hybridEngine) runDecodeFromCurrentCache(forced []int) ([][]float32, time.Duration, time.Duration) {
	logits := make([][]float32, 1+len(forced))

	// Step 0: boundary logits directly from ANE's zero-copy out IOSurface.
	handoffStart := time.Now()
	p0 := h.makeParams(0, 0)
	p0Bytes := unsafe.Slice((*byte)(unsafe.Pointer(&p0)), unsafe.Sizeof(p0))
	cb0 := h.queue.CommandBuffer()
	enc0 := cb0.ComputeCommandEncoder()
	enc0.SetComputePipelineState(h.boundaryPipe)
	enc0.SetBufferWithOffsetAtIndex(h.outSlab.Buffer(), 0, 0)
	enc0.SetBufferWithOffsetAtIndex(h.wlmBuf, 0, 1)
	enc0.SetBufferWithOffsetAtIndex(h.logitsBuf, 0, 2)
	enc0.SetBytesLengthAtIndex(p0Bytes, 3)
	dispatch1D(enc0, h.cfg.Vocab)
	enc0.EndEncoding()
	cb0.Commit()
	cb0.WaitUntilCompleted()
	runtime.KeepAlive(p0)
	logits[0] = h.readLogits()
	handoffDur := time.Since(handoffStart)

	decodeStart := time.Now()
	for step, tok := range forced {
		p := h.makeParams(step, tok)
		pBytes := unsafe.Slice((*byte)(unsafe.Pointer(&p)), unsafe.Sizeof(p))

		cb := h.queue.CommandBuffer()

		// 1. Embed + RMSNorm1
		e1 := cb.ComputeCommandEncoder()
		e1.SetComputePipelineState(h.embedPipe)
		e1.SetBufferWithOffsetAtIndex(h.embedBuf, 0, 0)
		e1.SetBufferWithOffsetAtIndex(h.rms1Buf, 0, 1)
		e1.SetBufferWithOffsetAtIndex(h.xBuf, 0, 2)
		e1.SetBufferWithOffsetAtIndex(h.xnBuf, 0, 3)
		e1.SetBytesLengthAtIndex(pBytes, 4)
		dispatch1D(e1, h.cfg.Dim)
		e1.EndEncoding()

		// 2. QKV projections + append to Metal decode KV cache
		e2 := cb.ComputeCommandEncoder()
		e2.SetComputePipelineState(h.qkvPipe)
		e2.SetBufferWithOffsetAtIndex(h.xnBuf, 0, 0)
		e2.SetBufferWithOffsetAtIndex(h.wqBuf, 0, 1)
		e2.SetBufferWithOffsetAtIndex(h.wkBuf, 0, 2)
		e2.SetBufferWithOffsetAtIndex(h.wvBuf, 0, 3)
		e2.SetBufferWithOffsetAtIndex(h.qBuf, 0, 4)
		e2.SetBufferWithOffsetAtIndex(h.decodeKBuf, 0, 5)
		e2.SetBufferWithOffsetAtIndex(h.decodeVBuf, 0, 6)
		e2.SetBytesLengthAtIndex(pBytes, 7)
		dispatch1D(e2, h.cfg.Dim)
		e2.EndEncoding()

		// 3. Causal attention over zero-copy ANE k_cache/v_cache + Metal decode KV
		e3 := cb.ComputeCommandEncoder()
		e3.SetComputePipelineState(h.attnPipe)
		e3.SetBufferWithOffsetAtIndex(h.qBuf, 0, 0)
		e3.SetBufferWithOffsetAtIndex(h.kSlab.Buffer(), 0, 1)
		e3.SetBufferWithOffsetAtIndex(h.vSlab.Buffer(), 0, 2)
		e3.SetBufferWithOffsetAtIndex(h.decodeKBuf, 0, 3)
		e3.SetBufferWithOffsetAtIndex(h.decodeVBuf, 0, 4)
		e3.SetBufferWithOffsetAtIndex(h.attnOutBuf, 0, 5)
		e3.SetBytesLengthAtIndex(pBytes, 6)
		dispatch1D(e3, h.cfg.Dim)
		e3.EndEncoding()

		// 4. Wo projection + residual
		e4 := cb.ComputeCommandEncoder()
		e4.SetComputePipelineState(h.woPipe)
		e4.SetBufferWithOffsetAtIndex(h.xBuf, 0, 0)
		e4.SetBufferWithOffsetAtIndex(h.attnOutBuf, 0, 1)
		e4.SetBufferWithOffsetAtIndex(h.woBuf, 0, 2)
		e4.SetBufferWithOffsetAtIndex(h.x2Buf, 0, 3)
		e4.SetBytesLengthAtIndex(pBytes, 4)
		dispatch1D(e4, h.cfg.Dim)
		e4.EndEncoding()

		// 5. FFN RMSNorm2
		e5 := cb.ComputeCommandEncoder()
		e5.SetComputePipelineState(h.ffnNormPipe)
		e5.SetBufferWithOffsetAtIndex(h.x2Buf, 0, 0)
		e5.SetBufferWithOffsetAtIndex(h.rms2Buf, 0, 1)
		e5.SetBufferWithOffsetAtIndex(h.xn2Buf, 0, 2)
		e5.SetBytesLengthAtIndex(pBytes, 3)
		dispatch1D(e5, h.cfg.Dim)
		e5.EndEncoding()

		// 6. FFN W1 + ReLU^2
		e6 := cb.ComputeCommandEncoder()
		e6.SetComputePipelineState(h.ffnW1Pipe)
		e6.SetBufferWithOffsetAtIndex(h.xn2Buf, 0, 0)
		e6.SetBufferWithOffsetAtIndex(h.w1Buf, 0, 1)
		e6.SetBufferWithOffsetAtIndex(h.hBuf, 0, 2)
		e6.SetBytesLengthAtIndex(pBytes, 3)
		dispatch1D(e6, h.cfg.Hidden)
		e6.EndEncoding()

		// 7. FFN W2 + residual
		e7 := cb.ComputeCommandEncoder()
		e7.SetComputePipelineState(h.ffnW2Pipe)
		e7.SetBufferWithOffsetAtIndex(h.x2Buf, 0, 0)
		e7.SetBufferWithOffsetAtIndex(h.hBuf, 0, 1)
		e7.SetBufferWithOffsetAtIndex(h.w2Buf, 0, 2)
		e7.SetBufferWithOffsetAtIndex(h.outBuf, 0, 3)
		e7.SetBytesLengthAtIndex(pBytes, 4)
		dispatch1D(e7, h.cfg.Dim)
		e7.EndEncoding()

		// 8. LM head
		e8 := cb.ComputeCommandEncoder()
		e8.SetComputePipelineState(h.lmHeadPipe)
		e8.SetBufferWithOffsetAtIndex(h.outBuf, 0, 0)
		e8.SetBufferWithOffsetAtIndex(h.wlmBuf, 0, 1)
		e8.SetBufferWithOffsetAtIndex(h.logitsBuf, 0, 2)
		e8.SetBytesLengthAtIndex(pBytes, 3)
		dispatch1D(e8, h.cfg.Vocab)
		e8.EndEncoding()

		cb.Commit()
		cb.WaitUntilCompleted()
		runtime.KeepAlive(p)
		logits[step+1] = h.readLogits()
	}
	decodeDur := time.Since(decodeStart)
	return logits, handoffDur, decodeDur
}

func (h *hybridEngine) run(prompt, forced []int) (runResult, error) {
	totalStart := time.Now()
	prefillDur, err := h.runPrefill(prompt)
	if err != nil {
		return runResult{}, err
	}
	logits, handoffDur, decodeDur := h.runDecodeFromCurrentCache(forced)
	return runResult{
		Logits:     logits,
		PrefillDur: prefillDur,
		HandoffDur: handoffDur,
		DecodeDur:  decodeDur,
		TotalDur:   time.Since(totalStart),
	}, nil
}

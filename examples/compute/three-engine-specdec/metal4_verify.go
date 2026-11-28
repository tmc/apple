//go:build darwin

package main

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/metal4"
	"github.com/tmc/apple/x/metalcounters"
)

const specdecMetalShader = `
#include <metal_stdlib>
using namespace metal;

struct VerifyParams {
	uint k;
	uint dim;
	uint vocab;
	uint inPlaneElems;
	uint outPlaneElems;
	float eps;
};

// Stage 2B (runs in parallel with ANE Eval): reads K draft hidden states
// directly from the zero-copy ANE input IOSurface (CHW [dim, 1, spatial]) and
// computes draft logits [K, vocab] + greedy draft token IDs [K].
kernel void draft_logits_f16(
	device const half *inSurf [[buffer(0)]],
	device const float *wDraft [[buffer(1)]],
	device const float *bDraft [[buffer(2)]],
	device float *logitsOut [[buffer(3)]],
	constant VerifyParams &p [[buffer(4)]],
	uint2 gid [[thread_position_in_grid]])
{
	uint v = gid.x;
	uint t = gid.y;
	if (v >= p.vocab || t >= p.k) {
		return;
	}
	float acc = bDraft[v];
	uint wRow = v * p.dim;
	for (uint c = 0; c < p.dim; c++) {
		float x = float(inSurf[c * p.inPlaneElems + t]);
		acc = fma(x, wDraft[wRow + c], acc);
	}
	logitsOut[t * p.vocab + v] = acc;
}

kernel void draft_logits_f32(
	device const float *inSurf [[buffer(0)]],
	device const float *wDraft [[buffer(1)]],
	device const float *bDraft [[buffer(2)]],
	device float *logitsOut [[buffer(3)]],
	constant VerifyParams &p [[buffer(4)]],
	uint2 gid [[thread_position_in_grid]])
{
	uint v = gid.x;
	uint t = gid.y;
	if (v >= p.vocab || t >= p.k) {
		return;
	}
	float acc = bDraft[v];
	uint wRow = v * p.dim;
	for (uint c = 0; c < p.dim; c++) {
		float x = inSurf[c * p.inPlaneElems + t];
		acc = fma(x, wDraft[wRow + c], acc);
	}
	logitsOut[t * p.vocab + v] = acc;
}

// Stage 3A: reads ANE output IOSurface + draft input IOSurface (both zero-copy
// MTLBuffers), applies residual add + RMSNorm * gamma, and writes row-major
// verified hidden states [K, dim]. One threadgroup per token t in [0, K).
kernel void verify_rmsnorm_f16(
	device const half *inSurf [[buffer(0)]],
	device const half *outSurf [[buffer(1)]],
	device const float *gamma [[buffer(2)]],
	device float *verifiedOut [[buffer(3)]],
	constant VerifyParams &p [[buffer(4)]],
	uint t [[threadgroup_position_in_grid]],
	uint lid [[thread_position_in_threadgroup]],
	uint tgSize [[threads_per_threadgroup]])
{
	if (t >= p.k) {
		return;
	}
	threadgroup float sharedSum[256];
	float localSS = 0.0f;
	for (uint c = lid; c < p.dim; c += tgSize) {
		float v = float(inSurf[c * p.inPlaneElems + t]) + float(outSurf[c * p.outPlaneElems + t]);
		localSS = fma(v, v, localSS);
	}
	sharedSum[lid] = localSS;
	threadgroup_barrier(mem_flags::mem_threadgroup);

	for (uint s = tgSize >> 1; s > 0; s >>= 1) {
		if (lid < s) {
			sharedSum[lid] += sharedSum[lid + s];
		}
		threadgroup_barrier(mem_flags::mem_threadgroup);
	}

	float invRMS = rsqrt(sharedSum[0] / float(p.dim) + p.eps);
	for (uint c = lid; c < p.dim; c += tgSize) {
		float v = float(inSurf[c * p.inPlaneElems + t]) + float(outSurf[c * p.outPlaneElems + t]);
		verifiedOut[t * p.dim + c] = v * invRMS * gamma[c];
	}
}

kernel void verify_rmsnorm_f32(
	device const float *inSurf [[buffer(0)]],
	device const float *outSurf [[buffer(1)]],
	device const float *gamma [[buffer(2)]],
	device float *verifiedOut [[buffer(3)]],
	constant VerifyParams &p [[buffer(4)]],
	uint t [[threadgroup_position_in_grid]],
	uint lid [[thread_position_in_threadgroup]],
	uint tgSize [[threads_per_threadgroup]])
{
	if (t >= p.k) {
		return;
	}
	threadgroup float sharedSum[256];
	float localSS = 0.0f;
	for (uint c = lid; c < p.dim; c += tgSize) {
		float v = inSurf[c * p.inPlaneElems + t] + outSurf[c * p.outPlaneElems + t];
		localSS = fma(v, v, localSS);
	}
	sharedSum[lid] = localSS;
	threadgroup_barrier(mem_flags::mem_threadgroup);

	for (uint s = tgSize >> 1; s > 0; s >>= 1) {
		if (lid < s) {
			sharedSum[lid] += sharedSum[lid + s];
		}
		threadgroup_barrier(mem_flags::mem_threadgroup);
	}

	float invRMS = rsqrt(sharedSum[0] / float(p.dim) + p.eps);
	for (uint c = lid; c < p.dim; c += tgSize) {
		float v = inSurf[c * p.inPlaneElems + t] + outSurf[c * p.outPlaneElems + t];
		verifiedOut[t * p.dim + c] = v * invRMS * gamma[c];
	}
}

// Stage 3B: projects verified hidden states [K, dim] through target LM head
// (wVocab [vocab, dim] + bVocab [vocab]) -> targetLogits [K, vocab].
kernel void target_logits(
	device const float *verified [[buffer(0)]],
	device const float *wVocab [[buffer(1)]],
	device const float *bVocab [[buffer(2)]],
	device float *logitsOut [[buffer(3)]],
	constant VerifyParams &p [[buffer(4)]],
	uint2 gid [[thread_position_in_grid]])
{
	uint v = gid.x;
	uint t = gid.y;
	if (v >= p.vocab || t >= p.k) {
		return;
	}
	float acc = bVocab[v];
	uint hRow = t * p.dim;
	uint wRow = v * p.dim;
	for (uint c = 0; c < p.dim; c++) {
		acc = fma(verified[hRow + c], wVocab[wRow + c], acc);
	}
	logitsOut[t * p.vocab + v] = acc;
}

// Argmax over vocab for each token t in [0, K).
kernel void argmax_tokens(
	device const float *logits [[buffer(0)]],
	device uint *tokensOut [[buffer(1)]],
	constant VerifyParams &p [[buffer(2)]],
	uint t [[thread_position_in_grid]])
{
	if (t >= p.k) {
		return;
	}
	uint base = t * p.vocab;
	uint bestTok = 0;
	float bestVal = logits[base];
	for (uint v = 1; v < p.vocab; v++) {
		float val = logits[base + v];
		if (val > bestVal) {
			bestVal = val;
			bestTok = v;
		}
	}
	tokensOut[t] = bestTok;
}
`

type verifyParams struct {
	K             uint32
	Dim           uint32
	Vocab         uint32
	InPlaneElems  uint32
	OutPlaneElems uint32
	Eps           float32
}

// metal4Verifier runs parallel K-token draft scoring and target verification +
// logits scoring on Metal 4 using x/metal4's reusable CommandContext
// (AllocatorPool ring, MTLResidencySet, pre-populated MTL4ArgumentTables) and
// x/metalcounters' MTL4CounterHeap for hardware GPU timestamps.
type metal4Verifier struct {
	dev     metal.MTLDevice
	ctx     *metal4.CommandContext
	sampler *metalcounters.Sampler

	draftLogitsPSO  metal.MTLComputePipelineState
	rmsNormPSO      metal.MTLComputePipelineState
	targetLogitsPSO metal.MTLComputePipelineState
	argmaxPSO       metal.MTLComputePipelineState

	draftLogitsArgs  metal.MTL4ArgumentTable
	draftArgmaxArgs  metal.MTL4ArgumentTable
	rmsNormArgs      metal.MTL4ArgumentTable
	targetLogitsArgs metal.MTL4ArgumentTable
	targetArgmaxArgs metal.MTL4ArgumentTable

	wDraftBuf       metal.MTLBuffer
	bDraftBuf       metal.MTLBuffer
	gammaBuf        metal.MTLBuffer
	wVocabBuf       metal.MTLBuffer
	bVocabBuf       metal.MTLBuffer
	verifiedBuf     metal.MTLBuffer
	draftLogitsBuf  metal.MTLBuffer
	targetLogitsBuf metal.MTLBuffer
	draftTokensBuf  metal.MTLBuffer
	targetTokensBuf metal.MTLBuffer
	paramsBuf       metal.MTLBuffer

	k     int
	dim   int
	vocab int
	rmsTG uint
}

func newMetal4Verifier(
	dev metal.MTLDevice,
	inBuf metal.MTLBuffer,
	outBuf metal.MTLBuffer,
	inLayout ane.TensorLayout,
	outLayout ane.TensorLayout,
	k int,
	w specDecWeights,
) (*metal4Verifier, error) {
	caps := metal4.Probe(dev)
	if !caps.Ready() {
		return nil, fmt.Errorf("metal4 not supported on %s", dev.Name())
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(specdecMetalShader, nil)
	if err != nil {
		return nil, fmt.Errorf("compile metal4 shader: %w", err)
	}

	ctx, err := metal4.NewCommandContext(dev, metal4.Options{
		RingDepth:         metal4.DefaultRingDepth,
		ResidencyCapacity: 16,
		Label:             "three-engine-specdec",
	})
	if err != nil {
		return nil, fmt.Errorf("new metal4 context: %w", err)
	}
	ok := false
	defer func() {
		if !ok {
			_ = ctx.Close()
		}
	}()

	draftFnName := "draft_logits_f16"
	rmsFnName := "verify_rmsnorm_f16"
	if inLayout.ElemSize == 4 {
		draftFnName = "draft_logits_f32"
		rmsFnName = "verify_rmsnorm_f32"
	}

	draftLogitsPSO, err := ctx.NewComputePipeline(lib, draftFnName)
	if err != nil {
		return nil, err
	}
	rmsNormPSO, err := ctx.NewComputePipeline(lib, rmsFnName)
	if err != nil {
		return nil, err
	}
	targetLogitsPSO, err := ctx.NewComputePipeline(lib, "target_logits")
	if err != nil {
		return nil, err
	}
	argmaxPSO, err := ctx.NewComputePipeline(lib, "argmax_tokens")
	if err != nil {
		return nil, err
	}

	mkBuf := func(ptr unsafe.Pointer, nBytes uint, name string) (metal.MTLBuffer, error) {
		var b metal.MTLBuffer
		if ptr != nil {
			b = dev.NewBufferWithBytesLengthOptions(ptr, nBytes, metal.MTLResourceStorageModeShared)
		} else {
			b = dev.NewBufferWithLengthOptions(nBytes, metal.MTLResourceStorageModeShared)
		}
		if b == nil || b.GetID() == 0 {
			return nil, fmt.Errorf("allocate metal4 buffer %s (%d bytes) failed", name, nBytes)
		}
		return b, nil
	}

	wDraftBuf, err := mkBuf(unsafe.Pointer(&w.WVocabDraft[0]), uint(len(w.WVocabDraft)*4), "wDraft")
	if err != nil {
		return nil, err
	}
	bDraftBuf, err := mkBuf(unsafe.Pointer(&w.BVocabDraft[0]), uint(len(w.BVocabDraft)*4), "bDraft")
	if err != nil {
		return nil, err
	}
	gammaBuf, err := mkBuf(unsafe.Pointer(&w.Gamma[0]), uint(len(w.Gamma)*4), "gamma")
	if err != nil {
		return nil, err
	}
	wVocabBuf, err := mkBuf(unsafe.Pointer(&w.WVocab[0]), uint(len(w.WVocab)*4), "wVocab")
	if err != nil {
		return nil, err
	}
	bVocabBuf, err := mkBuf(unsafe.Pointer(&w.BVocab[0]), uint(len(w.BVocab)*4), "bVocab")
	if err != nil {
		return nil, err
	}
	verifiedBuf, err := mkBuf(nil, uint(k*w.Dim*4), "verified")
	if err != nil {
		return nil, err
	}
	draftLogitsBuf, err := mkBuf(nil, uint(k*w.Vocab*4), "draftLogits")
	if err != nil {
		return nil, err
	}
	targetLogitsBuf, err := mkBuf(nil, uint(k*w.Vocab*4), "targetLogits")
	if err != nil {
		return nil, err
	}
	draftTokensBuf, err := mkBuf(nil, uint(k*4), "draftTokens")
	if err != nil {
		return nil, err
	}
	targetTokensBuf, err := mkBuf(nil, uint(k*4), "targetTokens")
	if err != nil {
		return nil, err
	}

	vp := verifyParams{
		K:             uint32(k),
		Dim:           uint32(w.Dim),
		Vocab:         uint32(w.Vocab),
		InPlaneElems:  uint32(inLayout.PlaneStride / inLayout.ElemSize),
		OutPlaneElems: uint32(outLayout.PlaneStride / outLayout.ElemSize),
		Eps:           w.Eps,
	}
	paramsBuf, err := mkBuf(unsafe.Pointer(&vp), uint(unsafe.Sizeof(vp)), "params")
	if err != nil {
		return nil, err
	}

	// Register zero-copy IOSurface-backed MTLBuffers AND weight/output buffers
	// with the Metal 4 residency set.
	if err := ctx.AddAllocations(
		inBuf, outBuf,
		wDraftBuf, bDraftBuf, gammaBuf, wVocabBuf, bVocabBuf,
		verifiedBuf, draftLogitsBuf, targetLogitsBuf,
		draftTokensBuf, targetTokensBuf, paramsBuf,
	); err != nil {
		return nil, fmt.Errorf("add metal4 residency allocations: %w", err)
	}

	draftLogitsArgs, err := ctx.NewArgumentTable("draft-logits-args",
		inBuf, wDraftBuf, bDraftBuf, draftLogitsBuf, paramsBuf)
	if err != nil {
		return nil, err
	}
	draftArgmaxArgs, err := ctx.NewArgumentTable("draft-argmax-args",
		draftLogitsBuf, draftTokensBuf, paramsBuf)
	if err != nil {
		return nil, err
	}
	rmsNormArgs, err := ctx.NewArgumentTable("verify-rmsnorm-args",
		inBuf, outBuf, gammaBuf, verifiedBuf, paramsBuf)
	if err != nil {
		return nil, err
	}
	targetLogitsArgs, err := ctx.NewArgumentTable("target-logits-args",
		verifiedBuf, wVocabBuf, bVocabBuf, targetLogitsBuf, paramsBuf)
	if err != nil {
		return nil, err
	}
	targetArgmaxArgs, err := ctx.NewArgumentTable("target-argmax-args",
		targetLogitsBuf, targetTokensBuf, paramsBuf)
	if err != nil {
		return nil, err
	}

	// Allocate a Metal 4 MTL4CounterHeap for per-pass GPU timestamps (4 slots:
	// [0,1] for draft-score pass, [2,3] for target-verify pass).
	var sampler *metalcounters.Sampler
	if metalcounters.Probe(dev).Metal4CounterHeap {
		s, sErr := metalcounters.NewHeapSampler(dev, 4)
		if sErr == nil {
			sampler = s
		}
	}

	rmsTG := uint(256)
	if maxTG := rmsNormPSO.MaxTotalThreadsPerThreadgroup(); maxTG < rmsTG {
		rmsTG = maxTG
	}
	for rmsTG > 32 && rmsTG > uint(w.Dim) {
		rmsTG >>= 1
	}

	ok = true
	return &metal4Verifier{
		dev:              dev,
		ctx:              ctx,
		sampler:          sampler,
		draftLogitsPSO:   draftLogitsPSO,
		rmsNormPSO:       rmsNormPSO,
		targetLogitsPSO:  targetLogitsPSO,
		argmaxPSO:        argmaxPSO,
		draftLogitsArgs:  draftLogitsArgs,
		draftArgmaxArgs:  draftArgmaxArgs,
		rmsNormArgs:      rmsNormArgs,
		targetLogitsArgs: targetLogitsArgs,
		targetArgmaxArgs: targetArgmaxArgs,
		wDraftBuf:        wDraftBuf,
		bDraftBuf:        bDraftBuf,
		gammaBuf:         gammaBuf,
		wVocabBuf:        wVocabBuf,
		bVocabBuf:        bVocabBuf,
		verifiedBuf:      verifiedBuf,
		draftLogitsBuf:   draftLogitsBuf,
		targetLogitsBuf:  targetLogitsBuf,
		draftTokensBuf:   draftTokensBuf,
		targetTokensBuf:  targetTokensBuf,
		paramsBuf:        paramsBuf,
		k:                k,
		dim:              w.Dim,
		vocab:            w.Vocab,
		rmsTG:            rmsTG,
	}, nil
}

func (v *metal4Verifier) Close() {
	if v.sampler != nil {
		_ = v.sampler.Close()
	}
	if v.ctx != nil {
		_ = v.ctx.Close()
	}
}

func (v *metal4Verifier) counterHeapActive() bool {
	return v.sampler != nil && v.sampler.Backend() == metalcounters.BackendCounterHeap
}

// runDraftScore encodes and runs the draft logits + argmax pass reading
// directly from the zero-copy ANE input IOSurface. It returns calibrated GPU
// [startNS, endNS] from x/metalcounters (or 0,0 if counter heap is unavailable).
func (v *metal4Verifier) runDraftScore(cal metalcounters.Calibration) (gpuStartNS, gpuEndNS uint64, err error) {
	slot, err := v.ctx.Acquire(metal4.DefaultTimeout)
	if err != nil {
		return 0, 0, fmt.Errorf("metal4 draft acquire: %w", err)
	}
	slot.Begin()
	enc := slot.CommandBuffer.ComputeCommandEncoder()
	if v.sampler != nil {
		_ = v.sampler.WriteTimestamp(enc, metal.MTL4TimestampGranularityPrecise, 0)
	}

	enc.SetComputePipelineState(v.draftLogitsPSO)
	enc.SetArgumentTable(v.draftLogitsArgs)
	tgW := min(uint(v.vocab), 64)
	tgH := min(uint(v.k), 4)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(v.vocab), Height: uint(v.k), Depth: 1},
		metal.MTLSize{Width: tgW, Height: tgH, Depth: 1},
	)

	metal4.DispatchBarrier(enc)

	enc.SetComputePipelineState(v.argmaxPSO)
	enc.SetArgumentTable(v.draftArgmaxArgs)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(v.k), Height: 1, Depth: 1},
		metal.MTLSize{Width: uint(v.k), Height: 1, Depth: 1},
	)

	if v.sampler != nil {
		_ = v.sampler.WriteTimestamp(enc, metal.MTL4TimestampGranularityPrecise, 1)
	}
	enc.EndEncoding()
	slot.End()

	if err := v.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		return 0, 0, fmt.Errorf("metal4 draft commit: %w", err)
	}

	if v.sampler != nil {
		nanos, rErr := v.sampler.ResolveRangeNanos(cal, 0, 2)
		if rErr == nil && len(nanos) == 2 && nanos[1] >= nanos[0] {
			return nanos[0], nanos[1], nil
		}
	}
	return 0, 0, nil
}

// runTargetVerify encodes and runs residual+RMSNorm -> target logits -> argmax
// reading directly from the zero-copy ANE output & input IOSurfaces.
func (v *metal4Verifier) runTargetVerify(cal metalcounters.Calibration) (gpuStartNS, gpuEndNS uint64, err error) {
	slot, err := v.ctx.Acquire(metal4.DefaultTimeout)
	if err != nil {
		return 0, 0, fmt.Errorf("metal4 verify acquire: %w", err)
	}
	slot.Begin()
	enc := slot.CommandBuffer.ComputeCommandEncoder()
	if v.sampler != nil {
		_ = v.sampler.WriteTimestamp(enc, metal.MTL4TimestampGranularityPrecise, 2)
	}

	enc.SetComputePipelineState(v.rmsNormPSO)
	enc.SetArgumentTable(v.rmsNormArgs)
	enc.DispatchThreadgroupsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(v.k), Height: 1, Depth: 1},
		metal.MTLSize{Width: v.rmsTG, Height: 1, Depth: 1},
	)

	metal4.DispatchBarrier(enc)

	enc.SetComputePipelineState(v.targetLogitsPSO)
	enc.SetArgumentTable(v.targetLogitsArgs)
	tgW := min(uint(v.vocab), 64)
	tgH := min(uint(v.k), 4)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(v.vocab), Height: uint(v.k), Depth: 1},
		metal.MTLSize{Width: tgW, Height: tgH, Depth: 1},
	)

	metal4.DispatchBarrier(enc)

	enc.SetComputePipelineState(v.argmaxPSO)
	enc.SetArgumentTable(v.targetArgmaxArgs)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(v.k), Height: 1, Depth: 1},
		metal.MTLSize{Width: uint(v.k), Height: 1, Depth: 1},
	)

	if v.sampler != nil {
		_ = v.sampler.WriteTimestamp(enc, metal.MTL4TimestampGranularityPrecise, 3)
	}
	enc.EndEncoding()
	slot.End()

	if err := v.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		return 0, 0, fmt.Errorf("metal4 verify commit: %w", err)
	}

	if v.sampler != nil {
		nanos, rErr := v.sampler.ResolveRangeNanos(cal, 2, 2)
		if rErr == nil && len(nanos) == 2 && nanos[1] >= nanos[0] {
			return nanos[0], nanos[1], nil
		}
	}
	return 0, 0, nil
}

func (v *metal4Verifier) readDraftTokens() []uint32 {
	src := unsafe.Slice((*uint32)(v.draftTokensBuf.Contents()), v.k)
	dst := make([]uint32, v.k)
	copy(dst, src)
	return dst
}

func (v *metal4Verifier) readTargetTokens() []uint32 {
	src := unsafe.Slice((*uint32)(v.targetTokensBuf.Contents()), v.k)
	dst := make([]uint32, v.k)
	copy(dst, src)
	return dst
}

func (v *metal4Verifier) readVerifiedHidden() []float32 {
	n := v.k * v.dim
	src := unsafe.Slice((*float32)(v.verifiedBuf.Contents()), n)
	dst := make([]float32, n)
	copy(dst, src)
	return dst
}

func (v *metal4Verifier) readDraftLogits() []float32 {
	n := v.k * v.vocab
	src := unsafe.Slice((*float32)(v.draftLogitsBuf.Contents()), n)
	dst := make([]float32, n)
	copy(dst, src)
	return dst
}

func (v *metal4Verifier) readTargetLogits() []float32 {
	n := v.k * v.vocab
	src := unsafe.Slice((*float32)(v.targetLogitsBuf.Contents()), n)
	dst := make([]float32, n)
	copy(dst, src)
	return dst
}

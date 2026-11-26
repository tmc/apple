//go:build darwin

// Command ane-metal-pingpong demonstrates zero-copy ANE <-> Metal GPU
// synchronization over shared IOSurface pages using MTLSharedEvent.
//
// It compiles a package-backed CoreML 1x1 convolution (W = 2*I) onto the Apple
// Neural Engine, wraps the ANE model's input and output IOSurfaces directly as
// zero-copy Metal buffers (MTLBuffer via NewBufferWithBytesNoCopy), proves page
// aliasing with x/zerocopy, validates a GPU-side torn-read/checksum oracle
// with a negative control, and benchmarks three ping-pong arms:
//
//  1. SharedEvent zero-copy: Metal GPU writes generation-stamped cache lines
//     into the ANE input IOSurface and signals an MTLSharedEvent; ANE waits on
//     the event in hardware (EvalBidirectional), computes y = 2*x into its
//     output IOSurface, and signals the next event value; Metal GPU waits on
//     that event in hardware and verifies every 64-byte cache line and checksum.
//  2. CPU-wait zero-copy: same shared IOSurfaces and compute kernels, but the
//     host waits on each engine completion before dispatching the next.
//  3. Impostor control (memcpy): separate non-aliased Metal buffers with
//     explicit CPU copies into/out of the ANE IOSurfaces on every iteration.
//
//	go run ./examples/iosurface/ane-metal-pingpong
//	go run ./examples/iosurface/ane-metal-pingpong -channels 64 -spatial 256 -iters 200
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/coremlcompiler"
	"github.com/tmc/apple/x/coremlcompiler/nnproto"
	"github.com/tmc/apple/x/zerocopy"
)

const metalShaderSource = `
#include <metal_stdlib>
using namespace metal;

struct LayoutParams {
	uint channels;
	uint width;
	uint planeElems;   // planeStride / elemSize
	uint elemsPerLine; // 64 / elemSize
	uint gen;
	uint prevGen;
	uint scale;
	uint pad;
};

struct OracleReport {
	atomic_uint currentLines;
	atomic_uint staleLines;
	atomic_uint tornLines;
	atomic_uint mismatchedElems;
	atomic_uint digestLo;
	atomic_uint digestHi;
};

inline uint expected_val(uint gen, uint lane) {
	return (gen % 500u) + 1u + (lane & 15u);
}

inline void atomic_add_u64(device atomic_uint *lo, device atomic_uint *hi, ulong val) {
	uint addLo = uint(val & 0xfffffffful);
	uint addHi = uint(val >> 32);
	uint oldLo = atomic_fetch_add_explicit(lo, addLo, memory_order_relaxed);
	if (oldLo + addLo < oldLo) {
		addHi += 1u;
	}
	if (addHi != 0u) {
		atomic_fetch_add_explicit(hi, addHi, memory_order_relaxed);
	}
}

kernel void write_gen_f16(
	device half *dst [[buffer(0)]],
	constant LayoutParams &p [[buffer(1)]],
	uint2 gid [[thread_position_in_grid]])
{
	if (gid.x >= p.width || gid.y >= p.channels) {
		return;
	}
	uint lane = gid.x % p.elemsPerLine;
	uint v = expected_val(p.gen, lane);
	dst[gid.y * p.planeElems + gid.x] = half(v);
}

kernel void write_gen_f32(
	device float *dst [[buffer(0)]],
	constant LayoutParams &p [[buffer(1)]],
	uint2 gid [[thread_position_in_grid]])
{
	if (gid.x >= p.width || gid.y >= p.channels) {
		return;
	}
	uint lane = gid.x % p.elemsPerLine;
	uint v = expected_val(p.gen, lane);
	dst[gid.y * p.planeElems + gid.x] = float(v);
}

// Each thread verifies one 64-byte cache line (elemsPerLine elements) within a channel row.
kernel void verify_gen_f16(
	device const half *src [[buffer(0)]],
	constant LayoutParams &p [[buffer(1)]],
	device OracleReport *rep [[buffer(2)]],
	uint2 gid [[thread_position_in_grid]])
{
	uint linesPerRow = (p.width + p.elemsPerLine - 1u) / p.elemsPerLine;
	if (gid.x >= linesPerRow || gid.y >= p.channels) {
		return;
	}
	uint startW = gid.x * p.elemsPerLine;
	uint endW = min(startW + p.elemsPerLine, p.width);
	uint base = gid.y * p.planeElems;

	uint curMatches = 0u;
	uint staleMatches = 0u;
	uint count = endW - startW;
	ulong lineDigest = 0ul;

	for (uint w = startW; w < endW; w++) {
		uint lane = w - startW;
		half raw = src[base + w];
		uint got = uint(rint(float(raw)));
		uint wantCur = p.scale * expected_val(p.gen, lane);
		uint wantPrev = p.scale * expected_val(p.prevGen, lane);
		if (got == wantCur) {
			curMatches++;
		}
		if (p.prevGen != 0u && got == wantPrev) {
			staleMatches++;
		}
		ulong idx = ulong(gid.y * p.width + w + 1u);
		ulong mix = ((idx * 2654435761ul) & 0xfffffffful) | 1ul;
		lineDigest += ulong(got) * mix;
	}

	if (curMatches == count) {
		atomic_fetch_add_explicit(&rep->currentLines, 1u, memory_order_relaxed);
	} else if (staleMatches == count) {
		atomic_fetch_add_explicit(&rep->staleLines, 1u, memory_order_relaxed);
		atomic_fetch_add_explicit(&rep->mismatchedElems, count - curMatches, memory_order_relaxed);
	} else {
		atomic_fetch_add_explicit(&rep->tornLines, 1u, memory_order_relaxed);
		atomic_fetch_add_explicit(&rep->mismatchedElems, count - curMatches, memory_order_relaxed);
	}
	atomic_add_u64(&rep->digestLo, &rep->digestHi, lineDigest);
}

kernel void verify_gen_f32(
	device const float *src [[buffer(0)]],
	constant LayoutParams &p [[buffer(1)]],
	device OracleReport *rep [[buffer(2)]],
	uint2 gid [[thread_position_in_grid]])
{
	uint linesPerRow = (p.width + p.elemsPerLine - 1u) / p.elemsPerLine;
	if (gid.x >= linesPerRow || gid.y >= p.channels) {
		return;
	}
	uint startW = gid.x * p.elemsPerLine;
	uint endW = min(startW + p.elemsPerLine, p.width);
	uint base = gid.y * p.planeElems;

	uint curMatches = 0u;
	uint staleMatches = 0u;
	uint count = endW - startW;
	ulong lineDigest = 0ul;

	for (uint w = startW; w < endW; w++) {
		uint lane = w - startW;
		float raw = src[base + w];
		uint got = uint(rint(raw));
		uint wantCur = p.scale * expected_val(p.gen, lane);
		uint wantPrev = p.scale * expected_val(p.prevGen, lane);
		if (got == wantCur) {
			curMatches++;
		}
		if (p.prevGen != 0u && got == wantPrev) {
			staleMatches++;
		}
		ulong idx = ulong(gid.y * p.width + w + 1u);
		ulong mix = ((idx * 2654435761ul) & 0xfffffffful) | 1ul;
		lineDigest += ulong(got) * mix;
	}

	if (curMatches == count) {
		atomic_fetch_add_explicit(&rep->currentLines, 1u, memory_order_relaxed);
	} else if (staleMatches == count) {
		atomic_fetch_add_explicit(&rep->staleLines, 1u, memory_order_relaxed);
		atomic_fetch_add_explicit(&rep->mismatchedElems, count - curMatches, memory_order_relaxed);
	} else {
		atomic_fetch_add_explicit(&rep->tornLines, 1u, memory_order_relaxed);
		atomic_fetch_add_explicit(&rep->mismatchedElems, count - curMatches, memory_order_relaxed);
	}
	atomic_add_u64(&rep->digestLo, &rep->digestHi, lineDigest);
}
`

type layoutParams struct {
	Channels     uint32
	Width        uint32
	PlaneElems   uint32
	ElemsPerLine uint32
	Gen          uint32
	PrevGen      uint32
	Scale        uint32
	Pad          uint32
}

type pingPongConfig struct {
	Channels int
	Spatial  int
	Warmup   int
	Iters    int
	FWToFW   bool
}

type armResult struct {
	Name    string
	Stats   latencyStats
	Oracle  oracleSummary
	Elapsed time.Duration
}

type pingPongHarness struct {
	cfg      pingPongConfig
	tmpDir   string
	client   *ane.Client
	model    *ane.Model
	pool     *zerocopy.SurfacePool
	aneEvent *ane.SharedEvent
	queue    metal.MTLCommandQueue

	inLayout  ane.TensorLayout
	outLayout ane.TensorLayout
	inSlab    *zerocopy.SurfaceSlab
	outSlab   *zerocopy.SurfaceSlab

	// Impostor control: separate non-aliased Metal buffers.
	impInBuf  metal.MTLBufferObject
	impOutBuf metal.MTLBufferObject

	// Small shared buffer for the GPU verify kernel's atomic oracle report.
	reportBuf metal.MTLBufferObject

	writePipe  metal.MTLComputePipelineState
	verifyPipe metal.MTLComputePipelineState
}

func buildScalePackage(channels, spatial int, dir string) (string, error) {
	weights := make([]float32, channels*channels)
	for c := 0; c < channels; c++ {
		weights[c*channels+c] = float32(scaleFactor)
	}
	conv, err := nnproto.Conv1x1("scale2", "x", "out", channels, channels, weights)
	if err != nil {
		return "", fmt.Errorf("nnproto conv1x1: %w", err)
	}
	m := nnproto.Model{
		Inputs:  []nnproto.Feature{{Name: "x", Shape: []int64{int64(channels), 1, int64(spatial)}}},
		Outputs: []nnproto.Feature{{Name: "out", Shape: []int64{int64(channels), 1, int64(spatial)}}},
		Layers:  []nnproto.Layer{conv},
	}
	protoBytes, err := m.Encode()
	if err != nil {
		return "", fmt.Errorf("nnproto encode: %w", err)
	}
	mlmodelPath := filepath.Join(dir, "scale2.mlmodel")
	if err := os.WriteFile(mlmodelPath, protoBytes, 0o644); err != nil {
		return "", fmt.Errorf("write mlmodel: %w", err)
	}
	modelcPath, err := coremlcompiler.CompileMLModelAtURL(mlmodelPath)
	if err != nil {
		return "", fmt.Errorf("compile mlmodel: %w", err)
	}
	return modelcPath, nil
}

func newPingPongHarness(cfg pingPongConfig) (*pingPongHarness, error) {
	if cfg.Channels <= 0 || cfg.Spatial <= 0 {
		return nil, fmt.Errorf("channels (%d) and spatial (%d) must be positive", cfg.Channels, cfg.Spatial)
	}
	tmpDir, err := os.MkdirTemp("", "ane-metal-pingpong-*")
	if err != nil {
		return nil, fmt.Errorf("mkdirtemp: %w", err)
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			os.RemoveAll(tmpDir)
		}
	}()

	modelcPath, err := buildScalePackage(cfg.Channels, cfg.Spatial, tmpDir)
	if err != nil {
		return nil, err
	}

	client, err := ane.Open()
	if err != nil {
		return nil, fmt.Errorf("ane open: %w", err)
	}
	m, err := client.Compile(ane.CompileOptions{
		ModelType:   ane.ModelTypePackage,
		PackagePath: modelcPath,
	})
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("ane compile package: %w", err)
	}

	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		m.Close()
		client.Close()
		return nil, fmt.Errorf("new surface pool: %w", err)
	}
	aneEvent, err := ane.SharedEventFromPort(pool.EventPort())
	if err != nil {
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("ane shared event from port: %w", err)
	}

	inSlab, err := pool.Wrap(iosurface.IOSurfaceRef(m.InputSurface(0)))
	if err != nil {
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("wrap input surface: %w", err)
	}
	outSlab, err := pool.Wrap(iosurface.IOSurfaceRef(m.OutputSurface(0)))
	if err != nil {
		inSlab.Close()
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("wrap output surface: %w", err)
	}

	inLayout := m.InputLayout(0)
	outLayout := m.OutputLayout(0)
	if inLayout.ElemSize != outLayout.ElemSize || (inLayout.ElemSize != 2 && inLayout.ElemSize != 4) {
		outSlab.Close()
		inSlab.Close()
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("unsupported layout elem sizes: in=%d out=%d", inLayout.ElemSize, outLayout.ElemSize)
	}

	dev := pool.Device()
	lib, err := dev.NewLibraryWithSourceOptionsError(metalShaderSource, nil)
	if err != nil {
		outSlab.Close()
		inSlab.Close()
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("compile metal shader: %w", err)
	}

	writeName, verifyName := "write_gen_f16", "verify_gen_f16"
	if inLayout.ElemSize == 4 {
		writeName, verifyName = "write_gen_f32", "verify_gen_f32"
	}
	writeFn := lib.NewFunctionWithName(writeName)
	verifyFn := lib.NewFunctionWithName(verifyName)
	if writeFn.GetID() == 0 || verifyFn.GetID() == 0 {
		outSlab.Close()
		inSlab.Close()
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("metal functions %q / %q not found", writeName, verifyName)
	}
	writePipe, err := dev.NewComputePipelineStateWithFunctionError(writeFn)
	if err != nil {
		outSlab.Close()
		inSlab.Close()
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("write pipeline: %w", err)
	}
	verifyPipe, err := dev.NewComputePipelineStateWithFunctionError(verifyFn)
	if err != nil {
		outSlab.Close()
		inSlab.Close()
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("verify pipeline: %w", err)
	}

	impIn := dev.NewBufferWithLengthOptions(inSlab.Buffer().Length(), metal.MTLResourceStorageModeShared)
	impOut := dev.NewBufferWithLengthOptions(outSlab.Buffer().Length(), metal.MTLResourceStorageModeShared)
	rep := dev.NewBufferWithLengthOptions(uint(unsafe.Sizeof(oracleLineReport{})), metal.MTLResourceStorageModeShared)
	if impIn.GetID() == 0 || impOut.GetID() == 0 || rep.GetID() == 0 {
		outSlab.Close()
		inSlab.Close()
		aneEvent.Close()
		pool.Close()
		m.Close()
		client.Close()
		return nil, fmt.Errorf("failed to allocate auxiliary Metal buffers")
	}

	cleanupTmp = false
	return &pingPongHarness{
		cfg:        cfg,
		tmpDir:     tmpDir,
		client:     client,
		model:      m,
		pool:       pool,
		aneEvent:   aneEvent,
		queue:      dev.NewCommandQueue(),
		inLayout:   inLayout,
		outLayout:  outLayout,
		inSlab:     inSlab,
		outSlab:    outSlab,
		impInBuf:   metal.MTLBufferObjectFromID(impIn.GetID()),
		impOutBuf:  metal.MTLBufferObjectFromID(impOut.GetID()),
		reportBuf:  metal.MTLBufferObjectFromID(rep.GetID()),
		writePipe:  writePipe,
		verifyPipe: verifyPipe,
	}, nil
}

func (h *pingPongHarness) Close() {
	if h.outSlab != nil {
		h.outSlab.Close()
	}
	if h.inSlab != nil {
		h.inSlab.Close()
	}
	if h.aneEvent != nil {
		h.aneEvent.Close()
	}
	if h.pool != nil {
		h.pool.Close()
	}
	if h.model != nil {
		h.model.Close()
	}
	if h.client != nil {
		h.client.Close()
	}
	if h.tmpDir != "" {
		os.RemoveAll(h.tmpDir)
	}
}

// verifyZeroCopyAliasing proves via x/zerocopy that the ANE IOSurface slabs
// and Metal MTLBuffers alias the exact same physical memory, and that the
// impostor buffers do not.
func (h *pingPongHarness) verifyZeroCopyAliasing() error {
	if err := h.inSlab.Verify(); err != nil {
		return fmt.Errorf("input zero-copy: %w", err)
	}
	if err := h.outSlab.Verify(); err != nil {
		return fmt.Errorf("output zero-copy: %w", err)
	}
	if err := zerocopy.Check(h.inSlab.Bytes(), unsafe.Slice((*byte)(h.impInBuf.Contents()), h.impInBuf.Length())); err == nil {
		return fmt.Errorf("impostor input buffer unexpectedly aliased IOSurface")
	}
	if err := zerocopy.Check(h.outSlab.Bytes(), unsafe.Slice((*byte)(h.impOutBuf.Contents()), h.impOutBuf.Length())); err == nil {
		return fmt.Errorf("impostor output buffer unexpectedly aliased IOSurface")
	}
	return nil
}

func (h *pingPongHarness) makeParams(l ane.TensorLayout, gen, prevGen uint32) layoutParams {
	return layoutParams{
		Channels:     uint32(l.Channels),
		Width:        uint32(l.Width),
		PlaneElems:   uint32(l.PlaneStride / l.ElemSize),
		ElemsPerLine: uint32(cacheLineBytes / l.ElemSize),
		Gen:          gen,
		PrevGen:      prevGen,
		Scale:        scaleFactor,
	}
}

func (h *pingPongHarness) resetReport() {
	rep := (*oracleLineReport)(h.reportBuf.Contents())
	*rep = oracleLineReport{}
}

func (h *pingPongHarness) readReport() oracleLineReport {
	return *(*oracleLineReport)(h.reportBuf.Contents())
}

func (h *pingPongHarness) linesPerPass() uint64 {
	elemsPerLine := cacheLineBytes / h.outLayout.ElemSize
	linesPerRow := (h.outLayout.Width + elemsPerLine - 1) / elemsPerLine
	return uint64(h.outLayout.Channels * linesPerRow)
}

func (h *pingPongHarness) encodeWrite(cb metal.MTLCommandBuffer, dst metal.MTLBufferObject, gen uint32) {
	p := h.makeParams(h.inLayout, gen, 0)
	pBytes := unsafe.Slice((*byte)(unsafe.Pointer(&p)), unsafe.Sizeof(p))
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(h.writePipe)
	enc.SetBufferWithOffsetAtIndex(dst, 0, 0)
	enc.SetBytesLengthAtIndex(pBytes, 1)
	tgW := min(uint(h.inLayout.Width), 16)
	tgH := min(uint(h.inLayout.Channels), 16)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(h.inLayout.Width), Height: uint(h.inLayout.Channels), Depth: 1},
		metal.MTLSize{Width: tgW, Height: tgH, Depth: 1},
	)
	enc.EndEncoding()
	runtime.KeepAlive(p)
}

func (h *pingPongHarness) encodeVerify(cb metal.MTLCommandBuffer, src metal.MTLBufferObject, gen, prevGen uint32) {
	p := h.makeParams(h.outLayout, gen, prevGen)
	pBytes := unsafe.Slice((*byte)(unsafe.Pointer(&p)), unsafe.Sizeof(p))
	linesPerRow := (h.outLayout.Width + int(p.ElemsPerLine) - 1) / int(p.ElemsPerLine)
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(h.verifyPipe)
	enc.SetBufferWithOffsetAtIndex(src, 0, 0)
	enc.SetBytesLengthAtIndex(pBytes, 1)
	enc.SetBufferWithOffsetAtIndex(h.reportBuf, 0, 2)
	tgW := min(uint(linesPerRow), 16)
	tgH := min(uint(h.outLayout.Channels), 16)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(linesPerRow), Height: uint(h.outLayout.Channels), Depth: 1},
		metal.MTLSize{Width: tgW, Height: tgH, Depth: 1},
	)
	enc.EndEncoding()
	runtime.KeepAlive(p)
}

func (h *pingPongHarness) recordOracle(sum *oracleSummary, rep oracleLineReport, gen uint32) {
	sum.Iterations++
	sum.TotalLines += h.linesPerPass()
	sum.CurrentLines += uint64(rep.CurrentLines)
	sum.StaleLines += uint64(rep.StaleLines)
	sum.TornLines += uint64(rep.TornLines)
	sum.MismatchedElems += uint64(rep.MismatchedElems)
	want := expectedDigest(gen, h.outLayout.Channels, h.outLayout.Width, h.outLayout.ElemSize)
	if rep.digest() != want {
		sum.DigestFailures++
	}
}

// verifyOracleNegativeControl proves the GPU oracle is sensitive by injecting
// both a stale cache line and a torn cache line (partial overwrite within a
// 64-byte line) and asserting both are classified and fail the digest check.
func (h *pingPongHarness) verifyOracleNegativeControl() (oracleLineReport, error) {
	// Produce a valid generation 10 output on ANE first.
	const gen = 10
	const prevGen = 9
	cbW := h.queue.CommandBuffer()
	h.encodeWrite(cbW, h.inSlab.Buffer(), gen)
	cbW.Commit()
	cbW.WaitUntilCompleted()
	if err := h.model.Eval(); err != nil {
		return oracleLineReport{}, fmt.Errorf("negative control eval: %w", err)
	}

	// Copy valid output into impOutBuf and inject 1 stale line (row 0, line 0)
	// and 1 torn line (row 1, line 0: half current, half corrupted).
	outBytes := h.outSlab.Bytes()
	impBytes := unsafe.Slice((*byte)(h.impOutBuf.Contents()), h.impOutBuf.Length())
	copy(impBytes, outBytes)

	elemsPerLine := cacheLineBytes / h.outLayout.ElemSize
	planeElems := h.outLayout.PlaneStride / h.outLayout.ElemSize
	if h.outLayout.ElemSize == 2 {
		u16 := unsafe.Slice((*uint16)(h.impOutBuf.Contents()), len(impBytes)/2)
		// Stale line: write prevGen values across channel 0, line 0.
		for lane := 0; lane < min(elemsPerLine, h.outLayout.Width); lane++ {
			u16[lane] = float32ToFP16(float32(expectedOutput(prevGen, lane)))
		}
		// Torn line: overwrite only the first element of channel 1 (or line 1 if channels==1).
		tornOff := planeElems
		if h.outLayout.Channels < 2 {
			tornOff = elemsPerLine
		}
		u16[tornOff] = float32ToFP16(float32(expectedOutput(prevGen, 0)))
	} else {
		f32 := unsafe.Slice((*float32)(h.impOutBuf.Contents()), len(impBytes)/4)
		for lane := 0; lane < min(elemsPerLine, h.outLayout.Width); lane++ {
			f32[lane] = float32(expectedOutput(prevGen, lane))
		}
		tornOff := planeElems
		if h.outLayout.Channels < 2 {
			tornOff = elemsPerLine
		}
		f32[tornOff] = float32(expectedOutput(prevGen, 0))
	}

	h.resetReport()
	cbV := h.queue.CommandBuffer()
	h.encodeVerify(cbV, h.impOutBuf, gen, prevGen)
	cbV.Commit()
	cbV.WaitUntilCompleted()
	rep := h.readReport()
	wantDigest := expectedDigest(gen, h.outLayout.Channels, h.outLayout.Width, h.outLayout.ElemSize)
	if rep.StaleLines != 1 || rep.TornLines != 1 || rep.digest() == wantDigest {
		return rep, fmt.Errorf("oracle negative control failed: got stale=%d torn=%d digestMatch=%v (want stale=1 torn=1 digestMatch=false)",
			rep.StaleLines, rep.TornLines, rep.digest() == wantDigest)
	}
	return rep, nil
}

// runSharedEventArm benchmarks hardware-synchronized MTLSharedEvent <-> ANE ping-pong.
// Both GPU command buffers (writer + reader) are committed before ANE eval so
// GPU->ANE and ANE->GPU handoffs execute in hardware via shared events with no
// intermediate CPU wait.
func (h *pingPongHarness) runSharedEventArm(baseGen uint32) (armResult, error) {
	mtlEv := h.pool.MetalEvent()
	evalOpts := ane.SharedEventEvalOptions{
		DisableIOFencesUseSharedEvents: true,
		EnableFWToFWSignal:             h.cfg.FWToFW,
	}

	total := h.cfg.Warmup + h.cfg.Iters
	samples := make([]time.Duration, 0, h.cfg.Iters)
	var oracle oracleSummary

	armStart := time.Now()
	for i := 0; i < total; i++ {
		gen := baseGen + uint32(i) + 1
		prevGen := gen - 1
		if i == 0 {
			prevGen = 0
		}

		sigGPU := h.pool.NextEventValue()
		sigANE := h.pool.NextEventValue()

		h.resetReport()
		iterStart := time.Now()

		// 1. GPU writes generation into shared ANE input IOSurface and signals sigGPU.
		cbWrite := h.queue.CommandBuffer()
		h.encodeWrite(cbWrite, h.inSlab.Buffer(), gen)
		cbWrite.EncodeSignalEventValue(mtlEv, sigGPU)
		cbWrite.Commit()

		// 2. GPU queues verify pass waiting in hardware on ANE's sigANE.
		cbRead := h.queue.CommandBuffer()
		cbRead.EncodeWaitForEventValue(mtlEv, sigANE)
		h.encodeVerify(cbRead, h.outSlab.Buffer(), gen, prevGen)
		cbRead.Commit()

		// 3. ANE waits in hardware for sigGPU, computes y = 2*x, and signals sigANE.
		if err := h.model.EvalBidirectionalEvents(h.aneEvent, sigGPU, h.aneEvent, sigANE, evalOpts); err != nil {
			return armResult{}, fmt.Errorf("shared-event iter %d EvalBidirectionalEvents: %w", i, err)
		}

		// 4. Wait for GPU verify pass to finish so host can read the oracle report.
		cbRead.WaitUntilCompleted()
		dur := time.Since(iterStart)

		if i >= h.cfg.Warmup {
			samples = append(samples, dur)
			h.recordOracle(&oracle, h.readReport(), gen)
		}
	}
	return armResult{
		Name:    "shared-event (zero-copy)",
		Stats:   computeLatencyStats(samples),
		Oracle:  oracle,
		Elapsed: time.Since(armStart),
	}, nil
}

// runCPUWaitArm benchmarks the same zero-copy IOSurfaces with CPU-mediated waits.
func (h *pingPongHarness) runCPUWaitArm(baseGen uint32) (armResult, error) {
	total := h.cfg.Warmup + h.cfg.Iters
	samples := make([]time.Duration, 0, h.cfg.Iters)
	var oracle oracleSummary

	armStart := time.Now()
	for i := 0; i < total; i++ {
		gen := baseGen + uint32(i) + 1
		prevGen := gen - 1
		if i == 0 {
			prevGen = 0
		}

		h.resetReport()
		iterStart := time.Now()

		cbWrite := h.queue.CommandBuffer()
		h.encodeWrite(cbWrite, h.inSlab.Buffer(), gen)
		cbWrite.Commit()
		cbWrite.WaitUntilCompleted()

		if err := h.model.Eval(); err != nil {
			return armResult{}, fmt.Errorf("cpu-wait iter %d Eval: %w", i, err)
		}

		cbRead := h.queue.CommandBuffer()
		h.encodeVerify(cbRead, h.outSlab.Buffer(), gen, prevGen)
		cbRead.Commit()
		cbRead.WaitUntilCompleted()

		dur := time.Since(iterStart)
		if i >= h.cfg.Warmup {
			samples = append(samples, dur)
			h.recordOracle(&oracle, h.readReport(), gen)
		}
	}
	return armResult{
		Name:    "cpu-wait (zero-copy)",
		Stats:   computeLatencyStats(samples),
		Oracle:  oracle,
		Elapsed: time.Since(armStart),
	}, nil
}

// runImpostorMemcpyArm benchmarks the copy-based control: separate non-aliased
// Metal buffers with explicit CPU memcpy into and out of the ANE IOSurfaces.
func (h *pingPongHarness) runImpostorMemcpyArm(baseGen uint32) (armResult, error) {
	total := h.cfg.Warmup + h.cfg.Iters
	samples := make([]time.Duration, 0, h.cfg.Iters)
	var oracle oracleSummary

	inRef := iosurface.IOSurfaceRef(h.model.InputSurface(0))
	outRef := iosurface.IOSurfaceRef(h.model.OutputSurface(0))
	impInSlice := unsafe.Slice((*byte)(h.impInBuf.Contents()), h.impInBuf.Length())
	impOutSlice := unsafe.Slice((*byte)(h.impOutBuf.Contents()), h.impOutBuf.Length())

	armStart := time.Now()
	for i := 0; i < total; i++ {
		gen := baseGen + uint32(i) + 1
		prevGen := gen - 1
		if i == 0 {
			prevGen = 0
		}

		h.resetReport()
		iterStart := time.Now()

		// 1. GPU writes into separate non-aliased Metal buffer.
		cbWrite := h.queue.CommandBuffer()
		h.encodeWrite(cbWrite, h.impInBuf, gen)
		cbWrite.Commit()
		cbWrite.WaitUntilCompleted()

		// 2. Explicit CPU memcpy: Metal buffer -> ANE input IOSurface.
		if rc := iosurface.IOSurfaceLock(inRef, 0, nil); rc != 0 {
			return armResult{}, fmt.Errorf("impostor lock input rc=%d", rc)
		}
		aneIn := unsafe.Slice((*byte)(iosurface.IOSurfaceGetBaseAddress(inRef)), len(impInSlice))
		copy(aneIn, impInSlice)
		iosurface.IOSurfaceUnlock(inRef, 0, nil)

		// 3. ANE eval.
		if err := h.model.Eval(); err != nil {
			return armResult{}, fmt.Errorf("impostor iter %d Eval: %w", i, err)
		}

		// 4. Explicit CPU memcpy: ANE output IOSurface -> separate Metal buffer.
		if rc := iosurface.IOSurfaceLock(outRef, 1, nil); rc != 0 {
			return armResult{}, fmt.Errorf("impostor lock output rc=%d", rc)
		}
		aneOut := unsafe.Slice((*byte)(iosurface.IOSurfaceGetBaseAddress(outRef)), len(impOutSlice))
		copy(impOutSlice, aneOut)
		iosurface.IOSurfaceUnlock(outRef, 1, nil)

		// 5. GPU verifies separate Metal buffer.
		cbRead := h.queue.CommandBuffer()
		h.encodeVerify(cbRead, h.impOutBuf, gen, prevGen)
		cbRead.Commit()
		cbRead.WaitUntilCompleted()

		dur := time.Since(iterStart)
		if i >= h.cfg.Warmup {
			samples = append(samples, dur)
			h.recordOracle(&oracle, h.readReport(), gen)
		}
	}
	return armResult{
		Name:    "impostor (memcpy)",
		Stats:   computeLatencyStats(samples),
		Oracle:  oracle,
		Elapsed: time.Since(armStart),
	}, nil
}

// float32ToFP16 converts a small non-negative integer float32 to IEEE 754 float16.
func float32ToFP16(f float32) uint16 {
	bits := *(*uint32)(unsafe.Pointer(&f))
	sign := uint16((bits >> 16) & 0x8000)
	exp := int((bits>>23)&0xff) - 127
	frac := bits & 0x7fffff
	if exp < -14 {
		return sign
	}
	if exp > 15 {
		return sign | 0x7c00
	}
	return sign | uint16((exp+15)<<10) | uint16(frac>>13)
}

func main() {
	log.SetFlags(0)
	channels := flag.Int("channels", 64, "tensor channels C")
	spatial := flag.Int("spatial", 256, "tensor spatial width W")
	warmup := flag.Int("warmup", 10, "warmup iterations per arm")
	iters := flag.Int("iters", 200, "measured ping-pong iterations per arm")
	fwtofw := flag.Bool("fwtofw", false, "set kANEFEnableFWToFWSignal on ANE shared-event eval")
	flag.Parse()

	cfg := pingPongConfig{
		Channels: *channels,
		Spatial:  *spatial,
		Warmup:   *warmup,
		Iters:    *iters,
		FWToFW:   *fwtofw,
	}

	h, err := newPingPongHarness(cfg)
	if err != nil {
		log.Fatalf("ane-metal-pingpong: %v", err)
	}
	defer h.Close()

	fmt.Printf("ANE <-> Metal Zero-Copy Shared-Event Ping-Pong\n")
	fmt.Printf("Tensor: [1, %d, 1, %d] elemSize=%dB (input alloc=%dB, output alloc=%dB, %d cache lines/pass)\n",
		h.inLayout.Channels, h.inLayout.Width, h.inLayout.ElemSize,
		h.inLayout.AllocSize(), h.outLayout.AllocSize(), h.linesPerPass())
	fmt.Printf("Iterations: %d warmup + %d measured per arm (fwtofw=%v)\n\n", cfg.Warmup, cfg.Iters, cfg.FWToFW)

	if err := h.verifyZeroCopyAliasing(); err != nil {
		log.Fatalf("ane-metal-pingpong: aliasing check: %v", err)
	}
	fmt.Printf("[PASS] x/zerocopy aliasing: ANE IOSurfaces <-> MTLBuffers share physical pages; impostor buffers isolated\n")

	negRep, err := h.verifyOracleNegativeControl()
	if err != nil {
		log.Fatalf("ane-metal-pingpong: oracle negative control: %v", err)
	}
	fmt.Printf("[PASS] oracle negative control: injected 1 stale + 1 torn line -> detected stale=%d torn=%d mismatched=%d\n\n",
		negRep.StaleLines, negRep.TornLines, negRep.MismatchedElems)

	arms := make([]armResult, 0, 3)
	resShared, err := h.runSharedEventArm(100)
	if err != nil {
		log.Fatalf("ane-metal-pingpong: %v", err)
	}
	arms = append(arms, resShared)

	resCPU, err := h.runCPUWaitArm(10000)
	if err != nil {
		log.Fatalf("ane-metal-pingpong: %v", err)
	}
	arms = append(arms, resCPU)

	resImp, err := h.runImpostorMemcpyArm(20000)
	if err != nil {
		log.Fatalf("ane-metal-pingpong: %v", err)
	}
	arms = append(arms, resImp)

	fmt.Printf("%-26s  %s  %s\n", "Arm", "Round-Trip Latency (GPU->ANE->GPU)", "Oracle (cur/stale/torn/digestErr)")
	fmt.Printf("%-26s  %s  %s\n", "--------------------------", "--------------------------------------------------------------", "---------------------------------")
	for _, a := range arms {
		status := "PASS"
		if !a.Oracle.ok() {
			status = "FAIL"
		}
		fmt.Printf("%-26s  %s  [%s] %d/%d/%d/%d\n",
			a.Name, a.Stats, status,
			a.Oracle.CurrentLines, a.Oracle.StaleLines, a.Oracle.TornLines, a.Oracle.DigestFailures)
		if !a.Oracle.ok() {
			log.Fatalf("ane-metal-pingpong: arm %q failed visibility oracle", a.Name)
		}
	}
}

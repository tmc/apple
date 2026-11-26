//go:build darwin

// Command dispatch-profiler benchmarks per-dispatch GPU timestamp sampling on a
// 32-dispatch synthetic transformer micro-layer using github.com/tmc/apple/x/metalcounters.
//
// It compares barrier-serialized vs. concurrent/overlapped execution across both
// Metal 3 (MTLCounterSampleBuffer) and Metal 4 (MTL4CounterHeap), reporting
// per-dispatch GPU durations, per-sample overhead, and the delta against
// MTLCommandBuffer GPUStartTime/GPUEndTime.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalcounters"
)

const (
	numDispatches = 32
	stagesCount   = 4
	headsPerStage = 8
)

const transformerMSL = `
#include <metal_stdlib>
using namespace metal;

struct DispatchParams {
    uint offset;
    uint workIters;
    float scale;
    uint pad;
};

kernel void rmsnorm_tile(device float *buf [[buffer(0)]],
                         constant DispatchParams &p [[buffer(1)]],
                         uint gid [[thread_position_in_grid]]) {
    float x = buf[p.offset + gid];
    float sq = x * x + 1e-5f;
    for (uint i = 0; i < p.workIters; i++) {
        x = x * rsqrt(sq) * p.scale + 0.001f;
        sq = fma(x, x, 1e-5f);
    }
    buf[p.offset + gid] = x;
}

kernel void qkv_proj_head(device float *buf [[buffer(0)]],
                          constant DispatchParams &p [[buffer(1)]],
                          uint gid [[thread_position_in_grid]]) {
    float acc = buf[p.offset + gid];
    float w = p.scale;
    for (uint i = 0; i < p.workIters; i++) {
        acc = fma(acc, w, 0.0005f);
        w = fma(w, 0.9999f, 0.0001f);
    }
    buf[p.offset + gid] = acc;
}

kernel void attn_score_head(device float *buf [[buffer(0)]],
                            constant DispatchParams &p [[buffer(1)]],
                            uint gid [[thread_position_in_grid]]) {
    float v = buf[p.offset + gid];
    for (uint i = 0; i < p.workIters; i++) {
        float s = v * p.scale;
        v = exp(-fabs(s) * 0.01f) * s + 0.001f;
    }
    buf[p.offset + gid] = v;
}

kernel void mlp_swiglu_tile(device float *buf [[buffer(0)]],
                            constant DispatchParams &p [[buffer(1)]],
                            uint gid [[thread_position_in_grid]]) {
    float x = buf[p.offset + gid];
    for (uint i = 0; i < p.workIters; i++) {
        float gate = x / (1.0f + exp(-x));
        x = fma(gate, p.scale, 0.0002f);
    }
    buf[p.offset + gid] = x;
}
`

type dispatchParams struct {
	offset    uint32
	workIters uint32
	scale     float32
	pad       uint32
}

type dispatchSpec struct {
	index   int
	name    string
	stage   int
	offset  uint32
	iters   uint32
	scale   float32
	threads int
}

type config struct {
	threads int
	work    int
	iters   int
	warmup  int
	verbose bool
}

type metal3Run struct {
	// Per-dispatch durations in microseconds (len == numDispatches).
	perDispatchUS []float64
	// Total counter span (end - start) in microseconds.
	counterSpanUS float64
	// Command buffer GPU duration (GPUEndTime - GPUStartTime) in microseconds.
	cmdBufGPUUS float64
	// Sample count encoded in this run.
	samples int
}

type metal4Run struct {
	perDispatchUS []float64
	counterSpanUS float64
	wallUS        float64
	samples       int
}

type profileReport struct {
	caps metalcounters.Capabilities

	// Metal 3 results (medians across iterations).
	m3SerializedSampledUS     float64
	m3SerializedUnsampledUS   float64
	m3SerializedSpanUS        float64
	m3SerializedCmdBufDeltaUS float64
	m3OverheadPerSampleUS     float64
	m3SingleSerialSpanUS      float64
	m3SingleSerialCmdBufUS    float64
	m3ConcurrentSpanUS        float64
	m3ConcurrentCmdBufUS      float64
	m3ConcurrentDeltaUS       float64
	m3PerDispatchMedianUS     []float64
	m3OverlapSpeedup          float64

	// Metal 4 results (populated when caps.Metal4CounterHeap is true).
	hasMetal4                bool
	m4SerializedSpanUS       float64
	m4SerializedSumUS        float64
	m4ConcurrentSpanUS       float64
	m4ConcurrentUnsampledUS  float64
	m4SerializedUnsampledUS  float64
	m4OverheadPerSampleUS    float64
	m4OverlapSpeedup         float64
	m4PerDispatchMedianUS    []float64
}

func buildSpecs(threads, work int) []dispatchSpec {
	stageNames := [stagesCount]string{
		"rmsnorm_tile",
		"qkv_proj_head",
		"attn_score_head",
		"mlp_swiglu_tile",
	}
	stageMult := [stagesCount]float64{0.8, 1.2, 1.0, 1.4}

	specs := make([]dispatchSpec, numDispatches)
	for i := range numDispatches {
		stage := i / headsPerStage
		head := i % headsPerStage
		iters := uint32(max(8, int(math.Round(float64(work)*stageMult[stage]))))
		specs[i] = dispatchSpec{
			index:   i,
			name:    fmt.Sprintf("%s[%d]", stageNames[stage], head),
			stage:   stage,
			offset:  uint32(i * threads),
			iters:   iters,
			scale:   1.0001 + float32(head)*0.00005,
			threads: threads,
		}
	}
	return specs
}

type profilerEnv struct {
	dev       metal.MTLDevice
	caps      metalcounters.Capabilities
	q         metal.MTLCommandQueue
	pipelines [stagesCount]metal.MTLComputePipelineState
	dataBuf   metal.MTLBuffer
	paramBufs [numDispatches]metal.MTLBuffer
	specs     []dispatchSpec
}

func releaseObj(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

func newProfilerEnv(dev metal.MTLDevice, cfg config) (*profilerEnv, error) {
	caps := metalcounters.Probe(dev)
	if !caps.Ready() {
		return nil, fmt.Errorf("timestamp counters unavailable on %q: %v", caps.DeviceName, caps.Notes)
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(transformerMSL, nil)
	if err != nil {
		return nil, fmt.Errorf("compile MSL: %w", err)
	}
	defer releaseObj(lib)

	names := [stagesCount]string{"rmsnorm_tile", "qkv_proj_head", "attn_score_head", "mlp_swiglu_tile"}
	env := &profilerEnv{
		dev:   dev,
		caps:  caps,
		q:     dev.NewCommandQueue(),
		specs: buildSpecs(cfg.threads, cfg.work),
	}

	for i, name := range names {
		fn := lib.NewFunctionWithName(name)
		if fn == nil || fn.GetID() == 0 {
			env.close()
			return nil, fmt.Errorf("function %q not found", name)
		}
		pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
		releaseObj(fn)
		if err != nil {
			env.close()
			return nil, fmt.Errorf("pipeline %q: %w", name, err)
		}
		env.pipelines[i] = pso
	}

	totalFloats := numDispatches * cfg.threads
	env.dataBuf = dev.NewBufferWithLengthOptions(uint(totalFloats*4), metal.MTLResourceStorageModeShared)
	data := unsafe.Slice((*float32)(env.dataBuf.Contents()), totalFloats)
	for i := range data {
		data[i] = float32((i%31)-15) * 0.05
	}

	paramSize := uint(unsafe.Sizeof(dispatchParams{}))
	for i, sp := range env.specs {
		pb := dev.NewBufferWithLengthOptions(paramSize, metal.MTLResourceStorageModeShared)
		p := (*dispatchParams)(pb.Contents())
		*p = dispatchParams{
			offset:    sp.offset,
			workIters: sp.iters,
			scale:     sp.scale,
		}
		env.paramBufs[i] = pb
	}

	return env, nil
}

func (e *profilerEnv) close() {
	for i := range e.paramBufs {
		releaseObj(e.paramBufs[i])
	}
	releaseObj(e.dataBuf)
	for i := range e.pipelines {
		releaseObj(e.pipelines[i])
	}
	releaseObj(e.q)
}

func (e *profilerEnv) runMetal3PerDispatch(sampler *metalcounters.Sampler, sample bool) (metal3Run, error) {
	cal := metalcounters.BeginCalibration(e.dev)
	cb := e.q.CommandBuffer()
	tg := metal.MTLSize{Width: 128, Height: 1, Depth: 1}

	if e.caps.DispatchBoundary {
		// Hardware supports in-encoder dispatch-boundary sampling.
		passDesc := metal.NewMTLComputePassDescriptor()
		defer passDesc.Release()
		passDesc.SetDispatchType(metal.MTLDispatchTypeSerial)
		enc := cb.ComputeCommandEncoderWithDescriptor(passDesc)
		if sample {
			if err := sampler.Sample(enc, 0); err != nil {
				return metal3Run{}, err
			}
		}
		for i, sp := range e.specs {
			enc.SetComputePipelineState(e.pipelines[sp.stage])
			enc.SetBufferWithOffsetAtIndex(e.dataBuf, 0, 0)
			enc.SetBufferWithOffsetAtIndex(e.paramBufs[i], 0, 1)
			enc.DispatchThreadsThreadsPerThreadgroup(metal.MTLSize{Width: uint(sp.threads), Height: 1, Depth: 1}, tg)
			if sample {
				if err := sampler.Sample(enc, i+1); err != nil {
					return metal3Run{}, err
				}
			}
		}
		enc.EndEncoding()
	} else {
		// Apple Silicon: stage-boundary sampling via one compute pass per dispatch
		// (64 samples across 32 passes, barrier-serialized by pass boundaries).
		for i, sp := range e.specs {
			passDesc := metal.NewMTLComputePassDescriptor()
			passDesc.SetDispatchType(metal.MTLDispatchTypeSerial)
			if sample {
				if err := sampler.AttachComputePass(passDesc, 2*i, 2*i+1); err != nil {
					passDesc.Release()
					return metal3Run{}, err
				}
			}
			enc := cb.ComputeCommandEncoderWithDescriptor(passDesc)
			passDesc.Release()
			enc.SetComputePipelineState(e.pipelines[sp.stage])
			enc.SetBufferWithOffsetAtIndex(e.dataBuf, 0, 0)
			enc.SetBufferWithOffsetAtIndex(e.paramBufs[i], 0, 1)
			enc.DispatchThreadsThreadsPerThreadgroup(metal.MTLSize{Width: uint(sp.threads), Height: 1, Depth: 1}, tg)
			enc.EndEncoding()
		}
	}

	cb.Commit()
	cb.WaitUntilCompleted()
	cal.Finish(e.dev)

	res := metal3Run{
		cmdBufGPUUS: (cb.GPUEndTime() - cb.GPUStartTime()) * 1e6,
	}
	if !sample {
		return res, nil
	}

	if e.caps.DispatchBoundary {
		nanos, err := sampler.ResolveRangeNanos(cal, 0, numDispatches+1)
		if err != nil {
			return metal3Run{}, err
		}
		res.samples = numDispatches + 1
		res.perDispatchUS = make([]float64, numDispatches)
		for i := range numDispatches {
			if nanos[i+1] >= nanos[i] {
				res.perDispatchUS[i] = float64(nanos[i+1]-nanos[i]) / 1e3
			}
		}
		if nanos[numDispatches] >= nanos[0] {
			res.counterSpanUS = float64(nanos[numDispatches]-nanos[0]) / 1e3
		}
		return res, nil
	}

	nanos, err := sampler.ResolveRangeNanos(cal, 0, numDispatches*2)
	if err != nil {
		return metal3Run{}, err
	}
	res.samples = numDispatches * 2
	res.perDispatchUS = make([]float64, numDispatches)
	for i := range numDispatches {
		s, end := nanos[2*i], nanos[2*i+1]
		if end >= s {
			res.perDispatchUS[i] = float64(end-s) / 1e3
		}
	}
	if nanos[numDispatches*2-1] >= nanos[0] {
		res.counterSpanUS = float64(nanos[numDispatches*2-1]-nanos[0]) / 1e3
	}
	return res, nil
}

func (e *profilerEnv) runMetal3SinglePass(sampler *metalcounters.Sampler, dispatchType metal.MTLDispatchType, sample bool) (metal3Run, error) {
	cal := metalcounters.BeginCalibration(e.dev)
	cb := e.q.CommandBuffer()
	passDesc := metal.NewMTLComputePassDescriptor()
	defer passDesc.Release()
	passDesc.SetDispatchType(dispatchType)
	if sample {
		if err := sampler.AttachComputePass(passDesc, 0, 1); err != nil {
			return metal3Run{}, err
		}
	}

	enc := cb.ComputeCommandEncoderWithDescriptor(passDesc)
	tg := metal.MTLSize{Width: 128, Height: 1, Depth: 1}
	for i, sp := range e.specs {
		enc.SetComputePipelineState(e.pipelines[sp.stage])
		enc.SetBufferWithOffsetAtIndex(e.dataBuf, 0, 0)
		enc.SetBufferWithOffsetAtIndex(e.paramBufs[i], 0, 1)
		enc.DispatchThreadsThreadsPerThreadgroup(metal.MTLSize{Width: uint(sp.threads), Height: 1, Depth: 1}, tg)
	}
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()
	cal.Finish(e.dev)

	res := metal3Run{
		cmdBufGPUUS: (cb.GPUEndTime() - cb.GPUStartTime()) * 1e6,
	}
	if sample {
		nanos, err := sampler.ResolveRangeNanos(cal, 0, 2)
		if err != nil {
			return metal3Run{}, err
		}
		res.samples = 2
		if nanos[1] >= nanos[0] {
			res.counterSpanUS = float64(nanos[1]-nanos[0]) / 1e3
		}
	}
	return res, nil
}

func (e *profilerEnv) runMetal4Suite(cfg config) (
	serSpanUS, serSumUS, concSpanUS, serUnsampUS, concUnsampUS, overheadUS float64,
	perDispatchMed []float64,
	err error,
) {
	q4 := e.dev.NewMTL4CommandQueue()
	if q4 == nil || q4.GetID() == 0 {
		return 0, 0, 0, 0, 0, 0, nil, fmt.Errorf("NewMTL4CommandQueue returned nil")
	}
	defer releaseObj(q4)

	alloc := e.dev.NewCommandAllocator()
	if alloc == nil || alloc.GetID() == 0 {
		return 0, 0, 0, 0, 0, 0, nil, fmt.Errorf("NewCommandAllocator returned nil")
	}
	defer releaseObj(alloc)

	cb := e.dev.NewCommandBuffer()
	if cb == nil || cb.GetID() == 0 {
		return 0, 0, 0, 0, 0, 0, nil, fmt.Errorf("MTL4 NewCommandBuffer returned nil")
	}
	defer releaseObj(cb)

	ev := e.dev.NewSharedEvent()
	defer releaseObj(ev)

	rsDesc := metal.NewMTLResidencySetDescriptor()
	defer rsDesc.Release()
	rsDesc.SetInitialCapacity(uint(numDispatches + 4))
	rs, err := e.dev.NewResidencySetWithDescriptorError(rsDesc)
	if err != nil {
		return 0, 0, 0, 0, 0, 0, nil, fmt.Errorf("residency set: %w", err)
	}
	defer releaseObj(rs)
	rs.AddAllocation(e.dataBuf)
	for _, pb := range e.paramBufs {
		rs.AddAllocation(pb)
	}
	rs.Commit()
	rs.RequestResidency()
	defer rs.EndResidency()
	q4.AddResidencySet(rs)
	defer q4.RemoveResidencySet(rs)

	var argTables [numDispatches]metal.MTL4ArgumentTable
	for i := range numDispatches {
		atDesc := metal.NewMTL4ArgumentTableDescriptor()
		atDesc.SetMaxBufferBindCount(2)
		at, err := e.dev.NewArgumentTableWithDescriptorError(atDesc)
		atDesc.Release()
		if err != nil {
			for j := range i {
				releaseObj(argTables[j])
			}
			return 0, 0, 0, 0, 0, 0, nil, fmt.Errorf("argument table %d: %w", i, err)
		}
		at.SetAddressAtIndex(e.dataBuf.GpuAddress(), 0)
		at.SetAddressAtIndex(e.paramBufs[i].GpuAddress(), 1)
		argTables[i] = at
	}
	defer func() {
		for _, at := range argTables {
			releaseObj(at)
		}
	}()

	// 33 slots: [0] before dispatch 0, [i+1] after dispatch i.
	heapSampler, err := metalcounters.NewHeapSampler(e.dev, numDispatches+1)
	if err != nil {
		return 0, 0, 0, 0, 0, 0, nil, err
	}
	defer heapSampler.Close()

	var sigVal uint64
	runOnce := func(barriers, samplePerDispatch bool) (metal4Run, error) {
		if err := heapSampler.Invalidate(0, numDispatches+1); err != nil {
			return metal4Run{}, err
		}
		cal := metalcounters.BeginCalibration(e.dev)
		t0 := time.Now()

		cb.BeginCommandBufferWithAllocator(alloc)
		enc := cb.ComputeCommandEncoder()
		tg := metal.MTLSize{Width: 128, Height: 1, Depth: 1}

		gran := metal.MTL4TimestampGranularityPrecise
		if !barriers {
			gran = metal.MTL4TimestampGranularityRelaxed
		}
		if err := heapSampler.WriteTimestamp(enc, gran, 0); err != nil {
			return metal4Run{}, err
		}
		for i, sp := range e.specs {
			enc.SetComputePipelineState(e.pipelines[sp.stage])
			enc.SetArgumentTable(argTables[i])
			enc.DispatchThreadsThreadsPerThreadgroup(metal.MTLSize{Width: uint(sp.threads), Height: 1, Depth: 1}, tg)
			if barriers {
				enc.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(
					metal.MTLStageDispatch,
					metal.MTLStageDispatch,
					metal.MTL4VisibilityOptionDevice,
				)
			}
			if samplePerDispatch && i < numDispatches-1 {
				if err := heapSampler.WriteTimestamp(enc, gran, i+1); err != nil {
					return metal4Run{}, err
				}
			}
		}
		if err := heapSampler.WriteTimestamp(enc, gran, numDispatches); err != nil {
			return metal4Run{}, err
		}
		enc.EndEncoding()
		cb.EndCommandBuffer()

		sigVal++
		q4.CommitCount([]metal.MTL4CommandBuffer{cb}, 1)
		q4.SignalEventValue(ev, sigVal)
		if !ev.WaitUntilSignaledValueTimeoutMS(sigVal, 5000) {
			return metal4Run{}, fmt.Errorf("Metal 4 command buffer timed out")
		}
		wall := time.Since(t0)
		cal.Finish(e.dev)
		alloc.Reset()

		out := metal4Run{
			wallUS: float64(wall.Nanoseconds()) / 1e3,
		}
		if samplePerDispatch {
			nanos, err := heapSampler.ResolveRangeNanos(cal, 0, numDispatches+1)
			if err != nil {
				return metal4Run{}, err
			}
			out.samples = numDispatches + 1
			out.perDispatchUS = make([]float64, numDispatches)
			for i := range numDispatches {
				if nanos[i+1] >= nanos[i] {
					out.perDispatchUS[i] = float64(nanos[i+1]-nanos[i]) / 1e3
				}
			}
			if nanos[numDispatches] >= nanos[0] {
				out.counterSpanUS = float64(nanos[numDispatches]-nanos[0]) / 1e3
			}
		} else {
			startTS, err := heapSampler.ResolveRangeNanos(cal, 0, 1)
			if err != nil {
				return metal4Run{}, err
			}
			endTS, err := heapSampler.ResolveRangeNanos(cal, numDispatches, 1)
			if err != nil {
				return metal4Run{}, err
			}
			out.samples = 2
			if endTS[0] >= startTS[0] {
				out.counterSpanUS = float64(endTS[0]-startTS[0]) / 1e3
			}
		}
		return out, nil
	}

	// Warmup.
	for range cfg.warmup {
		if _, err := runOnce(true, true); err != nil {
			return 0, 0, 0, 0, 0, 0, nil, err
		}
		if _, err := runOnce(false, false); err != nil {
			return 0, 0, 0, 0, 0, 0, nil, err
		}
	}

	serSpans := make([]float64, cfg.iters)
	serSums := make([]float64, cfg.iters)
	serUnsamp := make([]float64, cfg.iters)
	concSpans := make([]float64, cfg.iters)
	concUnsamp := make([]float64, cfg.iters)
	perDisp := make([][]float64, numDispatches)
	for i := range numDispatches {
		perDisp[i] = make([]float64, cfg.iters)
	}

	for it := range cfg.iters {
		rSer, err := runOnce(true, true)
		if err != nil {
			return 0, 0, 0, 0, 0, 0, nil, err
		}
		rSerU, err := runOnce(true, false)
		if err != nil {
			return 0, 0, 0, 0, 0, 0, nil, err
		}
		rConc, err := runOnce(false, false)
		if err != nil {
			return 0, 0, 0, 0, 0, 0, nil, err
		}
		serSpans[it] = rSer.counterSpanUS
		var sum float64
		for i, d := range rSer.perDispatchUS {
			perDisp[i][it] = d
			sum += d
		}
		serSums[it] = sum
		serUnsamp[it] = rSerU.counterSpanUS
		concSpans[it] = rConc.counterSpanUS
		concUnsamp[it] = rConc.wallUS
	}

	serSpanUS = median(serSpans)
	serSumUS = median(serSums)
	serUnsampUS = median(serUnsamp)
	concSpanUS = median(concSpans)
	concUnsampUS = median(concUnsamp)
	// Extra samples in per-dispatch mode vs start/end-only mode: (numDispatches - 1) = 31 samples.
	overheadUS = (serSpanUS - serUnsampUS) / float64(numDispatches-1)
	perDispatchMed = make([]float64, numDispatches)
	for i := range numDispatches {
		perDispatchMed[i] = median(perDisp[i])
	}
	return serSpanUS, serSumUS, concSpanUS, serUnsampUS, concUnsampUS, overheadUS, perDispatchMed, nil
}

func runProfile(cfg config) (profileReport, error) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return profileReport{}, fmt.Errorf("no Metal device available")
	}
	env, err := newProfilerEnv(dev, cfg)
	if err != nil {
		return profileReport{}, err
	}
	defer env.close()

	sampler, err := metalcounters.NewSampler(dev, numDispatches*2)
	if err != nil {
		return profileReport{}, err
	}
	defer sampler.Close()

	// Warmup Metal 3 paths.
	for range cfg.warmup {
		if _, err := env.runMetal3PerDispatch(sampler, true); err != nil {
			return profileReport{}, err
		}
		if _, err := env.runMetal3SinglePass(sampler, metal.MTLDispatchTypeConcurrent, true); err != nil {
			return profileReport{}, err
		}
	}

	serSampledCmd := make([]float64, cfg.iters)
	serUnsampledCmd := make([]float64, cfg.iters)
	serSpan := make([]float64, cfg.iters)
	serDelta := make([]float64, cfg.iters)
	singleSerSpan := make([]float64, cfg.iters)
	singleSerCmd := make([]float64, cfg.iters)
	concSpan := make([]float64, cfg.iters)
	concCmd := make([]float64, cfg.iters)
	concDelta := make([]float64, cfg.iters)
	perDisp := make([][]float64, numDispatches)
	for i := range numDispatches {
		perDisp[i] = make([]float64, cfg.iters)
	}
	var sampleCount int

	for it := range cfg.iters {
		rSer, err := env.runMetal3PerDispatch(sampler, true)
		if err != nil {
			return profileReport{}, err
		}
		rSerU, err := env.runMetal3PerDispatch(sampler, false)
		if err != nil {
			return profileReport{}, err
		}
		rSingleSer, err := env.runMetal3SinglePass(sampler, metal.MTLDispatchTypeSerial, true)
		if err != nil {
			return profileReport{}, err
		}
		rConc, err := env.runMetal3SinglePass(sampler, metal.MTLDispatchTypeConcurrent, true)
		if err != nil {
			return profileReport{}, err
		}

		sampleCount = rSer.samples
		serSampledCmd[it] = rSer.cmdBufGPUUS
		serUnsampledCmd[it] = rSerU.cmdBufGPUUS
		serSpan[it] = rSer.counterSpanUS
		serDelta[it] = rSer.counterSpanUS - rSer.cmdBufGPUUS
		singleSerSpan[it] = rSingleSer.counterSpanUS
		singleSerCmd[it] = rSingleSer.cmdBufGPUUS
		concSpan[it] = rConc.counterSpanUS
		concCmd[it] = rConc.cmdBufGPUUS
		concDelta[it] = rConc.counterSpanUS - rConc.cmdBufGPUUS
		for i, d := range rSer.perDispatchUS {
			perDisp[i][it] = d
		}
	}

	rep := profileReport{
		caps:                      env.caps,
		m3SerializedSampledUS:     median(serSampledCmd),
		m3SerializedUnsampledUS:   median(serUnsampledCmd),
		m3SerializedSpanUS:        median(serSpan),
		m3SerializedCmdBufDeltaUS: median(serDelta),
		m3SingleSerialSpanUS:      median(singleSerSpan),
		m3SingleSerialCmdBufUS:    median(singleSerCmd),
		m3ConcurrentSpanUS:        median(concSpan),
		m3ConcurrentCmdBufUS:      median(concCmd),
		m3ConcurrentDeltaUS:       median(concDelta),
		m3PerDispatchMedianUS:     make([]float64, numDispatches),
	}
	if sampleCount > 0 {
		rep.m3OverheadPerSampleUS = (rep.m3SerializedSampledUS - rep.m3SerializedUnsampledUS) / float64(sampleCount)
	}
	for i := range numDispatches {
		rep.m3PerDispatchMedianUS[i] = median(perDisp[i])
	}
	if rep.m3ConcurrentSpanUS > 0 {
		rep.m3OverlapSpeedup = rep.m3SingleSerialSpanUS / rep.m3ConcurrentSpanUS
	}

	if env.caps.Metal4CounterHeap {
		serS, serSum, concS, serU, concU, ovh, m4Disp, err := env.runMetal4Suite(cfg)
		if err != nil {
			return profileReport{}, fmt.Errorf("metal4 suite: %w", err)
		}
		rep.hasMetal4 = true
		rep.m4SerializedSpanUS = serS
		rep.m4SerializedSumUS = serSum
		rep.m4ConcurrentSpanUS = concS
		rep.m4SerializedUnsampledUS = serU
		rep.m4ConcurrentUnsampledUS = concU
		rep.m4OverheadPerSampleUS = ovh
		rep.m4PerDispatchMedianUS = m4Disp
		if concS > 0 {
			rep.m4OverlapSpeedup = serS / concS
		}
	}

	return rep, nil
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	cp := slices.Clone(xs)
	slices.Sort(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2
}

func sum(xs []float64) float64 {
	var total float64
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	var cfg config
	flag.IntVar(&cfg.threads, "threads", 4096, "threads per dispatch")
	flag.IntVar(&cfg.work, "work", 96, "base FMA iterations per thread")
	flag.IntVar(&cfg.iters, "iters", 7, "measured iterations (median reported)")
	flag.IntVar(&cfg.warmup, "warmup", 2, "warmup iterations")
	flag.BoolVar(&cfg.verbose, "verbose", true, "print all 32 per-dispatch durations")
	flag.Parse()

	rep, err := runProfile(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dispatch-profiler: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("=== Metal Dispatch Profiler (32-dispatch transformer micro-layer) ===\n")
	fmt.Printf("Device: %s\n", rep.caps.DeviceName)
	fmt.Printf("Capabilities: timestamp=%v stage=%v dispatch=%v m3=%v m4=%v freq=%dHz\n",
		rep.caps.TimestampCounterSet, rep.caps.StageBoundary, rep.caps.DispatchBoundary,
		rep.caps.Metal3SampleBuffer, rep.caps.Metal4CounterHeap, rep.caps.TimestampFrequency)
	fmt.Printf("Config: dispatches=%d threads=%d work=%d iters=%d warmup=%d\n\n",
		numDispatches, cfg.threads, cfg.work, cfg.iters, cfg.warmup)

	fmt.Printf("--- Metal 3 (MTLCounterSampleBuffer) ---\n")
	fmt.Printf("Barrier-serialized (per-dispatch sampled): counter_span=%.2fµs  cmdbuf_gpu=%.2fµs  delta=%+.2fµs\n",
		rep.m3SerializedSpanUS, rep.m3SerializedSampledUS, rep.m3SerializedCmdBufDeltaUS)
	fmt.Printf("Barrier-serialized (unsampled baseline):   cmdbuf_gpu=%.2fµs  overhead_per_sample=%+.3fµs\n",
		rep.m3SerializedUnsampledUS, rep.m3OverheadPerSampleUS)
	fmt.Printf("Single serial pass (MTLDispatchTypeSerial):     counter_span=%.2fµs  cmdbuf_gpu=%.2fµs\n",
		rep.m3SingleSerialSpanUS, rep.m3SingleSerialCmdBufUS)
	fmt.Printf("Single concurrent pass (overlapped):            counter_span=%.2fµs  cmdbuf_gpu=%.2fµs  delta=%+.2fµs\n",
		rep.m3ConcurrentSpanUS, rep.m3ConcurrentCmdBufUS, rep.m3ConcurrentDeltaUS)
	fmt.Printf("Concurrent overlap speedup vs serial pass:      %.2fx\n", rep.m3OverlapSpeedup)
	fmt.Printf("Sum of 32 per-dispatch medians:                 %.2fµs\n\n", sum(rep.m3PerDispatchMedianUS))

	if rep.hasMetal4 {
		fmt.Printf("--- Metal 4 (MTL4CounterHeap, in-encoder WriteTimestamp) ---\n")
		fmt.Printf("Barrier-serialized (33 samples, precise):   counter_span=%.2fµs  sum_32=%.2fµs\n",
			rep.m4SerializedSpanUS, rep.m4SerializedSumUS)
		fmt.Printf("Barrier-serialized (2 samples, start/end):  counter_span=%.2fµs  overhead_per_sample=%+.3fµs\n",
			rep.m4SerializedUnsampledUS, rep.m4OverheadPerSampleUS)
		fmt.Printf("Concurrent/overlapped (no barriers):        counter_span=%.2fµs  overlap_speedup=%.2fx\n\n",
			rep.m4ConcurrentSpanUS, rep.m4OverlapSpeedup)
	}

	specs := buildSpecs(cfg.threads, cfg.work)
	if cfg.verbose {
		fmt.Printf("--- Per-Dispatch GPU Durations (median µs) ---\n")
		if rep.hasMetal4 {
			fmt.Printf("%-4s %-20s %10s %10s\n", "Idx", "Op", "M3 (µs)", "M4 (µs)")
			for i, sp := range specs {
				fmt.Printf("%-4d %-20s %10.2f %10.2f\n", i, sp.name, rep.m3PerDispatchMedianUS[i], rep.m4PerDispatchMedianUS[i])
			}
		} else {
			fmt.Printf("%-4s %-20s %10s\n", "Idx", "Op", "M3 (µs)")
			for i, sp := range specs {
				fmt.Printf("%-4d %-20s %10.2f\n", i, sp.name, rep.m3PerDispatchMedianUS[i])
			}
		}
	}
}

//go:build darwin

// Command icb-decode-graph benchmarks a synthetic N-layer transformer decode
// graph replayed via github.com/tmc/apple/x/metalicb (MTLIndirectCommandBuffer)
// against traditional per-dispatch CPU encoding.
//
// It verifies exact numerical parity between both execution paths and measures
// CPU encode time, GPU execution time (via github.com/tmc/apple/x/metalcounters
// and MTLCommandBuffer GPUStartTime/GPUEndTime), and wall time across 100+
// decode steps.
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
	"github.com/tmc/apple/x/metalicb"
)

const decodeGraphMSL = `
#include <metal_stdlib>
using namespace metal;

struct LayerParams {
    float scale;
    float bias;
    float residual;
    uint  workIters;
};

// Even layers: RMSNorm + affine scale + residual mix.
kernel void rmsnorm_scale(device const float *in  [[buffer(0)]],
                          device float       *out [[buffer(1)]],
                          constant LayerParams &p [[buffer(2)]],
                          uint gid [[thread_position_in_grid]]) {
    float x = in[gid];
    float acc = x;
    for (uint i = 0; i < p.workIters; i++) {
        float invRms = rsqrt(fma(acc, acc, 1e-5f));
        acc = fma(acc * invRms, p.scale, p.bias);
    }
    out[gid] = fma(x, p.residual, acc * 0.25f);
}

// Odd layers: SwiGLU gated FFN micro-op + residual add.
kernel void ffn_swiglu_residual(device const float *in  [[buffer(0)]],
                                device float       *out [[buffer(1)]],
                                constant LayerParams &p [[buffer(2)]],
                                uint gid [[thread_position_in_grid]]) {
    float x = in[gid];
    float h = x;
    for (uint i = 0; i < p.workIters; i++) {
        float gate = h / (1.0f + exp(-h));
        h = fma(gate, p.scale, p.bias);
    }
    out[gid] = fma(x, p.residual, h * 0.25f);
}
`

type layerParams struct {
	scale     float32
	bias      float32
	residual  float32
	workIters uint32
}

type config struct {
	layers int
	dim    int
	work   int
	steps  int
	warmup int
}

type modeStats struct {
	encodeMedianUS float64
	encodeMeanUS   float64
	gpuCounterUS   float64
	gpuCmdBufUS    float64
	wallMedianUS   float64
}

type benchReport struct {
	deviceName      string
	hasCounters     bool
	cfg             config
	icbBuildUS      float64
	icbOptimizeUS   float64
	traditional     modeStats
	icb             modeStats
	maxAbsDiff      float64
	exactBitMatch   bool
	encodeSpeedup   float64
	gpuSpeedup      float64
	wallSpeedup     float64
}

func main() {
	var cfg config
	flag.IntVar(&cfg.layers, "layers", 32, "number of sequential dispatches (layers) per decode step")
	flag.IntVar(&cfg.dim, "dim", 4096, "activation vector length (multiple of 64)")
	flag.IntVar(&cfg.work, "work", 16, "inner ALU iterations per kernel")
	flag.IntVar(&cfg.steps, "steps", 128, "number of measured decode steps")
	flag.IntVar(&cfg.warmup, "warmup", 8, "number of warmup decode steps before timing")
	flag.Parse()

	rep, err := runBench(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "icb-decode-graph: %v\n", err)
		os.Exit(1)
	}
	printReport(rep)
}

func runBench(cfg config) (*benchReport, error) {
	if cfg.layers <= 0 || cfg.layers%2 != 0 {
		return nil, fmt.Errorf("layers must be a positive even integer, got %d", cfg.layers)
	}
	if cfg.dim <= 0 || cfg.dim%64 != 0 {
		return nil, fmt.Errorf("dim must be a positive multiple of 64, got %d", cfg.dim)
	}
	if cfg.steps <= 0 {
		return nil, fmt.Errorf("steps must be positive, got %d", cfg.steps)
	}
	if cfg.warmup < 0 {
		return nil, fmt.Errorf("warmup must be non-negative, got %d", cfg.warmup)
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("no Metal device available")
	}
	if !metalicb.SupportsComputeICB(dev) {
		return nil, fmt.Errorf("device %q: %w", dev.Name(), metalicb.ErrUnsupported)
	}

	queue := dev.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		return nil, fmt.Errorf("create command queue failed")
	}
	defer release(queue)

	lib, err := dev.NewLibraryWithSourceOptionsError(decodeGraphMSL, nil)
	if err != nil {
		return nil, fmt.Errorf("compile MSL: %w", err)
	}
	defer release(lib)

	fnNorm := lib.NewFunctionWithName("rmsnorm_scale")
	fnFFN := lib.NewFunctionWithName("ffn_swiglu_residual")
	if fnNorm == nil || fnNorm.GetID() == 0 || fnFFN == nil || fnFFN.GetID() == 0 {
		return nil, fmt.Errorf("lookup kernel functions failed")
	}
	defer release(fnNorm)
	defer release(fnFFN)

	pipeNorm, err := metalicb.NewComputePipeline(dev, fnNorm)
	if err != nil {
		return nil, fmt.Errorf("compile rmsnorm_scale pipeline: %w", err)
	}
	defer release(pipeNorm)

	pipeFFN, err := metalicb.NewComputePipeline(dev, fnFFN)
	if err != nil {
		return nil, fmt.Errorf("compile ffn_swiglu_residual pipeline: %w", err)
	}
	defer release(pipeFFN)

	// Ping-pong activation buffers + 256-byte-aligned per-layer parameter table.
	const paramStride = 256
	actBytes := uint(cfg.dim * 4)
	actA := dev.NewBufferWithLengthOptions(actBytes, metal.MTLResourceStorageModeShared)
	actB := dev.NewBufferWithLengthOptions(actBytes, metal.MTLResourceStorageModeShared)
	paramBuf := dev.NewBufferWithLengthOptions(uint(cfg.layers*paramStride), metal.MTLResourceStorageModeShared)
	defer release(actA)
	defer release(actB)
	defer release(paramBuf)

	for i := range cfg.layers {
		p := (*layerParams)(unsafe.Add(paramBuf.Contents(), i*paramStride))
		*p = layerParams{
			scale:     0.95 + float32(i%7)*0.015,
			bias:      0.01 * float32((i%5)-2),
			residual:  0.75,
			workIters: uint32(cfg.work),
		}
	}

	const tgWidth = 64
	grid := metal.MTLSize{Width: uint(cfg.dim / tgWidth), Height: 1, Depth: 1}
	tg := metal.MTLSize{Width: tgWidth, Height: 1, Depth: 1}

	// Build and optimize the ICB graph once.
	tBuild := time.Now()
	graph, err := metalicb.NewGraph(dev, metalicb.Config{
		MaxCommands:      cfg.layers,
		MaxKernelBuffers: 3,
		Label:            "icb-decode-graph",
	})
	if err != nil {
		return nil, fmt.Errorf("NewGraph: %w", err)
	}
	defer graph.Close()

	for i := range cfg.layers {
		inBuf, outBuf := actA, actB
		if i%2 == 1 {
			inBuf, outBuf = actB, actA
		}
		pipe := pipeNorm
		if i%2 == 1 {
			pipe = pipeFFN
		}
		bindings := []metalicb.BufferBinding{
			{Buffer: inBuf},
			{Buffer: outBuf},
			{Buffer: paramBuf, Offset: uint(i * paramStride)},
		}
		if err := graph.SetComputeDispatch(i, pipe, bindings, grid, tg); err != nil {
			return nil, fmt.Errorf("SetComputeDispatch(%d): %w", i, err)
		}
	}
	icbBuildUS := float64(time.Since(tBuild).Nanoseconds()) / 1e3

	tOpt := time.Now()
	optCB := queue.CommandBuffer()
	if err := graph.Optimize(optCB); err != nil {
		return nil, fmt.Errorf("Optimize: %w", err)
	}
	optCB.Commit()
	optCB.WaitUntilCompleted()
	icbOptimizeUS := float64(time.Since(tOpt).Nanoseconds()) / 1e3

	resources := []metalicb.ResourceUsage{
		{Resource: actA, Usage: metal.MTLResourceUsageRead | metal.MTLResourceUsageWrite},
		{Resource: actB, Usage: metal.MTLResourceUsageRead | metal.MTLResourceUsageWrite},
		{Resource: paramBuf, Usage: metal.MTLResourceUsageRead},
	}

	// Optional GPU timestamp sampling via x/metalcounters.
	caps := metalcounters.Probe(dev)
	hasCounters := caps.Metal3SampleBuffer && caps.StageBoundary
	var tradSampler, icbSampler *metalcounters.Sampler
	if hasCounters {
		tradSampler, err = metalcounters.NewSampler(dev, cfg.steps*2)
		if err != nil {
			hasCounters = false
		} else {
			defer tradSampler.Close()
		}
	}
	if hasCounters {
		icbSampler, err = metalcounters.NewSampler(dev, cfg.steps*2)
		if err != nil {
			hasCounters = false
		} else {
			defer icbSampler.Close()
		}
	}

	// 1. Run traditional per-dispatch CPU encoding.
	initActivations(actA, cfg.dim)
	tradStats, err := runTraditional(dev, queue, pipeNorm, pipeFFN, actA, actB, paramBuf, paramStride, grid, tg, cfg, tradSampler, hasCounters)
	if err != nil {
		return nil, fmt.Errorf("traditional run: %w", err)
	}
	tradOut := copyActivations(actA, cfg.dim)

	// 2. Run ICB single-replay encoding from the exact same initial state.
	initActivations(actA, cfg.dim)
	icbStats, err := runICB(dev, queue, graph, resources, cfg, icbSampler, hasCounters)
	if err != nil {
		return nil, fmt.Errorf("ICB run: %w", err)
	}
	icbOut := copyActivations(actA, cfg.dim)

	// Verify exact numerical parity.
	maxDiff := 0.0
	exact := true
	for i := range cfg.dim {
		if math.Float32bits(tradOut[i]) != math.Float32bits(icbOut[i]) {
			exact = false
		}
		d := math.Abs(float64(tradOut[i] - icbOut[i]))
		if d > maxDiff {
			maxDiff = d
		}
	}

	tradGPU := tradStats.gpuCmdBufUS
	icbGPU := icbStats.gpuCmdBufUS
	if hasCounters && tradStats.gpuCounterUS > 0 && icbStats.gpuCounterUS > 0 {
		tradGPU = tradStats.gpuCounterUS
		icbGPU = icbStats.gpuCounterUS
	}

	rep := &benchReport{
		deviceName:    dev.Name(),
		hasCounters:   hasCounters,
		cfg:           cfg,
		icbBuildUS:    icbBuildUS,
		icbOptimizeUS: icbOptimizeUS,
		traditional:   tradStats,
		icb:           icbStats,
		maxAbsDiff:    maxDiff,
		exactBitMatch: exact,
		encodeSpeedup: safeDiv(tradStats.encodeMedianUS, icbStats.encodeMedianUS),
		gpuSpeedup:    safeDiv(tradGPU, icbGPU),
		wallSpeedup:   safeDiv(tradStats.wallMedianUS, icbStats.wallMedianUS),
	}
	return rep, nil
}

func runTraditional(
	dev metal.MTLDevice,
	queue metal.MTLCommandQueue,
	pipeNorm, pipeFFN metal.MTLComputePipelineState,
	actA, actB, paramBuf metal.MTLBuffer,
	paramStride int,
	grid, tg metal.MTLSize,
	cfg config,
	sampler *metalcounters.Sampler,
	hasCounters bool,
) (modeStats, error) {
	encodeUS := make([]float64, 0, cfg.steps)
	cmdBufUS := make([]float64, 0, cfg.steps)
	wallUS := make([]float64, 0, cfg.steps)

	var cal metalcounters.Calibration
	if hasCounters {
		cal = metalcounters.BeginCalibration(dev)
	}

	totalSteps := cfg.warmup + cfg.steps
	for step := range totalSteps {
		measured := step >= cfg.warmup
		mIdx := step - cfg.warmup

		tWall := time.Now()
		cb := queue.CommandBuffer()

		tEnc := time.Now()
		var enc metal.MTLComputeCommandEncoder
		if measured && hasCounters {
			desc := metal.NewMTLComputePassDescriptor()
			desc.SetDispatchType(metal.MTLDispatchTypeSerial)
			if err := sampler.AttachComputePass(desc, mIdx*2, mIdx*2+1); err != nil {
				desc.Release()
				return modeStats{}, err
			}
			enc = cb.ComputeCommandEncoderWithDescriptor(desc)
			desc.Release()
		} else {
			enc = cb.ComputeCommandEncoder()
		}

		for i := range cfg.layers {
			inBuf, outBuf := actA, actB
			if i%2 == 1 {
				inBuf, outBuf = actB, actA
			}
			pipe := pipeNorm
			if i%2 == 1 {
				pipe = pipeFFN
			}
			enc.SetComputePipelineState(pipe)
			enc.SetBufferWithOffsetAtIndex(inBuf, 0, 0)
			enc.SetBufferWithOffsetAtIndex(outBuf, 0, 1)
			enc.SetBufferWithOffsetAtIndex(paramBuf, uint(i*paramStride), 2)
			enc.DispatchThreadgroupsThreadsPerThreadgroup(grid, tg)
		}
		enc.EndEncoding()
		encElapsed := float64(time.Since(tEnc).Nanoseconds()) / 1e3

		cb.Commit()
		cb.WaitUntilCompleted()
		wallElapsed := float64(time.Since(tWall).Nanoseconds()) / 1e3

		if measured {
			encodeUS = append(encodeUS, encElapsed)
			wallUS = append(wallUS, wallElapsed)
			gpuDur := (cb.GPUEndTime() - cb.GPUStartTime()) * 1e6
			if gpuDur > 0 {
				cmdBufUS = append(cmdBufUS, gpuDur)
			}
		}
	}

	stats := modeStats{
		encodeMedianUS: median(encodeUS),
		encodeMeanUS:   mean(encodeUS),
		gpuCmdBufUS:    median(cmdBufUS),
		wallMedianUS:   median(wallUS),
	}

	if hasCounters {
		cal.Finish(dev)
		nanos, err := sampler.ResolveRangeNanos(cal, 0, cfg.steps*2)
		if err == nil {
			counterUS := make([]float64, 0, cfg.steps)
			for i := range cfg.steps {
				if nanos[i*2+1] >= nanos[i*2] {
					counterUS = append(counterUS, float64(nanos[i*2+1]-nanos[i*2])/1e3)
				}
			}
			stats.gpuCounterUS = median(counterUS)
		}
	}

	return stats, nil
}

func runICB(
	dev metal.MTLDevice,
	queue metal.MTLCommandQueue,
	graph *metalicb.Graph,
	resources []metalicb.ResourceUsage,
	cfg config,
	sampler *metalcounters.Sampler,
	hasCounters bool,
) (modeStats, error) {
	encodeUS := make([]float64, 0, cfg.steps)
	cmdBufUS := make([]float64, 0, cfg.steps)
	wallUS := make([]float64, 0, cfg.steps)

	var cal metalcounters.Calibration
	if hasCounters {
		cal = metalcounters.BeginCalibration(dev)
	}

	totalSteps := cfg.warmup + cfg.steps
	for step := range totalSteps {
		measured := step >= cfg.warmup
		mIdx := step - cfg.warmup

		tWall := time.Now()
		cb := queue.CommandBuffer()

		tEnc := time.Now()
		var enc metal.MTLComputeCommandEncoder
		if measured && hasCounters {
			desc := metal.NewMTLComputePassDescriptor()
			desc.SetDispatchType(metal.MTLDispatchTypeSerial)
			if err := sampler.AttachComputePass(desc, mIdx*2, mIdx*2+1); err != nil {
				desc.Release()
				return modeStats{}, err
			}
			enc = cb.ComputeCommandEncoderWithDescriptor(desc)
			desc.Release()
		} else {
			enc = cb.ComputeCommandEncoder()
		}

		if err := graph.Replay(enc, resources); err != nil {
			enc.EndEncoding()
			return modeStats{}, err
		}
		enc.EndEncoding()
		encElapsed := float64(time.Since(tEnc).Nanoseconds()) / 1e3

		cb.Commit()
		cb.WaitUntilCompleted()
		wallElapsed := float64(time.Since(tWall).Nanoseconds()) / 1e3

		if measured {
			encodeUS = append(encodeUS, encElapsed)
			wallUS = append(wallUS, wallElapsed)
			gpuDur := (cb.GPUEndTime() - cb.GPUStartTime()) * 1e6
			if gpuDur > 0 {
				cmdBufUS = append(cmdBufUS, gpuDur)
			}
		}
	}

	stats := modeStats{
		encodeMedianUS: median(encodeUS),
		encodeMeanUS:   mean(encodeUS),
		gpuCmdBufUS:    median(cmdBufUS),
		wallMedianUS:   median(wallUS),
	}

	if hasCounters {
		cal.Finish(dev)
		nanos, err := sampler.ResolveRangeNanos(cal, 0, cfg.steps*2)
		if err == nil {
			counterUS := make([]float64, 0, cfg.steps)
			for i := range cfg.steps {
				if nanos[i*2+1] >= nanos[i*2] {
					counterUS = append(counterUS, float64(nanos[i*2+1]-nanos[i*2])/1e3)
				}
			}
			stats.gpuCounterUS = median(counterUS)
		}
	}

	return stats, nil
}

func initActivations(buf metal.MTLBuffer, dim int) {
	s := unsafe.Slice((*float32)(buf.Contents()), dim)
	for i := range dim {
		s[i] = float32(math.Sin(float64(i)*0.017)) * 0.5
	}
}

func copyActivations(buf metal.MTLBuffer, dim int) []float32 {
	src := unsafe.Slice((*float32)(buf.Contents()), dim)
	dst := make([]float32, dim)
	copy(dst, src)
	return dst
}

func printReport(r *benchReport) {
	fmt.Printf("Device: %s (metalcounters=%v)\n", r.deviceName, r.hasCounters)
	fmt.Printf("Config: layers=%d dim=%d work=%d steps=%d warmup=%d\n",
		r.cfg.layers, r.cfg.dim, r.cfg.work, r.cfg.steps, r.cfg.warmup)
	fmt.Printf("ICB one-time setup: build=%.2f µs, optimize=%.2f µs\n\n",
		r.icbBuildUS, r.icbOptimizeUS)

	fmt.Printf("%-24s %12s %12s %12s %12s\n",
		"Mode", "CPU Enc (µs)", "GPU Cnt (µs)", "GPU CB (µs)", "Wall (µs)")
	fmt.Printf("%-24s %12s %12s %12s %12s\n",
		"------------------------", "------------", "------------", "------------", "------------")
	fmt.Printf("%-24s %12.2f %12.2f %12.2f %12.2f\n",
		"Traditional (per-disp)",
		r.traditional.encodeMedianUS, r.traditional.gpuCounterUS,
		r.traditional.gpuCmdBufUS, r.traditional.wallMedianUS)
	fmt.Printf("%-24s %12.2f %12.2f %12.2f %12.2f\n",
		"ICB (single-replay)",
		r.icb.encodeMedianUS, r.icb.gpuCounterUS,
		r.icb.gpuCmdBufUS, r.icb.wallMedianUS)

	fmt.Printf("\nSpeedup (ICB vs Traditional):\n")
	fmt.Printf("  CPU encode: %.2fx (median %.2f -> %.2f µs/step; mean %.2f -> %.2f µs/step)\n",
		r.encodeSpeedup,
		r.traditional.encodeMedianUS, r.icb.encodeMedianUS,
		r.traditional.encodeMeanUS, r.icb.encodeMeanUS)
	fmt.Printf("  GPU time:   %.2fx\n", r.gpuSpeedup)
	fmt.Printf("  Wall time:  %.2fx\n", r.wallSpeedup)
	fmt.Printf("Numerical parity: maxAbsDiff=%g exactBitMatch=%v\n",
		r.maxAbsDiff, r.exactBitMatch)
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

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func release(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

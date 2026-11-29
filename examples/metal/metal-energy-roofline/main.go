//go:build darwin

// Command metal-energy-roofline sweeps inline MSL compute kernels from
// bandwidth-bound AXPY to compute-bound FMA chains on Apple Silicon,
// measuring GPU throughput (x/metalcounters), live IOReport GPU power
// (x/powersample), and thermal state (x/thermal).
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalcounters"
	"github.com/tmc/apple/x/powersample"
	"github.com/tmc/apple/x/thermal"
)

const rooflineMSL = `#include <metal_stdlib>
using namespace metal;
kernel void roofline(device const float *x [[buffer(0)]], device const float *y [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint &fmaSteps [[buffer(3)]],
                     uint gid [[thread_position_in_grid]]) {
    float a = x[gid], b = y[gid];
    if (fmaSteps == 0) { out[gid] = fma(1.0001f, a, b); return; }
    float v0 = a, v1 = b, v2 = a + 0.5f, v3 = b - 0.5f;
    for (uint i = 0; i < fmaSteps; i++) {
        v0 = fma(v0, 0.99999f, b); v1 = fma(v1, 0.99998f, a);
        v2 = fma(v2, 0.99997f, b); v3 = fma(v3, 0.99996f, a);
    }
    out[gid] = v0 + v1 + v2 + v3;
}`

type sweepPoint struct {
	name     string
	fmaSteps uint32
	flops    int
}

type pointResult struct {
	pt       sweepPoint
	ai, gf   float64
	gbs, w   float64
	mjPerGF  float64
	thermalS string
}

func release(objs ...objectivec.IObject) {
	for _, o := range objs {
		if o != nil && o.GetID() != 0 {
			objectivec.ObjectFromID(o.GetID()).Release()
		}
	}
}

func main() {
	n := flag.Int("n", 4<<20, "float32 elements per buffer")
	iters := flag.Int("iters", 48, "dispatches per command buffer")
	flag.Parse()

	if err := run(*n, *iters); err != nil {
		fmt.Fprintf(os.Stderr, "metal-energy-roofline: %v\n", err)
		os.Exit(1)
	}
}

func run(n, iters int) error {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return fmt.Errorf("no Metal device available")
	}
	lib, err := dev.NewLibraryWithSourceOptionsError(rooflineMSL, nil)
	if err != nil {
		return fmt.Errorf("compile MSL: %w", err)
	}
	defer release(lib)

	fn := lib.NewFunctionWithName("roofline")
	pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
	release(fn)
	if err != nil {
		return fmt.Errorf("pipeline: %w", err)
	}
	defer release(pso)

	q := dev.NewCommandQueue()
	defer release(q)

	bytesPerBuf := uint(n * 4)
	xBuf := dev.NewBufferWithLengthOptions(bytesPerBuf, metal.MTLResourceStorageModeShared)
	yBuf := dev.NewBufferWithLengthOptions(bytesPerBuf, metal.MTLResourceStorageModeShared)
	outBuf := dev.NewBufferWithLengthOptions(bytesPerBuf, metal.MTLResourceStorageModeShared)
	stepBuf := dev.NewBufferWithLengthOptions(4, metal.MTLResourceStorageModeShared)
	defer release(xBuf, yBuf, outBuf, stepBuf)

	xs, ys := unsafe.Slice((*float32)(xBuf.Contents()), n), unsafe.Slice((*float32)(yBuf.Contents()), n)
	for i := range n {
		xs[i], ys[i] = float32(i%251+1)*0.01, float32(i%127+1)*0.02
	}

	sampler, _ := metalcounters.NewSampler(dev, 2)
	if sampler != nil {
		defer sampler.Close()
	}

	snap0 := thermal.TakeSnapshot()
	fmt.Printf("Metal Energy Roofline | %s | thermal=%s | power=%s\n", dev.Name(), snap0.State, snap0.PowerSource)
	fmt.Printf("Buffers: %d floats (%.1f MiB x 3) | batch=%d dispatches | GPU counters=%v\n\n",
		n, float64(bytesPerBuf)/(1<<20), iters, sampler != nil)

	points := []sweepPoint{
		{"axpy", 0, 2}, {"fma-16", 4, 32}, {"fma-64", 16, 128}, {"fma-256", 64, 512}, {"fma-1024", 256, 2048},
	}
	grid := metal.MTLSize{Width: uint(n), Height: 1, Depth: 1}
	tg := metal.MTLSize{Width: 256, Height: 1, Depth: 1}

	runBatch := func() float64 {
		var cal metalcounters.Calibration
		if sampler != nil {
			cal = metalcounters.BeginCalibration(dev)
		}
		cb := q.CommandBuffer()
		desc := metal.NewMTLComputePassDescriptor()
		if sampler != nil {
			_ = sampler.AttachComputePass(desc, 0, 1)
		}
		enc := cb.ComputeCommandEncoderWithDescriptor(desc)
		desc.Release()
		enc.SetComputePipelineState(pso)
		for i, b := range []metal.MTLBuffer{xBuf, yBuf, outBuf, stepBuf} {
			enc.SetBufferWithOffsetAtIndex(b, 0, uint(i))
		}
		for range iters {
			enc.DispatchThreadsThreadsPerThreadgroup(grid, tg)
		}
		enc.EndEncoding()
		cb.Commit()
		cb.WaitUntilCompleted()
		if sampler != nil {
			cal.Finish(dev)
			if ns, err := sampler.ResolveRangeNanos(cal, 0, 2); err == nil && ns[1] > ns[0] {
				return float64(ns[1]-ns[0]) / 1e9
			}
		}
		return cb.GPUEndTime() - cb.GPUStartTime()
	}

	results := make([]pointResult, 0, len(points))
	var peakGF float64
	for _, pt := range points {
		*(*uint32)(stepBuf.Contents()) = pt.fmaSteps
		runBatch() // warmup
		meter, mErr := powersample.Start(50 * time.Millisecond)
		t0, gpuSec, batches := time.Now(), 0.0, 0
		for batches == 0 || time.Since(t0) < 300*time.Millisecond {
			gpuSec += runBatch()
			batches++
		}
		var rep *powersample.Report
		if mErr == nil {
			rep, mErr = meter.Stop()
		}
		totalDisp := float64(batches * iters)
		totalFLOPs := totalDisp * float64(n) * float64(pt.flops)
		gf := totalFLOPs / gpuSec / 1e9
		gbs := (totalDisp * float64(n) * 12.0) / gpuSec / 1e9
		var w, mj float64
		if mErr == nil && rep != nil {
			w, mj = rep.Average.GPU, (rep.Energy.GPU*1e3)/(totalFLOPs/1e9)
		}
		peakGF = max(peakGF, gf)
		results = append(results, pointResult{
			pt: pt, ai: float64(pt.flops) / 12.0, gf: gf, gbs: gbs,
			w: w, mjPerGF: mj, thermalS: thermal.CurrentState().String(),
		})
	}

	fmt.Printf("%-9s %8s %9s %8s %7s %10s %-8s %s\n",
		"Kernel", "FLOP/B", "GFLOP/s", "GB/s", "GPU W", "mJ/GFLOP", "Thermal", "Roofline")
	fmt.Println(strings.Repeat("-", 82))
	for _, r := range results {
		bars := max(1, int(r.gf/peakGF*18))
		fmt.Printf("%-9s %8.2f %9.1f %8.1f %7.2f %10.3f %-8s %s\n",
			r.pt.name, r.ai, r.gf, r.gbs, r.w, r.mjPerGF, r.thermalS, strings.Repeat("#", bars))
	}
	return nil
}

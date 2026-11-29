//go:build darwin

package main

import (
	"context"
	"fmt"
	"runtime"
	"runtime/trace"
	"sync"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/signpost"
	"github.com/tmc/apple/x/unifiedtrace"
)

// decodeKernel simulates a decode-step compute pass (RMSNorm + FMA projection)
// with configurable inner iterations so each GPU dispatch has a clearly
// measurable execution window on Apple Silicon.
const decodeKernel = `
#include <metal_stdlib>
using namespace metal;
kernel void decode_step(device float *buf [[buffer(0)]],
                        constant uint &iters [[buffer(1)]],
                        uint i [[thread_position_in_grid]]) {
    float x = buf[i];
    for (uint k = 0; k < iters; k++) {
        x = fma(x, 0.99991f, 0.00013f);
    }
    buf[i] = x;
}
`

// Config controls the synthetic decode workload.
type Config struct {
	Steps    int
	Elements int
	Iters    uint32
}

// DefaultConfig returns a balanced workload that runs in ~150-300ms on Apple Silicon.
func DefaultConfig() Config {
	return Config{
		Steps:    12,
		Elements: 1 << 20, // 1M float32 (4 MiB)
		Iters:    64,
	}
}

// StepRecord captures CPU, lock, and Metal GPU timestamps for one decode step.
type StepRecord struct {
	Step          int
	StepStartNS   uint64
	StepEndNS     uint64
	LockWaitStart uint64
	LockWaitEnd   uint64
	EncodeStartNS uint64
	EncodeEndNS   uint64
	GPU           unifiedtrace.GPUEvent
	AllocBytes    int
}

// RunResult contains the correlated unified timeline and per-step breakdown.
type RunResult struct {
	Config   Config
	Timeline *unifiedtrace.Timeline
	Steps    []StepRecord
	Checksum float32
}

// RunDecodeWorkload executes a multi-step synthetic decode loop on Metal while
// simultaneously recording Go runtime/trace, x/signpost intervals, and Metal
// GPU timestamps via x/unifiedtrace.
func RunDecodeWorkload(cfg Config) (*RunResult, error) {
	if cfg.Steps <= 0 {
		return nil, fmt.Errorf("workload: steps must be > 0, got %d", cfg.Steps)
	}
	if cfg.Elements <= 0 {
		return nil, fmt.Errorf("workload: elements must be > 0, got %d", cfg.Elements)
	}
	if cfg.Iters == 0 {
		cfg.Iters = 1
	}

	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		return nil, fmt.Errorf("workload: no Metal device available")
	}

	lib, err := device.NewLibraryWithSourceOptionsError(decodeKernel, nil)
	if err != nil {
		return nil, fmt.Errorf("workload: compile Metal shader: %w", err)
	}
	fn := lib.NewFunctionWithName("decode_step")
	if fn.GetID() == 0 {
		return nil, fmt.Errorf("workload: kernel decode_step not found")
	}
	pipeline, err := device.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		return nil, fmt.Errorf("workload: create compute pipeline: %w", err)
	}

	bufBytes := uint(cfg.Elements * 4)
	dataBuf := device.NewBufferWithLengthOptions(bufBytes, metal.MTLResourceStorageModeShared)
	if dataBuf.GetID() == 0 {
		return nil, fmt.Errorf("workload: allocate Metal data buffer (%d bytes)", bufBytes)
	}
	itersBuf := device.NewBufferWithLengthOptions(4, metal.MTLResourceStorageModeShared)
	if itersBuf.GetID() == 0 {
		return nil, fmt.Errorf("workload: allocate Metal iters buffer")
	}

	data := unsafe.Slice((*float32)(dataBuf.Contents()), cfg.Elements)
	for i := range data {
		data[i] = float32(i%97) * 0.01
	}
	*(*uint32)(itersBuf.Contents()) = cfg.Iters

	queue := device.NewCommandQueue()
	if queue.GetID() == 0 {
		return nil, fmt.Errorf("workload: create Metal command queue")
	}

	// Warm up one command buffer before tracing so lazy init does not skew step 0.
	warmCB := queue.CommandBuffer()
	warmEnc := warmCB.ComputeCommandEncoder()
	warmEnc.SetComputePipelineState(pipeline)
	warmEnc.SetBufferWithOffsetAtIndex(dataBuf, 0, 0)
	warmEnc.SetBufferWithOffsetAtIndex(itersBuf, 0, 1)
	warmEnc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: 1024, Height: 1, Depth: 1},
		metal.MTLSize{Width: 64, Height: 1, Depth: 1},
	)
	warmEnc.EndEncoding()
	warmCB.Commit()
	warmCB.WaitUntilCompleted()

	sp := signpost.New("com.github.tmc.apple.unifiedtrace", signpost.PointsOfInterest)
	rec, err := unifiedtrace.NewRecorder(device, sp)
	if err != nil {
		return nil, err
	}
	if err := rec.Start(); err != nil {
		return nil, err
	}
	clk := rec.Clock()

	ctx, task := trace.NewTask(context.Background(), "decode-loop")

	// Simulate evalMu lock contention from a background helper goroutine.
	var evalMu sync.Mutex
	contentionTrigger := make(chan struct{}, 1)
	contentionHeld := make(chan struct{}, 1)
	stopContention := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stopContention:
				return
			case <-contentionTrigger:
				evalMu.Lock()
				select {
				case contentionHeld <- struct{}{}:
				default:
				}
				trace.WithRegion(ctx, "evalMu-holder", func() {
					time.Sleep(2 * time.Millisecond)
				})
				evalMu.Unlock()
			}
		}
	}()

	var (
		steps = make([]StepRecord, 0, cfg.Steps)
		sink  [][]byte // retains transient allocations briefly to provoke GC
	)

	tgWidth := pipeline.MaxTotalThreadsPerThreadgroup()
	if tgWidth > 256 {
		tgWidth = 256
	}
	if tgWidth == 0 {
		tgWidth = 64
	}

	for step := range cfg.Steps {
		stepArgs := map[string]any{"step": step}
		stepRec := StepRecord{Step: step, StepStartNS: clk.AbsoluteNowNS()}
		stepSpan := rec.BeginSignpost("decode_step", stepArgs)

		// Every 3rd step, provoke evalMu contention so runtime/trace records
		// a real sync-mutex block interval on the decode goroutine.
		if step%3 == 1 {
			contentionTrigger <- struct{}{}
			<-contentionHeld
		}

		trace.WithRegion(ctx, "decode-step", func() {
			stepRec.LockWaitStart = clk.AbsoluteNowNS()
			trace.WithRegion(ctx, "evalMu-wait", func() {
				evalMu.Lock()
			})
			stepRec.LockWaitEnd = clk.AbsoluteNowNS()

			encSpan := rec.BeginSignpost("metal_encode", stepArgs)
			stepRec.EncodeStartNS = encSpan.StartNS()

			var cb metal.MTLCommandBuffer
			trace.WithRegion(ctx, "metal-encode", func() {
				cb = queue.CommandBuffer()
				enc := cb.ComputeCommandEncoder()
				enc.SetComputePipelineState(pipeline)
				enc.SetBufferWithOffsetAtIndex(dataBuf, 0, 0)
				enc.SetBufferWithOffsetAtIndex(itersBuf, 0, 1)
				enc.DispatchThreadsThreadsPerThreadgroup(
					metal.MTLSize{Width: uint(cfg.Elements), Height: 1, Depth: 1},
					metal.MTLSize{Width: tgWidth, Height: 1, Depth: 1},
				)
				enc.EndEncoding()
			})
			stepRec.EncodeEndNS = encSpan.End().EndNS

			commitNS := clk.AbsoluteNowNS()
			cb.Commit()
			evalMu.Unlock()

			// While the GPU is executing, allocate Go heap memory and trigger GC
			// on alternating steps so STW pauses overlap with in-flight GPU work.
			allocSpan := rec.BeginSignpost("heap_alloc", stepArgs)
			trace.WithRegion(ctx, "heap-alloc", func() {
				const chunk = 512 * 1024 // 512 KiB
				for range 6 {
					b := make([]byte, chunk)
					b[0] = byte(step)
					b[len(b)-1] = byte(step)
					sink = append(sink, b)
					stepRec.AllocBytes += chunk
				}
				if len(sink) > 12 {
					sink = sink[len(sink)-6:]
				}
				if step%4 == 2 {
					runtime.GC()
				}
			})
			allocSpan.End()

			trace.WithRegion(ctx, "metal-wait", func() {
				cb.WaitUntilCompleted()
			})

			stepRec.GPU = rec.RecordCommandBuffer(
				fmt.Sprintf("decode_step[%d]", step),
				commitNS,
				cb,
				map[string]any{"step": step, "alloc_bytes": stepRec.AllocBytes},
			)
		})

		stepRec.StepEndNS = stepSpan.End().EndNS
		steps = append(steps, stepRec)

		// Mid-run calibration sample to measure drift across the entire run.
		if step == cfg.Steps/2 {
			_, _ = rec.SampleClock()
		}
	}

	close(stopContention)
	wg.Wait()
	task.End()
	runtime.KeepAlive(sink)

	tl, err := rec.Stop()
	if err != nil {
		return nil, err
	}

	return &RunResult{
		Config:   cfg,
		Timeline: tl,
		Steps:    steps,
		Checksum: data[0] + data[cfg.Elements-1],
	}, nil
}

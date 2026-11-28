//go:build darwin

package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"strconv"
	"sync"
	"text/tabwriter"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/mempressure"
	"github.com/tmc/apple/x/metalcounters"
	"github.com/tmc/apple/x/signpost"
	"github.com/tmc/apple/x/thermal"
	"github.com/tmc/apple/x/unifiedtrace"
)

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

// Config controls the synthetic Metal decode loop and anomaly detector.
type Config struct {
	OutDir           string
	Steps            int
	SpikeStep        int
	Threshold        time.Duration
	Cooldown         time.Duration
	Elements         int
	Iters            uint32
	DispatchesPerStep int
	SpikeLockHold    time.Duration
	SpikeAllocMB     int
	SpikeItersMult   uint32
	StepInterval     time.Duration
}

// DefaultConfig returns a balanced configuration that completes in under a
// second on Apple Silicon while giving the 5 Hz telemetry sampler multiple
// samples inside the FlightRecorder window.
func DefaultConfig() Config {
	return Config{
		Steps:             16,
		SpikeStep:         10,
		Threshold:         25 * time.Millisecond,
		Cooldown:          500 * time.Millisecond,
		Elements:          1 << 19, // 512K float32 (2 MiB)
		Iters:             64,
		DispatchesPerStep: 2,
		SpikeLockHold:     30 * time.Millisecond,
		SpikeAllocMB:      16,
		SpikeItersMult:    6,
		StepInterval:      25 * time.Millisecond,
	}
}

// StepRecord records the measured latency and GPU execution stats for one step.
type StepRecord struct {
	Step         int
	Duration     time.Duration
	Spiked       bool
	Triggered    bool
	Debounced    bool
	GPUDispatches int
	GPUExecNS    uint64
}

// BundleVerification summarizes the files written by unifiedtrace.WriteBundle
// and the decoded Chrome Trace event phase counts from timeline.json.gz.
type BundleVerification struct {
	Files         map[string]int64
	TotalEvents   int
	CounterEvents int // ph:"C"
	InstantEvents int // ph:"i"
	SpanEvents    int // ph:"X"
	MetaEvents    int // ph:"M"
	MetalSpans    int // track "metal.dispatch"
}

// RunResult holds the captured snapshot timeline, bundle verification, and
// per-step metrics from a flighttrace run.
type RunResult struct {
	Config            Config
	BundleDir         string
	DeviceName        string
	CounterBackend    string
	DispatchBoundary  bool
	TriggerStep       int
	TriggerDuration   time.Duration
	TriggerCount      int
	DebouncedCount    int
	Timeline          *unifiedtrace.Timeline
	Summary           unifiedtrace.Summary
	Verification      *BundleVerification
	Steps             []StepRecord
	LastMemStats      mempressure.Stats
	LastThermalState  thermal.State
	Checksum          float32
}

// anomalyGate enforces a latency threshold with cooldown/debounce so a burst
// of slow steps produces at most one snapshot per cooldown window.
type anomalyGate struct {
	threshold time.Duration
	cooldown  time.Duration
	lastFire  time.Time
	fired     bool
}

func newAnomalyGate(threshold, cooldown time.Duration) *anomalyGate {
	return &anomalyGate{
		threshold: threshold,
		cooldown:  cooldown,
	}
}

func (g *anomalyGate) check(now time.Time, dur time.Duration) (trigger, debounced bool) {
	if dur <= g.threshold {
		return false, false
	}
	if g.fired && g.cooldown > 0 && now.Sub(g.lastFire) < g.cooldown {
		return false, true
	}
	g.fired = true
	g.lastFire = now
	return true, false
}

// Run executes the synthetic Metal decode workload with an always-on Go 1.27
// runtime/trace.FlightRecorder and x/unifiedtrace.Ring, injects a latency spike
// on cfg.SpikeStep, writes the post-mortem bundle to cfg.OutDir, and verifies
// the written timeline.json.gz.
func Run(cfg Config) (*RunResult, error) {
	if cfg.Steps <= 0 {
		return nil, fmt.Errorf("flighttrace: steps must be > 0, got %d", cfg.Steps)
	}
	if cfg.Elements <= 0 {
		return nil, fmt.Errorf("flighttrace: elements must be > 0, got %d", cfg.Elements)
	}
	if cfg.Iters == 0 {
		cfg.Iters = 1
	}
	if cfg.DispatchesPerStep <= 0 {
		cfg.DispatchesPerStep = 2
	}
	if cfg.SpikeItersMult == 0 {
		cfg.SpikeItersMult = 4
	}
	if cfg.OutDir == "" {
		return nil, errors.New("flighttrace: output directory is required")
	}

	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		return nil, errors.New("flighttrace: no Metal device available")
	}

	lib, err := device.NewLibraryWithSourceOptionsError(decodeKernel, nil)
	if err != nil {
		return nil, fmt.Errorf("flighttrace: compile Metal shader: %w", err)
	}
	defer releaseObj(lib)

	fn := lib.NewFunctionWithName("decode_step")
	if fn == nil || fn.GetID() == 0 {
		return nil, errors.New("flighttrace: kernel decode_step not found")
	}
	defer releaseObj(fn)

	pipeline, err := device.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		return nil, fmt.Errorf("flighttrace: create compute pipeline: %w", err)
	}
	defer releaseObj(pipeline)

	bufBytes := uint(cfg.Elements * 4)
	dataBuf := device.NewBufferWithLengthOptions(bufBytes, metal.MTLResourceStorageModeShared)
	if dataBuf == nil || dataBuf.GetID() == 0 {
		return nil, fmt.Errorf("flighttrace: allocate Metal data buffer (%d bytes)", bufBytes)
	}
	defer releaseObj(dataBuf)

	itersBuf := device.NewBufferWithLengthOptions(4, metal.MTLResourceStorageModeShared)
	if itersBuf == nil || itersBuf.GetID() == 0 {
		return nil, errors.New("flighttrace: allocate Metal iters buffer")
	}
	defer releaseObj(itersBuf)

	data := unsafe.Slice((*float32)(dataBuf.Contents()), cfg.Elements)
	for i := range data {
		data[i] = float32(i%97) * 0.01
	}
	*(*uint32)(itersBuf.Contents()) = cfg.Iters

	queue := device.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		return nil, errors.New("flighttrace: create Metal command queue")
	}
	defer releaseObj(queue)

	// Set up x/metalcounters sampler for per-batch GPU dispatch spans.
	caps := metalcounters.Probe(device)
	maxDispatches := cfg.DispatchesPerStep * 2
	// Two slots per pass (start/end) plus optional dispatch-boundary slots.
	slotCount := maxDispatches*2 + maxDispatches + 1
	var sampler *metalcounters.Sampler
	counterBackend := "command-buffer-fallback"
	if caps.Metal3SampleBuffer {
		sampler, err = metalcounters.NewSampler(device, slotCount)
		if err != nil {
			return nil, fmt.Errorf("flighttrace: metalcounters.NewSampler: %w", err)
		}
		defer sampler.Close()
		counterBackend = sampler.Backend().String()
	}

	// Warm up Metal pipeline before starting flight recording.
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

	// Caller-owned Go 1.27 FlightRecorder and x/unifiedtrace.Ring.
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{
		MinAge:   2 * time.Second,
		MaxBytes: 4 << 20,
	})
	if err := fr.Start(); err != nil {
		return nil, fmt.Errorf("flighttrace: FlightRecorder.Start: %w", err)
	}
	defer fr.Stop()

	sp := signpost.New("com.github.tmc.apple.flighttrace", signpost.PointsOfInterest)
	ring, err := unifiedtrace.NewRing(device, unifiedtrace.RingOptions{
		MaxSpans:            2048,
		MaxCounters:         2048,
		MaxMarkers:          512,
		MaxSignposts:        512,
		MaxClockSamples:     256,
		ClockAnchorInterval: 200 * time.Millisecond,
		Signpost:            sp,
	})
	if err != nil {
		return nil, fmt.Errorf("flighttrace: unifiedtrace.NewRing: %w", err)
	}
	clk := ring.Clock()
	ring.SampleClock()

	// 5 Hz caller-owned telemetry goroutine sampling x/mempressure + x/thermal.
	samplerCtx, stopSampler := context.WithCancel(context.Background())
	var (
		samplerWG    sync.WaitGroup
		sampleMu     sync.Mutex
		lastMem      mempressure.Stats
		lastThermal  = thermal.CurrentState()
	)
	recordSystemTelemetry := func(prevThermal *thermal.State, emitInitialMarker bool) {
		tsNS := clk.AbsoluteNowNS()
		if st, err := mempressure.Snapshot(); err == nil {
			sampleMu.Lock()
			lastMem = st
			sampleMu.Unlock()
			ring.RecordCounter("mempressure", tsNS, map[string]float64{
				"phys_footprint_mb": float64(st.PhysFootprint) / (1 << 20),
				"resident_mb":       float64(st.ResidentSize) / (1 << 20),
			})
		}
		th := thermal.CurrentState()
		sampleMu.Lock()
		lastThermal = th
		sampleMu.Unlock()
		ring.RecordCounter("thermal", tsNS, map[string]float64{
			"state": float64(th),
		})
		if emitInitialMarker || th != *prevThermal {
			ring.RecordMarker("thermal_state", tsNS, map[string]any{
				"state": th.String(),
				"level": int(th),
			})
			*prevThermal = th
		}
	}

	samplerWG.Add(1)
	go func() {
		defer samplerWG.Done()
		pprof.Do(samplerCtx, pprof.Labels("phase", "telemetry_sampler"), func(ctx context.Context) {
			prev := lastThermal
			recordSystemTelemetry(&prev, true)
			ticker := time.NewTicker(200 * time.Millisecond) // 5 Hz
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					recordSystemTelemetry(&prev, false)
				}
			}
		})
	}()

	// Background lock holder to inject a real sync-mutex stall on SpikeStep.
	var evalMu sync.Mutex
	stallTrigger := make(chan time.Duration, 1)
	stallHeld := make(chan struct{}, 1)
	stopStall := make(chan struct{})
	var stallWG sync.WaitGroup
	stallWG.Add(1)
	go func() {
		defer stallWG.Done()
		for {
			select {
			case <-stopStall:
				return
			case hold := <-stallTrigger:
				evalMu.Lock()
				select {
				case stallHeld <- struct{}{}:
				default:
				}
				trace.WithRegion(context.Background(), "evalMu-stall-holder", func() {
					time.Sleep(hold)
				})
				evalMu.Unlock()
			}
		}
	}()

	tgWidth := pipeline.MaxTotalThreadsPerThreadgroup()
	if tgWidth > 256 {
		tgWidth = 256
	}
	if tgWidth == 0 {
		tgWidth = 64
	}

	gate := newAnomalyGate(cfg.Threshold, cfg.Cooldown)
	ctx, task := trace.NewTask(context.Background(), "flighttrace-decode")

	var (
		steps          = make([]StepRecord, 0, cfg.Steps)
		sink           [][]byte
		snapshotTL     *unifiedtrace.Timeline
		triggerStep    = -1
		triggerDur     time.Duration
		triggerCount   int
		debouncedCount int
	)

	for step := range cfg.Steps {
		isSpike := step == cfg.SpikeStep
		stepStart := time.Now()
		stepSpan := ring.BeginSignpost("decode_step", map[string]any{
			"step":  step,
			"spike": isSpike,
		})

		var (
			stepDispatches int
			stepGPUExecNS  uint64
		)

		pprof.Do(ctx, pprof.Labels("step", strconv.Itoa(step), "phase", "decode"), func(ctx context.Context) {
			trace.WithRegion(ctx, "decode-step", func() {
				if isSpike && cfg.SpikeLockHold > 0 {
					stallTrigger <- cfg.SpikeLockHold
					<-stallHeld
				}

				trace.WithRegion(ctx, "evalMu-wait", func() {
					evalMu.Lock()
				})

				dispatches := cfg.DispatchesPerStep
				iters := cfg.Iters
				if isSpike {
					dispatches = cfg.DispatchesPerStep * 2
					iters = cfg.Iters * cfg.SpikeItersMult
				}
				*(*uint32)(itersBuf.Contents()) = iters

				var (
					cb       metal.MTLCommandBuffer
					commitNS uint64
					cal      metalcounters.Calibration
				)

				pprof.Do(ctx, pprof.Labels("step", strconv.Itoa(step), "phase", "encode"), func(ctx context.Context) {
					trace.WithRegion(ctx, "metal-encode", func() {
						cal = metalcounters.BeginCalibration(device)
						cb = queue.CommandBuffer()
						grid := metal.MTLSize{Width: uint(cfg.Elements), Height: 1, Depth: 1}
						tg := metal.MTLSize{Width: tgWidth, Height: 1, Depth: 1}

						if sampler != nil && caps.DispatchBoundary {
							// Single compute pass with barrier=false dispatch-boundary sampling.
							passDesc := metal.NewMTLComputePassDescriptor()
							passDesc.SetDispatchType(metal.MTLDispatchTypeSerial)
							_ = sampler.AttachComputePass(passDesc, 0, 1)
							enc := cb.ComputeCommandEncoderWithDescriptor(passDesc)
							passDesc.Release()

							enc.SetComputePipelineState(pipeline)
							enc.SetBufferWithOffsetAtIndex(dataBuf, 0, 0)
							enc.SetBufferWithOffsetAtIndex(itersBuf, 0, 1)
							_ = sampler.SampleWithBarrier(enc, 2, false)
							for d := range dispatches {
								enc.DispatchThreadsThreadsPerThreadgroup(grid, tg)
								_ = sampler.SampleWithBarrier(enc, 3+d, false)
							}
							enc.EndEncoding()
						} else if sampler != nil {
							// Pass-level counter attachments (zero dispatch barriers, supported on all Apple Silicon GPUs).
							for d := range dispatches {
								passDesc := metal.NewMTLComputePassDescriptor()
								passDesc.SetDispatchType(metal.MTLDispatchTypeSerial)
								_ = sampler.AttachComputePass(passDesc, d*2, d*2+1)
								enc := cb.ComputeCommandEncoderWithDescriptor(passDesc)
								passDesc.Release()

								enc.SetComputePipelineState(pipeline)
								enc.SetBufferWithOffsetAtIndex(dataBuf, 0, 0)
								enc.SetBufferWithOffsetAtIndex(itersBuf, 0, 1)
								enc.DispatchThreadsThreadsPerThreadgroup(grid, tg)
								enc.EndEncoding()
							}
						} else {
							enc := cb.ComputeCommandEncoder()
							enc.SetComputePipelineState(pipeline)
							enc.SetBufferWithOffsetAtIndex(dataBuf, 0, 0)
							enc.SetBufferWithOffsetAtIndex(itersBuf, 0, 1)
							for range dispatches {
								enc.DispatchThreadsThreadsPerThreadgroup(grid, tg)
							}
							enc.EndEncoding()
						}

						commitNS = clk.AbsoluteNowNS()
						cb.Commit()
					})
				})

				evalMu.Unlock()

				// Allocate heap memory while the GPU executes; on the spike step
				// allocate heavily and force a GC cycle to capture STW/mark-assist.
				pprof.Do(ctx, pprof.Labels("step", strconv.Itoa(step), "phase", "alloc"), func(ctx context.Context) {
					trace.WithRegion(ctx, "heap-alloc", func() {
						allocMB := 1
						if isSpike && cfg.SpikeAllocMB > 0 {
							allocMB = cfg.SpikeAllocMB
						}
						const chunk = 512 * 1024
						for range allocMB * 2 {
							b := make([]byte, chunk)
							b[0] = byte(step)
							b[len(b)-1] = byte(step)
							sink = append(sink, b)
						}
						if len(sink) > 16 {
							sink = sink[len(sink)-8:]
						}
						if isSpike || step%6 == 3 {
							runtime.GC()
						}
					})
				})

				pprof.Do(ctx, pprof.Labels("step", strconv.Itoa(step), "phase", "gpu_wait"), func(ctx context.Context) {
					trace.WithRegion(ctx, "metal-wait", func() {
						cb.WaitUntilCompleted()
					})
				})
				cal.Finish(device)

				gpuEv := ring.RecordCommandBuffer(
					fmt.Sprintf("decode_step[%d]", step),
					commitNS,
					cb,
					map[string]any{"step": step, "dispatches": dispatches, "spike": isSpike},
				)
				if gpuEv.GPUEndNS > gpuEv.GPUStartNS {
					stepGPUExecNS = gpuEv.GPUEndNS - gpuEv.GPUStartNS
				}

				// Resolve per-batch x/metalcounters GPU timestamps into metal.dispatch spans.
				if sampler != nil {
					if caps.DispatchBoundary {
						nanos, err := sampler.ResolveRangeNanos(cal, 2, dispatches+1)
						if err == nil {
							for d := range dispatches {
								s0, s1 := nanos[d], nanos[d+1]
								if s1 > s0 {
									ring.RecordSpan("metal.dispatch", fmt.Sprintf("step[%d].dispatch[%d]", step, d), s0, s1, map[string]any{
										"step":     step,
										"dispatch": d,
										"barrier":  false,
										"spike":    isSpike,
									})
									stepDispatches++
								}
							}
						}
					} else {
						nanos, err := sampler.ResolveRangeNanos(cal, 0, dispatches*2)
						if err == nil {
							for d := range dispatches {
								s0, s1 := nanos[d*2], nanos[d*2+1]
								if s1 > s0 {
									ring.RecordSpan("metal.dispatch", fmt.Sprintf("step[%d].pass[%d]", step, d), s0, s1, map[string]any{
										"step":       step,
										"pass":       d,
										"pass_level": true,
										"spike":      isSpike,
									})
									stepDispatches++
								}
							}
						}
					}
				}
			})
		})

		stepSpan.End()
		stepDur := time.Since(stepStart)

		// Maintain a realistic cadence so the 5 Hz sampler collects multiple
		// samples within the FlightRecorder window.
		if !isSpike && cfg.StepInterval > 0 && stepDur < cfg.StepInterval {
			time.Sleep(cfg.StepInterval - stepDur)
		}

		triggered, debounced := gate.check(time.Now(), stepDur)
		if debounced {
			debouncedCount++
		}
		if triggered {
			triggerCount++
			triggerStep = step
			triggerDur = stepDur
			tsNS := clk.AbsoluteNowNS()
			ring.RecordMarker("anomaly_trigger", tsNS, map[string]any{
				"step":         step,
				"duration_ms":  float64(stepDur.Microseconds()) / 1000.0,
				"threshold_ms": float64(cfg.Threshold.Microseconds()) / 1000.0,
			})
			snapSpan := ring.BeginSignpost("anomaly_snapshot", map[string]any{"step": step})
			ring.SampleClock()
			tl, snapErr := ring.Snapshot(fr)
			snapSpan.End()
			if snapErr != nil {
				stopSampler()
				samplerWG.Wait()
				close(stopStall)
				stallWG.Wait()
				task.End()
				return nil, fmt.Errorf("flighttrace: ring.Snapshot: %w", snapErr)
			}
			snapshotTL = tl
		}

		steps = append(steps, StepRecord{
			Step:          step,
			Duration:      stepDur,
			Spiked:        isSpike,
			Triggered:     triggered,
			Debounced:     debounced,
			GPUDispatches: stepDispatches,
			GPUExecNS:     stepGPUExecNS,
		})
	}

	// If no step crossed threshold (e.g. a very high custom -threshold), take a
	// fallback snapshot so the bundle is still written cleanly.
	if snapshotTL == nil {
		ring.RecordMarker("fallback_snapshot", clk.AbsoluteNowNS(), map[string]any{
			"reason": "no_step_exceeded_threshold",
		})
		ring.SampleClock()
		tl, err := ring.Snapshot(fr)
		if err != nil {
			stopSampler()
			samplerWG.Wait()
			close(stopStall)
			stallWG.Wait()
			task.End()
			return nil, fmt.Errorf("flighttrace: fallback ring.Snapshot: %w", err)
		}
		snapshotTL = tl
	}

	stopSampler()
	samplerWG.Wait()
	close(stopStall)
	stallWG.Wait()
	task.End()
	runtime.KeepAlive(sink)

	extra := map[string]io.WriterTo{
		"heap.pb.gz":      pprofProfileWriter{name: "heap"},
		"goroutine.pb.gz": pprofProfileWriter{name: "goroutine"},
	}
	if err := unifiedtrace.WriteBundle(cfg.OutDir, snapshotTL, extra); err != nil {
		return nil, fmt.Errorf("flighttrace: unifiedtrace.WriteBundle: %w", err)
	}

	ver, err := VerifyBundle(cfg.OutDir)
	if err != nil {
		return nil, fmt.Errorf("flighttrace: verify bundle: %w", err)
	}

	sampleMu.Lock()
	memSnap := lastMem
	thSnap := lastThermal
	sampleMu.Unlock()

	return &RunResult{
		Config:           cfg,
		BundleDir:        cfg.OutDir,
		DeviceName:       device.Name(),
		CounterBackend:   counterBackend,
		DispatchBoundary: caps.DispatchBoundary,
		TriggerStep:      triggerStep,
		TriggerDuration:  triggerDur,
		TriggerCount:     triggerCount,
		DebouncedCount:   debouncedCount,
		Timeline:         snapshotTL,
		Summary:          snapshotTL.Summarize(),
		Verification:     ver,
		Steps:            steps,
		LastMemStats:     memSnap,
		LastThermalState: thSnap,
		Checksum:         data[0] + data[cfg.Elements-1],
	}, nil
}

// VerifyBundle checks that dir contains non-empty bundle files and that
// timeline.json.gz decompresses to valid Chrome Trace JSON containing ph:"C",
// ph:"i", and ph:"X" events.
func VerifyBundle(dir string) (*BundleVerification, error) {
	expected := []string{"trace.out", "timeline.json.gz", "heap.pb.gz", "goroutine.pb.gz"}
	files := make(map[string]int64, len(expected))
	for _, name := range expected {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", name, err)
		}
		if st.Size() == 0 {
			return nil, fmt.Errorf("%s is empty", name)
		}
		files[name] = st.Size()
	}

	f, err := os.Open(filepath.Join(dir, "timeline.json.gz"))
	if err != nil {
		return nil, fmt.Errorf("open timeline.json.gz: %w", err)
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("gzip reader: %w", err)
	}
	defer gzr.Close()

	var ct unifiedtrace.ChromeTrace
	if err := json.NewDecoder(gzr).Decode(&ct); err != nil {
		return nil, fmt.Errorf("decode timeline.json.gz: %w", err)
	}
	if len(ct.TraceEvents) == 0 {
		return nil, errors.New("timeline.json.gz contains 0 trace events")
	}

	ver := &BundleVerification{
		Files:       files,
		TotalEvents: len(ct.TraceEvents),
	}
	for _, ev := range ct.TraceEvents {
		switch ev.Ph {
		case "C":
			ver.CounterEvents++
		case "i":
			ver.InstantEvents++
		case "X":
			ver.SpanEvents++
			if ev.Cat == "track,metal.dispatch" {
				ver.MetalSpans++
			}
		case "M":
			ver.MetaEvents++
		}
	}
	if ver.CounterEvents == 0 || ver.InstantEvents == 0 || ver.SpanEvents == 0 {
		return ver, fmt.Errorf("timeline.json.gz missing required event phases: C=%d i=%d X=%d",
			ver.CounterEvents, ver.InstantEvents, ver.SpanEvents)
	}
	return ver, nil
}

// PrintSummary writes a concise summary of the anomaly trigger, snapshot
// window, Go runtime stats, GPU dispatch spans, counter samples, and bundle
// sizes to w.
func PrintSummary(w io.Writer, res *RunResult) {
	tl := res.Timeline
	g := res.Summary
	v := res.Verification

	fmt.Fprintf(w, "FlightRecorder Anomaly Post-Mortem Summary (zero-cgo, zero-TCC)\n")
	fmt.Fprintf(w, "Device: %s | Counter backend: %s (dispatch_boundary=%t) | Checksum: %.4f\n",
		res.DeviceName, res.CounterBackend, res.DispatchBoundary, res.Checksum)
	fmt.Fprintf(w, "Trigger: step=%d latency=%s threshold=%s cooldown=%s (triggers=%d debounced=%d)\n",
		res.TriggerStep,
		res.TriggerDuration.Round(time.Microsecond),
		res.Config.Threshold,
		res.Config.Cooldown,
		res.TriggerCount,
		res.DebouncedCount,
	)
	fmt.Fprintf(w, "Snapshot window: %s | Clock cal: %d samples slope=%.9f drift=%+.2f ppm max_res=%.1f ns sleep_discontinuity=%t\n",
		fmtNS(g.WallNS),
		len(tl.Calibration.Samples),
		tl.Calibration.Slope,
		tl.Calibration.DriftPPM,
		tl.Calibration.MaxResidualNS,
		tl.Calibration.SleepDiscontinuity,
	)

	var heapCounterSamples int
	if tl.GoTrace != nil {
		heapCounterSamples = len(tl.GoTrace.HeapCounters)
	}
	fmt.Fprintf(w, "Go runtime: stw=%d (%s) gc_cycles=%d mark_assists=%d lock_waits=%d regions=%d heap_counters=%d\n",
		g.STWCount,
		fmtNS(g.STWPauseNS),
		g.GCCycleCount,
		g.MarkAssistCount,
		g.LockWaitCount,
		g.UserRegionCount,
		heapCounterSamples,
	)
	fmt.Fprintf(w, "GPU telemetry: command_buffers=%d exec=%s metal.dispatch_spans=%d signposts=%d\n",
		g.GPUEventCount,
		fmtNS(g.GPUExecNS),
		v.MetalSpans,
		g.SignpostCount,
	)
	fmt.Fprintf(w, "System counters: samples=%d markers=%d phys_footprint=%.1f MiB resident=%.1f MiB thermal=%s\n",
		g.CounterCount,
		g.MarkerCount,
		float64(res.LastMemStats.PhysFootprint)/(1<<20),
		float64(res.LastMemStats.ResidentSize)/(1<<20),
		res.LastThermalState.String(),
	)
	fmt.Fprintf(w, "Chrome Trace verified (timeline.json.gz): total=%d ph:C=%d ph:i=%d ph:X=%d ph:M=%d\n\n",
		v.TotalEvents, v.CounterEvents, v.InstantEvents, v.SpanEvents, v.MetaEvents)

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "BUNDLE FILE\tSIZE (BYTES)")
	fmt.Fprintln(tw, "-----------\t------------")
	for _, name := range []string{"trace.out", "timeline.json.gz", "heap.pb.gz", "goroutine.pb.gz"} {
		fmt.Fprintf(tw, "%s\t%d\n", name, v.Files[name])
	}
	tw.Flush()
}

type pprofProfileWriter struct {
	name string
}

func (p pprofProfileWriter) WriteTo(w io.Writer) (int64, error) {
	prof := pprof.Lookup(p.name)
	if prof == nil {
		return 0, fmt.Errorf("pprof profile %q not found", p.name)
	}
	cw := &countingWriter{w: w}
	if err := prof.WriteTo(cw, 0); err != nil {
		return cw.n, err
	}
	return cw.n, nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func releaseObj(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

func fmtNS(ns uint64) string {
	switch {
	case ns == 0:
		return "0"
	case ns < 1_000:
		return fmt.Sprintf("%d ns", ns)
	case ns < 1_000_000:
		return fmt.Sprintf("%.1f µs", float64(ns)/1e3)
	default:
		return fmt.Sprintf("%.2f ms", float64(ns)/1e6)
	}
}

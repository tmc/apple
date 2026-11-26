//go:build darwin

// Command duplex-voice-loop benchmarks lock-free 24 kHz float32 full-duplex
// audio loopback, instant barge-in flush-to-silence latency under synthetic CPU
// load with x/workgroup thread pinning, ring-buffer throughput (0 allocs/op),
// and probes host VoiceProcessingIO, CoreAudio devices, and CATapDescription.
package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tmc/apple/x/duplexaudio"
	"github.com/tmc/apple/x/workgroup"
)

type runConfig struct {
	SampleRate  int
	FrameSize   int
	Duration    time.Duration
	BargeIns    int
	LoadWorkers int
	Workgroup   bool
	RingIters   int
}

type ringBenchResult struct {
	SamplesPerOp  int
	Iterations    int
	Elapsed       time.Duration
	MSamplesPerS  float64
	GiBPerS       float64
	FlushNsPerOp  float64
	AllocsTotal   uint64
}

type duplexReport struct {
	Host              duplexaudio.HostCapabilities
	Ring              ringBenchResult
	Stats             duplexaudio.EngineStats
	CapturedSamples   uint64
	NonZeroCaptures   uint64
	BargeInLatencies  []time.Duration
	BargeInMin        time.Duration
	BargeInP50        time.Duration
	BargeInP95        time.Duration
	BargeInMax        time.Duration
	LoadWorkers       int
	SyntheticLoadOps  uint64
}

func main() {
	defaultLoad := runtime.NumCPU() / 2
	if defaultLoad < 1 {
		defaultLoad = 1
	}
	cfg := runConfig{}
	flag.IntVar(&cfg.SampleRate, "rate", 24000, "sample rate in Hz (16000, 24000, 48000)")
	flag.IntVar(&cfg.FrameSize, "frame", 128, "frames per render slice")
	flag.DurationVar(&cfg.Duration, "dur", time.Second, "duplex loopback run duration")
	flag.IntVar(&cfg.BargeIns, "barge-ins", 10, "number of barge-in flush-to-silence events")
	flag.IntVar(&cfg.LoadWorkers, "load-workers", defaultLoad, "synthetic CPU load worker goroutines")
	flag.BoolVar(&cfg.Workgroup, "workgroup", true, "pin audio threads via x/workgroup")
	flag.IntVar(&cfg.RingIters, "ring-iters", 200000, "iterations for ring-buffer throughput check")
	flag.Parse()

	rep, err := run(context.Background(), cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "duplex-voice-loop: %v\n", err)
		os.Exit(1)
	}
	printReport(rep, cfg)
}

func run(ctx context.Context, cfg runConfig) (duplexReport, error) {
	var rep duplexReport
	rep.Host = duplexaudio.Probe()
	rep.Ring = benchRingBuffer(cfg.FrameSize, cfg.RingIters)
	rep.LoadWorkers = cfg.LoadWorkers

	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate:      cfg.SampleRate,
		Channels:        1,
		FrameSize:       cfg.FrameSize,
		RingCapacity:    cfg.FrameSize * 8,
		VoiceProcessing: true,
		AGC:             true,
		Workgroup:       cfg.Workgroup,
		Mode:            duplexaudio.ModeLoopback,
		LoopbackEcho:    true,
	})
	if err != nil {
		return rep, fmt.Errorf("new engine: %w", err)
	}
	defer eng.Close()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Start synthetic CPU load workers to contend for cores during the duplex run.
	var loadOps atomic.Uint64
	var loadWG sync.WaitGroup
	for i := 0; i < cfg.LoadWorkers; i++ {
		loadWG.Add(1)
		go func(seed int) {
			defer loadWG.Done()
			x := float64(seed+1) * 0.123456
			var ops uint64
			for runCtx.Err() == nil {
				for j := 0; j < 2048; j++ {
					x = math.Sin(x)*0.9999 + 0.0001
				}
				ops += 2048
			}
			if x == 42 {
				loadOps.Add(1)
			}
			loadOps.Add(ops)
		}(i)
	}

	if err := eng.Start(runCtx); err != nil {
		cancel()
		loadWG.Wait()
		return rep, fmt.Errorf("start engine: %w", err)
	}

	// Optional workgroup for the playback producer thread.
	var prodWG *workgroup.Group
	if cfg.Workgroup {
		prodWG, _ = workgroup.New("duplexaudio.producer")
		if prodWG != nil {
			defer prodWG.Close()
		}
	}

	var audioWG sync.WaitGroup
	var capturedSamples atomic.Uint64
	var nonZeroCaptures atomic.Uint64

	// Producer: keeps the playback ring fed with a 440 Hz float32 tone.
	audioWG.Add(1)
	go func() {
		defer audioWG.Done()
		produce := func(ctx context.Context) error {
			buf := make([]float32, cfg.FrameSize)
			sliceDur := time.Duration(int64(cfg.FrameSize)*int64(time.Second)) / time.Duration(cfg.SampleRate)
			var sampleIdx uint64
			for ctx.Err() == nil {
				// Keep ring roughly half-full (~4 slices) to leave headroom without overruns.
				if eng.PlaybackRing().Available() < cfg.FrameSize*4 {
					for i := range buf {
						phase := float64(sampleIdx) / float64(cfg.SampleRate)
						buf[i] = float32(0.5 * math.Sin(2*math.Pi*440*phase))
						sampleIdx++
					}
					eng.WritePlayback(buf)
					continue
				}
				time.Sleep(sliceDur / 4)
			}
			return nil
		}
		if prodWG != nil {
			_ = workgroup.RunPinned(runCtx, workgroup.UserInteractive, prodWG, produce)
			return
		}
		_ = produce(runCtx)
	}()

	// Capture consumer: drains the capture ring and verifies non-zero loopback energy.
	audioWG.Add(1)
	go func() {
		defer audioWG.Done()
		buf := make([]float32, cfg.FrameSize)
		for runCtx.Err() == nil {
			n := eng.ReadCapture(buf)
			if n > 0 {
				capturedSamples.Add(uint64(n))
				for _, s := range buf[:n] {
					if s != 0 {
						nonZeroCaptures.Add(1)
						break
					}
				}
			} else {
				time.Sleep(time.Millisecond)
			}
		}
	}()

	// Run for cfg.Duration, firing cfg.BargeIns barge-in flushes evenly spaced.
	bargeIns := cfg.BargeIns
	if bargeIns < 0 {
		bargeIns = 0
	}
	interval := cfg.Duration / time.Duration(bargeIns+1)
	if interval < 15*time.Millisecond {
		interval = 15 * time.Millisecond
	}

	latencies := make([]time.Duration, 0, bargeIns)
	for i := 0; i < bargeIns; i++ {
		select {
		case <-runCtx.Done():
			break
		case <-time.After(interval):
		}
		lat := eng.BargeIn()
		latencies = append(latencies, lat)
	}
	// Let the loop settle for one final interval after the last barge-in.
	select {
	case <-runCtx.Done():
	case <-time.After(interval):
	}

	rep.Stats = eng.Stats()
	cancel()
	audioWG.Wait()
	_ = eng.Stop()
	loadWG.Wait()

	rep.CapturedSamples = capturedSamples.Load()
	rep.NonZeroCaptures = nonZeroCaptures.Load()
	rep.SyntheticLoadOps = loadOps.Load()
	rep.BargeInLatencies = latencies
	if len(latencies) > 0 {
		sorted := slices.Clone(latencies)
		slices.Sort(sorted)
		rep.BargeInMin = sorted[0]
		rep.BargeInP50 = sorted[len(sorted)/2]
		p95Idx := (len(sorted) * 95) / 100
		if p95Idx >= len(sorted) {
			p95Idx = len(sorted) - 1
		}
		rep.BargeInP95 = sorted[p95Idx]
		rep.BargeInMax = sorted[len(sorted)-1]
	}

	return rep, nil
}

func benchRingBuffer(frameSize, iters int) ringBenchResult {
	if iters <= 0 {
		iters = 100000
	}
	rb := duplexaudio.NewRingBuffer(frameSize * 8)
	src := make([]float32, frameSize)
	dst := make([]float32, frameSize)
	for i := range src {
		src[i] = float32(i) * 0.001
	}

	// Warmup.
	for i := 0; i < 1000; i++ {
		rb.Write(src)
		rb.Read(dst)
	}

	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	start := time.Now()
	for i := 0; i < iters; i++ {
		rb.Write(src)
		rb.Read(dst)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&m1)

	totalSamples := float64(iters) * float64(frameSize)
	secs := elapsed.Seconds()
	msamples := (totalSamples / 1e6) / secs
	gib := (totalSamples * 4 / (1 << 30)) / secs

	flushIters := iters
	fStart := time.Now()
	for i := 0; i < flushIters; i++ {
		rb.Write(src)
		rb.Flush()
		rb.Read(nil)
	}
	flushNs := float64(time.Since(fStart).Nanoseconds()) / float64(flushIters)

	return ringBenchResult{
		SamplesPerOp: frameSize,
		Iterations:   iters,
		Elapsed:      elapsed,
		MSamplesPerS: msamples,
		GiBPerS:      gib,
		FlushNsPerOp: flushNs,
		AllocsTotal:  m1.Mallocs - m0.Mallocs,
	}
}

func printReport(rep duplexReport, cfg runConfig) {
	fmt.Printf("=== Host Audio Probe ===\n")
	fmt.Printf("CoreAudio devices:      %d (defaultIn=%d defaultOut=%d)\n",
		len(rep.Host.Devices), rep.Host.DefaultInputID, rep.Host.DefaultOutputID)
	for _, d := range rep.Host.Devices {
		def := ""
		if d.IsDefaultInput {
			def += " [default-in]"
		}
		if d.IsDefaultOutput {
			def += " [default-out]"
		}
		fmt.Printf("  - id=%-3d %-32s rate=%6.0fHz in=%d out=%d%s\n",
			d.ID, d.Name, d.SampleRate, d.InputChannels, d.OutputChannels, def)
	}
	fmt.Printf("Mic TCC permission:     %s\n", rep.Host.MicPermission)
	fmt.Printf("VoiceProcessingIO AU:   %v\n", rep.Host.VoiceProcessingIOAvailable)
	fmt.Printf("AVAudioIONode VP API:   %v\n", rep.Host.AVAudioVoiceProcessingAvailable)
	fmt.Printf("CATapDescription API:   %v (active_taps=%d)\n", rep.Host.SystemTapAvailable, rep.Host.ActiveSystemTaps)
	fmt.Printf("x/workgroup available:  %v (max_parallel_threads=%d, device_wg=%v)\n",
		rep.Host.WorkgroupAvailable, rep.Host.MaxParallelThreads, rep.Host.DeviceWorkgroupAvailable)

	fmt.Printf("\n=== Lock-Free Float32 RingBuffer ===\n")
	fmt.Printf("Frame size:             %d samples x %d iters in %v\n",
		rep.Ring.SamplesPerOp, rep.Ring.Iterations, rep.Ring.Elapsed.Round(time.Microsecond))
	fmt.Printf("Write+Read throughput:  %.1f MSamples/s (%.2f GiB/s)\n",
		rep.Ring.MSamplesPerS, rep.Ring.GiBPerS)
	fmt.Printf("Write+Flush+Ack:        %.1f ns/op\n", rep.Ring.FlushNsPerOp)
	fmt.Printf("Heap allocs (Write+Rd): %d\n", rep.Ring.AllocsTotal)

	fmt.Printf("\n=== Full-Duplex Loopback + Barge-In Under CPU Load ===\n")
	fmt.Printf("Config:                 %d Hz mono float32, frame=%d (%.2f ms/slice), workgroup=%v, load_workers=%d\n",
		cfg.SampleRate, cfg.FrameSize, float64(cfg.FrameSize)*1000/float64(cfg.SampleRate), cfg.Workgroup, rep.LoadWorkers)
	fmt.Printf("Active mode:            %s (workgroup_active=%v)\n", rep.Stats.Mode, rep.Stats.WorkgroupActive)
	fmt.Printf("Render callbacks:       %d\n", rep.Stats.RenderCallbacks)
	fmt.Printf("Playback underruns:     %d (overruns=%d)\n", rep.Stats.PlaybackUnderruns, rep.Stats.PlaybackOverruns)
	fmt.Printf("Captured samples:       %d (non_zero_slices=%d)\n", rep.CapturedSamples, rep.NonZeroCaptures)
	fmt.Printf("Synthetic load ops:     %d\n", rep.SyntheticLoadOps)
	fmt.Printf("Barge-in events:        %d\n", len(rep.BargeInLatencies))
	if len(rep.BargeInLatencies) > 0 {
		fmt.Printf("Barge-in flush->silence: min=%v p50=%v p95=%v max=%v\n",
			rep.BargeInMin.Round(time.Microsecond),
			rep.BargeInP50.Round(time.Microsecond),
			rep.BargeInP95.Round(time.Microsecond),
			rep.BargeInMax.Round(time.Microsecond))
	}
}

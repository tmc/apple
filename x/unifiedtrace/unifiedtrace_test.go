//go:build darwin

package unifiedtrace_test

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"runtime"
	"runtime/trace"
	"strings"
	"testing"
	"time"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/unifiedtrace"
)

func TestIntervalOverlapNS(t *testing.T) {
	tests := []struct {
		name           string
		a0, a1, b0, b1 uint64
		want           uint64
	}{
		{"disjoint_before", 10, 20, 30, 40, 0},
		{"disjoint_after", 30, 40, 10, 20, 0},
		{"touching", 10, 20, 20, 30, 0},
		{"partial", 10, 25, 20, 40, 5},
		{"contained", 10, 50, 20, 30, 10},
		{"identical", 15, 35, 15, 35, 20},
		{"empty", 20, 20, 10, 30, 0},
		{"inverted", 30, 10, 15, 25, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := unifiedtrace.IntervalOverlapNS(tc.a0, tc.a1, tc.b0, tc.b1); got != tc.want {
				t.Errorf("IntervalOverlapNS(%d,%d,%d,%d) = %d, want %d",
					tc.a0, tc.a1, tc.b0, tc.b1, got, tc.want)
			}
		})
	}
}

func TestFitCalibration(t *testing.T) {
	if _, err := unifiedtrace.FitCalibration(nil); err == nil {
		t.Fatal("FitCalibration(nil) succeeded, want error")
	}
	if _, err := unifiedtrace.FitCalibration([]unifiedtrace.ClockSample{{CPUNS: 1, GPUNS: 1}}); err == nil {
		t.Fatal("FitCalibration(1 sample) succeeded, want error")
	}

	samples := []unifiedtrace.ClockSample{
		{CPUNS: 10_000_000, GPUNS: 2_000_000},
		{CPUNS: 11_000_100, GPUNS: 3_000_000}, // +100 ppm drift
		{CPUNS: 12_000_200, GPUNS: 4_000_000},
		{CPUNS: 13_000_300, GPUNS: 5_000_000},
	}
	cal, err := unifiedtrace.FitCalibration(samples)
	if err != nil {
		t.Fatalf("FitCalibration: %v", err)
	}
	if !cal.MonotonicCPU || !cal.MonotonicGPU {
		t.Errorf("expected monotonic clocks, got cpu=%t gpu=%t", cal.MonotonicCPU, cal.MonotonicGPU)
	}
	if math.Abs(cal.DriftPPM-100.0) > 1e-3 {
		t.Errorf("DriftPPM = %.6f, want 100.0", cal.DriftPPM)
	}
	if cal.MaxResidualNS > 1.0 {
		t.Errorf("MaxResidualNS = %.3f, want <= 1.0", cal.MaxResidualNS)
	}
	if got := cal.GPUToCPUNS(6_000_000); got != 14_000_400 {
		t.Errorf("GPUToCPUNS(6_000_000) = %d, want 14000400", got)
	}

	nonMono := []unifiedtrace.ClockSample{
		{CPUNS: 200, GPUNS: 100},
		{CPUNS: 150, GPUNS: 50},
	}
	cal2, err := unifiedtrace.FitCalibration(nonMono)
	if err != nil {
		t.Fatalf("FitCalibration(nonMono): %v", err)
	}
	if cal2.MonotonicCPU || cal2.MonotonicGPU {
		t.Errorf("expected non-monotonic detection, got cpu=%t gpu=%t", cal2.MonotonicCPU, cal2.MonotonicGPU)
	}
}

func TestParseGoTraceErrors(t *testing.T) {
	if _, err := unifiedtrace.ParseGoTrace([]byte("short")); err == nil {
		t.Error("expected error for short buffer")
	}
	if _, err := unifiedtrace.ParseGoTrace([]byte("not a go trace!!")); err == nil {
		t.Error("expected error for invalid header")
	}
}

func TestTimelineSummarizeAndChromeTrace(t *testing.T) {
	tl := &unifiedtrace.Timeline{
		DeviceName: "Test GPU",
		StartNS:    1_000,
		EndNS:      11_000,
		GoTrace: &unifiedtrace.GoTrace{
			STWPauses: []unifiedtrace.TraceInterval{
				{Kind: "stw", Name: "GC mark termination", StartNS: 3_500, EndNS: 4_500},
			},
			GCCycles: []unifiedtrace.TraceInterval{
				{Kind: "gc", Name: "GC#1", StartNS: 2_000, EndNS: 6_000},
			},
			LockWaits: []unifiedtrace.TraceInterval{
				{Kind: "lock-wait", Name: "sync", StartNS: 1_200, EndNS: 1_700},
			},
			UserRegions: []unifiedtrace.TraceInterval{
				{Kind: "region", Name: "step", StartNS: 1_000, EndNS: 5_000},
			},
			UserTasks: []unifiedtrace.TraceInterval{
				{Kind: "task", Name: "loop", StartNS: 1_000, EndNS: 10_000},
			},
		},
		Signposts: []unifiedtrace.SignpostEvent{
			{Name: "encode", StartNS: 2_000, EndNS: 2_800},
		},
		GPUEvents: []unifiedtrace.GPUEvent{
			{Name: "pass0", CommitNS: 2_800, GPUStartNS: 3_000, GPUEndNS: 5_000, KernelStartNS: 2_900, KernelEndNS: 3_100},
		},
	}

	sum := tl.Summarize()
	if sum.WallNS != 10_000 {
		t.Errorf("WallNS = %d, want 10000", sum.WallNS)
	}
	if sum.GPUQueueWaitNS != 200 {
		t.Errorf("GPUQueueWaitNS = %d, want 200", sum.GPUQueueWaitNS)
	}
	if sum.GPUExecNS != 2_000 {
		t.Errorf("GPUExecNS = %d, want 2000", sum.GPUExecNS)
	}
	if sum.STWPauseNS != 1_000 {
		t.Errorf("STWPauseNS = %d, want 1000", sum.STWPauseNS)
	}
	if sum.STWOverlapGPUNS != 1_000 {
		t.Errorf("STWOverlapGPUNS = %d, want 1000", sum.STWOverlapGPUNS)
	}
	if got := tl.GCOverlapNS(3_000, 5_000); got != 2_000 {
		t.Errorf("GCOverlapNS = %d, want 2000", got)
	}

	var buf bytes.Buffer
	if err := tl.WriteChromeTrace(&buf); err != nil {
		t.Fatalf("WriteChromeTrace: %v", err)
	}
	var parsed unifiedtrace.ChromeTrace
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	var sawGo, sawSP, sawGPU bool
	for _, ev := range parsed.TraceEvents {
		if ev.TS < 0 {
			t.Errorf("negative TS for %q: %v", ev.Name, ev.TS)
		}
		if strings.Contains(ev.Cat, "go-trace") {
			sawGo = true
		}
		if strings.Contains(ev.Cat, "signpost") {
			sawSP = true
		}
		if strings.Contains(ev.Cat, "metal-gpu") {
			sawGPU = true
		}
	}
	if !sawGo || !sawSP || !sawGPU {
		t.Errorf("missing categories: go=%t signpost=%t gpu=%t", sawGo, sawSP, sawGPU)
	}
}

func TestMachClockMonotonicity(t *testing.T) {
	clk, err := unifiedtrace.NewMachClock()
	if err != nil {
		t.Fatalf("NewMachClock: %v", err)
	}
	numer, denom := clk.Timebase()
	if numer == 0 || denom == 0 {
		t.Fatalf("invalid timebase: %d/%d", numer, denom)
	}
	prevAbs := clk.AbsoluteNowNS()
	prevCont := clk.ContinuousNowNS()
	for i := range 32 {
		curAbs := clk.AbsoluteNowNS()
		curCont := clk.ContinuousNowNS()
		if curAbs < prevAbs {
			t.Fatalf("mach_absolute_time went backwards at iter %d: %d < %d", i, curAbs, prevAbs)
		}
		if curCont < prevCont {
			t.Fatalf("mach_continuous_time went backwards at iter %d: %d < %d", i, curCont, prevCont)
		}
		prevAbs, prevCont = curAbs, curCont
	}
}

func TestCalibratorLive(t *testing.T) {
	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		t.Skip("no Metal device")
	}
	cal, err := unifiedtrace.NewCalibrator(device)
	if err != nil {
		t.Fatalf("NewCalibrator: %v", err)
	}
	cal.SampleN(8, time.Millisecond)
	fit, err := cal.Fit()
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	if !fit.MonotonicCPU || !fit.MonotonicGPU {
		t.Errorf("non-monotonic clock samples: cpu=%t gpu=%t", fit.MonotonicCPU, fit.MonotonicGPU)
	}
	if fit.Slope <= 0.5 || fit.Slope >= 2.0 {
		t.Errorf("unexpected CPU/GPU clock slope: %v", fit.Slope)
	}
	t.Logf("device=%s slope=%.9f drift=%+.2f ppm max_res=%.1f ns rms_res=%.1f ns",
		device.Name(), fit.Slope, fit.DriftPPM, fit.MaxResidualNS, fit.RMSResidualNS)
}

func TestRecorderLive(t *testing.T) {
	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		t.Skip("no Metal device")
	}
	queue := device.NewCommandQueue()
	if queue.GetID() == 0 {
		t.Fatal("failed to create Metal command queue")
	}

	rec, err := unifiedtrace.NewRecorder(device, nil)
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}
	if _, err := rec.Stop(); err == nil {
		t.Fatal("Stop before Start succeeded, want error")
	}
	if err := rec.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := rec.Start(); err == nil {
		t.Fatal("second Start succeeded, want error")
	}

	ctx, task := trace.NewTask(context.Background(), "recorder-test")
	span := rec.BeginSignpost("test_step", map[string]any{"step": 0})
	trace.WithRegion(ctx, "gpu-submit", func() {
		cb := queue.CommandBuffer()
		commitNS := rec.Clock().AbsoluteNowNS()
		cb.Commit()
		runtime.GC()
		cb.WaitUntilCompleted()
		rec.RecordCommandBuffer("empty_cb", commitNS, cb, map[string]any{"step": 0})
	})
	span.End()
	task.End()

	tl, err := rec.Stop()
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := rec.Stop(); err == nil {
		t.Fatal("second Stop succeeded, want error")
	}
	if tl.GoTrace == nil || len(tl.GoTrace.Anchors) == 0 {
		t.Fatalf("missing GoTrace anchors")
	}
	if len(tl.GoTrace.UserRegions) == 0 || len(tl.GoTrace.STWPauses) == 0 {
		t.Errorf("expected regions and STW pauses, got regions=%d stw=%d",
			len(tl.GoTrace.UserRegions), len(tl.GoTrace.STWPauses))
	}
	if len(tl.Signposts) != 1 {
		t.Errorf("Signposts = %d, want 1", len(tl.Signposts))
	}
	if len(tl.GPUEvents) != 1 {
		t.Errorf("GPUEvents = %d, want 1", len(tl.GPUEvents))
	}
	if !tl.Calibration.MonotonicCPU || !tl.Calibration.MonotonicGPU {
		t.Errorf("calibration not monotonic: cpu=%t gpu=%t", tl.Calibration.MonotonicCPU, tl.Calibration.MonotonicGPU)
	}

	var buf bytes.Buffer
	if err := tl.WriteChromeTrace(&buf); err != nil {
		t.Fatalf("WriteChromeTrace: %v", err)
	}
	var ct unifiedtrace.ChromeTrace
	if err := json.Unmarshal(buf.Bytes(), &ct); err != nil {
		t.Fatalf("unmarshal chrome trace: %v", err)
	}
	if len(ct.TraceEvents) == 0 {
		t.Fatal("chrome trace has 0 events")
	}
}

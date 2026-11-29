//go:build darwin

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/unifiedtrace"
)

func TestUnifiedTraceLive(t *testing.T) {
	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		t.Skip("no Metal device")
	}

	cfg := Config{
		Steps:    8,
		Elements: 1 << 19, // 512K float32
		Iters:    48,
	}
	res, err := RunDecodeWorkload(cfg)
	if err != nil {
		t.Fatalf("RunDecodeWorkload: %v", err)
	}

	tl := res.Timeline
	if len(res.Steps) != cfg.Steps {
		t.Fatalf("got %d steps, want %d", len(res.Steps), cfg.Steps)
	}
	for _, st := range res.Steps {
		if st.GPU.GPUStartNS == 0 || st.GPU.GPUEndNS == 0 {
			t.Errorf("step %d: zero GPU timestamp (start=%d end=%d)", st.Step, st.GPU.GPUStartNS, st.GPU.GPUEndNS)
		}
		if st.GPU.GPUEndNS <= st.GPU.GPUStartNS {
			t.Errorf("step %d: GPUEndNS (%d) <= GPUStartNS (%d)", st.Step, st.GPU.GPUEndNS, st.GPU.GPUStartNS)
		}
	}

	if !tl.Calibration.MonotonicCPU || !tl.Calibration.MonotonicGPU {
		t.Errorf("calibration not monotonic: cpu=%t gpu=%t", tl.Calibration.MonotonicCPU, tl.Calibration.MonotonicGPU)
	}
	if len(tl.Signposts) == 0 {
		t.Errorf("expected x/signpost intervals, got 0")
	}
	if tl.GoTrace == nil {
		t.Fatalf("GoTrace is nil")
	}
	if len(tl.GoTrace.Anchors) == 0 {
		t.Errorf("expected EvClockSnapshot anchor in Go runtime/trace, got 0")
	}
	if len(tl.GoTrace.UserRegions) == 0 {
		t.Errorf("expected user regions in Go runtime/trace, got 0")
	}
	if len(tl.GoTrace.STWPauses) == 0 {
		t.Errorf("expected at least one STW GC pause in Go runtime/trace, got 0")
	}

	// Verify Chrome Trace Event JSON round-trip.
	outPath := filepath.Join(t.TempDir(), "unified-trace.json")
	f, err := os.Create(outPath)
	if err != nil {
		t.Fatalf("create trace json: %v", err)
	}
	if err := tl.WriteChromeTrace(f); err != nil {
		f.Close()
		t.Fatalf("WriteChromeTrace: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close trace json: %v", err)
	}

	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read trace json: %v", err)
	}
	var parsed unifiedtrace.ChromeTrace
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal trace json: %v", err)
	}
	if len(parsed.TraceEvents) == 0 {
		t.Fatalf("parsed Chrome trace has 0 events")
	}

	var sawGoTrace, sawSignpost, sawMetal bool
	for _, ev := range parsed.TraceEvents {
		if ev.TS < 0 {
			t.Errorf("negative timestamp in Chrome trace event %q: %v", ev.Name, ev.TS)
		}
		if strings.Contains(ev.Cat, "go-trace") {
			sawGoTrace = true
		}
		if strings.Contains(ev.Cat, "signpost") {
			sawSignpost = true
		}
		if strings.Contains(ev.Cat, "metal-gpu") {
			sawMetal = true
		}
	}
	if !sawGoTrace || !sawSignpost || !sawMetal {
		t.Errorf("missing correlated categories in Chrome trace: go-trace=%t signpost=%t metal-gpu=%t",
			sawGoTrace, sawSignpost, sawMetal)
	}

	sum := Summarize(res)
	t.Logf("steps=%d wall=%s gpu_exec=%s stw_pauses=%d (%s) lock_waits=%d regions=%d signposts=%d chrome_events=%d",
		len(res.Steps), fmtNS(sum.Global.WallNS), fmtNS(sum.Global.GPUExecNS),
		sum.Global.STWCount, fmtNS(sum.Global.STWPauseNS), sum.Global.LockWaitCount,
		sum.Global.UserRegionCount, sum.Global.SignpostCount, len(parsed.TraceEvents))
}

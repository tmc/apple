//go:build darwin

package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/tmc/apple/metal"
)

func TestAnomalyGateCooldown(t *testing.T) {
	gate := newAnomalyGate(20*time.Millisecond, 500*time.Millisecond)
	t0 := time.Now()

	if trig, deb := gate.check(t0, 10*time.Millisecond); trig || deb {
		t.Fatalf("below threshold: trig=%t deb=%t, want false, false", trig, deb)
	}
	if trig, deb := gate.check(t0.Add(10*time.Millisecond), 30*time.Millisecond); !trig || deb {
		t.Fatalf("first spike: trig=%t deb=%t, want true, false", trig, deb)
	}
	if trig, deb := gate.check(t0.Add(100*time.Millisecond), 40*time.Millisecond); trig || !deb {
		t.Fatalf("within cooldown: trig=%t deb=%t, want false, true", trig, deb)
	}
	if trig, deb := gate.check(t0.Add(600*time.Millisecond), 35*time.Millisecond); !trig || deb {
		t.Fatalf("after cooldown: trig=%t deb=%t, want true, false", trig, deb)
	}
}

func TestFlightTraceLiveBundle(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}

	cfg := DefaultConfig()
	cfg.OutDir = t.TempDir()
	cfg.Steps = 12
	cfg.SpikeStep = 7
	cfg.Cooldown = time.Minute // Only the first crossing should capture a snapshot.
	cfg.Threshold = 20 * time.Millisecond
	cfg.SpikeLockHold = 25 * time.Millisecond
	cfg.SpikeAllocMB = 12
	cfg.StepInterval = 20 * time.Millisecond

	res, err := Run(cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if res.TriggerCount != 1 {
		t.Errorf("TriggerCount = %d, want 1", res.TriggerCount)
	}
	// A real scheduling stall can trigger a snapshot before the injected
	// spike. In that case the gate must debounce the spike during cooldown.
	if len(res.Steps) != cfg.Steps {
		t.Fatalf("got %d steps, want %d", len(res.Steps), cfg.Steps)
	}
	first := -1
	for i, step := range res.Steps {
		if step.Duration > cfg.Threshold {
			first = i
			break
		}
	}
	if first < 0 || res.TriggerStep != first || !res.Steps[first].Triggered {
		t.Errorf("TriggerStep = %d, first threshold crossing = %d", res.TriggerStep, first)
	}
	spike := res.Steps[cfg.SpikeStep]
	if !spike.Spiked || spike.Duration <= cfg.Threshold || (!spike.Triggered && !spike.Debounced) {
		t.Errorf("injected spike was not detected: %+v", spike)
	}
	if res.TriggerDuration <= cfg.Threshold {
		t.Errorf("TriggerDuration = %v, want > %v", res.TriggerDuration, cfg.Threshold)
	}
	if res.Timeline == nil || res.Timeline.GoTrace == nil {
		t.Fatal("Timeline or GoTrace is nil")
	}
	if len(res.Timeline.RawGoTrace) == 0 {
		t.Error("RawGoTrace is empty")
	}
	if res.Summary.STWCount == 0 {
		t.Error("expected at least one Go STW GC pause in snapshot")
	}
	if res.Summary.SignpostCount == 0 {
		t.Error("expected at least one x/signpost interval in snapshot")
	}
	if res.Summary.CounterCount == 0 {
		t.Error("expected at least one 5 Hz counter sample in snapshot")
	}
	if res.Summary.MarkerCount == 0 {
		t.Error("expected at least one marker in snapshot")
	}
	if res.Summary.GPUEventCount == 0 {
		t.Error("expected at least one Metal GPU command buffer event in snapshot")
	}
	if res.Verification.MetalSpans == 0 {
		t.Errorf("expected metal.dispatch spans in timeline.json.gz, got 0 (backend=%s)", res.CounterBackend)
	}
	if res.Verification.CounterEvents == 0 || res.Verification.InstantEvents == 0 || res.Verification.SpanEvents == 0 {
		t.Errorf("missing Chrome Trace phases: C=%d i=%d X=%d",
			res.Verification.CounterEvents, res.Verification.InstantEvents, res.Verification.SpanEvents)
	}

	var buf bytes.Buffer
	PrintSummary(&buf, res)
	out := buf.String()
	for _, want := range []string{"FlightRecorder Anomaly Post-Mortem Summary", "timeline.json.gz", "heap.pb.gz", "goroutine.pb.gz"} {
		if !strings.Contains(out, want) {
			t.Errorf("PrintSummary missing %q:\n%s", want, out)
		}
	}

	t.Logf("\n%s", out)
}

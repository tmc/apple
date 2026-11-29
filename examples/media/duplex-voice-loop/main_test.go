//go:build darwin

package main

import (
	"context"
	"testing"
	"time"
)

func TestDuplexVoiceLoop(t *testing.T) {
	cfg := runConfig{
		SampleRate:  24000,
		FrameSize:   128,
		Duration:    300 * time.Millisecond,
		BargeIns:    5,
		LoadWorkers: 4,
		Workgroup:   true,
		RingIters:   50000,
	}

	rep, err := run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if !rep.Host.VoiceProcessingIOAvailable {
		t.Error("expected VoiceProcessingIO AudioUnit to be available")
	}
	if !rep.Host.WorkgroupAvailable {
		t.Error("expected x/workgroup to be available")
	}
	if rep.Ring.AllocsTotal != 0 {
		t.Errorf("ring Write+Read allocs = %d, want 0", rep.Ring.AllocsTotal)
	}
	if rep.Ring.MSamplesPerS <= 0 {
		t.Errorf("ring throughput = %.1f MSamples/s, want > 0", rep.Ring.MSamplesPerS)
	}
	if rep.Stats.RenderCallbacks == 0 {
		t.Error("expected RenderCallbacks > 0")
	}
	if rep.CapturedSamples == 0 || rep.NonZeroCaptures == 0 {
		t.Errorf("expected non-zero loopback capture, got samples=%d nonZero=%d",
			rep.CapturedSamples, rep.NonZeroCaptures)
	}
	if len(rep.BargeInLatencies) != cfg.BargeIns {
		t.Errorf("barge-in count = %d, want %d", len(rep.BargeInLatencies), cfg.BargeIns)
	}
	if rep.BargeInP50 > 50*time.Millisecond {
		t.Errorf("barge-in p50 latency = %v, want <= 50ms", rep.BargeInP50)
	}
	if rep.BargeInMax > 250*time.Millisecond {
		t.Errorf("barge-in max latency = %v, want <= 250ms", rep.BargeInMax)
	}
	if rep.SyntheticLoadOps == 0 {
		t.Error("expected SyntheticLoadOps > 0")
	}

	t.Logf("throughput=%.1f MSamples/s (%.2f GiB/s) flush=%.1fns callbacks=%d underruns=%d bargeIn(p50=%v max=%v)",
		rep.Ring.MSamplesPerS, rep.Ring.GiBPerS, rep.Ring.FlushNsPerOp,
		rep.Stats.RenderCallbacks, rep.Stats.PlaybackUnderruns,
		rep.BargeInP50.Round(time.Microsecond), rep.BargeInMax.Round(time.Microsecond))
}

//go:build darwin

package main

import (
	"math"
	"testing"

	"github.com/tmc/apple/metal"
)

func TestDispatchProfiler(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}

	rep, err := runProfile(config{
		threads: 2048,
		work:    64,
		iters:   3,
		warmup:  1,
	})
	if err != nil {
		t.Fatalf("runProfile: %v", err)
	}

	if len(rep.m3PerDispatchMedianUS) != numDispatches {
		t.Fatalf("len(m3PerDispatchMedianUS) = %d, want %d", len(rep.m3PerDispatchMedianUS), numDispatches)
	}
	if rep.m3SerializedSpanUS <= 0 || rep.m3ConcurrentSpanUS <= 0 {
		t.Fatalf("expected positive GPU spans: serial=%.2fµs concurrent=%.2fµs",
			rep.m3SerializedSpanUS, rep.m3ConcurrentSpanUS)
	}
	if math.IsNaN(rep.m3SerializedCmdBufDeltaUS) || math.IsInf(rep.m3SerializedCmdBufDeltaUS, 0) {
		t.Fatalf("invalid cmdbuf delta: %v", rep.m3SerializedCmdBufDeltaUS)
	}
	t.Logf("M3 serial=%.2fµs concurrent=%.2fµs speedup=%.2fx delta=%+.2fµs overhead=%+.3fµs/sample",
		rep.m3SingleSerialSpanUS, rep.m3ConcurrentSpanUS, rep.m3OverlapSpeedup,
		rep.m3ConcurrentDeltaUS, rep.m3OverheadPerSampleUS)

	if rep.hasMetal4 {
		if len(rep.m4PerDispatchMedianUS) != numDispatches {
			t.Fatalf("len(m4PerDispatchMedianUS) = %d, want %d", len(rep.m4PerDispatchMedianUS), numDispatches)
		}
		if rep.m4SerializedSpanUS <= 0 || rep.m4ConcurrentSpanUS <= 0 {
			t.Fatalf("expected positive Metal 4 spans: serial=%.2fµs concurrent=%.2fµs",
				rep.m4SerializedSpanUS, rep.m4ConcurrentSpanUS)
		}
		t.Logf("M4 serial=%.2fµs concurrent=%.2fµs speedup=%.2fx overhead=%+.3fµs/sample",
			rep.m4SerializedSpanUS, rep.m4ConcurrentSpanUS, rep.m4OverlapSpeedup, rep.m4OverheadPerSampleUS)
	}
}

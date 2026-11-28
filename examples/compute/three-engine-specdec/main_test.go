//go:build darwin

package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
	"github.com/tmc/apple/x/unifiedtrace"
)

func TestSpecDecAcceptanceMechanics(t *testing.T) {
	tests := []struct {
		name   string
		draft  []uint32
		target []uint32
		want   int
	}{
		{
			name:   "all accepted",
			draft:  []uint32{7, 12, 3, 99},
			target: []uint32{7, 12, 3, 99},
			want:   4,
		},
		{
			name:   "partial prefix match",
			draft:  []uint32{7, 12, 3, 99},
			target: []uint32{7, 12, 5, 99},
			want:   2,
		},
		{
			name:   "first token mismatch",
			draft:  []uint32{1, 2, 3, 4},
			target: []uint32{9, 2, 3, 4},
			want:   0,
		},
		{
			name:   "empty",
			draft:  nil,
			target: nil,
			want:   0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := countAcceptedPrefix(tc.draft, tc.target); got != tc.want {
				t.Fatalf("countAcceptedPrefix(%v, %v) = %d, want %d", tc.draft, tc.target, got, tc.want)
			}
		})
	}
}

func TestThreeEngineSpecDecParityAndTrace(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	if !metal4.Probe(dev).Ready() {
		t.Skip("Metal 4 not supported on this host")
	}

	cfg := DefaultConfig()
	cfg.Steps = 8
	cfg.Warmup = 2

	rep, err := RunThreeEngineSpecDec(cfg)
	if err != nil {
		t.Fatalf("RunThreeEngineSpecDec: %v", err)
	}

	if !rep.ZeroCopyVerified {
		t.Fatal("expected zero-copy IOSurface aliasing to be verified")
	}
	if rep.BNNSAllocsPerStep > 0 {
		t.Fatalf("BNNSAllocsPerStep = %.2f, want 0", rep.BNNSAllocsPerStep)
	}
	if rep.AllocatorBytesAfter != rep.AllocatorBytesBefore {
		t.Fatalf("MTL4CommandAllocator grew across rounds: before=%d after=%d",
			rep.AllocatorBytesBefore, rep.AllocatorBytesAfter)
	}

	if rep.Parity.AMXDraftMaxErr > 1e-4 {
		t.Fatalf("AMX draft max abs err = %.3e, want <= 1e-4", rep.Parity.AMXDraftMaxErr)
	}
	aneTol := 2e-2
	if rep.Parity.ANEElemSize == 4 {
		aneTol = 1e-4
	}
	if rep.Parity.ANEFFNMaxErr > aneTol {
		t.Fatalf("ANE FFN max abs err = %.3e, want <= %.1e (fp%d)",
			rep.Parity.ANEFFNMaxErr, aneTol, rep.Parity.ANEElemSize*8)
	}
	if rep.Parity.Metal4VerifiedMaxErr > 1e-4 {
		t.Fatalf("Metal 4 RMSNorm max abs err = %.3e, want <= 1e-4", rep.Parity.Metal4VerifiedMaxErr)
	}
	if rep.Parity.Metal4TargetLogitMaxErr > 1e-4 {
		t.Fatalf("Metal 4 target logits max abs err = %.3e, want <= 1e-4", rep.Parity.Metal4TargetLogitMaxErr)
	}
	if rep.Parity.DraftTokenMatches != rep.Parity.TotalCheckedTokens {
		t.Fatalf("draft token parity = %d/%d, want exact match",
			rep.Parity.DraftTokenMatches, rep.Parity.TotalCheckedTokens)
	}
	if rep.Parity.TargetTokenMatches != rep.Parity.TotalCheckedTokens {
		t.Fatalf("target token parity = %d/%d, want exact match",
			rep.Parity.TargetTokenMatches, rep.Parity.TotalCheckedTokens)
	}
	if !rep.Parity.ExactAcceptanceMatch {
		t.Fatal("speculative acceptance mismatch vs CPU reference")
	}

	if rep.Timeline == nil {
		t.Fatal("expected non-nil unifiedtrace.Timeline")
	}
	tlSum := rep.Timeline.Summarize()
	if tlSum.SignpostCount < cfg.Steps*4 {
		t.Fatalf("signpost count = %d, want >= %d", tlSum.SignpostCount, cfg.Steps*4)
	}
	if tlSum.GPUEventCount != cfg.Steps*2 {
		t.Fatalf("GPU event count = %d, want %d", tlSum.GPUEventCount, cfg.Steps*2)
	}

	var buf bytes.Buffer
	if err := rep.Timeline.WriteChromeTrace(&buf); err != nil {
		t.Fatalf("WriteChromeTrace: %v", err)
	}
	var ct unifiedtrace.ChromeTrace
	if err := json.Unmarshal(buf.Bytes(), &ct); err != nil {
		t.Fatalf("unmarshal ChromeTrace JSON: %v", err)
	}
	if len(ct.TraceEvents) == 0 {
		t.Fatal("ChromeTrace JSON contained zero events")
	}

	if rep.Overlap.GPUOverlapFractionMetal < 0 || rep.Overlap.GPUOverlapFractionMetal > 1.0001 {
		t.Fatalf("GPUOverlapFractionMetal = %.4f, want in [0, 1]", rep.Overlap.GPUOverlapFractionMetal)
	}
	if rep.Overlap.WallOverlapFractionANE < 0 || rep.Overlap.WallOverlapFractionANE > 1.0001 {
		t.Fatalf("WallOverlapFractionANE = %.4f, want in [0, 1]", rep.Overlap.WallOverlapFractionANE)
	}

	t.Logf("AMX p50=%.2fµs/tok | ANE p50=%.2fµs | M4 draft p50=%.2fµs | M4 verify p50=%.2fµs | gpu_overlap=%.1fµs (%.1f%%) | wall_overlap=%.1fµs (%.1f%%) | accept=%.1f%% | chrome_events=%d",
		rep.AMXDraftPerToken.P50US, rep.ANEEval.P50US,
		rep.Metal4DraftGPU.P50US, rep.Metal4VerifyGPU.P50US,
		float64(rep.Overlap.TotalGPUOverlapNS)/1e3, rep.Overlap.GPUOverlapFractionMetal*100,
		float64(rep.Overlap.TotalWallOverlapNS)/1e3, rep.Overlap.WallOverlapFractionANE*100,
		rep.AcceptanceRate*100, len(ct.TraceEvents))
}

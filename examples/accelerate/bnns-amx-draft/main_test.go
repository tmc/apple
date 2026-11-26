//go:build darwin

package main

import "testing"

func TestDraftBlockParityAndZeroAllocs(t *testing.T) {
	rep, err := runBenchmark(128, 512, 10, 100, true)
	if err != nil {
		t.Fatalf("runBenchmark: %v", err)
	}
	t.Logf("BNNSGraph p50=%.2fµs p95=%.2fµs p99=%.2fµs allocs=%.2f maxErr=%.3e",
		rep.BNNSLatency.P50US, rep.BNNSLatency.P95US, rep.BNNSLatency.P99US,
		rep.BNNSAllocsPerStep, rep.BNNSMaxAbsErr)
	t.Logf("Metal     p50=%.2fµs p95=%.2fµs p99=%.2fµs maxErr=%.3e parity=%.3e",
		rep.MetalLatency.P50US, rep.MetalLatency.P95US, rep.MetalLatency.P99US,
		rep.MetalMaxAbsErr, rep.ParityMaxDiff)

	if rep.BNNSAllocsPerStep != 0 {
		t.Fatalf("BNNSAllocsPerStep = %.2f, want 0", rep.BNNSAllocsPerStep)
	}
	if rep.BNNSMaxAbsErr > 1e-4 {
		t.Fatalf("BNNSMaxAbsErr = %v, want <= 1e-4", rep.BNNSMaxAbsErr)
	}
	if rep.MetalMaxAbsErr > 1e-4 {
		t.Fatalf("MetalMaxAbsErr = %v, want <= 1e-4", rep.MetalMaxAbsErr)
	}
	if rep.ParityMaxDiff > 1e-4 {
		t.Fatalf("ParityMaxDiff = %v, want <= 1e-4", rep.ParityMaxDiff)
	}
}

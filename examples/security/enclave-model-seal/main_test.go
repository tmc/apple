//go:build darwin

package main

import "testing"

func TestRunDemo(t *testing.T) {
	rep, err := runDemo(config{
		chunkBytes: 1 << 20, // 1 MiB for fast unit test
		sealIters:  2,
		signIters:  10,
		modelID:    "llama-3.3-70b-q4",
		tenantID:   "test-tenant",
	})
	if err != nil {
		t.Fatalf("runDemo: %v", err)
	}
	if !rep.TamperCTRejected {
		t.Error("expected mutated ciphertext to be rejected")
	}
	if !rep.TamperAADReject {
		t.Error("expected mutated AAD to be rejected")
	}
	if rep.ChunkBytes != 1<<20 {
		t.Errorf("ChunkBytes = %d, want %d", rep.ChunkBytes, 1<<20)
	}
	if rep.EnvelopeOverhead <= 0 {
		t.Errorf("EnvelopeOverhead = %d, want > 0", rep.EnvelopeOverhead)
	}
	if rep.SealGiBPerSec <= 0 || rep.OpenGiBPerSec <= 0 {
		t.Errorf("expected positive throughput, got seal=%.3f open=%.3f", rep.SealGiBPerSec, rep.OpenGiBPerSec)
	}
	if rep.SignLatencyUs <= 0 || rep.VerifyLatencyUs <= 0 {
		t.Errorf("expected positive latencies, got sign=%.1f verify=%.1f", rep.SignLatencyUs, rep.VerifyLatencyUs)
	}
	t.Logf("hardware=%t seal=%.2f GiB/s open=%.2f GiB/s sign=%.1f us verify=%.1f us",
		rep.HardwareBacked, rep.SealGiBPerSec, rep.OpenGiBPerSec, rep.SignLatencyUs, rep.VerifyLatencyUs)
}

//go:build darwin

package main

import (
	"context"
	"testing"
)

func TestFastWeightLoaderParity(t *testing.T) {
	report, err := runBenchmark(context.Background(), runConfig{
		SizeMiB: 4,
		Tensors: 8,
		Iters:   2,
		Warmup:  1,
	})
	if err != nil {
		t.Fatalf("runBenchmark: %v", err)
	}
	if !report.ExactParity {
		t.Fatalf("byte/CRC32 parity failed: want=0x%08x single=0x%08x batch=0x%08x readfile=0x%08x mmap=0x%08x",
			report.WantCRC32, report.SingleCRC32, report.BatchCRC32, report.ReadFileCRC32, report.MmapCRC32)
	}
	if report.DotRelErr > 1e-4 {
		t.Fatalf("GPU compute sum-of-squares mismatch: gpu=%.6f cpu=%.6f rel_err=%.3e",
			report.GPUDot, report.CPUDot, report.DotRelErr)
	}
	if len(report.Stats) != 4 {
		t.Fatalf("got %d benchmark rows, want 4", len(report.Stats))
	}
	for _, s := range report.Stats {
		if s.Median <= 0 || s.MedianGiBS <= 0 {
			t.Fatalf("invalid benchmark stat %+v", s)
		}
		t.Logf("%-26s median=%v (%.2f GiB/s)", s.Name, s.Median, s.MedianGiBS)
	}
}

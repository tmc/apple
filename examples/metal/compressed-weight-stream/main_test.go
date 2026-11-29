//go:build darwin

package main

import (
	"context"
	"testing"
)

func TestCompressedWeightStreamParity(t *testing.T) {
	report, err := runBenchmark(context.Background(), runConfig{
		SizeMiB: 4,
		Iters:   2,
		Warmup:  1,
	})
	if err != nil {
		t.Fatalf("runBenchmark: %v", err)
	}
	if !report.AllExact {
		for _, r := range report.Results {
			if !r.Exact {
				t.Errorf("%s parity failed: got crc32=0x%08x, want 0x%08x", r.Name, r.CRC32, report.WantCRC32)
			}
		}
		t.FailNow()
	}
	if len(report.Results) != 5 {
		t.Fatalf("got %d results, want 5", len(report.Results))
	}
	for _, r := range report.Results {
		if r.Median <= 0 || r.MedianGiBS <= 0 {
			t.Fatalf("invalid benchmark result: %+v", r)
		}
		if r.Name != "metalio (uncompressed)" && r.Ratio <= 1.0 {
			t.Errorf("%s ratio=%.2fx, want > 1.0x for synthetic FP16 weights", r.Name, r.Ratio)
		}
		t.Logf("%-30s disk=%.2f MiB ratio=%.2fx median=%v (%.2f GiB/s) crc=0x%08x",
			r.Name, float64(r.DiskBytes)/float64(1<<20), r.Ratio, r.Median, r.MedianGiBS, r.CRC32)
	}
}

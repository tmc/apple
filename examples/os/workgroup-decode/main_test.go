//go:build darwin

package main

import (
	"context"
	"testing"
	"time"

	"github.com/tmc/apple/x/workgroup"
)

func TestPercentile(t *testing.T) {
	sorted := make([]time.Duration, 100)
	for i := range sorted {
		sorted[i] = time.Duration(i+1) * time.Microsecond
	}
	tests := []struct {
		p    int
		want time.Duration
	}{
		{0, 1 * time.Microsecond},
		{50, 50 * time.Microsecond},
		{95, 95 * time.Microsecond},
		{99, 99 * time.Microsecond},
		{100, 100 * time.Microsecond},
	}
	for _, tt := range tests {
		if got := percentile(sorted, tt.p); got != tt.want {
			t.Errorf("percentile(%d) = %v, want %v", tt.p, got, tt.want)
		}
	}
	if got := percentile(nil, 50); got != 0 {
		t.Errorf("percentile(nil, 50) = %v, want 0", got)
	}
}

func TestRunBenchmark(t *testing.T) {
	pcore, ecore, err := runBenchmark(context.Background(), config{
		steps:     20,
		work:      4096,
		bgWorkers: 2,
	})
	if err != nil {
		t.Fatalf("runBenchmark() failed: %v", err)
	}

	if pcore.ReportedQoS != workgroup.UserInteractive {
		t.Errorf("pcore.ReportedQoS = %s, want UserInteractive", pcore.ReportedQoS)
	}
	if !pcore.InWorkgroup {
		t.Error("pcore.InWorkgroup = false, want true")
	}
	if pcore.MaxParallelThreads <= 0 {
		t.Errorf("pcore.MaxParallelThreads = %d, want > 0", pcore.MaxParallelThreads)
	}

	if ecore.ReportedQoS != ecore.RequestedQoS {
		t.Errorf("ecore.ReportedQoS = %s, want %s", ecore.ReportedQoS, ecore.RequestedQoS)
	}
	if ecore.InWorkgroup {
		t.Error("ecore.InWorkgroup = true, want false")
	}

	for _, r := range []modeResult{pcore, ecore} {
		if r.P50 <= 0 {
			t.Errorf("%s: P50 = %v, want > 0", r.Name, r.P50)
		}
		if r.P95 < r.P50 {
			t.Errorf("%s: P95 (%v) < P50 (%v)", r.Name, r.P95, r.P50)
		}
		if r.P99 < r.P95 {
			t.Errorf("%s: P99 (%v) < P95 (%v)", r.Name, r.P99, r.P95)
		}
		if r.Throughput <= 0 {
			t.Errorf("%s: Throughput = %v, want > 0", r.Name, r.Throughput)
		}
	}
}

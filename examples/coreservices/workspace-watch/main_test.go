//go:build darwin

package main

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	vals := []time.Duration{
		50 * time.Millisecond,
		10 * time.Millisecond,
		30 * time.Millisecond,
		20 * time.Millisecond,
		40 * time.Millisecond,
	}
	if got := percentile(vals, 0.50); got != 30*time.Millisecond {
		t.Fatalf("p50 = %v, want 30ms", got)
	}
	if got := percentile(vals, 0.95); got != 50*time.Millisecond {
		t.Fatalf("p95 = %v, want 50ms", got)
	}
}

func TestSplitCSV(t *testing.T) {
	got := splitCSV(" build/ , node_modules/ , *.tmp ")
	if len(got) != 3 || got[0] != "build/" || got[1] != "node_modules/" || got[2] != "*.tmp" {
		t.Fatalf("splitCSV = %q", got)
	}
}

func TestRunDemo(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var buf bytes.Buffer
	rep, err := runDemo(ctx, demoConfig{
		latency:  15 * time.Millisecond,
		debounce: 150 * time.Millisecond,
		samples:  5,
		ignore:   []string{"build/", "node_modules/", "*.tmp"},
	}, &buf)
	if err != nil {
		t.Fatalf("runDemo failed: %v\noutput:\n%s", err, buf.String())
	}
	if rep.ignoredLeaked != 0 {
		t.Fatalf("ignoredLeaked = %d, want 0", rep.ignoredLeaked)
	}
	if rep.trackedEvents == 0 {
		t.Fatalf("trackedEvents = 0, want >0")
	}
	if rep.coalescedDelivered == 0 || rep.coalescedDelivered > 3 {
		t.Fatalf("coalescedDelivered = %d, want 1..3", rep.coalescedDelivered)
	}
	if len(rep.latencies) != 5 {
		t.Fatalf("len(latencies) = %d, want 5", len(rep.latencies))
	}
	if rep.p50 <= 0 || rep.p95 < rep.p50 {
		t.Fatalf("invalid latency stats: p50=%v p95=%v", rep.p50, rep.p95)
	}
}

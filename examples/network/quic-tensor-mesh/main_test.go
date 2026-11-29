//go:build darwin

package main

import (
	"context"
	"testing"
	"time"
)

func TestRunMesh16MiB(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	const (
		numStreams = 4
		totalBytes = 16 << 20 // 16 MiB
	)

	res, err := runMesh(ctx, numStreams, totalBytes)
	if err != nil {
		t.Fatalf("runMesh: %v", err)
	}
	if len(res.StreamIDs) != numStreams {
		t.Fatalf("distinct stream IDs = %d, want %d (ids=%v)", len(res.StreamIDs), numStreams, res.StreamIDs)
	}
	if res.TotalBytes != totalBytes {
		t.Fatalf("total bytes = %d, want %d", res.TotalBytes, totalBytes)
	}
	if res.ThroughputMiBs <= 0 {
		t.Fatalf("throughput = %.2f MiB/s, want > 0", res.ThroughputMiBs)
	}
	if res.Report.SentAppBytes < uint64(totalBytes) {
		t.Fatalf("TransferReport.SentAppBytes = %d, want >= %d", res.Report.SentAppBytes, totalBytes)
	}
	t.Logf("16 MiB across %d streams (IDs=%v): %.2f MiB/s in %v, datagramRTT=%v, sentApp=%d smoothedRTT=%v",
		res.Streams, res.StreamIDs, res.ThroughputMiBs, res.Elapsed.Round(time.Microsecond),
		res.DatagramRTT.Round(time.Microsecond), res.Report.SentAppBytes, res.Report.SmoothedRTT)
}

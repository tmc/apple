//go:build darwin

package main

import (
	"context"
	"testing"

	"github.com/tmc/apple/metal"
)

func TestAsyncPrefetchRingLZFSE(t *testing.T) {
	if metal.MTLCreateSystemDefaultDevice().GetID() == 0 {
		t.Skip("no Metal device available")
	}

	rep, err := runRingDemo(context.Background(), config{
		Layers:       8,
		LayerMiB:     4,
		Codec:        "lzfse",
		ComputeIters: 256,
		Threads:      32768,
		Iters:        2,
		Warmup:       1,
	})
	if err != nil {
		t.Fatalf("runRingDemo(lzfse): %v", err)
	}

	assertRingInvariants(t, rep)
}

func TestAsyncPrefetchRingLZ4(t *testing.T) {
	if metal.MTLCreateSystemDefaultDevice().GetID() == 0 {
		t.Skip("no Metal device available")
	}

	rep, err := runRingDemo(context.Background(), config{
		Layers:       8,
		LayerMiB:     4,
		Codec:        "lz4",
		ComputeIters: 128,
		Threads:      32768,
		Iters:        2,
		Warmup:       1,
	})
	if err != nil {
		t.Fatalf("runRingDemo(lz4): %v", err)
	}

	assertRingInvariants(t, rep)
}

func assertRingInvariants(t *testing.T, rep *ringReport) {
	t.Helper()

	if !rep.BitIdentical {
		t.Fatalf("final layer output mismatch: serial=0x%08x overlap=0x%08x",
			rep.Serial.OutputCRC32, rep.Overlapped.OutputCRC32)
	}
	if rep.Serial.OutputCRC32 == 0 {
		t.Fatalf("unexpected zero output CRC32")
	}
	if !rep.CompressionRoundTrip {
		t.Fatalf("x/compression round-trip failed for %s", rep.Codec)
	}
	if rep.CompressionRatio <= 1.0 {
		t.Fatalf("expected compression ratio > 1.0 for %s, got %.3f", rep.Codec, rep.CompressionRatio)
	}

	wantHeapBytes := rep.AlignedLayerBytes * 2
	if rep.HeapBytes != wantHeapBytes {
		t.Fatalf("heap size = %d, want exact 2-slot size %d", rep.HeapBytes, wantHeapBytes)
	}
	if rep.HeapUsedBytes != wantHeapBytes {
		t.Fatalf("heap used = %d, want %d", rep.HeapUsedBytes, wantHeapBytes)
	}
	if rep.HeapActiveBuffers != 2 {
		t.Fatalf("active heap buffers = %d, want 2", rep.HeapActiveBuffers)
	}
	if rep.PeakResidentHeapBytes != uint64(wantHeapBytes) {
		t.Fatalf("MTLResidencySet allocatedSize = %d, want exact 2-slot heap %d",
			rep.PeakResidentHeapBytes, wantHeapBytes)
	}
	if !rep.ThirdSlotRejected {
		t.Fatalf("expected 3rd slot allocation to fail with ErrOutOfMemory on 2-slot heap")
	}
	if rep.Serial.WallMedian <= 0 || rep.Overlapped.WallMedian <= 0 {
		t.Fatalf("non-positive wall times: serial=%v overlap=%v",
			rep.Serial.WallMedian, rep.Overlapped.WallMedian)
	}
	wantSpeedup := float64(rep.Serial.WallMedian) / float64(rep.Overlapped.WallMedian)
	if rep.OverlapSpeedup != wantSpeedup {
		t.Fatalf("reported speedup = %g, want %g", rep.OverlapSpeedup, wantSpeedup)
	}
	// The short suite runs alongside other GPU workloads. Keep the
	// performance comparisons for full runs on an idle machine.
	if !testing.Short() && rep.OverlapSpeedup <= 1.0 {
		t.Fatalf("expected overlapped prefetch ring speedup > 1.0x, got %.2fx (serial=%v, overlap=%v)",
			rep.OverlapSpeedup, rep.Serial.WallMedian, rep.Overlapped.WallMedian)
	}
	if rep.CountersEnabled {
		if rep.Serial.GPUComputeMedian <= 0 || rep.Overlapped.GPUComputeMedian <= 0 {
			t.Fatalf("expected positive GPU compute counter durations: serial=%v overlap=%v",
				rep.Serial.GPUComputeMedian, rep.Overlapped.GPUComputeMedian)
		}
		if !testing.Short() && rep.Overlapped.GPUIdleGapMedian >= rep.Serial.GPUIdleGapMedian {
			t.Fatalf("expected overlapped GPU idle gap (%v) < serial GPU idle gap (%v)",
				rep.Overlapped.GPUIdleGapMedian, rep.Serial.GPUIdleGapMedian)
		}
	}

	t.Logf("codec=%s ratio=%.2fx heap=%dB resident=%dB serial=%v overlap=%v speedup=%.2fx eff=%.1f%% crc32=0x%08x",
		rep.Codec, rep.CompressionRatio, rep.HeapBytes, rep.PeakResidentHeapBytes,
		rep.Serial.WallMedian, rep.Overlapped.WallMedian, rep.OverlapSpeedup,
		rep.OverlapEffPct, rep.Overlapped.OutputCRC32)
}

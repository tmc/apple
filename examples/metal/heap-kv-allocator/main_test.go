//go:build darwin

package main

import (
	"testing"

	"github.com/tmc/apple/metal"
)

func TestHeapKVAllocator(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}

	rep, err := runBench(config{
		cycles:     2000,
		warmup:     64,
		poolBlocks: 64,
		blockBytes: 262144,
	})
	if err != nil {
		t.Fatalf("runBench: %v", err)
	}

	if !rep.offsetsAligned {
		t.Fatalf("expected all HeapOffset values aligned to %d", rep.alignment)
	}
	if !rep.aliasByteMatch || !rep.aliasMutationMatch {
		t.Fatalf("MakeAliasable byte sharing failed: pattern=%v mutation=%v", rep.aliasByteMatch, rep.aliasMutationMatch)
	}
	if !rep.purgeableRoundTrip {
		t.Fatalf("purgeable round-trip failed: %v -> %v -> %v",
			rep.purgeableBefore, rep.purgeableAfterVol, rep.purgeableAfterRest)
	}
	if !rep.residencyCoversHeap || rep.residencyCount < 1 {
		t.Fatalf("residency set check failed: count=%d allocatedSize=%d heapSize=%d",
			rep.residencyCount, rep.residencyAllocBytes, rep.heapBytes)
	}
	if rep.speedup < 5.0 {
		t.Fatalf("placement sub-allocation speedup %.2fx < 5.0x (device=%.2fµs/alloc heap=%.2fµs/alloc)",
			rep.speedup, rep.deviceUSPerOp, rep.heapUSPerOp)
	}

	t.Logf("device=%.2fµs/alloc heap=%.2fµs/alloc speedup=%.2fx align=%d residency=%dB",
		rep.deviceUSPerOp, rep.heapUSPerOp, rep.speedup, rep.alignment, rep.residencyAllocBytes)
}

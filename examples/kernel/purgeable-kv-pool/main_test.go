//go:build darwin

package main

import (
	"testing"

	"github.com/tmc/apple/x/purgeable"
)

func TestPurgeableKVPoolRun(t *testing.T) {
	rep, err := run(config{
		sizeMiB:  16,
		slabMiB:  4,
		behavior: purgeable.FIFO,
		iters:    5,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if rep.numSlabs != 4 {
		t.Fatalf("numSlabs = %d, want 4", rep.numSlabs)
	}
	if !rep.checksumOK {
		t.Fatal("expected deterministic prefix block checksums to match")
	}
	if !rep.emptyStateOK {
		t.Fatal("expected probe slab State() == Empty after MarkEmpty")
	}
	if !rep.errPurgedOK {
		t.Fatal("expected probe slab Pin() to return ErrPurged after MarkEmpty")
	}
	if !rep.zeroedAfterPurge {
		t.Fatal("expected probe slab pages to be zeroed after purge")
	}
	if rep.poolPurgedCount != uint64(rep.numSlabs) {
		t.Fatalf("poolPurgedCount = %d, want %d", rep.poolPurgedCount, rep.numSlabs)
	}
	if len(rep.phases) < 5 {
		t.Fatalf("phases = %d, want at least 5 mempressure snapshots", len(rep.phases))
	}
	t.Logf("16 MiB (4 slabs): release=%v/slab acquire=%v/slab roundtrip=%v/slab purged=%d/%d",
		rep.releasePerSlab, rep.acquirePerSlab, rep.roundTripPerSlab, rep.poolPurgedCount, rep.numSlabs)
}

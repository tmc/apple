//go:build darwin

package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/tmc/apple/x/mempressure"
)

func TestCoWBranchIsolation(t *testing.T) {
	const slabSize = 32 << 20 // 32 MiB
	const numBranches = 4
	const mutateFrac = 0.125 // 1/8 of pages = 4 MiB

	base, err := AllocSlab(slabSize)
	if err != nil {
		t.Fatalf("AllocSlab: %v", err)
	}
	defer func() { _ = base.Close() }()
	base.PopulatePrefix(prefixSeed)

	beforeStats, err := mempressure.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	beforeFork := beforeStats.PhysFootprint

	branches := make([]*Slab, 0, numBranches)
	for i := 0; i < numBranches; i++ {
		b, err := base.Fork()
		if err != nil {
			t.Fatalf("Fork branch %d: %v", i, err)
		}
		defer func(s *Slab) { _ = s.Close() }(b)
		branches = append(branches, b)
	}

	afterStats, err := mempressure.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	afterFork := afterStats.PhysFootprint
	forkDelta := int64(afterFork) - int64(beforeFork)
	// Four 32 MiB CoW forks represent 128 MiB of virtual mappings, but physical
	// footprint growth must stay well below even half of one slab.
	if forkDelta > int64(slabSize/2) {
		t.Fatalf("CoW fork grew phys_footprint by %s (expected near 0 for shared pages)",
			formatDeltaMiB(beforeFork, afterFork))
	}
	t.Logf("CoW fork %d x 32 MiB: phys_footprint %s -> %s (%s)",
		numBranches, formatMiB(beforeFork), formatMiB(afterFork), formatDeltaMiB(beforeFork, afterFork))

	// Mutate 12.5% of pages in branch 0.
	mutated := branches[0].MutatePages(mutateFrac, branchTag0)
	mutStats, err := mempressure.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	afterMut := mutStats.PhysFootprint
	mutDelta := int64(afterMut) - int64(afterFork)

	expectedMutBytes := uint64(mutated) * uint64(base.PageSize())
	// Mutated pages must fault in private copies (at least 50% of expectedMutBytes,
	// and well below a full slab copy).
	if mutDelta < int64(expectedMutBytes/2) || mutDelta > int64(slabSize/2) {
		t.Fatalf("unexpected phys_footprint delta after mutating %s: got %s",
			formatMiB(expectedMutBytes), formatDeltaMiB(afterFork, afterMut))
	}
	t.Logf("mutated %d pages (%s): phys_footprint %s -> %s (%s)",
		mutated, formatMiB(expectedMutBytes), formatMiB(afterFork), formatMiB(afterMut), formatDeltaMiB(afterFork, afterMut))

	// Verify isolation: base and sibling branches unchanged; branch 0 updated.
	if err := base.VerifyPrefix(prefixSeed); err != nil {
		t.Fatalf("base slab corrupted: %v", err)
	}
	if err := branches[0].VerifyBranch(prefixSeed, mutated, branchTag0); err != nil {
		t.Fatalf("branch 0 mismatch: %v", err)
	}
	for i := 1; i < len(branches); i++ {
		if err := branches[i].VerifyPrefix(prefixSeed); err != nil {
			t.Fatalf("sibling branch %d corrupted: %v", i, err)
		}
	}
}

func TestForkSpeedupVsMemcpy(t *testing.T) {
	const slabSize = 64 << 20 // 64 MiB

	base, err := AllocSlab(slabSize)
	if err != nil {
		t.Fatalf("AllocSlab: %v", err)
	}
	defer func() { _ = base.Close() }()
	base.PopulatePrefix(prefixSeed)

	tFork := time.Now()
	forked, err := base.Fork()
	if err != nil {
		t.Fatalf("Fork: %v", err)
	}
	forkDur := time.Since(tFork)
	defer func() { _ = forked.Close() }()

	tMemcpy := time.Now()
	copied, err := base.CloneMemcpy()
	if err != nil {
		t.Fatalf("CloneMemcpy: %v", err)
	}
	memcpyDur := time.Since(tMemcpy)
	defer func() { _ = copied.Close() }()

	speedup := float64(memcpyDur.Nanoseconds()) / float64(forkDur.Nanoseconds())
	t.Logf("64 MiB slab: CoW fork=%d µs, memcpy=%d µs, speedup=%.1fx",
		forkDur.Microseconds(), memcpyDur.Microseconds(), speedup)

	if speedup < 5.0 {
		t.Fatalf("expected CoW fork to be at least 5x faster than memcpy, got %.1fx (fork=%v, memcpy=%v)",
			speedup, forkDur, memcpyDur)
	}
}

func TestPressureSheddingAndActivePreservation(t *testing.T) {
	const slabSize = 16 << 20 // 16 MiB per slab
	const baseLimit = int64(512 << 20)

	pool := NewSlabPool()
	defer pool.CloseAll()

	var lastRep mempressure.Report
	ctrl := mempressure.NewController(mempressure.Config{
		BaseLimit: baseLimit,
		OnReport: func(rep mempressure.Report) {
			lastRep = rep
		},
	})
	defer ctrl.Close()
	ctrl.Register(pool.Evict)

	// Wire live DISPATCH_SOURCE_TYPE_MEMORYPRESSURE watcher and exercise via Notify.
	watcher := mempressure.NewWatcher(func(level mempressure.Level) {
		ctrl.Handle(level)
	})
	defer watcher.Close()

	// Register 2 pinned active branches and 4 unpinned cached prefix slabs.
	for i := 0; i < 2; i++ {
		s, err := AllocSlab(slabSize)
		if err != nil {
			t.Fatalf("AllocSlab active %d: %v", i, err)
		}
		seed := prefixSeed + uint64(100+i)
		s.PopulatePrefix(seed)
		if err := pool.Register(fmt.Sprintf("active-%d", i), s, seed, true); err != nil {
			t.Fatalf("Register active-%d: %v", i, err)
		}
	}
	for i := 0; i < 4; i++ {
		s, err := AllocSlab(slabSize)
		if err != nil {
			t.Fatalf("AllocSlab cached %d: %v", i, err)
		}
		seed := prefixSeed + uint64(200+i)
		s.PopulatePrefix(seed)
		if err := pool.Register(fmt.Sprintf("cached-%d", i), s, seed, false); err != nil {
			t.Fatalf("Register cached-%d: %v", i, err)
		}
	}
	// Make cached-0 MRU so LRU order is: cached-1, cached-2, cached-3, cached-0.
	pool.Touch("cached-0")

	// WARN should evict oldest 50% (cached-1, cached-2), drop footprint, and tighten limit to 75%.
	watcher.Notify(mempressure.Warn)
	evicted := pool.LastEvicted()
	st := pool.Stats()
	t.Logf("WARN: evicted=%v freed=%s footprint %s -> %s limit=%s",
		evicted, formatMiB(lastRep.FreedBytes),
		formatMiB(lastRep.FootprintBefore), formatMiB(lastRep.FootprintAfter),
		formatMiB(uint64(lastRep.NewMemoryLimit)))

	if len(evicted) != 2 || evicted[0] != "cached-1" || evicted[1] != "cached-2" {
		t.Fatalf("WARN evicted %v, want [cached-1 cached-2]", evicted)
	}
	if st.ActiveCount != 2 || st.CachedCount != 2 {
		t.Fatalf("WARN counts: active=%d cached=%d, want 2 and 2", st.ActiveCount, st.CachedCount)
	}
	if lastRep.NewMemoryLimit != (baseLimit*3)/4 {
		t.Fatalf("WARN MemoryLimit=%d, want %d", lastRep.NewMemoryLimit, (baseLimit*3)/4)
	}
	if lastRep.FootprintAfter >= lastRep.FootprintBefore {
		t.Fatalf("WARN did not reduce phys_footprint: %s -> %s",
			formatMiB(lastRep.FootprintBefore), formatMiB(lastRep.FootprintAfter))
	}
	if err := pool.VerifyActive(); err != nil {
		t.Fatalf("active slabs corrupted after WARN: %v", err)
	}

	// CRITICAL should evict remaining unpinned (cached-3, cached-0) and tighten limit to 50%.
	watcher.Notify(mempressure.Critical)
	evicted = pool.LastEvicted()
	st = pool.Stats()
	t.Logf("CRITICAL: evicted=%v freed=%s footprint %s -> %s limit=%s",
		evicted, formatMiB(lastRep.FreedBytes),
		formatMiB(lastRep.FootprintBefore), formatMiB(lastRep.FootprintAfter),
		formatMiB(uint64(lastRep.NewMemoryLimit)))

	if len(evicted) != 2 || evicted[0] != "cached-3" || evicted[1] != "cached-0" {
		t.Fatalf("CRITICAL evicted %v, want [cached-3 cached-0]", evicted)
	}
	if st.ActiveCount != 2 || st.CachedCount != 0 {
		t.Fatalf("CRITICAL counts: active=%d cached=%d, want 2 and 0", st.ActiveCount, st.CachedCount)
	}
	if lastRep.NewMemoryLimit != baseLimit/2 {
		t.Fatalf("CRITICAL MemoryLimit=%d, want %d", lastRep.NewMemoryLimit, baseLimit/2)
	}
	if lastRep.FootprintAfter >= lastRep.FootprintBefore {
		t.Fatalf("CRITICAL did not reduce phys_footprint: %s -> %s",
			formatMiB(lastRep.FootprintBefore), formatMiB(lastRep.FootprintAfter))
	}
	if err := pool.VerifyActive(); err != nil {
		t.Fatalf("active slabs corrupted after CRITICAL: %v", err)
	}

	// NORMAL should restore base Go memory limit without evicting active slabs.
	watcher.Notify(mempressure.Normal)
	st = pool.Stats()
	if lastRep.NewMemoryLimit != baseLimit {
		t.Fatalf("NORMAL MemoryLimit=%d, want %d", lastRep.NewMemoryLimit, baseLimit)
	}
	if st.ActiveCount != 2 {
		t.Fatalf("NORMAL active=%d, want 2", st.ActiveCount)
	}
	if err := pool.VerifyActive(); err != nil {
		t.Fatalf("active slabs corrupted after NORMAL: %v", err)
	}
}

//go:build darwin

// Command kv-vm-snapshot prototypes OS virtual-memory primitives for LLM
// KV-cache prefix sharing and memory-pressure shedding on macOS:
//
//  1. Copy-on-write slab forks via Mach mach_vm_remap (x/mach) vs. full memcpy.
//  2. Resident physical footprint verification via x/mempressure.Snapshot
//     before fork, after fork, and after partial-page mutation.
//  3. Live memory-pressure handling via x/mempressure.Watcher and
//     x/mempressure.Controller backed by an LRU + refcounted KV-cache SlabPool.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/tmc/apple/x/mempressure"
)

const (
	prefixSeed = uint64(0x4b565f5052454649) // "KV_PREFI"
	branchTag0 = uint64(0x4252414e43485f30) // "BRANCH_0"
)

func main() {
	sizeMiB := flag.Uint64("size-mib", 64, "KV-cache slab size in MiB (e.g. 64, 256, 1024)")
	branches := flag.Int("branches", 4, "number of copy-on-write branches to fork")
	mutateFrac := flag.Float64("mutate", 0.10, "fraction of pages to mutate in branch 0 (0..1)")
	simulatePressure := flag.Bool("simulate-pressure", false, "exercise LRU slab eviction + debug.SetMemoryLimit across WARN -> CRITICAL -> NORMAL")
	listenPressure := flag.Bool("listen-pressure", false, "keep slabs resident and wait for live OS memory-pressure events (Ctrl-C to exit)")
	flag.Parse()

	log.SetFlags(0)
	if *sizeMiB == 0 {
		log.Fatal("-size-mib must be > 0")
	}
	if *branches < 1 {
		log.Fatal("-branches must be >= 1")
	}
	if *mutateFrac < 0 || *mutateFrac > 1 {
		log.Fatal("-mutate must be in [0, 1]")
	}

	slabBytes := uintptr(*sizeMiB) << 20
	pageSize := os.Getpagesize()

	fmt.Printf("kv-vm-snapshot: slab=%d MiB (%d pages @ %d B), branches=%d, mutate=%.1f%%\n",
		*sizeMiB, int(slabBytes)/pageSize, pageSize, *branches, *mutateFrac*100)

	// Arm a live memory-pressure controller + watcher for the process lifetime.
	pool := NewSlabPool()
	defer pool.CloseAll()

	ctrl := mempressure.NewController(mempressure.Config{
		BaseLimit: 512 << 20,
		OnReport: func(rep mempressure.Report) {
			printShedReport(rep, pool)
		},
	})
	defer ctrl.Close()
	ctrl.Register(pool.Evict)

	watcher := mempressure.NewWatcher(func(level mempressure.Level) {
		ctrl.Handle(level)
	})
	defer watcher.Close()

	// 1. Allocate and populate the base KV-cache prefix slab.
	m0 := mustSnapshot()
	tAlloc := time.Now()
	base, err := AllocSlab(slabBytes)
	if err != nil {
		log.Fatalf("alloc base slab: %v", err)
	}
	base.PopulatePrefix(prefixSeed)
	allocDur := time.Since(tAlloc)
	mBase := mustSnapshot()

	fmt.Printf("\n[1] Base KV prefix slab allocated & populated in %v\n", allocDur.Round(time.Microsecond))
	fmt.Printf("    phys_footprint: %s -> %s (%s) | resident: %s | maxrss: %s\n",
		formatMiB(m0.PhysFootprint), formatMiB(mBase.PhysFootprint),
		formatDeltaMiB(m0.PhysFootprint, mBase.PhysFootprint),
		formatMiB(mBase.ResidentSize), formatMiB(mBase.MaxRSS))

	// 2. Fork N copy-on-write branches via x/mach vm_remap(copy=true).
	forked := make([]*Slab, 0, *branches)
	forkDurs := make([]time.Duration, 0, *branches)
	tForkAll := time.Now()
	for i := 0; i < *branches; i++ {
		t0 := time.Now()
		b, err := base.Fork()
		if err != nil {
			log.Fatalf("fork branch %d: %v", i, err)
		}
		forkDurs = append(forkDurs, time.Since(t0))
		forked = append(forked, b)
	}
	forkAllDur := time.Since(tForkAll)
	mForked := mustSnapshot()

	meanForkUs := float64(forkAllDur.Microseconds()) / float64(*branches)
	fmt.Printf("\n[2] CoW fork %d branches via mach_vm_remap(copy=true)\n", *branches)
	fmt.Printf("    total: %d µs | mean/branch: %.1f µs | first: %d µs\n",
		forkAllDur.Microseconds(), meanForkUs, forkDurs[0].Microseconds())
	fmt.Printf("    phys_footprint: %s -> %s (%s across %d x %d MiB logical slabs)\n",
		formatMiB(mBase.PhysFootprint), formatMiB(mForked.PhysFootprint),
		formatDeltaMiB(mBase.PhysFootprint, mForked.PhysFootprint),
		*branches, *sizeMiB)

	// 3. Full memcpy control (single slab copy).
	tMemcpy := time.Now()
	control, err := base.CloneMemcpy()
	if err != nil {
		log.Fatalf("memcpy control: %v", err)
	}
	memcpyDur := time.Since(tMemcpy)
	mMemcpy := mustSnapshot()
	speedup := float64(memcpyDur.Nanoseconds()) / (float64(forkAllDur.Nanoseconds()) / float64(*branches))

	fmt.Printf("\n[3] Full memcpy control (1 x %d MiB slab)\n", *sizeMiB)
	fmt.Printf("    memcpy: %d µs | CoW fork speedup: %.1fx\n",
		memcpyDur.Microseconds(), speedup)
	fmt.Printf("    phys_footprint: %s -> %s (%s)\n",
		formatMiB(mForked.PhysFootprint), formatMiB(mMemcpy.PhysFootprint),
		formatDeltaMiB(mForked.PhysFootprint, mMemcpy.PhysFootprint))

	if err := control.Close(); err != nil {
		log.Fatalf("unmap control: %v", err)
	}
	mAfterControlClose := mustSnapshot()

	// 4. Mutate a fraction of pages in branch 0 and prove CoW isolation.
	tMut := time.Now()
	mutatedPages := forked[0].MutatePages(*mutateFrac, branchTag0)
	mutDur := time.Since(tMut)
	mMutated := mustSnapshot()

	if err := base.VerifyPrefix(prefixSeed); err != nil {
		log.Fatalf("base prefix corrupted after branch mutation: %v", err)
	}
	if err := forked[0].VerifyBranch(prefixSeed, mutatedPages, branchTag0); err != nil {
		log.Fatalf("branch 0 verification failed: %v", err)
	}
	for i := 1; i < len(forked); i++ {
		if err := forked[i].VerifyPrefix(prefixSeed); err != nil {
			log.Fatalf("sibling branch %d corrupted after branch 0 mutation: %v", i, err)
		}
	}
	mVerified := mustSnapshot()

	expectedMutBytes := uint64(mutatedPages) * uint64(pageSize)
	fmt.Printf("\n[4] Mutated %d/%d pages (%.1f%%, %s) in branch 0 in %v\n",
		mutatedPages, forked[0].NumPages(), *mutateFrac*100, formatMiB(expectedMutBytes), mutDur.Round(time.Microsecond))
	fmt.Printf("    phys_footprint: %s -> %s (%s) | after full-read verify: %s (resident: %s)\n",
		formatMiB(mAfterControlClose.PhysFootprint), formatMiB(mMutated.PhysFootprint),
		formatDeltaMiB(mAfterControlClose.PhysFootprint, mMutated.PhysFootprint),
		formatMiB(mVerified.PhysFootprint), formatMiB(mVerified.ResidentSize))
	fmt.Printf("    isolation check: PASS (base prefix intact, %d sibling branches intact, branch 0 updated)\n", len(forked)-1)

	// Register active base + branches into the pool.
	_ = pool.Register("base-prefix", base, prefixSeed, true)
	for i, b := range forked {
		if i == 0 {
			defer func(s *Slab) { _ = s.Close() }(b)
			continue
		}
		_ = pool.Register(fmt.Sprintf("fork-branch-%d", i), b, prefixSeed, false)
	}

	// 5. Optional simulated memory-pressure eviction exercise via watcher.Notify.
	if *simulatePressure {
		fmt.Printf("\n[5] Simulated memory-pressure shedding (x/mempressure Watcher + Controller + LRU SlabPool)\n")

		cacheSlabBytes := slabBytes
		if cacheSlabBytes > 32<<20 {
			cacheSlabBytes = 32 << 20
		}
		for i := 0; i < 4; i++ {
			id := fmt.Sprintf("cached-prefix-%d", i)
			s, err := AllocSlab(cacheSlabBytes)
			if err != nil {
				log.Fatalf("alloc %s: %v", id, err)
			}
			seed := prefixSeed + uint64(i+1)
			s.PopulatePrefix(seed)
			_ = pool.Register(id, s, seed, false)
		}
		// Touch cached-prefix-0 so it becomes MRU; cached-prefix-1 becomes oldest cached prefix.
		pool.Touch("cached-prefix-0")

		stBefore := pool.Stats()
		memBefore := mustSnapshot()
		fmt.Printf("    pool armed: active=%d (%s) cached=%d (%s) go_mem_limit=%s footprint=%s\n",
			stBefore.ActiveCount, formatMiB(stBefore.ActiveBytes),
			stBefore.CachedCount, formatMiB(stBefore.CachedBytes),
			formatMiB(uint64(ctrl.MemoryLimit())), formatMiB(memBefore.PhysFootprint))

		for _, level := range []mempressure.Level{
			mempressure.Warn,
			mempressure.Critical,
			mempressure.Normal,
		} {
			watcher.Notify(level)
			if err := pool.VerifyActive(); err != nil {
				log.Fatalf("active slab integrity failed after %s: %v", level, err)
			}
			if err := forked[0].VerifyBranch(prefixSeed, mutatedPages, branchTag0); err != nil {
				log.Fatalf("active mutated branch 0 corrupted after %s: %v", level, err)
			}
		}
		fmt.Printf("    active branch integrity after WARN -> CRITICAL -> NORMAL: PASS\n")
	}

	if *listenPressure {
		fmt.Printf("\n[listen] Live DISPATCH_SOURCE_TYPE_MEMORYPRESSURE active (pid=%d); press Ctrl-C to exit\n", os.Getpid())
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
	}
}

func mustSnapshot() mempressure.Stats {
	st, err := mempressure.Snapshot()
	if err != nil {
		log.Fatalf("mempressure.Snapshot: %v", err)
	}
	return st
}

func printShedReport(rep mempressure.Report, pool *SlabPool) {
	evicted := "none"
	if ids := pool.LastEvicted(); len(ids) > 0 {
		evicted = strings.Join(ids, ", ")
	}
	st := pool.Stats()
	fmt.Printf("    [PRESSURE level=%s] evicted=[%s] freed=%s | active_kept=%d cached_left=%d | footprint %s -> %s (%s) | GoMemLimit %s -> %s\n",
		rep.Level, evicted, formatMiB(rep.FreedBytes),
		st.ActiveCount, st.CachedCount,
		formatMiB(rep.FootprintBefore), formatMiB(rep.FootprintAfter),
		formatDeltaMiB(rep.FootprintBefore, rep.FootprintAfter),
		formatMiB(uint64(rep.OldMemoryLimit)), formatMiB(uint64(rep.NewMemoryLimit)))
}

func formatMiB(b uint64) string {
	return fmt.Sprintf("%.2f MiB", float64(b)/(1024*1024))
}

func formatDeltaMiB(before, after uint64) string {
	delta := int64(after) - int64(before)
	return fmt.Sprintf("%+.2f MiB", float64(delta)/(1024*1024))
}

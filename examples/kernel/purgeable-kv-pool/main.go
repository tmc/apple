//go:build darwin

// Command purgeable-kv-pool demonstrates kernel-synchronous volatile KV/prefix
// cache slabs backed by Darwin mach_vm_purgable_control via x/purgeable,
// paired with live process footprint accounting from x/mempressure.
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/tmc/apple/x/mempressure"
	"github.com/tmc/apple/x/purgeable"
)

type config struct {
	sizeMiB  int
	slabMiB  int
	behavior purgeable.Behavior
	iters    int
}

type phaseSnapshot struct {
	label string
	stats mempressure.Stats
}

type report struct {
	numSlabs         int
	slabBytes        int
	totalBytes       int
	populateDur      time.Duration
	intactCount      int
	purgedOnReacq    int
	checksumOK       bool
	releasePerSlab   time.Duration
	acquirePerSlab   time.Duration
	roundTripPerSlab time.Duration
	emptyStateOK     bool
	errPurgedOK      bool
	zeroedAfterPurge bool
	poolPurgedCount  uint64
	phases           []phaseSnapshot
}

func main() {
	sizeMiB := flag.Int("size-mib", 256, "total KV pool size in MiB")
	slabMiB := flag.Int("slab-mib", 4, "size of each purgeable slab in MiB")
	behaviorStr := flag.String("behavior", "fifo", "volatile eviction behavior: fifo or lifo")
	iters := flag.Int("iters", 20, "benchmark rounds for Volatile <-> NonVolatile transitions")
	flag.Parse()

	var behavior purgeable.Behavior
	switch *behaviorStr {
	case "fifo":
		behavior = purgeable.FIFO
	case "lifo":
		behavior = purgeable.LIFO
	default:
		log.Fatalf("invalid -behavior %q: want fifo or lifo", *behaviorStr)
	}

	rep, err := run(config{
		sizeMiB:  *sizeMiB,
		slabMiB:  *slabMiB,
		behavior: behavior,
		iters:    *iters,
	})
	if err != nil {
		log.Fatal(err)
	}
	printReport(os.Stdout, *sizeMiB, *slabMiB, behavior, *iters, rep)
}

func run(cfg config) (*report, error) {
	if cfg.sizeMiB <= 0 || cfg.slabMiB <= 0 || cfg.sizeMiB < cfg.slabMiB {
		return nil, fmt.Errorf("invalid sizes: size-mib=%d slab-mib=%d", cfg.sizeMiB, cfg.slabMiB)
	}
	if cfg.iters <= 0 {
		cfg.iters = 1
	}

	numSlabs := cfg.sizeMiB / cfg.slabMiB
	slabBytes := cfg.slabMiB << 20
	totalBytes := numSlabs * slabBytes

	rep := &report{
		numSlabs:   numSlabs,
		slabBytes:  slabBytes,
		totalBytes: totalBytes,
	}

	recordPhase := func(label string) error {
		st, err := mempressure.Snapshot()
		if err != nil {
			return fmt.Errorf("snapshot (%s): %w", label, err)
		}
		rep.phases = append(rep.phases, phaseSnapshot{label: label, stats: st})
		return nil
	}

	if err := recordPhase("baseline"); err != nil {
		return nil, err
	}

	pool, err := purgeable.NewPool(purgeable.PoolConfig{
		SlabSize: slabBytes,
		Capacity: numSlabs,
		Options: purgeable.Options{
			Behavior: cfg.behavior,
			Group:    0,
		},
	})
	if err != nil {
		return nil, err
	}
	defer pool.Close()

	// [1] Acquire all slabs and populate deterministic prefix blocks.
	slabs := make([]*purgeable.Slab, numSlabs)
	wantChecksums := make(map[*purgeable.Slab]uint64, numSlabs)
	t0 := time.Now()
	for i := range numSlabs {
		s, _, err := pool.Acquire()
		if err != nil {
			return nil, fmt.Errorf("initial acquire %d: %w", i, err)
		}
		slabs[i] = s
		wantChecksums[s] = fillPrefixBlock(s.Bytes(), uint64(i+1))
	}
	rep.populateDur = time.Since(t0)

	if err := recordPhase("populated (NonVolatile)"); err != nil {
		return nil, err
	}

	// [2] Transition all slabs NonVolatile -> Volatile.
	for _, s := range slabs {
		if err := pool.Release(s, cfg.behavior); err != nil {
			return nil, fmt.Errorf("release volatile: %w", err)
		}
	}
	if err := recordPhase("marked Volatile"); err != nil {
		return nil, err
	}

	// [3] Re-acquire all slabs Volatile -> NonVolatile and verify checksums.
	rep.checksumOK = true
	for i := range numSlabs {
		s, purged, err := pool.Acquire()
		if err != nil {
			return nil, fmt.Errorf("re-acquire %d: %w", i, err)
		}
		slabs[i] = s
		if purged {
			rep.purgedOnReacq++
			wantChecksums[s] = fillPrefixBlock(s.Bytes(), uint64(i+1))
			continue
		}
		rep.intactCount++
		if got := checksumPrefixBlock(s.Bytes()); got != wantChecksums[s] {
			rep.checksumOK = false
		}
	}
	if err := recordPhase("re-acquired (NonVolatile)"); err != nil {
		return nil, err
	}

	// [4] Benchmark NonVolatile -> Volatile -> NonVolatile re-acquire latency.
	var totalRelease, totalAcquire time.Duration
	for range cfg.iters {
		tr := time.Now()
		for _, s := range slabs {
			if err := pool.Release(s, cfg.behavior); err != nil {
				return nil, fmt.Errorf("bench release: %w", err)
			}
		}
		totalRelease += time.Since(tr)

		ta := time.Now()
		for i := range numSlabs {
			s, _, err := pool.Acquire()
			if err != nil {
				return nil, fmt.Errorf("bench acquire: %w", err)
			}
			slabs[i] = s
		}
		totalAcquire += time.Since(ta)
	}
	totalOps := time.Duration(cfg.iters * numSlabs)
	rep.releasePerSlab = totalRelease / totalOps
	rep.acquirePerSlab = totalAcquire / totalOps
	rep.roundTripPerSlab = (totalRelease + totalAcquire) / totalOps

	// [5] Verify explicit VM_PURGABLE_EMPTY and ErrPurged semantics on one slab.
	probe := slabs[0]
	if err := probe.MarkEmpty(); err != nil {
		return nil, fmt.Errorf("probe MarkEmpty: %w", err)
	}
	st, err := probe.State()
	if err != nil {
		return nil, fmt.Errorf("probe State: %w", err)
	}
	rep.emptyStateOK = st == purgeable.Empty
	pinErr := probe.Pin()
	rep.errPurgedOK = errors.Is(pinErr, purgeable.ErrPurged)
	rep.zeroedAfterPurge = isAllZeroSampled(probe.Bytes())

	// [6] Release all slabs, mark entire pool VM_PURGABLE_EMPTY, observe footprint drop.
	for _, s := range slabs {
		if err := pool.Release(s, cfg.behavior); err != nil {
			return nil, fmt.Errorf("release before MarkAllEmpty: %w", err)
		}
	}
	if err := pool.MarkAllEmpty(); err != nil {
		return nil, fmt.Errorf("MarkAllEmpty: %w", err)
	}
	if err := recordPhase("after MarkAllEmpty"); err != nil {
		return nil, err
	}

	beforePurged := pool.Stats().Purged
	for i := range numSlabs {
		s, purged, err := pool.Acquire()
		if err != nil {
			return nil, fmt.Errorf("post-empty acquire %d: %w", i, err)
		}
		slabs[i] = s
		if !purged {
			return nil, fmt.Errorf("slab %d unexpectedly reported purged=false after MarkAllEmpty", i)
		}
	}
	rep.poolPurgedCount = pool.Stats().Purged - beforePurged

	if err := pool.Close(); err != nil {
		return nil, fmt.Errorf("pool close: %w", err)
	}
	if err := recordPhase("after Close"); err != nil {
		return nil, err
	}

	return rep, nil
}

// fillPrefixBlock writes a deterministic 64-bit word pattern across every page
// of buf and returns a checksum over the written words.
func fillPrefixBlock(buf []byte, seed uint64) uint64 {
	const pageStride = 4096
	var h uint64 = 0xcbf29ce484222325
	for off := 0; off+8 <= len(buf); off += pageStride {
		v := seed*0x9e3779b97f4a7c15 ^ uint64(off)
		binary.LittleEndian.PutUint64(buf[off:off+8], v)
		h ^= v
		h *= 0x100000001b3
	}
	return h
}

func checksumPrefixBlock(buf []byte) uint64 {
	const pageStride = 4096
	var h uint64 = 0xcbf29ce484222325
	for off := 0; off+8 <= len(buf); off += pageStride {
		v := binary.LittleEndian.Uint64(buf[off : off+8])
		h ^= v
		h *= 0x100000001b3
	}
	return h
}

func isAllZeroSampled(buf []byte) bool {
	const pageStride = 4096
	for off := 0; off+8 <= len(buf); off += pageStride {
		if binary.LittleEndian.Uint64(buf[off:off+8]) != 0 {
			return false
		}
	}
	return true
}

func printReport(w *os.File, sizeMiB, slabMiB int, behavior purgeable.Behavior, iters int, rep *report) {
	fmt.Fprintf(w, "purgeable-kv-pool: total=%d MiB (%d slabs x %d MiB), behavior=%s, bench-iters=%d\n\n",
		sizeMiB, rep.numSlabs, slabMiB, behavior, iters)

	popMiBs := float64(rep.totalBytes) / (1 << 20) / rep.populateDur.Seconds()
	fmt.Fprintf(w, "[1] Populate deterministic prefix blocks\n")
	fmt.Fprintf(w, "    elapsed: %v (%.1f MiB/s)\n\n", rep.populateDur.Round(time.Microsecond), popMiBs)

	fmt.Fprintf(w, "[2] NonVolatile -> Volatile -> NonVolatile Verification\n")
	fmt.Fprintf(w, "    intact slabs: %d/%d (kernel-purged: %d), checksums ok: %v\n\n",
		rep.intactCount, rep.numSlabs, rep.purgedOnReacq, rep.checksumOK)

	fmt.Fprintf(w, "[3] Transition Latency (%d rounds x %d slabs)\n", iters, rep.numSlabs)
	fmt.Fprintf(w, "    MarkVolatile (Release):    %.2f µs/slab\n", float64(rep.releasePerSlab.Nanoseconds())/1000.0)
	fmt.Fprintf(w, "    MarkNonVolatile (Acquire): %.2f µs/slab\n", float64(rep.acquirePerSlab.Nanoseconds())/1000.0)
	fmt.Fprintf(w, "    Full round-trip:           %.2f µs/slab\n\n", float64(rep.roundTripPerSlab.Nanoseconds())/1000.0)

	fmt.Fprintf(w, "[4] VM_PURGABLE_EMPTY & ErrPurged Verification\n")
	fmt.Fprintf(w, "    single-slab State()==Empty: %v, Pin()==ErrPurged: %v, zeroed: %v\n",
		rep.emptyStateOK, rep.errPurgedOK, rep.zeroedAfterPurge)
	fmt.Fprintf(w, "    pool MarkAllEmpty detected purged slabs: %d/%d\n\n",
		rep.poolPurgedCount, rep.numSlabs)

	fmt.Fprintf(w, "[5] x/mempressure.Snapshot() Footprint Deltas (vs baseline)\n")
	if len(rep.phases) == 0 {
		return
	}
	base := rep.phases[0].stats
	fmt.Fprintf(w, "    %-28s %12s %12s %12s %12s\n", "Phase", "PhysFoot MiB", "Delta MiB", "Resident MiB", "Delta MiB")
	for _, p := range rep.phases {
		physMiB := float64(p.stats.PhysFootprint) / (1 << 20)
		physDelta := (float64(p.stats.PhysFootprint) - float64(base.PhysFootprint)) / (1 << 20)
		resMiB := float64(p.stats.ResidentSize) / (1 << 20)
		resDelta := (float64(p.stats.ResidentSize) - float64(base.ResidentSize)) / (1 << 20)
		fmt.Fprintf(w, "    %-28s %12.2f %+12.2f %12.2f %+12.2f\n",
			p.label, physMiB, physDelta, resMiB, resDelta)
	}
}

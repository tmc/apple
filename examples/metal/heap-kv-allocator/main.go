//go:build darwin

// Command heap-kv-allocator benchmarks paged KV-cache block allocation on a
// Metal placement heap (x/metalheap) against per-block MTLDevice buffer
// allocations, and verifies alignment, aliasing, purgeability, and residency
// set accounting.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalheap"
)

type config struct {
	cycles     int
	warmup     int
	poolBlocks int
	blockBytes uint
}

type report struct {
	deviceName string

	blockBytes   uint
	alignedSize  uint
	alignment    uint
	heapBytes    uint
	cycles       int
	poolBlocks   int
	reusedAllocs uint64

	deviceTotal    time.Duration
	heapTotal      time.Duration
	deviceUSPerOp  float64
	heapUSPerOp    float64
	speedup        float64
	offsetsAligned bool
	maxCheckedOff  uint

	aliasByteMatch      bool
	aliasMutationMatch  bool
	purgeableBefore     metal.MTLPurgeableState
	purgeableAfterVol   metal.MTLPurgeableState
	purgeableAfterRest  metal.MTLPurgeableState
	purgeableRoundTrip  bool
	residencyCount      uint
	residencyAllocBytes uint64
	residencyCoversHeap bool
}

func runBench(cfg config) (*report, error) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("no Metal device available")
	}

	if cfg.cycles < 1 {
		return nil, fmt.Errorf("cycles must be >= 1")
	}
	if cfg.poolBlocks < 1 {
		return nil, fmt.Errorf("poolBlocks must be >= 1")
	}
	if cfg.blockBytes == 0 {
		return nil, fmt.Errorf("blockBytes must be > 0")
	}

	// Probe exact heap buffer size and alignment for our KV block size.
	probeOpts := metal.MTLResourceStorageModeShared
	sa := dev.HeapBufferSizeAndAlignWithLengthOptions(cfg.blockBytes, probeOpts)
	if sa.Align == 0 {
		sa.Align = 1
	}
	if sa.Size < cfg.blockBytes {
		sa.Size = cfg.blockBytes
	}

	// Size the heap to hold the active sliding window of KV blocks.
	heapSize := sa.Size * uint(cfg.poolBlocks)

	heap, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        heapSize,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "kv-cache-placement-heap",
	})
	if err != nil {
		return nil, fmt.Errorf("new placement heap: %w", err)
	}
	defer heap.Close()

	// Bulk residency set commit for the heap.
	rs, err := metalheap.NewResidency(dev, metalheap.ResidencyConfig{
		Label:           "kv-cache-residency",
		InitialCapacity: 4,
	})
	if err != nil {
		return nil, fmt.Errorf("new residency set: %w", err)
	}
	defer rs.Close()

	if err := rs.AddHeap(heap); err != nil {
		return nil, fmt.Errorf("residency add heap: %w", err)
	}
	if err := rs.Commit(); err != nil {
		return nil, fmt.Errorf("residency commit: %w", err)
	}
	if err := rs.RequestResidency(); err != nil {
		return nil, fmt.Errorf("residency request: %w", err)
	}
	residencyCount := rs.AllocationCount()
	residencyAllocBytes := rs.AllocatedSize()
	residencyCoversHeap := residencyAllocBytes >= uint64(heap.Size())

	// Warmup both allocators so driver caches and ObjC selectors are hot.
	if err := runDeviceCycles(dev, cfg.blockBytes, cfg.warmup, min(cfg.poolBlocks, 16)); err != nil {
		return nil, fmt.Errorf("warmup device alloc: %w", err)
	}
	if _, _, err := runHeapCycles(heap, cfg.blockBytes, sa.Align, cfg.warmup, min(cfg.poolBlocks, 16)); err != nil {
		return nil, fmt.Errorf("warmup heap alloc: %w", err)
	}

	// Measure 3 rounds and take the median so transient OS scheduling jitter
	// does not distort per-alloc timings.
	const rounds = 3
	devDurs := make([]time.Duration, rounds)
	heapDurs := make([]time.Duration, rounds)
	offsetsAligned := true
	var maxOff uint

	for r := 0; r < rounds; r++ {
		t0 := time.Now()
		if err := runDeviceCycles(dev, cfg.blockBytes, cfg.cycles, cfg.poolBlocks); err != nil {
			return nil, fmt.Errorf("device alloc cycles (round %d): %w", r, err)
		}
		devDurs[r] = time.Since(t0)

		t1 := time.Now()
		aligned, mOff, err := runHeapCycles(heap, cfg.blockBytes, sa.Align, cfg.cycles, cfg.poolBlocks)
		if err != nil {
			return nil, fmt.Errorf("heap alloc cycles (round %d): %w", r, err)
		}
		heapDurs[r] = time.Since(t1)
		if !aligned {
			offsetsAligned = false
		}
		if mOff > maxOff {
			maxOff = mOff
		}
	}

	slices.Sort(devDurs)
	slices.Sort(heapDurs)
	deviceTotal := devDurs[rounds/2]
	heapTotal := heapDurs[rounds/2]

	st := heap.Stats()

	// Verify MakeAliasable byte-sharing on a shared placement heap.
	aliasMatch, aliasMutMatch, err := verifyAliasableSharing(heap, cfg.blockBytes, sa.Align)
	if err != nil {
		return nil, fmt.Errorf("verify aliasable sharing: %w", err)
	}

	// Verify Volatile <-> NonVolatile purgeable state round-trip.
	beforePurge, err := heap.PurgeableState()
	if err != nil {
		return nil, fmt.Errorf("query purgeable state: %w", err)
	}
	if _, err := heap.SetPurgeable(metal.MTLPurgeableStateVolatile); err != nil {
		return nil, fmt.Errorf("set volatile: %w", err)
	}
	afterVol, err := heap.PurgeableState()
	if err != nil {
		return nil, fmt.Errorf("query after volatile: %w", err)
	}
	if _, err := heap.SetPurgeable(metal.MTLPurgeableStateNonVolatile); err != nil {
		return nil, fmt.Errorf("restore non-volatile: %w", err)
	}
	afterRest, err := heap.PurgeableState()
	if err != nil {
		return nil, fmt.Errorf("query after restore: %w", err)
	}
	purgeRoundTrip := beforePurge == metal.MTLPurgeableStateNonVolatile &&
		(afterVol == metal.MTLPurgeableStateVolatile || afterVol == metal.MTLPurgeableStateEmpty) &&
		afterRest == metal.MTLPurgeableStateNonVolatile

	devUS := float64(deviceTotal.Microseconds()) / float64(cfg.cycles)
	heapUS := float64(heapTotal.Microseconds()) / float64(cfg.cycles)
	speedup := 0.0
	if heapTotal > 0 {
		speedup = float64(deviceTotal) / float64(heapTotal)
	}

	return &report{
		deviceName:          dev.Name(),
		blockBytes:          cfg.blockBytes,
		alignedSize:         sa.Size,
		alignment:           sa.Align,
		heapBytes:           heap.Size(),
		cycles:              cfg.cycles,
		poolBlocks:          cfg.poolBlocks,
		reusedAllocs:        st.ReusedAllocs,
		deviceTotal:         deviceTotal,
		heapTotal:           heapTotal,
		deviceUSPerOp:       devUS,
		heapUSPerOp:         heapUS,
		speedup:             speedup,
		offsetsAligned:      offsetsAligned,
		maxCheckedOff:       maxOff,
		aliasByteMatch:      aliasMatch,
		aliasMutationMatch:  aliasMutMatch,
		purgeableBefore:     beforePurge,
		purgeableAfterVol:   afterVol,
		purgeableAfterRest:  afterRest,
		purgeableRoundTrip:  purgeRoundTrip,
		residencyCount:      residencyCount,
		residencyAllocBytes: residencyAllocBytes,
		residencyCoversHeap: residencyCoversHeap,
	}, nil
}

func runDeviceCycles(dev metal.MTLDevice, blockBytes uint, cycles, window int) error {
	ring := make([]metal.MTLBuffer, window)
	opts := metal.MTLResourceStorageModeShared
	for i := 0; i < cycles; i++ {
		slot := i % window
		if ring[slot] != nil {
			objectivec.ObjectFromID(ring[slot].GetID()).Release()
			ring[slot] = nil
		}
		buf := dev.NewBufferWithLengthOptions(blockBytes, opts)
		if buf == nil || buf.GetID() == 0 {
			return fmt.Errorf("cycle %d: NewBufferWithLengthOptions returned nil", i)
		}
		if ptr := buf.Contents(); ptr != nil {
			*(*byte)(ptr) = byte(i)
		}
		ring[slot] = buf
	}
	for i := range ring {
		if ring[i] != nil {
			objectivec.ObjectFromID(ring[i].GetID()).Release()
			ring[i] = nil
		}
	}
	return nil
}

func runHeapCycles(h *metalheap.Heap, blockBytes, align uint, cycles, window int) (allAligned bool, maxOff uint, err error) {
	ring := make([]*metalheap.Buffer, window)
	allAligned = true
	for i := 0; i < cycles; i++ {
		slot := i % window
		if ring[slot] != nil {
			if err := h.Free(ring[slot]); err != nil {
				return false, 0, fmt.Errorf("cycle %d free: %w", i, err)
			}
			ring[slot] = nil
		}
		buf, err := h.AllocBuffer(blockBytes)
		if err != nil {
			return false, 0, fmt.Errorf("cycle %d alloc: %w", i, err)
		}
		if ptr := buf.Contents(); ptr != nil {
			*(*byte)(ptr) = byte(i)
		}
		off := buf.Offset()
		if off%align != 0 || buf.MTLBuffer().HeapOffset() != off {
			allAligned = false
		}
		if off > maxOff {
			maxOff = off
		}
		ring[slot] = buf
	}
	for i := range ring {
		if ring[i] != nil {
			if err := h.Free(ring[i]); err != nil {
				return false, 0, fmt.Errorf("drain free %d: %w", i, err)
			}
			ring[i] = nil
		}
	}
	return allAligned, maxOff, nil
}

func verifyAliasableSharing(h *metalheap.Heap, blockBytes, align uint) (byteMatch, mutationMatch bool, err error) {
	offset := align
	bufA, err := h.AllocAt(blockBytes, offset)
	if err != nil {
		return false, false, fmt.Errorf("AllocAt bufA: %w", err)
	}
	defer h.Free(bufA)

	// Fill bufA with a deterministic KV-block signature.
	pattern := make([]byte, blockBytes)
	for i := 0; i+4 <= len(pattern); i += 4 {
		binary.LittleEndian.PutUint32(pattern[i:i+4], uint32(0xCAFE0000+i))
	}
	copy(bufA.Bytes(), pattern)

	if err := h.MakeAliasable(bufA); err != nil {
		return false, false, fmt.Errorf("MakeAliasable: %w", err)
	}
	if !bufA.IsAliasable() {
		return false, false, fmt.Errorf("bufA.IsAliasable() is false after MakeAliasable")
	}

	bufB, err := h.AllocAt(blockBytes, offset)
	if err != nil {
		return false, false, fmt.Errorf("AllocAt bufB: %w", err)
	}
	defer h.Free(bufB)

	byteMatch = bytes.Equal(bufB.Bytes(), pattern)

	// Mutate through bufB and verify bufA observes the exact same bytes.
	bufB.Bytes()[0] ^= 0xFF
	bufB.Bytes()[blockBytes-1] ^= 0xAA
	mutationMatch = bufA.Bytes()[0] == bufB.Bytes()[0] &&
		bufA.Bytes()[blockBytes-1] == bufB.Bytes()[blockBytes-1]

	return byteMatch, mutationMatch, nil
}

func main() {
	var cfg config
	flag.IntVar(&cfg.cycles, "cycles", 2000, "number of KV-block alloc/free cycles to benchmark")
	flag.IntVar(&cfg.warmup, "warmup", 64, "number of warmup cycles before timing")
	flag.IntVar(&cfg.poolBlocks, "pool-blocks", 64, "active sliding-window block count in the heap")
	flag.UintVar(&cfg.blockBytes, "block-bytes", 262144, "size of each KV-cache block in bytes (default 256 KiB)")
	flag.Parse()

	rep, err := runBench(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "heap-kv-allocator: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Device: %s\n", rep.deviceName)
	fmt.Printf("KV block: %d bytes (heap size=%d, align=%d), pool=%d blocks, heap=%d bytes\n",
		rep.blockBytes, rep.alignedSize, rep.alignment, rep.poolBlocks, rep.heapBytes)
	fmt.Printf("Cycles: %d (placement reused allocs=%d)\n\n", rep.cycles, rep.reusedAllocs)

	fmt.Printf("Allocator benchmark (%d KV-block alloc/free cycles):\n", rep.cycles)
	fmt.Printf("  MTLDevice.NewBufferWithLengthOptions : %8.2f µs/alloc  (total %v)\n", rep.deviceUSPerOp, rep.deviceTotal.Round(time.Microsecond))
	fmt.Printf("  x/metalheap placement sub-allocation : %8.2f µs/alloc  (total %v)\n", rep.heapUSPerOp, rep.heapTotal.Round(time.Microsecond))
	fmt.Printf("  Speedup                              : %8.2fx\n\n", rep.speedup)

	fmt.Printf("Verification:\n")
	fmt.Printf("  HeapOffset alignment (align=%d)      : %v (max offset=%d)\n", rep.alignment, rep.offsetsAligned, rep.maxCheckedOff)
	fmt.Printf("  MakeAliasable byte sharing           : pattern=%v mutation=%v\n", rep.aliasByteMatch, rep.aliasMutationMatch)
	fmt.Printf("  Purgeable round-trip                 : %v -> %v -> %v (ok=%v)\n",
		rep.purgeableBefore, rep.purgeableAfterVol, rep.purgeableAfterRest, rep.purgeableRoundTrip)
	fmt.Printf("  MTLResidencySet                      : allocations=%d allocatedSize=%d bytes (coversHeap=%v)\n",
		rep.residencyCount, rep.residencyAllocBytes, rep.residencyCoversHeap)
}

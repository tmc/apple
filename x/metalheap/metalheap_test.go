//go:build darwin

package metalheap_test

import (
	"bytes"
	"errors"
	"sync"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metalheap"
)

func testDevice(t *testing.T) metal.MTLDevice {
	t.Helper()
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	return dev
}

func TestNewHeapValidation(t *testing.T) {
	dev := testDevice(t)

	if _, err := metalheap.NewHeap(nil, metalheap.Config{Size: 4096}); !errors.Is(err, metalheap.ErrUnsupported) {
		t.Fatalf("nil device: got %v, want %v", err, metalheap.ErrUnsupported)
	}
	if _, err := metalheap.NewHeap(dev, metalheap.Config{Size: 0}); !errors.Is(err, metalheap.ErrInvalidConfig) {
		t.Fatalf("zero size: got %v, want %v", err, metalheap.ErrInvalidConfig)
	}
	if _, err := metalheap.NewHeap(dev, metalheap.Config{Size: 4096, Type: metal.MTLHeapTypeSparse}); !errors.Is(err, metalheap.ErrInvalidConfig) {
		t.Fatalf("sparse type: got %v, want %v", err, metalheap.ErrInvalidConfig)
	}
}

func TestPlacementAllocFreeReuseCoalesce(t *testing.T) {
	dev := testDevice(t)

	const heapSize = 1 << 20 // 1 MiB
	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        heapSize,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "test-placement",
	})
	if err != nil {
		t.Fatalf("NewHeap: %v", err)
	}
	defer h.Close()

	const blockSize = 4096
	sa := h.SizeAndAlign(blockSize)
	if sa.Align == 0 || sa.Size < blockSize {
		t.Fatalf("unexpected SizeAndAlign(%d): %+v", blockSize, sa)
	}

	b1, err := h.AllocBuffer(blockSize)
	if err != nil {
		t.Fatalf("AllocBuffer b1: %v", err)
	}
	b2, err := h.AllocBuffer(blockSize)
	if err != nil {
		t.Fatalf("AllocBuffer b2: %v", err)
	}
	b3, err := h.AllocBuffer(blockSize)
	if err != nil {
		t.Fatalf("AllocBuffer b3: %v", err)
	}

	for i, b := range []*metalheap.Buffer{b1, b2, b3} {
		if b.Offset()%sa.Align != 0 {
			t.Fatalf("b%d offset %d not aligned to %d", i+1, b.Offset(), sa.Align)
		}
		if b.MTLBuffer().HeapOffset() != b.Offset() {
			t.Fatalf("b%d HeapOffset=%d != Offset=%d", i+1, b.MTLBuffer().HeapOffset(), b.Offset())
		}
	}
	if b2.Offset() < b1.Offset()+sa.Size || b3.Offset() < b2.Offset()+sa.Size {
		t.Fatalf("overlapping offsets: b1=%d b2=%d b3=%d (size=%d)", b1.Offset(), b2.Offset(), b3.Offset(), sa.Size)
	}

	// Free middle block and reallocate: must reuse b2's exact offset.
	wantOffset := b2.Offset()
	if err := h.Free(b2); err != nil {
		t.Fatalf("Free b2: %v", err)
	}
	// Double-free must fail.
	if err := h.Free(b2); !errors.Is(err, metalheap.ErrInvalidBuffer) {
		t.Fatalf("double Free: got %v, want %v", err, metalheap.ErrInvalidBuffer)
	}

	b4, err := h.AllocBuffer(blockSize)
	if err != nil {
		t.Fatalf("AllocBuffer b4: %v", err)
	}
	if b4.Offset() != wantOffset {
		t.Fatalf("reused offset = %d, want %d", b4.Offset(), wantOffset)
	}

	st := h.Stats()
	if st.ActiveBuffers != 3 || st.ReusedAllocs < 1 || st.TotalAllocs != 4 || st.TotalFrees != 1 {
		t.Fatalf("unexpected stats after reuse: %+v", st)
	}

	// Free all and verify full coalescing back to 1 free block.
	for _, b := range []*metalheap.Buffer{b1, b4, b3} {
		if err := h.Free(b); err != nil {
			t.Fatalf("Free: %v", err)
		}
	}
	st = h.Stats()
	if st.ActiveBuffers != 0 || st.UsedBytes != 0 || st.FreeBlocks != 1 || st.FreeBytes != h.Size() {
		t.Fatalf("expected fully coalesced heap, got %+v", st)
	}
}

func TestPlacementAllocAtAndAliasableByteSharing(t *testing.T) {
	dev := testDevice(t)

	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        256 << 10,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "test-alias",
	})
	if err != nil {
		t.Fatalf("NewHeap: %v", err)
	}
	defer h.Close()

	sa := h.SizeAndAlign(4096)

	// Unaligned offset must be rejected when align > 1.
	if sa.Align > 1 {
		if _, err := h.AllocAt(4096, 1); !errors.Is(err, metalheap.ErrInvalidOffset) {
			t.Fatalf("unaligned AllocAt: got %v, want %v", err, metalheap.ErrInvalidOffset)
		}
	}
	// Out-of-bounds offset must be rejected.
	if _, err := h.AllocAt(4096, h.Size()); !errors.Is(err, metalheap.ErrInvalidOffset) {
		t.Fatalf("oob AllocAt: got %v, want %v", err, metalheap.ErrInvalidOffset)
	}

	offset := sa.Align
	bufA, err := h.AllocAt(4096, offset)
	if err != nil {
		t.Fatalf("AllocAt bufA: %v", err)
	}
	defer h.Free(bufA)

	if bufA.Offset() != offset || bufA.MTLBuffer().HeapOffset() != offset {
		t.Fatalf("bufA offset=%d heapOffset=%d, want %d", bufA.Offset(), bufA.MTLBuffer().HeapOffset(), offset)
	}

	// Write distinctive pattern into bufA.
	pattern := bytes.Repeat([]byte{0xDE, 0xAD, 0xBE, 0xEF}, 1024)
	copy(bufA.Bytes(), pattern)

	if err := h.MakeAliasable(bufA); err != nil {
		t.Fatalf("MakeAliasable: %v", err)
	}
	if !bufA.IsAliasable() {
		t.Fatalf("bufA.IsAliasable() = false after MakeAliasable")
	}

	// Alias bufB at the exact same offset and verify byte-for-byte sharing.
	bufB, err := h.AllocAt(4096, offset)
	if err != nil {
		t.Fatalf("AllocAt bufB: %v", err)
	}
	defer h.Free(bufB)

	if !bytes.Equal(bufB.Bytes(), pattern) {
		t.Fatalf("aliased bufB bytes do not match bufA pattern")
	}

	// Mutate through bufB and observe through bufA.
	bufB.Bytes()[0] = 0x42
	bufB.Bytes()[4095] = 0x99
	if bufA.Bytes()[0] != 0x42 || bufA.Bytes()[4095] != 0x99 {
		t.Fatalf("writes through aliased bufB not visible in bufA: got [%#x, %#x]", bufA.Bytes()[0], bufA.Bytes()[4095])
	}
}

func TestAutomaticHeapAndMakeAliasable(t *testing.T) {
	dev := testDevice(t)

	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        256 << 10,
		Type:        metal.MTLHeapTypeAutomatic,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "test-automatic",
	})
	if err != nil {
		t.Fatalf("NewHeap automatic: %v", err)
	}
	defer h.Close()

	// AllocAt must fail on automatic heap.
	if _, err := h.AllocAt(4096, 0); !errors.Is(err, metalheap.ErrWrongHeapType) {
		t.Fatalf("AllocAt on automatic heap: got %v, want %v", err, metalheap.ErrWrongHeapType)
	}

	b1, err := h.AllocBuffer(16384)
	if err != nil {
		t.Fatalf("AllocBuffer b1: %v", err)
	}
	defer h.Free(b1)

	copy(b1.Bytes()[:8], []byte("METALKV!"))
	if b1.IsAliasable() {
		t.Fatalf("expected automatic heap buffer b1.IsAliasable() == false before MakeAliasable")
	}
	if err := b1.MakeAliasable(); err != nil {
		t.Fatalf("MakeAliasable: %v", err)
	}
	if !b1.IsAliasable() {
		t.Fatalf("expected b1.IsAliasable() == true")
	}

	b2, err := h.AllocBuffer(16384)
	if err != nil {
		t.Fatalf("AllocBuffer b2: %v", err)
	}
	defer h.Free(b2)

	if b2.Length() != 16384 {
		t.Fatalf("b2.Length() = %d, want 16384", b2.Length())
	}
}

func TestPurgeableStateRoundTrip(t *testing.T) {
	dev := testDevice(t)

	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        256 << 10,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
	})
	if err != nil {
		t.Fatalf("NewHeap: %v", err)
	}
	defer h.Close()

	cur, err := h.PurgeableState()
	if err != nil {
		t.Fatalf("PurgeableState: %v", err)
	}
	if cur != metal.MTLPurgeableStateNonVolatile {
		t.Fatalf("initial purgeable state = %v, want NonVolatile", cur)
	}

	prev, err := h.SetPurgeable(metal.MTLPurgeableStateVolatile)
	if err != nil {
		t.Fatalf("SetPurgeable(Volatile): %v", err)
	}
	if prev != metal.MTLPurgeableStateNonVolatile {
		t.Fatalf("prev state = %v, want NonVolatile", prev)
	}

	prev, err = h.SetPurgeable(metal.MTLPurgeableStateNonVolatile)
	if err != nil {
		t.Fatalf("SetPurgeable(NonVolatile): %v", err)
	}
	if prev != metal.MTLPurgeableStateVolatile && prev != metal.MTLPurgeableStateEmpty {
		t.Fatalf("prev state after Volatile = %v, want Volatile or Empty", prev)
	}

	prev, err = h.SetPurgeable(metal.MTLPurgeableStateEmpty)
	if err != nil {
		t.Fatalf("SetPurgeable(Empty): %v", err)
	}
	if prev != metal.MTLPurgeableStateNonVolatile {
		t.Fatalf("prev state before Empty = %v, want NonVolatile", prev)
	}
}

func TestResidencySetBulkCommit(t *testing.T) {
	dev := testDevice(t)

	h1, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        512 << 10,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "residency-h1",
	})
	if err != nil {
		t.Fatalf("NewHeap h1: %v", err)
	}
	defer h1.Close()

	h2, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        512 << 10,
		Type:        metal.MTLHeapTypeAutomatic,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "residency-h2",
	})
	if err != nil {
		t.Fatalf("NewHeap h2: %v", err)
	}
	defer h2.Close()

	rs, err := metalheap.NewResidency(dev, metalheap.ResidencyConfig{
		Label:           "test-bulk-residency",
		InitialCapacity: 4,
	})
	if err != nil {
		t.Fatalf("NewResidency: %v", err)
	}
	defer rs.Close()

	if err := rs.AddHeap(h1); err != nil {
		t.Fatalf("AddHeap h1: %v", err)
	}
	if err := rs.AddHeap(h2); err != nil {
		t.Fatalf("AddHeap h2: %v", err)
	}
	if err := rs.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := rs.RequestResidency(); err != nil {
		t.Fatalf("RequestResidency: %v", err)
	}

	if got := rs.AllocationCount(); got != 2 {
		t.Fatalf("AllocationCount = %d, want 2", got)
	}
	if !rs.Contains(h1.MTLHeap()) || !rs.Contains(h2.MTLHeap()) {
		t.Fatalf("expected residency set to contain both heaps")
	}
	wantMin := uint64(h1.Size() + h2.Size())
	if got := rs.AllocatedSize(); got < wantMin {
		t.Fatalf("AllocatedSize = %d, want >= %d", got, wantMin)
	}

	if err := rs.Remove(h2.MTLHeap()); err != nil {
		t.Fatalf("Remove h2: %v", err)
	}
	if err := rs.Commit(); err != nil {
		t.Fatalf("Commit after remove: %v", err)
	}
	if got := rs.AllocationCount(); got != 1 {
		t.Fatalf("AllocationCount after remove = %d, want 1", got)
	}

	if err := rs.EndResidency(); err != nil {
		t.Fatalf("EndResidency: %v", err)
	}
	if err := rs.RemoveAll(); err != nil {
		t.Fatalf("RemoveAll: %v", err)
	}
	if err := rs.Commit(); err != nil {
		t.Fatalf("Commit after RemoveAll: %v", err)
	}
	if got := rs.AllocationCount(); got != 0 {
		t.Fatalf("AllocationCount after RemoveAll = %d, want 0", got)
	}
}

func TestHeapOutOfMemoryAndClose(t *testing.T) {
	dev := testDevice(t)

	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        64 << 10,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
	})
	if err != nil {
		t.Fatalf("NewHeap: %v", err)
	}

	if _, err := h.AllocBuffer(h.Size() + 4096); !errors.Is(err, metalheap.ErrOutOfMemory) {
		t.Fatalf("oversized alloc: got %v, want %v", err, metalheap.ErrOutOfMemory)
	}

	if err := h.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Idempotent close.
	if err := h.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := h.AllocBuffer(4096); !errors.Is(err, metalheap.ErrClosed) {
		t.Fatalf("AllocBuffer after Close: got %v, want %v", err, metalheap.ErrClosed)
	}
	if _, err := h.SetPurgeable(metal.MTLPurgeableStateVolatile); !errors.Is(err, metalheap.ErrClosed) {
		t.Fatalf("SetPurgeable after Close: got %v, want %v", err, metalheap.ErrClosed)
	}
}

func TestHeapConcurrentAllocFree(t *testing.T) {
	dev := testDevice(t)

	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        4 << 20,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
	})
	if err != nil {
		t.Fatalf("NewHeap: %v", err)
	}
	defer h.Close()

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 64; i++ {
				b, err := h.AllocBuffer(4096)
				if err != nil {
					errs <- err
					return
				}
				if err := h.Free(b); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent alloc/free error: %v", err)
	}

	st := h.Stats()
	if st.ActiveBuffers != 0 || st.FreeBlocks != 1 {
		t.Fatalf("expected clean state after concurrent test, got %+v", st)
	}
}

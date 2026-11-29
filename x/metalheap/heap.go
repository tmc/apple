//go:build darwin

package metalheap

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

var (
	// ErrUnsupported is returned when the Metal device is nil or cannot create
	// the requested heap or residency set.
	ErrUnsupported = errors.New("metalheap: unsupported metal device")

	// ErrClosed is returned when a method is called on a nil or closed Heap or
	// Residency.
	ErrClosed = errors.New("metalheap: closed")

	// ErrInvalidConfig is returned when Config contains invalid parameters.
	ErrInvalidConfig = errors.New("metalheap: invalid config")

	// ErrOutOfMemory is returned when a heap cannot satisfy an allocation.
	ErrOutOfMemory = errors.New("metalheap: out of heap memory")

	// ErrInvalidOffset is returned when AllocAt receives an unaligned or
	// out-of-bounds offset.
	ErrInvalidOffset = errors.New("metalheap: invalid offset")

	// ErrInvalidBuffer is returned when a Buffer is nil, already freed, or
	// belongs to a different Heap.
	ErrInvalidBuffer = errors.New("metalheap: invalid buffer")

	// ErrWrongHeapType is returned when an operation requires a different
	// MTLHeapType (for example, AllocAt on an automatic heap).
	ErrWrongHeapType = errors.New("metalheap: incompatible heap type")
)

// Config configures a [Heap] backed by a [metal.MTLHeap].
type Config struct {
	// Size is the total backing capacity of the heap in bytes. Must be > 0.
	Size uint

	// Type selects the heap placement strategy. Supported values are
	// metal.MTLHeapTypePlacement and metal.MTLHeapTypeAutomatic.
	// The zero value (MTLHeapTypeAutomatic) creates an automatic heap; set
	// MTLHeapTypePlacement explicitly for placement sub-allocation.
	Type metal.MTLHeapType

	// StorageMode sets the heap storage mode (default: MTLStorageModeShared).
	StorageMode metal.MTLStorageMode

	// CPUCacheMode sets the CPU cache mode (default: MTLCPUCacheModeDefaultCache).
	CPUCacheMode metal.MTLCPUCacheMode

	// HazardTrackingMode sets the hazard tracking mode
	// (default: MTLHazardTrackingModeDefault).
	HazardTrackingMode metal.MTLHazardTrackingMode

	// Label is an optional debug label attached to the underlying MTLHeap.
	Label string
}

// Stats reports point-in-time accounting for a [Heap].
type Stats struct {
	// Size is the configured heap size in bytes.
	Size uint

	// AllocatedSize is the Metal driver's current allocated size in bytes.
	AllocatedSize uint

	// UsedBytes is the sum of aligned byte spans currently allocated on a
	// placement heap, or MTLHeap.UsedSize on an automatic heap.
	UsedBytes uint

	// FreeBytes is the remaining free capacity in bytes.
	FreeBytes uint

	// ActiveBuffers is the number of live sub-allocated buffers not yet freed.
	ActiveBuffers int

	// FreeBlocks is the number of coalesced free spans in the placement
	// free list (0 for automatic heaps).
	FreeBlocks int

	// TotalAllocs is the cumulative number of successful allocations.
	TotalAllocs uint64

	// TotalFrees is the cumulative number of successful Free calls.
	TotalFrees uint64

	// ReusedAllocs is the number of placement allocations satisfied from a
	// previously freed span.
	ReusedAllocs uint64
}

// Buffer is a sub-allocated [metal.MTLBuffer] backed by a [Heap].
type Buffer struct {
	heap          *Heap
	buf           metal.MTLBuffer
	offset        uint
	length        uint
	allocSize     uint
	align         uint
	untrackedSpan bool
	freed         bool
	aliased       bool
}

// MTLBuffer returns the underlying [metal.MTLBuffer], or nil if b is nil or freed.
func (b *Buffer) MTLBuffer() metal.MTLBuffer {
	if b == nil || b.freed {
		return nil
	}
	return b.buf
}

// Offset returns the byte offset of the buffer within its backing heap.
func (b *Buffer) Offset() uint {
	if b == nil {
		return 0
	}
	return b.offset
}

// Length returns the logical length of the buffer in bytes.
func (b *Buffer) Length() uint {
	if b == nil {
		return 0
	}
	return b.length
}

// AllocatedSize returns the aligned span size reserved in the heap in bytes.
func (b *Buffer) AllocatedSize() uint {
	if b == nil {
		return 0
	}
	return b.allocSize
}

// Alignment returns the required heap alignment for this buffer in bytes.
func (b *Buffer) Alignment() uint {
	if b == nil {
		return 0
	}
	return b.align
}

// Contents returns the CPU pointer to the buffer's storage, or nil if b is nil,
// freed, or backed by private storage.
func (b *Buffer) Contents() unsafe.Pointer {
	if b == nil || b.freed || b.buf == nil || b.buf.GetID() == 0 {
		return nil
	}
	return b.buf.Contents()
}

// Bytes returns a byte slice backed by the buffer's CPU-accessible memory, or
// nil if b is nil, freed, empty, or backed by private storage.
func (b *Buffer) Bytes() []byte {
	ptr := b.Contents()
	if ptr == nil || b.length == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(ptr), b.length)
}

// IsAliasable reports whether [Heap.MakeAliasable] has been called on b.
func (b *Buffer) IsAliasable() bool {
	if b == nil || b.freed || b.buf == nil || b.buf.GetID() == 0 {
		return false
	}
	return b.buf.IsAliasable()
}

// MakeAliasable marks b's backing heap memory as reusable by future heap
// allocations.
func (b *Buffer) MakeAliasable() error {
	if b == nil || b.heap == nil {
		return ErrInvalidBuffer
	}
	return b.heap.MakeAliasable(b)
}

// Free releases b and returns its placement span (if any) to the backing heap.
func (b *Buffer) Free() error {
	if b == nil || b.heap == nil {
		return ErrInvalidBuffer
	}
	return b.heap.Free(b)
}

type freeRegion struct {
	offset    uint
	size      uint
	reused    bool
	cachedBuf metal.MTLBuffer
	cachedLen uint
}

// Heap wraps a [metal.MTLHeap] and provides alignment-aware buffer
// sub-allocation, free-list reuse, aliasing, and purgeability control.
type Heap struct {
	mu      sync.Mutex
	dev     metal.MTLDevice
	heap    metal.MTLHeap
	cfg     Config
	options metal.MTLResourceOptions
	size    uint
	closed  bool

	sizeAlignCache map[uint]metal.MTLSizeAndAlign
	freeList       []freeRegion

	activeBuffers int
	usedBytes     uint
	totalAllocs   uint64
	totalFrees    uint64
	reusedAllocs  uint64
}

// NewHeap allocates a Metal heap configured by cfg on dev.
func NewHeap(dev metal.MTLDevice, cfg Config) (*Heap, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, fmt.Errorf("new heap: %w", ErrUnsupported)
	}
	if cfg.Size == 0 {
		return nil, fmt.Errorf("size 0: %w", ErrInvalidConfig)
	}
	if cfg.Type != metal.MTLHeapTypeAutomatic && cfg.Type != metal.MTLHeapTypePlacement {
		return nil, fmt.Errorf("heap type %v: %w", cfg.Type, ErrInvalidConfig)
	}

	desc := metal.NewMTLHeapDescriptor()
	if desc.GetID() == 0 {
		return nil, errors.New("metalheap: allocate heap descriptor failed")
	}
	defer desc.Release()

	desc.SetType(cfg.Type)
	desc.SetSize(cfg.Size)
	desc.SetStorageMode(cfg.StorageMode)
	desc.SetCpuCacheMode(cfg.CPUCacheMode)
	desc.SetHazardTrackingMode(cfg.HazardTrackingMode)

	mtlHeap := dev.NewHeapWithDescriptor(desc)
	if mtlHeap == nil || mtlHeap.GetID() == 0 {
		return nil, fmt.Errorf("new heap (%d bytes, %v): %w", cfg.Size, cfg.Type, ErrOutOfMemory)
	}
	if cfg.Label != "" {
		mtlHeap.SetLabel(cfg.Label)
	}

	actualSize := mtlHeap.Size()
	if actualSize == 0 {
		actualSize = cfg.Size
	}

	h := &Heap{
		dev:            dev,
		heap:           mtlHeap,
		cfg:            cfg,
		options:        mtlHeap.ResourceOptions(),
		size:           actualSize,
		sizeAlignCache: make(map[uint]metal.MTLSizeAndAlign),
	}
	if cfg.Type == metal.MTLHeapTypePlacement {
		h.freeList = []freeRegion{{offset: 0, size: actualSize}}
	}
	return h, nil
}

// SizeAndAlign returns the Metal driver's required heap size and alignment for
// a buffer of length bytes with the heap's resource options.
func (h *Heap) SizeAndAlign(length uint) metal.MTLSizeAndAlign {
	if h == nil {
		return metal.MTLSizeAndAlign{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return metal.MTLSizeAndAlign{}
	}
	return h.sizeAndAlignLocked(length)
}

func (h *Heap) sizeAndAlignLocked(length uint) metal.MTLSizeAndAlign {
	if sa, ok := h.sizeAlignCache[length]; ok {
		return sa
	}
	sa := h.dev.HeapBufferSizeAndAlignWithLengthOptions(length, h.options)
	if sa.Align == 0 {
		sa.Align = 1
	}
	if sa.Size < length {
		sa.Size = alignUp(length, sa.Align)
	}
	h.sizeAlignCache[length] = sa
	return sa
}

// AllocBuffer sub-allocates a buffer of at least length bytes from h.
//
// On a placement heap, AllocBuffer queries HeapBufferSizeAndAlignWithLengthOptions
// to satisfy alignment and reserves a span from the internal free list. On an
// automatic heap, it delegates placement to Metal.
func (h *Heap) AllocBuffer(length uint) (*Buffer, error) {
	if h == nil {
		return nil, ErrClosed
	}
	if length == 0 {
		return nil, fmt.Errorf("length 0: %w", ErrInvalidConfig)
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, ErrClosed
	}

	sa := h.sizeAndAlignLocked(length)

	if h.cfg.Type == metal.MTLHeapTypeAutomatic {
		mtlBuf := h.heap.NewBufferWithLengthOptions(length, h.options)
		if mtlBuf == nil || mtlBuf.GetID() == 0 {
			return nil, fmt.Errorf("alloc automatic buffer (%d bytes): %w", length, ErrOutOfMemory)
		}
		h.activeBuffers++
		h.totalAllocs++
		return &Buffer{
			heap:      h,
			buf:       mtlBuf,
			offset:    mtlBuf.HeapOffset(),
			length:    length,
			allocSize: sa.Size,
			align:     sa.Align,
		}, nil
	}

	offset, reused, cachedBuf, ok := h.takeFreeRegionLocked(sa.Size, sa.Align, length)
	if !ok {
		return nil, fmt.Errorf("alloc placement buffer (%d bytes, aligned %d/%d): %w", length, sa.Size, sa.Align, ErrOutOfMemory)
	}

	mtlBuf := cachedBuf
	bufOffset := offset
	if mtlBuf == nil {
		mtlBuf = h.heap.NewBufferWithLengthOptionsOffset(length, h.options, offset)
		if mtlBuf == nil || mtlBuf.GetID() == 0 {
			h.returnFreeRegionLocked(offset, sa.Size, reused, nil, 0)
			return nil, fmt.Errorf("newBufferWithLength:options:offset: (%d @ %d): %w", length, offset, ErrOutOfMemory)
		}
		bufOffset = mtlBuf.HeapOffset()
	}

	h.activeBuffers++
	h.usedBytes += sa.Size
	h.totalAllocs++
	if reused {
		h.reusedAllocs++
	}

	return &Buffer{
		heap:      h,
		buf:       mtlBuf,
		offset:    bufOffset,
		length:    length,
		allocSize: sa.Size,
		align:     sa.Align,
	}, nil
}

// AllocAt creates a buffer of length bytes at an exact byte offset on a
// placement heap.
//
// Offset must be a multiple of the alignment returned by
// HeapBufferSizeAndAlignWithLengthOptions and fit within the heap's size. If
// the span is currently free in the free list it is reserved; if it overlaps
// an existing or aliased span, AllocAt still succeeds so callers can perform
// explicit offset aliasing.
func (h *Heap) AllocAt(length, offset uint) (*Buffer, error) {
	if h == nil {
		return nil, ErrClosed
	}
	if length == 0 {
		return nil, fmt.Errorf("length 0: %w", ErrInvalidConfig)
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, ErrClosed
	}
	if h.cfg.Type != metal.MTLHeapTypePlacement {
		return nil, fmt.Errorf("alloc at offset %d: %w", offset, ErrWrongHeapType)
	}

	sa := h.sizeAndAlignLocked(length)
	if offset%sa.Align != 0 {
		return nil, fmt.Errorf("offset %d not aligned to %d: %w", offset, sa.Align, ErrInvalidOffset)
	}
	if offset > h.size || sa.Size > h.size-offset {
		return nil, fmt.Errorf("span [%d, %d) exceeds heap size %d: %w", offset, offset+sa.Size, h.size, ErrInvalidOffset)
	}

	carved, reused := h.carveExactRegionLocked(offset, sa.Size)

	mtlBuf := h.heap.NewBufferWithLengthOptionsOffset(length, h.options, offset)
	if mtlBuf == nil || mtlBuf.GetID() == 0 {
		if carved {
			h.returnFreeRegionLocked(offset, sa.Size, reused, nil, 0)
		}
		return nil, fmt.Errorf("newBufferWithLength:options:offset: (%d @ %d): %w", length, offset, ErrOutOfMemory)
	}

	h.activeBuffers++
	h.totalAllocs++
	if carved {
		h.usedBytes += sa.Size
		if reused {
			h.reusedAllocs++
		}
	}

	return &Buffer{
		heap:          h,
		buf:           mtlBuf,
		offset:        mtlBuf.HeapOffset(),
		length:        length,
		allocSize:     sa.Size,
		align:         sa.Align,
		untrackedSpan: !carved,
	}, nil
}

// Free releases b's Metal buffer handle and, for placement heaps, returns its
// aligned span to the free list and coalesces adjacent free spans.
func (h *Heap) Free(b *Buffer) error {
	if h == nil {
		return ErrClosed
	}
	if b == nil || b.heap != h {
		return ErrInvalidBuffer
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return ErrClosed
	}
	if b.freed {
		return ErrInvalidBuffer
	}

	b.freed = true
	releasedBuf := b.buf
	b.buf = nil

	if h.activeBuffers > 0 {
		h.activeBuffers--
	}
	h.totalFrees++

	if h.cfg.Type == metal.MTLHeapTypePlacement && !b.untrackedSpan {
		if h.usedBytes >= b.allocSize {
			h.usedBytes -= b.allocSize
		} else {
			h.usedBytes = 0
		}
		// Cache the placement MTLBuffer handle on the free span for O(1) reuse
		// unless it was marked aliasable (aliased resources cannot be un-aliased).
		if releasedBuf != nil && !b.aliased {
			h.returnFreeRegionLocked(b.offset, b.allocSize, true, releasedBuf, b.length)
			return nil
		}
		if releasedBuf != nil {
			releaseObject(releasedBuf)
		}
		h.returnFreeRegionLocked(b.offset, b.allocSize, true, nil, 0)
		return nil
	}

	if releasedBuf != nil {
		releaseObject(releasedBuf)
	}
	return nil
}

// MakeAliasable marks b's backing memory as aliasable via
// [metal.MTLResource.MakeAliasable].
func (h *Heap) MakeAliasable(b *Buffer) error {
	if h == nil {
		return ErrClosed
	}
	if b == nil || b.heap != h {
		return ErrInvalidBuffer
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return ErrClosed
	}
	if b.freed || b.buf == nil || b.buf.GetID() == 0 {
		return ErrInvalidBuffer
	}

	b.buf.MakeAliasable()
	b.aliased = true
	return nil
}

// SetPurgeable transitions the heap's purgeable state and returns the previous
// state.
//
// Valid states include [metal.MTLPurgeableStateNonVolatile],
// [metal.MTLPurgeableStateVolatile], [metal.MTLPurgeableStateEmpty], and
// [metal.MTLPurgeableStateKeepCurrent].
func (h *Heap) SetPurgeable(state metal.MTLPurgeableState) (metal.MTLPurgeableState, error) {
	if h == nil {
		return 0, ErrClosed
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return 0, ErrClosed
	}
	return h.heap.SetPurgeableState(state), nil
}

// PurgeableState queries the heap's current purgeable state without modifying it.
func (h *Heap) PurgeableState() (metal.MTLPurgeableState, error) {
	return h.SetPurgeable(metal.MTLPurgeableStateKeepCurrent)
}

// Stats returns a snapshot of the heap's memory and allocator statistics.
func (h *Heap) Stats() Stats {
	if h == nil {
		return Stats{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return Stats{}
	}

	st := Stats{
		Size:          h.size,
		AllocatedSize: h.heap.CurrentAllocatedSize(),
		ActiveBuffers: h.activeBuffers,
		FreeBlocks:    len(h.freeList),
		TotalAllocs:   h.totalAllocs,
		TotalFrees:    h.totalFrees,
		ReusedAllocs:  h.reusedAllocs,
	}
	if h.cfg.Type == metal.MTLHeapTypePlacement {
		st.UsedBytes = h.usedBytes
		if h.size >= h.usedBytes {
			st.FreeBytes = h.size - h.usedBytes
		}
	} else {
		st.UsedBytes = h.heap.UsedSize()
		if h.size >= st.UsedBytes {
			st.FreeBytes = h.size - st.UsedBytes
		}
	}
	return st
}

// MTLHeap returns the underlying [metal.MTLHeap], or nil if h is nil or closed.
func (h *Heap) MTLHeap() metal.MTLHeap {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	return h.heap
}

// Type returns the heap's [metal.MTLHeapType].
func (h *Heap) Type() metal.MTLHeapType {
	if h == nil {
		return 0
	}
	return h.cfg.Type
}

// Size returns the heap's total capacity in bytes.
func (h *Heap) Size() uint {
	if h == nil {
		return 0
	}
	return h.size
}

// Close releases the underlying [metal.MTLHeap]. Close is idempotent.
func (h *Heap) Close() error {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	h.closed = true
	for i := range h.freeList {
		if h.freeList[i].cachedBuf != nil {
			releaseObject(h.freeList[i].cachedBuf)
			h.freeList[i].cachedBuf = nil
		}
	}
	h.freeList = nil
	if h.heap != nil {
		releaseObject(h.heap)
		h.heap = nil
	}
	return nil
}

func (h *Heap) takeFreeRegionLocked(size, align, length uint) (offset uint, reused bool, cachedBuf metal.MTLBuffer, ok bool) {
	for i := 0; i < len(h.freeList); i++ {
		r := h.freeList[i]
		aligned := alignUp(r.offset, align)
		if aligned < r.offset {
			continue // overflow
		}
		pad := aligned - r.offset
		if pad > r.size || size > r.size-pad {
			continue
		}

		end := aligned + size
		rEnd := r.offset + r.size
		wasReused := r.reused

		if pad == 0 && end == rEnd && r.cachedBuf != nil && r.cachedLen == length {
			buf := r.cachedBuf
			h.freeList = append(h.freeList[:i], h.freeList[i+1:]...)
			return aligned, wasReused, buf, true
		}

		if r.cachedBuf != nil {
			releaseObject(r.cachedBuf)
		}

		switch {
		case pad == 0 && end == rEnd:
			h.freeList = append(h.freeList[:i], h.freeList[i+1:]...)
		case pad == 0:
			h.freeList[i] = freeRegion{offset: end, size: rEnd - end, reused: wasReused}
		case end == rEnd:
			h.freeList[i] = freeRegion{offset: r.offset, size: pad, reused: wasReused}
		default:
			h.freeList[i] = freeRegion{offset: r.offset, size: pad, reused: wasReused}
			tail := freeRegion{offset: end, size: rEnd - end, reused: wasReused}
			h.freeList = append(h.freeList, freeRegion{})
			copy(h.freeList[i+2:], h.freeList[i+1:])
			h.freeList[i+1] = tail
		}
		return aligned, wasReused, nil, true
	}
	return 0, false, nil, false
}

func (h *Heap) carveExactRegionLocked(offset, size uint) (carved bool, reused bool) {
	end := offset + size
	for i := 0; i < len(h.freeList); i++ {
		r := h.freeList[i]
		rEnd := r.offset + r.size
		if offset < r.offset || end > rEnd {
			continue
		}
		if r.cachedBuf != nil {
			releaseObject(r.cachedBuf)
		}
		wasReused := r.reused
		switch {
		case offset == r.offset && end == rEnd:
			h.freeList = append(h.freeList[:i], h.freeList[i+1:]...)
		case offset == r.offset:
			h.freeList[i] = freeRegion{offset: end, size: rEnd - end, reused: wasReused}
		case end == rEnd:
			h.freeList[i] = freeRegion{offset: r.offset, size: offset - r.offset, reused: wasReused}
		default:
			h.freeList[i] = freeRegion{offset: r.offset, size: offset - r.offset, reused: wasReused}
			tail := freeRegion{offset: end, size: rEnd - end, reused: wasReused}
			h.freeList = append(h.freeList, freeRegion{})
			copy(h.freeList[i+2:], h.freeList[i+1:])
			h.freeList[i+1] = tail
		}
		return true, wasReused
	}
	return false, false
}

func (h *Heap) returnFreeRegionLocked(offset, size uint, reused bool, cachedBuf metal.MTLBuffer, cachedLen uint) {
	if size == 0 {
		if cachedBuf != nil {
			releaseObject(cachedBuf)
		}
		return
	}
	idx := len(h.freeList)
	for i := 0; i < len(h.freeList); i++ {
		if h.freeList[i].offset >= offset {
			idx = i
			break
		}
	}

	h.freeList = append(h.freeList, freeRegion{})
	copy(h.freeList[idx+1:], h.freeList[idx:])
	h.freeList[idx] = freeRegion{
		offset:    offset,
		size:      size,
		reused:    reused,
		cachedBuf: cachedBuf,
		cachedLen: cachedLen,
	}

	// Coalesce with next region.
	if idx+1 < len(h.freeList) {
		cur := h.freeList[idx]
		next := h.freeList[idx+1]
		if cur.offset+cur.size == next.offset {
			if cur.cachedBuf != nil {
				releaseObject(cur.cachedBuf)
			}
			if next.cachedBuf != nil {
				releaseObject(next.cachedBuf)
			}
			h.freeList[idx] = freeRegion{
				offset: cur.offset,
				size:   cur.size + next.size,
				reused: cur.reused || next.reused,
			}
			h.freeList = append(h.freeList[:idx+1], h.freeList[idx+2:]...)
		}
	}

	// Coalesce with previous region.
	if idx > 0 {
		prev := h.freeList[idx-1]
		cur := h.freeList[idx]
		if prev.offset+prev.size == cur.offset {
			if prev.cachedBuf != nil {
				releaseObject(prev.cachedBuf)
			}
			if cur.cachedBuf != nil {
				releaseObject(cur.cachedBuf)
			}
			h.freeList[idx-1] = freeRegion{
				offset: prev.offset,
				size:   prev.size + cur.size,
				reused: prev.reused || cur.reused,
			}
			h.freeList = append(h.freeList[:idx], h.freeList[idx+1:]...)
		}
	}
}

func alignUp(v, align uint) uint {
	if align <= 1 {
		return v
	}
	rem := v % align
	if rem == 0 {
		return v
	}
	return v + (align - rem)
}

func releaseObject(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

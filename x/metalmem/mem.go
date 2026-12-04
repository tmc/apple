//go:build darwin

package metalmem

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// Element constrains [Slice] to fixed-width numeric types containing no Go
// pointers.
//
// Platform-sized int and uint are excluded because Metal Shading Language uses
// fixed-width integer types.
type Element interface {
	~int8 | ~uint8 | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64 | ~float32 | ~float64
}

// Slice is a typed, contiguous run of elements in Apple unified memory.
//
// A Slice is a value: copying one shares the underlying MTLBuffer rather than
// duplicating it, and so does [Slice.Slice]. Every copy shares one owner, so
// the buffer is released by the first [Slice.Close] and later calls are no-ops.
//
// The zero Slice has no buffer and no elements. [Slice.Buffer] returns nil for
// it, which binds a null pointer into a kernel's argument table, so a kernel
// that accepts an optional input can be given a zero Slice directly.
type Slice[T Element] struct {
	buf   metal.MTLBuffer
	off   int // element offset of the first element within buf
	len   int
	cap   int
	owner *owner
}

// owner releases the resources behind one buffer exactly once. Slices derived
// from an allocation share its owner, so closing any of them releases the
// allocation and closing the rest is a no-op.
type owner struct {
	once     sync.Once
	released atomic.Bool
	buf      metal.MTLBuffer
	charge   *charge
}

func (o *owner) release() {
	if o == nil {
		return
	}
	o.once.Do(func() {
		o.released.Store(true)
		if o.buf != nil && o.buf.GetID() != 0 {
			objectivec.ObjectFromID(o.buf.GetID()).Release()
		}
		o.charge.release()
	})
}

// onMMapUnmap is an optional test hook invoked after syscall.Munmap completes.
var onMMapUnmap atomic.Pointer[func()]

func validateDevice(dev metal.MTLDevice) error {
	if dev == nil || dev.GetID() == 0 {
		return errors.New("metalmem: nil device")
	}
	return nil
}

func elemSizeOf[T Element]() uintptr {
	var zero T
	return unsafe.Sizeof(zero)
}

// byteLen returns the number of bytes needed for count elements, rejecting
// negative counts and sizes that overflow int.
func byteLen(count int, elemSize uintptr) (int, error) {
	if count < 0 {
		return 0, fmt.Errorf("negative allocation count %d", count)
	}
	const maxInt = int(^uint(0) >> 1)
	if uintptr(count) > uintptr(maxInt)/elemSize {
		return 0, fmt.Errorf("allocation size overflows for %d elements", count)
	}
	return int(uintptr(count) * elemSize), nil
}

// Alloc allocates a [Slice] of count elements in shared unified memory.
// A count of zero allocates no Metal buffer and returns the zero Slice.
func Alloc[T Element](dev metal.MTLDevice, count int) (Slice[T], error) {
	return alloc[T](dev, count, nil)
}

func alloc[T Element](dev metal.MTLDevice, count int, tracker *Tracker) (Slice[T], error) {
	if err := validateDevice(dev); err != nil {
		return Slice[T]{}, err
	}
	elemSize := elemSizeOf[T]()
	totalBytes, err := byteLen(count, elemSize)
	if err != nil {
		return Slice[T]{}, fmt.Errorf("metalmem: %w", err)
	}
	if count == 0 {
		return Slice[T]{}, nil
	}
	if maxLen := dev.MaxBufferLength(); maxLen > 0 && uint64(totalBytes) > uint64(maxLen) {
		return Slice[T]{}, fmt.Errorf("metalmem: allocation length %d exceeds Metal maximum %d", totalBytes, maxLen)
	}
	buf := dev.NewBufferWithLengthOptions(uint(totalBytes), metal.MTLResourceStorageModeShared)
	if buf == nil || buf.GetID() == 0 {
		return Slice[T]{}, fmt.Errorf("metalmem: alloc %d elements (%d bytes) failed", count, totalBytes)
	}
	return newSlice[T](buf, count, tracker.acquire(uint64(totalBytes))), nil
}

// AllocFromSlice allocates a [Slice] holding a copy of data in shared unified
// memory. An empty data slice allocates no Metal buffer and returns the zero
// Slice.
func AllocFromSlice[T Element](dev metal.MTLDevice, data []T) (Slice[T], error) {
	return allocFromSlice[T](dev, data, nil)
}

func allocFromSlice[T Element](dev metal.MTLDevice, data []T, tracker *Tracker) (Slice[T], error) {
	if err := validateDevice(dev); err != nil {
		return Slice[T]{}, err
	}
	if len(data) == 0 {
		return Slice[T]{}, nil
	}
	elemSize := elemSizeOf[T]()
	totalBytes, err := byteLen(len(data), elemSize)
	if err != nil {
		return Slice[T]{}, fmt.Errorf("metalmem: %w", err)
	}
	if maxLen := dev.MaxBufferLength(); maxLen > 0 && uint64(totalBytes) > uint64(maxLen) {
		return Slice[T]{}, fmt.Errorf("metalmem: allocation length %d exceeds Metal maximum %d", totalBytes, maxLen)
	}
	buf := dev.NewBufferWithBytesLengthOptions(unsafe.Pointer(&data[0]), uint(totalBytes), metal.MTLResourceStorageModeShared)
	runtime.KeepAlive(data)
	if buf == nil || buf.GetID() == 0 {
		return Slice[T]{}, fmt.Errorf("metalmem: alloc buffer for %d elements failed", len(data))
	}
	return newSlice[T](buf, len(data), tracker.acquire(uint64(totalBytes))), nil
}

// AllocMMapZeroCopy maps count elements of f starting at byte offset and wraps
// the mapping in a shared Metal buffer without copying.
//
// The mapping is private (MAP_PRIVATE), so host or GPU writes do not modify the
// underlying file. Offset must be non-negative and aligned to the byte size of
// T, and the requested byte range must lie within the current file size. Offset
// need not be page-aligned: the mapping starts at the preceding page boundary
// and the returned Slice reports its byte offset through [Slice.Offset].
//
// The mapping is unmapped from Metal's buffer deallocator block when the
// underlying MTLBuffer is deallocated, so calling [Slice.Close] while an
// in-flight command buffer still retains the buffer will not unmap pages out
// from under the GPU.
func AllocMMapZeroCopy[T Element](dev metal.MTLDevice, f *os.File, offset int64, count int) (Slice[T], error) {
	if err := validateDevice(dev); err != nil {
		return Slice[T]{}, err
	}
	if f == nil {
		return Slice[T]{}, errors.New("metalmem: nil mmap file")
	}
	if offset < 0 {
		return Slice[T]{}, fmt.Errorf("metalmem: negative mmap offset %d", offset)
	}
	elemSize := elemSizeOf[T]()
	totalBytes, err := byteLen(count, elemSize)
	if err != nil {
		return Slice[T]{}, fmt.Errorf("metalmem: %w", err)
	}
	if offset%int64(elemSize) != 0 {
		return Slice[T]{}, fmt.Errorf("metalmem: mmap offset %d is not aligned for element size %d", offset, elemSize)
	}
	info, err := f.Stat()
	if err != nil {
		return Slice[T]{}, fmt.Errorf("metalmem: stat mmap file: %w", err)
	}
	fileSize := info.Size()
	if offset > fileSize || int64(totalBytes) > fileSize-offset {
		return Slice[T]{}, fmt.Errorf("metalmem: mmap range [%d:%d] exceeds file size %d", offset, offset+int64(totalBytes), fileSize)
	}
	if count == 0 {
		return Slice[T]{}, nil
	}

	page := os.Getpagesize()
	mapOffset := offset &^ int64(page-1)
	delta := int(offset - mapOffset)
	const maxInt = int(^uint(0) >> 1)
	if totalBytes > maxInt-delta-(page-1) {
		return Slice[T]{}, errors.New("metalmem: mmap length overflows int")
	}
	mappedBytes := (delta + totalBytes + page - 1) &^ (page - 1)
	if maxLen := dev.MaxBufferLength(); maxLen > 0 && uint64(mappedBytes) > uint64(maxLen) {
		return Slice[T]{}, fmt.Errorf("metalmem: mapped length %d exceeds Metal maximum %d", mappedBytes, maxLen)
	}

	data, err := syscall.Mmap(int(f.Fd()), mapOffset, mappedBytes, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE)
	runtime.KeepAlive(f)
	if err != nil {
		return Slice[T]{}, fmt.Errorf("metalmem: mmap file: %w", err)
	}

	var unmapOnce sync.Once
	unmap := func() {
		unmapOnce.Do(func() {
			_ = syscall.Munmap(data)
			if hook := onMMapUnmap.Load(); hook != nil {
				(*hook)()
			}
		})
	}
	// Pass the deallocator block directly via objc.Send instead of the
	// generated wrapper, which currently double-releases the block between
	// AssociateBlockWithReceiver and its deferred cleanup.
	deallocBlock := objc.NewBlock(func(_ objc.Block, _ unsafe.Pointer, _ uint) {
		unmap()
	})
	bufID := objc.Send[objc.ID](
		dev.GetID(),
		objc.Sel("newBufferWithBytesNoCopy:length:options:deallocator:"),
		unsafe.Pointer(&data[0]),
		uint(mappedBytes),
		metal.MTLResourceStorageModeShared,
		objc.ID(deallocBlock),
	)
	deallocBlock.Release()
	if bufID == 0 {
		unmap()
		return Slice[T]{}, fmt.Errorf("metalmem: create Metal buffer from mapping of %d bytes failed", totalBytes)
	}
	buf := metal.MTLBufferObjectFromID(bufID)
	if buf.Contents() != unsafe.Pointer(&data[0]) {
		objectivec.ObjectFromID(buf.GetID()).Release()
		unmap()
		return Slice[T]{}, errors.New("metalmem: Metal buffer does not alias mapping")
	}
	s := newSlice[T](buf, count, nil)
	s.off = delta / int(elemSize)
	return s, nil
}

// newSlice wraps a freshly created buffer owned by the returned Slice.
func newSlice[T Element](buf metal.MTLBuffer, count int, charge *charge) Slice[T] {
	return Slice[T]{
		buf:   buf,
		len:   count,
		cap:   count,
		owner: &owner{buf: buf, charge: charge},
	}
}

// Buffer returns the underlying MTLBuffer, or nil for the zero or closed Slice.
// Bind it at [Slice.Offset], not at zero.
func (s Slice[T]) Buffer() metal.MTLBuffer {
	if s.owner != nil && s.owner.released.Load() {
		return nil
	}
	return s.buf
}

// Offset returns the byte offset of the slice's first element within
// [Slice.Buffer]. It may be non-zero for slices created by [Slice.Slice] or
// [AllocMMapZeroCopy].
func (s Slice[T]) Offset() uint {
	return uint(uintptr(s.off) * elemSizeOf[T]())
}

// Len returns the number of elements in the slice.
func (s Slice[T]) Len() int {
	return s.len
}

// Cap returns the number of elements from the slice's first element to the end
// of the allocation.
func (s Slice[T]) Cap() int {
	return s.cap
}

// ByteLen returns the number of bytes occupied by the slice's elements.
func (s Slice[T]) ByteLen() int {
	return int(uintptr(s.len) * elemSizeOf[T]())
}

// Close releases the allocation the slice came from. Every slice derived from
// one allocation shares its owner, so the first Close releases the underlying
// buffer and subsequent calls are no-ops. Closing the zero Slice is a no-op.
func (s Slice[T]) Close() error {
	s.owner.release()
	return nil
}

// HostSlice returns a Go slice aliasing the unified buffer, or nil if the slice
// is empty or closed. Writes through the returned slice are visible to the GPU.
//
// Lifetime: the returned Go slice points directly into non-Go Metal buffer
// memory and is valid only while the Slice (and any owning [Arena]) has not
// been closed and no GPU command buffer is concurrently accessing the memory.
// Using the returned slice after [Slice.Close] is a use-after-free. Prefer
// [Slice.CopyFromHost] and [Slice.CopyToHost] when direct aliasing is not
// required.
func (s Slice[T]) HostSlice() []T {
	if s.owner != nil && s.owner.released.Load() {
		return nil
	}
	if s.len == 0 || s.buf == nil || s.buf.GetID() == 0 {
		return nil
	}
	ptr := s.buf.Contents()
	if ptr == nil {
		return nil
	}
	return unsafe.Slice((*T)(unsafe.Add(ptr, s.Offset())), s.len)
}

// Slice returns the elements of s in [low:high]. The result shares s's
// allocation and owner, and reports its position within the buffer through
// [Slice.Offset].
func (s Slice[T]) Slice(low, high int) (Slice[T], error) {
	if s.owner != nil && s.owner.released.Load() {
		return Slice[T]{}, errors.New("metalmem: slice of closed allocation")
	}
	if low < 0 || high < low || high > s.cap {
		return Slice[T]{}, fmt.Errorf("metalmem: slice bounds out of range [%d:%d] with cap %d", low, high, s.cap)
	}
	sub := s
	sub.off = s.off + low
	sub.len = high - low
	sub.cap = s.cap - low
	return sub, nil
}

// CopyFromHost copies src into the slice. It reports an error if the slice is
// closed or src is longer than the slice.
func (s Slice[T]) CopyFromHost(src []T) error {
	if s.owner != nil && s.owner.released.Load() {
		return errors.New("metalmem: copy to closed allocation")
	}
	if len(src) == 0 {
		return nil
	}
	if len(src) > s.len {
		return fmt.Errorf("metalmem: source length %d exceeds destination length %d", len(src), s.len)
	}
	dst := s.HostSlice()
	if dst == nil {
		return errors.New("metalmem: buffer contents pointer is nil")
	}
	copy(dst, src)
	return nil
}

// CopyToHost copies the slice into dst. It reports an error if the slice is
// closed or dst is shorter than the slice.
func (s Slice[T]) CopyToHost(dst []T) error {
	if s.owner != nil && s.owner.released.Load() {
		return errors.New("metalmem: copy from closed allocation")
	}
	if s.len == 0 {
		return nil
	}
	if len(dst) < s.len {
		return fmt.Errorf("metalmem: destination length %d smaller than source length %d", len(dst), s.len)
	}
	src := s.HostSlice()
	if src == nil {
		return errors.New("metalmem: buffer contents pointer is nil")
	}
	copy(dst, src)
	return nil
}

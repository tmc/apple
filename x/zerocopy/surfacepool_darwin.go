//go:build darwin

package zerocopy

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

// SurfacePool manages reusable zero-copy IOSurface <-> MTLBuffer slabs and a
// bridged MTLSharedEvent / IOSurfaceSharedEvent pair for cross-engine hardware
// synchronization (such as Metal GPU <-> ANE).
//
// A zero SurfacePool is not usable; create one with [NewSurfacePool].
type SurfacePool struct {
	mu       sync.Mutex
	device   metal.MTLDeviceObject
	ioEvent  iosurface.IOSurfaceSharedEvent
	mtlEvent metal.MTLSharedEventObject
	counter  atomic.Uint64
	free     map[int][]*SurfaceSlab
	closed   bool
}

// SurfaceSlab pairs an IOSurface with a zero-copy Metal buffer aliasing the
// same physical pages.
//
// Slabs returned by [SurfacePool.Acquire] are owned by the pool and should be
// returned with [SurfaceSlab.Release] for reuse. Slabs returned by
// [SurfacePool.Wrap] borrow a caller-owned IOSurface and release only the
// Metal buffer wrapper on [SurfaceSlab.Close].
type SurfaceSlab struct {
	pool    *SurfacePool
	surface iosurface.IOSurfaceRef
	buffer  metal.MTLBufferObject
	size    int
	poolKey int
	owned   bool

	mu     sync.Mutex
	inPool bool
	closed bool
}

// NewSurfacePool creates a SurfacePool bound to device. If device is zero, the
// system default Metal device is opened.
func NewSurfacePool(device metal.MTLDeviceObject) (*SurfacePool, error) {
	if device.GetID() == 0 {
		device = metal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			return nil, fmt.Errorf("zerocopy: no Metal device available")
		}
	}

	ioEv := iosurface.NewIOSurfaceSharedEvent()
	if ioEv.ID == 0 {
		return nil, fmt.Errorf("zerocopy: failed to create IOSurfaceSharedEvent")
	}
	port := ioEv.EventPort()
	if port == 0 {
		ioEv.Release()
		return nil, fmt.Errorf("zerocopy: IOSurfaceSharedEvent has zero Mach port")
	}
	mtlEv := device.NewSharedEventWithMachPort(port)
	if mtlEv == nil || mtlEv.GetID() == 0 {
		ioEv.Release()
		return nil, fmt.Errorf("zerocopy: failed to bridge MTLSharedEvent from port %d", port)
	}

	return &SurfacePool{
		device:   device,
		ioEvent:  ioEv,
		mtlEvent: metal.MTLSharedEventObjectFromID(mtlEv.GetID()),
		free:     make(map[int][]*SurfaceSlab),
	}, nil
}

// Device returns the Metal device associated with the pool.
func (p *SurfacePool) Device() metal.MTLDeviceObject { return p.device }

// MetalEvent returns the Metal-side shared event backed by [SurfacePool.EventPort].
func (p *SurfacePool) MetalEvent() metal.MTLSharedEventObject { return p.mtlEvent }

// SharedEvent returns the IOSurface-side shared event backed by [SurfacePool.EventPort].
func (p *SurfacePool) SharedEvent() iosurface.IOSurfaceSharedEvent { return p.ioEvent }

// EventPort returns the Mach port shared by [SurfacePool.MetalEvent] and
// [SurfacePool.SharedEvent].
func (p *SurfacePool) EventPort() uint32 {
	if p == nil || p.ioEvent.ID == 0 {
		return 0
	}
	return p.ioEvent.EventPort()
}

// NextEventValue atomically increments and returns the next monotonic shared
// event value, starting at 1.
func (p *SurfacePool) NextEventValue() uint64 {
	return p.counter.Add(1)
}

// SignaledValue returns the current signaled value of the shared event.
func (p *SurfacePool) SignaledValue() uint64 {
	if p == nil || p.ioEvent.ID == 0 {
		return 0
	}
	return p.ioEvent.SignaledValue()
}

// Acquire returns a zero-copy SurfaceSlab with at least size bytes of shared
// IOSurface / MTLBuffer backing storage. When a matching slab is available in
// the pool it is reused without allocating a new IOSurface.
func (p *SurfacePool) Acquire(size int) (*SurfaceSlab, error) {
	if p == nil {
		return nil, fmt.Errorf("zerocopy: surface pool is nil")
	}
	if size <= 0 {
		return nil, fmt.Errorf("zerocopy: slab size %d must be positive", size)
	}

	allocSize := align64(size)

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, fmt.Errorf("zerocopy: surface pool is closed")
	}
	if list := p.free[allocSize]; len(list) > 0 {
		slab := list[len(list)-1]
		p.free[allocSize] = list[:len(list)-1]
		p.mu.Unlock()
		slab.mu.Lock()
		slab.inPool = false
		slab.mu.Unlock()
		return slab, nil
	}
	p.mu.Unlock()

	surf, err := createLinearSurface(allocSize)
	if err != nil {
		return nil, err
	}
	buf, actualSize, err := wrapSurfaceAsMetalBuffer(p.device, surf)
	if err != nil {
		cfRelease(uintptr(surf))
		return nil, err
	}
	return &SurfaceSlab{
		pool:    p,
		surface: surf,
		buffer:  buf,
		size:    actualSize,
		poolKey: allocSize,
		owned:   true,
	}, nil
}

// Wrap wraps an externally owned IOSurfaceRef as a zero-copy SurfaceSlab.
// Closing the returned slab releases the Metal buffer wrapper but does not
// release surface.
func (p *SurfacePool) Wrap(surface iosurface.IOSurfaceRef) (*SurfaceSlab, error) {
	if p == nil {
		return nil, fmt.Errorf("zerocopy: surface pool is nil")
	}
	if surface == 0 {
		return nil, fmt.Errorf("zerocopy: IOSurfaceRef is zero")
	}
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return nil, fmt.Errorf("zerocopy: surface pool is closed")
	}

	buf, actualSize, err := wrapSurfaceAsMetalBuffer(p.device, surface)
	if err != nil {
		return nil, err
	}
	return &SurfaceSlab{
		pool:    p,
		surface: surface,
		buffer:  buf,
		size:    actualSize,
		owned:   false,
	}, nil
}

// Close releases all pooled free slabs and the pool's shared events.
// Calling Close multiple times is safe.
func (p *SurfacePool) Close() error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	free := p.free
	p.free = nil
	mtlEv := p.mtlEvent
	p.mtlEvent = metal.MTLSharedEventObject{}
	ioEv := p.ioEvent
	p.ioEvent = iosurface.IOSurfaceSharedEvent{}
	p.mu.Unlock()

	for _, list := range free {
		for _, slab := range list {
			slab.Close()
		}
	}
	if mtlEv.GetID() != 0 {
		objectivec.ObjectFromID(mtlEv.GetID()).Release()
	}
	if ioEv.ID != 0 {
		ioEv.Release()
	}
	return nil
}

// Surface returns the underlying IOSurfaceRef.
func (s *SurfaceSlab) Surface() iosurface.IOSurfaceRef {
	if s == nil {
		return 0
	}
	return s.surface
}

// Buffer returns the zero-copy Metal buffer aliasing the IOSurface pages.
func (s *SurfaceSlab) Buffer() metal.MTLBufferObject {
	if s == nil {
		return metal.MTLBufferObject{}
	}
	return s.buffer
}

// Size returns the allocation size of the slab in bytes.
func (s *SurfaceSlab) Size() int {
	if s == nil {
		return 0
	}
	return s.size
}

// Bytes returns a byte slice backed by the Metal buffer's shared memory.
// Returns nil if the slab is closed or has no contents pointer.
func (s *SurfaceSlab) Bytes() []byte {
	if s == nil || s.buffer.GetID() == 0 || s.size <= 0 {
		return nil
	}
	ptr := s.buffer.Contents()
	if ptr == nil {
		return nil
	}
	return unsafe.Slice((*byte)(ptr), s.size)
}

// Verify proves via [Check] that the slab's IOSurface and MTLBuffer alias the
// same physical memory, restoring the original bytes before returning.
func (s *SurfaceSlab) Verify() error {
	if s == nil || s.surface == 0 || s.buffer.GetID() == 0 {
		return fmt.Errorf("zerocopy: slab is closed or uninitialized")
	}
	if rc := iosurface.IOSurfaceLock(s.surface, 0, nil); rc != 0 {
		return fmt.Errorf("zerocopy: IOSurfaceLock failed (rc=%d)", rc)
	}
	defer iosurface.IOSurfaceUnlock(s.surface, 0, nil)

	base := iosurface.IOSurfaceGetBaseAddress(s.surface)
	if base == nil {
		return fmt.Errorf("zerocopy: IOSurface base address is nil")
	}
	alloc := int(iosurface.IOSurfaceGetAllocSize(s.surface))
	if alloc <= 0 {
		return fmt.Errorf("zerocopy: IOSurface alloc size is %d", alloc)
	}
	mtlPtr := s.buffer.Contents()
	if mtlPtr == nil {
		return fmt.Errorf("zerocopy: MTLBuffer contents is nil")
	}
	surfBytes := unsafe.Slice((*byte)(base), alloc)
	mtlBytes := unsafe.Slice((*byte)(mtlPtr), s.buffer.Length())
	return Check(surfBytes, mtlBytes)
}

// Release returns an owned slab to its SurfacePool for reuse. If the slab is
// not owned (created via [SurfacePool.Wrap]) or the pool is already closed,
// Release closes the slab. Calling Release multiple times is safe and
// idempotent.
func (s *SurfaceSlab) Release() {
	if s == nil {
		return
	}
	if !s.owned || s.pool == nil {
		s.Close()
		return
	}
	s.mu.Lock()
	if s.closed || s.inPool {
		s.mu.Unlock()
		return
	}
	s.inPool = true
	s.mu.Unlock()

	p := s.pool
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		s.Close()
		return
	}
	p.free[s.poolKey] = append(p.free[s.poolKey], s)
	p.mu.Unlock()
}

// Close releases the Metal buffer wrapper and, if the slab owns its IOSurface,
// releases the IOSurfaceRef. Calling Close multiple times is safe.
func (s *SurfaceSlab) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	buf := s.buffer
	s.buffer = metal.MTLBufferObject{}
	surf := s.surface
	s.surface = 0
	owned := s.owned
	s.mu.Unlock()

	if buf.GetID() != 0 {
		objectivec.ObjectFromID(buf.GetID()).Release()
	}
	if owned && surf != 0 {
		cfRelease(uintptr(surf))
	}
	return nil
}

func align64(n int) int {
	const align = 64
	return (n + align - 1) &^ (align - 1)
}

func createLinearSurface(allocSize int) (iosurface.IOSurfaceRef, error) {
	keys := [6]corefoundation.CFStringRef{
		cfString("IOSurfaceWidth"),
		cfString("IOSurfaceHeight"),
		cfString("IOSurfaceBytesPerElement"),
		cfString("IOSurfaceBytesPerRow"),
		cfString("IOSurfaceAllocSize"),
		cfString("IOSurfacePixelFormat"),
	}
	values := [6]corefoundation.CFNumberRef{
		cfInt(allocSize),
		cfInt(1),
		cfInt(1),
		cfInt(allocSize),
		cfInt(allocSize),
		cfInt(0),
	}
	dict := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&values[0]),
		len(keys),
		nil,
		nil,
	)
	surf := iosurface.IOSurfaceCreate(corefoundation.CFDictionaryRef(dict))
	cfRelease(uintptr(dict))
	for i := range keys {
		cfRelease(uintptr(keys[i]))
		cfRelease(uintptr(values[i]))
	}
	if surf == 0 {
		return 0, fmt.Errorf("zerocopy: IOSurfaceCreate(%d bytes) failed", allocSize)
	}
	return surf, nil
}

func wrapSurfaceAsMetalBuffer(device metal.MTLDeviceObject, surf iosurface.IOSurfaceRef) (metal.MTLBufferObject, int, error) {
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	if base == nil {
		return metal.MTLBufferObject{}, 0, fmt.Errorf("zerocopy: IOSurface base address is nil")
	}
	alloc := int(iosurface.IOSurfaceGetAllocSize(surf))
	if alloc <= 0 {
		return metal.MTLBufferObject{}, 0, fmt.Errorf("zerocopy: IOSurface alloc size is %d", alloc)
	}
	buf := device.NewBufferWithBytesNoCopyLengthOptionsDeallocator(
		base,
		uint(alloc),
		metal.MTLResourceStorageModeShared,
		nil, // IOSurface owns the backing pages
	)
	if buf == nil || buf.GetID() == 0 {
		return metal.MTLBufferObject{}, 0, fmt.Errorf("zerocopy: NewBufferWithBytesNoCopy(%d bytes) failed", alloc)
	}
	return metal.MTLBufferObjectFromID(buf.GetID()), alloc, nil
}

var (
	cfOnce      sync.Once
	cfReleaseFn func(uintptr)
)

func cfRelease(ref uintptr) {
	if ref == 0 {
		return
	}
	cfOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&cfReleaseFn, lib, "CFRelease")
	})
	if cfReleaseFn != nil {
		cfReleaseFn(ref)
	}
}

func cfString(s string) corefoundation.CFStringRef {
	return corefoundation.CFStringCreateWithCString(0, s, 0x08000100) // kCFStringEncodingUTF8
}

func cfInt(v int) corefoundation.CFNumberRef {
	val := int64(v)
	return corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt64Type, unsafe.Pointer(&val))
}

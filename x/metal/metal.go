//go:build darwin

package metal

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	apple "github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

// ErrClosed is returned by operations on a closed [Device] or [Compiler].
var ErrClosed = errors.New("metal: closed")

// Device represents an Apple Metal GPU device and its default command queue.
// The zero value is not usable; construct one with [NewDevice] or [WrapDevice].
type Device struct {
	mu     sync.RWMutex
	closed bool
	raw    apple.MTLDevice
	queue  apple.MTLCommandQueue
}

// NewDevice returns the system default Metal GPU device.
func NewDevice() (*Device, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dev := apple.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, errors.New("metal: no default Metal device found")
	}
	queue := dev.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		objectivec.ObjectFromID(dev.GetID()).Release()
		return nil, errors.New("metal: failed creating command queue")
	}
	return &Device{
		raw:   dev,
		queue: queue,
	}, nil
}

// WrapDevice adopts an existing Metal device, retaining it and creating a
// command queue so that [Device.Close] can safely release its own reference
// without invalidating the caller's reference.
func WrapDevice(raw apple.MTLDevice) (*Device, error) {
	if raw == nil || raw.GetID() == 0 {
		return nil, errors.New("metal: nil or uninitialized Metal device")
	}
	queue := raw.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		return nil, errors.New("metal: failed creating command queue")
	}
	objectivec.ObjectFromID(raw.GetID()).Retain()
	return &Device{
		raw:   raw,
		queue: queue,
	}, nil
}

// Name returns the device name, or an empty string if the device is nil or closed.
func (d *Device) Name() string {
	if d == nil {
		return ""
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed || d.raw == nil || d.raw.GetID() == 0 {
		return ""
	}
	return d.raw.Name()
}

// Raw returns the underlying Metal device. The result is borrowed and remains
// valid only until [Device.Close]. Raw must not run concurrently with Close.
func (d *Device) Raw() apple.MTLDevice {
	if d == nil {
		return nil
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.raw
}

// Queue returns the device's borrowed default command queue. It returns nil
// after [Device.Close]. Before Close it is non-nil because [NewDevice] and
// [WrapDevice] reject a device that cannot create a queue. The result must not
// be used concurrently with Close.
func (d *Device) Queue() apple.MTLCommandQueue {
	if d == nil {
		return nil
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.queue
}

// Close releases the command queue and Metal device. It is idempotent. The
// caller must complete all command buffers and release device-derived objects
// before calling Close. Close waits for Device methods already in progress;
// borrowed values returned by [Device.Raw] and [Device.Queue] must not be used
// concurrently with Close.
func (d *Device) Close() error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	if d.queue != nil && d.queue.GetID() != 0 {
		objectivec.ObjectFromID(d.queue.GetID()).Release()
	}
	if d.raw != nil && d.raw.GetID() != 0 {
		objectivec.ObjectFromID(d.raw.GetID()).Release()
	}
	d.queue = nil
	d.raw = nil
	return nil
}

// CompileLibrary compiles MSL source into a library owned by the caller. The
// caller must release the library after creating its functions and pipelines.
func (d *Device) CompileLibrary(source string) (apple.MTLLibrary, error) {
	if d == nil {
		return nil, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return nil, ErrClosed
	}
	lib, err := d.raw.NewLibraryWithSourceOptionsError(source, apple.MTLCompileOptions{})
	if err != nil {
		return nil, fmt.Errorf("metal: compile MSL library: %w", err)
	}
	if lib == nil || lib.GetID() == 0 {
		return nil, errors.New("metal: compile MSL library: nil library")
	}
	return lib, nil
}

// NewComputePipeline creates a pipeline owned by the caller. The temporary
// function used to create the pipeline is released before the method returns.
func (d *Device) NewComputePipeline(lib apple.MTLLibrary, name string) (apple.MTLComputePipelineState, error) {
	if d == nil {
		return nil, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return nil, ErrClosed
	}
	if lib == nil || lib.GetID() == 0 {
		return nil, errors.New("metal: nil or uninitialized library")
	}
	fn := lib.NewFunctionWithName(name)
	if fn == nil || fn.GetID() == 0 {
		return nil, fmt.Errorf("metal: kernel function %q not found in library", name)
	}
	defer objectivec.ObjectFromID(fn.GetID()).Release()
	pso, err := d.raw.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		return nil, fmt.Errorf("metal: create compute pipeline for %q: %w", name, err)
	}
	if pso == nil || pso.GetID() == 0 {
		return nil, fmt.Errorf("metal: create compute pipeline for %q: nil pipeline", name)
	}
	return pso, nil
}

// AllocBuffer allocates a shared Metal buffer owned by the caller.
// A negative byte count returns an error. A byte count of 0 allocates a
// 4-byte placeholder buffer because Metal rejects zero-length buffers.
func (d *Device) AllocBuffer(bytes int) (apple.MTLBuffer, error) {
	if d == nil {
		return nil, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return nil, ErrClosed
	}
	if bytes < 0 {
		return nil, fmt.Errorf("metal: negative buffer size %d", bytes)
	}
	allocBytes := bytes
	if allocBytes == 0 {
		allocBytes = 4
	}
	buf := d.raw.NewBufferWithLengthOptions(uint(allocBytes), apple.MTLResourceStorageModeShared)
	if buf == nil || buf.GetID() == 0 {
		return nil, fmt.Errorf("metal: alloc buffer with %d bytes failed", allocBytes)
	}
	return buf, nil
}

// AllocBufferBytes copies host data into a shared Metal buffer owned by the
// caller. If data is empty, it allocates a 4-byte placeholder buffer.
func (d *Device) AllocBufferBytes(data []byte) (apple.MTLBuffer, error) {
	if len(data) == 0 {
		return d.AllocBuffer(0)
	}
	if d == nil {
		return nil, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return nil, ErrClosed
	}
	buf := d.raw.NewBufferWithBytesLengthOptions(unsafe.Pointer(&data[0]), uint(len(data)), apple.MTLResourceStorageModeShared)
	runtime.KeepAlive(data)
	if buf == nil || buf.GetID() == 0 {
		return nil, fmt.Errorf("metal: alloc buffer with %d bytes failed", len(data))
	}
	return buf, nil
}

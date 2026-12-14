//go:build darwin

package xpctensor

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/zerocopy"
	"github.com/tmc/apple/xpc"
)

var (
	// ErrNotFound is returned when a requested tensor name is not registered
	// with the broker.
	ErrNotFound = errors.New("xpctensor: tensor not found")

	// ErrClosed is returned when an operation is attempted on a closed Broker
	// or Client.
	ErrClosed = errors.New("xpctensor: closed")
)

// DType identifies the scalar element type of a shared tensor.
type DType string

const (
	DTypeFloat16  DType = "float16"
	DTypeBFloat16 DType = "bfloat16"
	DTypeFloat32  DType = "float32"
	DTypeInt8     DType = "int8"
	DTypeUInt8    DType = "uint8"
	DTypeInt32    DType = "int32"
	DTypeInt64    DType = "int64"
)

// ElementSize returns the byte width of a single element of d, or 0 if d is
// empty or unrecognized.
func (d DType) ElementSize() int {
	switch d {
	case DTypeInt8, DTypeUInt8:
		return 1
	case DTypeFloat16, DTypeBFloat16:
		return 2
	case DTypeFloat32, DTypeInt32:
		return 4
	case DTypeInt64:
		return 8
	default:
		return 0
	}
}

// TensorDesc describes the logical metadata of a named shared tensor.
type TensorDesc struct {
	Name       string
	Shape      []int64
	DType      DType
	ByteLength int64
}

// Validate checks that d has a non-empty name, a positive byte length,
// non-negative shape dimensions, and a consistent element count when both
// Shape and a known DType are provided.
func (d TensorDesc) Validate() error {
	if d.Name == "" {
		return errors.New("xpctensor: tensor name is empty")
	}
	if d.ByteLength <= 0 {
		return fmt.Errorf("xpctensor: tensor %q byte length %d must be positive", d.Name, d.ByteLength)
	}
	if len(d.Shape) > 0 {
		elems := int64(1)
		for i, dim := range d.Shape {
			if dim <= 0 {
				return fmt.Errorf("xpctensor: tensor %q shape[%d]=%d must be positive", d.Name, i, dim)
			}
			if dim > math.MaxInt64/elems {
				return fmt.Errorf("xpctensor: tensor %q shape overflows int64", d.Name)
			}
			elems *= dim
		}
		if es := d.DType.ElementSize(); es > 0 {
			if elems > math.MaxInt64/int64(es) {
				return fmt.Errorf("xpctensor: tensor %q shape*dtype overflows int64", d.Name)
			}
			want := elems * int64(es)
			if d.ByteLength < want {
				return fmt.Errorf("xpctensor: tensor %q byte length %d < shape*dtype (%d)", d.Name, d.ByteLength, want)
			}
		}
	}
	return nil
}

func cloneDesc(d TensorDesc) TensorDesc {
	out := d
	if len(d.Shape) > 0 {
		out.Shape = append([]int64(nil), d.Shape...)
	}
	return out
}

// EncodeSurface wraps surf in an XPC object holding a Mach send right to the
// IOSurface via IOSurfaceCreateXPCObject.
//
// The caller owns the returned xpc.Xpc_object_t and must release it with
// [ReleaseXPCObject] when finished.
func EncodeSurface(surf iosurface.IOSurfaceRef) (xpc.Xpc_object_t, error) {
	if surf == 0 {
		return xpc.Xpc_object_t{}, errors.New("xpctensor: IOSurfaceRef is zero")
	}
	obj := iosurface.IOSurfaceCreateXPCObject(surf)
	if obj.ID == 0 {
		return xpc.Xpc_object_t{}, errors.New("xpctensor: IOSurfaceCreateXPCObject returned nil")
	}
	return obj, nil
}

// DecodeSurface looks up an IOSurfaceRef from an XPC object produced by
// [EncodeSurface] (or received over an XPC connection) via
// IOSurfaceLookupFromXPCObject.
//
// The caller owns the returned IOSurfaceRef and must release it with
// [ReleaseSurface] when finished.
func DecodeSurface(xpcObj xpc.Xpc_object_t) (iosurface.IOSurfaceRef, error) {
	if xpcObj.ID == 0 {
		return 0, errors.New("xpctensor: xpc surface object is nil")
	}
	surf := iosurface.IOSurfaceLookupFromXPCObject(xpcObj)
	if surf == 0 {
		return 0, errors.New("xpctensor: IOSurfaceLookupFromXPCObject returned zero")
	}
	return surf, nil
}

// ReleaseXPCObject releases an xpc.Xpc_object_t obtained from [EncodeSurface].
// Calling it with a zero object is a no-op.
func ReleaseXPCObject(xpcObj xpc.Xpc_object_t) {
	if xpcObj.ID == 0 {
		return
	}
	if err := initRaw(); err != nil {
		return
	}
	fnXPCRelease(uintptr(xpcObj.ID))
}

// ReleaseSurface releases an iosurface.IOSurfaceRef obtained from
// [DecodeSurface]. Calling it with a zero surface is a no-op.
func ReleaseSurface(surf iosurface.IOSurfaceRef) {
	if surf == 0 {
		return
	}
	if err := initRaw(); err != nil {
		return
	}
	fnCFRelease(uintptr(surf))
}

// Tensor is a client's zero-copy handle to a shared IOSurface-backed tensor
// and its aliased Metal buffer.
//
// Call [Tensor.Close] when finished to release the Metal buffer wrapper,
// release the local IOSurface reference, and notify the broker.
type Tensor struct {
	Desc        TensorDesc
	Surface     iosurface.IOSurfaceRef
	MetalBuffer metal.MTLBufferObject

	mu      sync.Mutex
	slab    *zerocopy.SurfaceSlab
	onClose func()
	closed  bool
}

// Bytes returns a byte slice backed by the shared Metal buffer / IOSurface
// memory, bounded to Desc.ByteLength when positive. Returns nil if the tensor
// is closed.
func (t *Tensor) Bytes() []byte {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	slab := t.slab
	closed := t.closed
	t.mu.Unlock()
	if closed || slab == nil {
		return nil
	}
	b := slab.Bytes()
	if t.Desc.ByteLength > 0 && int(t.Desc.ByteLength) <= len(b) {
		return b[:t.Desc.ByteLength]
	}
	return b
}

// Verify proves via [zerocopy.Check] that the Tensor's IOSurface and
// MetalBuffer alias the same physical pages, restoring the original bytes
// before returning.
func (t *Tensor) Verify() error {
	if t == nil {
		return ErrClosed
	}
	t.mu.Lock()
	slab := t.slab
	closed := t.closed
	t.mu.Unlock()
	if closed || slab == nil {
		return ErrClosed
	}
	return slab.Verify()
}

// Close releases the Metal buffer wrapper, the local IOSurface reference, and
// the broker lease if the client is still connected. Calling Close multiple
// times is safe.
func (t *Tensor) Close() error {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	if t.closed {
		t.mu.Unlock()
		return nil
	}
	t.closed = true
	slab := t.slab
	surf := t.Surface
	onClose := t.onClose
	t.slab = nil
	t.Surface = 0
	t.MetalBuffer = metal.MTLBufferObject{}
	t.onClose = nil
	t.mu.Unlock()

	if slab != nil {
		_ = slab.Close()
	}
	if surf != 0 {
		ReleaseSurface(surf)
	}
	if onClose != nil {
		onClose()
	}
	return nil
}

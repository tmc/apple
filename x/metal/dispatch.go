//go:build darwin

package metal

import (
	"runtime"
	"unsafe"

	apple "github.com/tmc/apple/metal"
)

// Scalar is the set of types a Metal kernel scalar argument may have.
//
// Go's int, uint, and float64 are deliberately absent. Go's int and uint are
// 64 bits wide on Apple silicon while MSL's int and uint are 32, and MSL has
// no double (float64) type on Apple GPUs. Convert to a fixed-width MSL-compatible
// type at the call site instead.
type Scalar interface {
	~int8 | ~uint8 |
		~int16 | ~uint16 |
		~int32 | ~uint32 |
		~int64 | ~uint64 |
		~float32
}

// SetScalar binds v into enc's argument table at index. Kernel scalars are
// small and change on every dispatch, so copying them inline is cheaper than
// allocating a buffer per argument per dispatch. It is a no-op if enc is nil,
// uninitialized, or index is negative.
func SetScalar[T Scalar](enc apple.MTLComputeCommandEncoder, v T, index int) {
	if enc == nil || enc.GetID() == 0 || index < 0 {
		return
	}
	enc.SetBytesLengthAtIndex(unsafe.Slice((*byte)(unsafe.Pointer(&v)), unsafe.Sizeof(v)), uint(index))
	runtime.KeepAlive(&v)
}

// Threads returns the one-dimensional size covering n threads, for
// dispatching by thread count. An n below one becomes one: Metal rejects an
// empty grid.
func Threads(n int) apple.MTLSize {
	if n < 1 {
		n = 1
	}
	return apple.MTLSize{Width: uint(n), Height: 1, Depth: 1}
}

// Threadgroups returns the one-dimensional size covering n threads in groups
// of group threads each, rounding up so a partial final group still runs. A
// group below one is treated as one.
func Threadgroups(n, group int) apple.MTLSize {
	if group < 1 {
		group = 1
	}
	if n < 1 {
		n = 1
	}
	return apple.MTLSize{Width: uint((n + group - 1) / group), Height: 1, Depth: 1}
}

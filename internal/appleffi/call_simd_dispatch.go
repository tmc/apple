//go:build (arm64 && (darwin || freebsd || linux || netbsd || windows)) || (amd64 && (darwin || freebsd || linux || netbsd))

package appleffi

import (
	"sync"
	"unsafe"
)

type simdCallArgs struct {
	v0    [16]byte   // offset 0
	retV0 [16]byte   // offset 16
	fn    uintptr    // offset 32
	args  [8]uintptr // offset 40..96
	r1    uintptr    // offset 104
}

var simdCallArgsPool = sync.Pool{New: func() any { return new(simdCallArgs) }}

// CallV128 calls the C function fn with n integer/pointer arguments from
// args[:n] and a 128-bit vector argument v0 passed by value in V0/Q0 (arm64)
// or XMM0 (amd64). It returns the integer result r1 (R0/AX) and the 128-bit
// vector result retV0 (V0/XMM0).
//
// CallV128 is not marked //go:uintptrescapes because args *[MaxArgs]uintptr
// cannot pin laundered pointers. Callers passing Go pointers in args MUST
// bracket the call with [runtime.Pinner].
//
// fn must be non-zero, args non-nil, and n in [0, 8] on arm64 or [0, 6] on
// SysV amd64; CallV128 panics otherwise. Steady-state calls perform zero heap
// allocations.
func CallV128(fn uintptr, n int, args *[MaxArgs]uintptr, v0 [16]byte) (r1 uintptr, retV0 [16]byte) {
	if fn == 0 {
		panic("ffi: fn is zero")
	}
	if args == nil {
		panic("ffi: nil arguments")
	}
	if n < 0 || n > maxSIMDArgs {
		panic("ffi: n out of range")
	}
	if !cgoReady() {
		panic(ErrCgoDisabled)
	}
	s := simdCallArgsPool.Get().(*simdCallArgs)
	*s = simdCallArgs{
		v0: v0,
		fn: fn,
	}
	for i := 0; i < n; i++ {
		s.args[i] = args[i]
	}
	runtime_cgocall(simdCallABI0, unsafe.Pointer(s))
	r1, retV0 = s.r1, s.retV0
	simdCallArgsPool.Put(s)
	return r1, retV0
}

//go:build (arm64 && (darwin || freebsd || linux || netbsd || windows)) || (amd64 && (darwin || freebsd || linux || netbsd))

package appleffi

import "unsafe"

// CallOut1 calls the 1-argument C function fn(out*) with a pre-zeroed 8-byte
// scalar out-parameter on the g0 stack, returning the integer result r1 and the
// scalar out word without heap allocation.
//
// CallOut1 does not capture errno and is strictly for functions with a single
// scalar out-parameter (up to 8 bytes). It panics if fn is zero or cgo is
// unavailable.
func CallOut1(fn uintptr) (r1, out uintptr) {
	return callOut(callOut1ABI0, fn, 0, 0, 0, 0, 0, 0)
}

// CallOut2 calls the 2-argument C function fn(a1, out*) with a pre-zeroed
// 8-byte scalar out-parameter on the g0 stack, returning the integer result r1
// and the scalar out word without heap allocation.
//
// Any Go pointer passed in a1 must be converted via uintptr(unsafe.Pointer(x))
// directly in the call expression so //go:uintptrescapes pins it for the call.
// CallOut2 does not capture errno and is strictly for functions with a single
// scalar out-parameter (up to 8 bytes). It panics if fn is zero or cgo is
// unavailable.
//
//go:uintptrescapes
func CallOut2(fn, a1 uintptr) (r1, out uintptr) {
	return callOut(callOut2ABI0, fn, a1, 0, 0, 0, 0, 0)
}

// CallOut3 calls the 3-argument C function fn(a1, a2, out*) with a pre-zeroed
// 8-byte scalar out-parameter on the g0 stack, returning the integer result r1
// and the scalar out word without heap allocation.
//
// Any Go pointer passed in a1..a2 must be converted via
// uintptr(unsafe.Pointer(x)) directly in the call expression so
// //go:uintptrescapes pins it for the call. CallOut3 does not capture errno and
// is strictly for functions with a single scalar out-parameter (up to 8 bytes).
// It panics if fn is zero or cgo is unavailable.
//
//go:uintptrescapes
func CallOut3(fn, a1, a2 uintptr) (r1, out uintptr) {
	return callOut(callOut3ABI0, fn, a1, a2, 0, 0, 0, 0)
}

// CallOut4 calls the 4-argument C function fn(a1, a2, a3, out*) with a
// pre-zeroed 8-byte scalar out-parameter on the g0 stack, returning the integer
// result r1 and the scalar out word without heap allocation.
//
// Any Go pointer passed in a1..a3 must be converted via
// uintptr(unsafe.Pointer(x)) directly in the call expression so
// //go:uintptrescapes pins it for the call. CallOut4 does not capture errno and
// is strictly for functions with a single scalar out-parameter (up to 8 bytes).
// It panics if fn is zero or cgo is unavailable.
//
//go:uintptrescapes
func CallOut4(fn, a1, a2, a3 uintptr) (r1, out uintptr) {
	return callOut(callOut4ABI0, fn, a1, a2, a3, 0, 0, 0)
}

// CallOut5 calls the 5-argument C function fn(a1, a2, a3, a4, out*) with a
// pre-zeroed 8-byte scalar out-parameter on the g0 stack, returning the integer
// result r1 and the scalar out word without heap allocation.
//
// Any Go pointer passed in a1..a4 must be converted via
// uintptr(unsafe.Pointer(x)) directly in the call expression so
// //go:uintptrescapes pins it for the call. CallOut5 does not capture errno and
// is strictly for functions with a single scalar out-parameter (up to 8 bytes).
// It panics if fn is zero or cgo is unavailable.
//
//go:uintptrescapes
func CallOut5(fn, a1, a2, a3, a4 uintptr) (r1, out uintptr) {
	return callOut(callOut5ABI0, fn, a1, a2, a3, a4, 0, 0)
}

// CallOut6 calls the 6-argument C function fn(a1, a2, a3, a4, a5, out*) with a
// pre-zeroed 8-byte scalar out-parameter on the g0 stack, returning the integer
// result r1 and the scalar out word without heap allocation.
//
// Any Go pointer passed in a1..a5 must be converted via
// uintptr(unsafe.Pointer(x)) directly in the call expression so
// //go:uintptrescapes pins it for the call. CallOut6 does not capture errno and
// is strictly for functions with a single scalar out-parameter (up to 8 bytes).
// It panics if fn is zero or cgo is unavailable.
//
//go:uintptrescapes
func CallOut6(fn, a1, a2, a3, a4, a5 uintptr) (r1, out uintptr) {
	return callOut(callOut6ABI0, fn, a1, a2, a3, a4, a5, 0)
}

// CallOut7 calls the 7-argument C function fn(a1, a2, a3, a4, a5, a6, out*)
// with a pre-zeroed 8-byte scalar out-parameter on the g0 stack, returning the
// integer result r1 and the scalar out word without heap allocation.
//
// Any Go pointer passed in a1..a6 must be converted via
// uintptr(unsafe.Pointer(x)) directly in the call expression so
// //go:uintptrescapes pins it for the call. CallOut7 does not capture errno and
// is strictly for functions with a single scalar out-parameter (up to 8 bytes).
// It panics if fn is zero or cgo is unavailable.
//
//go:uintptrescapes
func CallOut7(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, out uintptr) {
	return callOut(callOut7ABI0, fn, a1, a2, a3, a4, a5, a6)
}

func callOut(tramp, fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, out uintptr) {
	if fn == 0 {
		panic("ffi: fn is zero")
	}
	if !cgoReady() {
		panic(ErrCgoDisabled)
	}
	s := syscallArgsPool.Get().(*syscallArgs)
	*s = syscallArgs{
		fn: fn,
		a1: a1, a2: a2, a3: a3, a4: a4, a5: a5, a6: a6,
	}
	runtime_cgocall(tramp, unsafe.Pointer(s))
	r1, out = s.a1, s.a2
	syscallArgsPool.Put(s)
	return r1, out
}

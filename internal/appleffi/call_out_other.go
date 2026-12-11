//go:build windows && amd64

package appleffi

// CallOut1 is unsupported on windows/amd64 and panics unconditionally.
// CallOut1 does not capture errno and is strictly for single-scalar out-params.
func CallOut1(fn uintptr) (r1, out uintptr) {
	panic("ffi: CallOut1 is unsupported on windows/amd64")
}

// CallOut2 is unsupported on windows/amd64 and panics unconditionally.
// Go pointers in a1 must be passed as uintptr(unsafe.Pointer(x)) directly in
// the call expression. CallOut2 does not capture errno and is strictly for
// single-scalar out-params.
//
//go:uintptrescapes
func CallOut2(fn, a1 uintptr) (r1, out uintptr) {
	panic("ffi: CallOut2 is unsupported on windows/amd64")
}

// CallOut3 is unsupported on windows/amd64 and panics unconditionally.
// Go pointers in a1..a2 must be passed as uintptr(unsafe.Pointer(x)) directly in
// the call expression. CallOut3 does not capture errno and is strictly for
// single-scalar out-params.
//
//go:uintptrescapes
func CallOut3(fn, a1, a2 uintptr) (r1, out uintptr) {
	panic("ffi: CallOut3 is unsupported on windows/amd64")
}

// CallOut4 is unsupported on windows/amd64 and panics unconditionally.
// Go pointers in a1..a3 must be passed as uintptr(unsafe.Pointer(x)) directly in
// the call expression. CallOut4 does not capture errno and is strictly for
// single-scalar out-params.
//
//go:uintptrescapes
func CallOut4(fn, a1, a2, a3 uintptr) (r1, out uintptr) {
	panic("ffi: CallOut4 is unsupported on windows/amd64")
}

// CallOut5 is unsupported on windows/amd64 and panics unconditionally.
// Go pointers in a1..a4 must be passed as uintptr(unsafe.Pointer(x)) directly in
// the call expression. CallOut5 does not capture errno and is strictly for
// single-scalar out-params.
//
//go:uintptrescapes
func CallOut5(fn, a1, a2, a3, a4 uintptr) (r1, out uintptr) {
	panic("ffi: CallOut5 is unsupported on windows/amd64")
}

// CallOut6 is unsupported on windows/amd64 and panics unconditionally.
// Go pointers in a1..a5 must be passed as uintptr(unsafe.Pointer(x)) directly in
// the call expression. CallOut6 does not capture errno and is strictly for
// single-scalar out-params.
//
//go:uintptrescapes
func CallOut6(fn, a1, a2, a3, a4, a5 uintptr) (r1, out uintptr) {
	panic("ffi: CallOut6 is unsupported on windows/amd64")
}

// CallOut7 is unsupported on windows/amd64 and panics unconditionally.
// Go pointers in a1..a6 must be passed as uintptr(unsafe.Pointer(x)) directly in
// the call expression. CallOut7 does not capture errno and is strictly for
// single-scalar out-params.
//
//go:uintptrescapes
func CallOut7(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, out uintptr) {
	panic("ffi: CallOut7 is unsupported on windows/amd64")
}

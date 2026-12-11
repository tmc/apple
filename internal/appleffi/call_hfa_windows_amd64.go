//go:build windows && amd64

package appleffi

// CallFloat4 is unsupported on windows/amd64 and panics unconditionally.
func CallFloat4(fn uintptr, n int, args *[MaxArgs]uintptr, floatMask uint32) (f1, f2, f3, f4 uintptr) {
	panic("ffi: CallFloat4 is unsupported on windows/amd64")
}

// CallFloat4Widths is unsupported on windows/amd64 and panics unconditionally.
func CallFloat4Widths(fn uintptr, n int, args *[MaxArgs]uintptr, floatMask uint32, widths uint64) (f1, f2, f3, f4 uintptr) {
	panic("ffi: CallFloat4Widths is unsupported on windows/amd64")
}

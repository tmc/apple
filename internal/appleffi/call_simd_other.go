//go:build windows && amd64

package appleffi

// CallV128 is unsupported on windows/amd64 and panics unconditionally.
func CallV128(fn uintptr, n int, args *[MaxArgs]uintptr, v0 [16]byte) (r1 uintptr, retV0 [16]byte) {
	panic("ffi: CallV128 is unsupported on windows/amd64")
}

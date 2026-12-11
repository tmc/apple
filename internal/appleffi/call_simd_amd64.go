//go:build amd64 && (darwin || freebsd || linux || netbsd)

package appleffi

const maxSIMDArgs = 6

// simdCallABI0 is the address of the amd64 SIMD call trampoline.
// call_simd_amd64.s defines it with DATA ·simdCallABI0(SB).
var simdCallABI0 uintptr

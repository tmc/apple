//go:build arm64 && (darwin || freebsd || linux || netbsd || windows)

package appleffi

const maxSIMDArgs = 8

// simdCallABI0 is the address of the arm64 SIMD call trampoline.
// call_simd_arm64.s defines it with DATA ·simdCallABI0(SB).
var simdCallABI0 uintptr

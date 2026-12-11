//go:build ((amd64 || arm64) && (darwin || freebsd || linux || netbsd)) || (windows && arm64)

package appleffi

import (
	"runtime"
	"unsafe"
)

// CallFloat4 is like [CallFloat] but returns up to four floating-point result
// registers (f1..f4), for C functions returning Homogeneous Floating-point
// Aggregates (HFAs) or multi-register SSE aggregates without hidden sret
// lowering.
//
// On arm64, f1..f4 hold F0..F3 (covering up to 4xfloat64 in D0..D3 or 4xfloat32
// in S0..S3). On SysV amd64, f1..f2 hold XMM0..XMM1 and f3..f4 are zero (SysV
// returns aggregates <=16 bytes in XMM0..XMM1, packing two float32 values per
// register; aggregates >16 bytes use hidden sret in RDI).
//
// CallFloat4 is not marked //go:uintptrescapes because args *[MaxArgs]uintptr
// cannot pin laundered pointers. Callers passing Go pointers in args MUST
// bracket the call with [runtime.Pinner].
//
// fn must be non-zero, args non-nil, n in [0, MaxArgs], and floatMask must mark
// at most 8 positions and no position beyond n; CallFloat4 panics otherwise.
// Steady-state calls perform zero heap allocations.
func CallFloat4(fn uintptr, n int, args *[MaxArgs]uintptr, floatMask uint32) (f1, f2, f3, f4 uintptr) {
	return CallFloat4Widths(fn, n, args, floatMask, 0)
}

// CallFloat4Widths is like [CallFloat4] but takes argument widths as
// [CallWidths] does.
//
// CallFloat4Widths is not marked //go:uintptrescapes. Callers passing Go
// pointers in args MUST bracket the call with [runtime.Pinner].
func CallFloat4Widths(fn uintptr, n int, args *[MaxArgs]uintptr, floatMask uint32, widths uint64) (f1, f2, f3, f4 uintptr) {
	return routeFloat4(syscallXABI0, fn, n, args, floatMask, widths)
}

func routeFloat4(tramp, fn uintptr, n int, args *[MaxArgs]uintptr, floatMask uint32, widths uint64) (f1, f2, f3, f4 uintptr) {
	validateCall(fn, n, args, floatMask, widths)
	var ints [MaxArgs]uintptr
	var floats [8]uintptr
	ni, nf := 0, 0
	off := 0 // byte offset into the packed stack area, darwin/arm64 only
	for i := 0; i < n; i++ {
		switch {
		case floatMask&(1<<uint(i)) != 0:
			if nf == len(floats) {
				panic("ffi: more than 8 floating-point arguments")
			}
			floats[nf] = args[i]
			nf++
		case packStack && ni >= intRegs && widths != 0:
			size := argWidth(widths, i)
			off = (off + size - 1) &^ (size - 1)
			shift := uint(off%8) * 8
			mask := uintptr(1)<<(uint(size)*8) - 1
			ints[intRegs+off/8] |= (args[i] & mask) << shift
			off += size
		default:
			ints[ni] = args[i]
			ni++
		}
	}
	if !cgoReady() {
		panic(ErrCgoDisabled)
	}
	s := syscallArgsPool.Get().(*syscallArgs)
	*s = syscallArgs{
		fn: fn,
		a1: ints[0], a2: ints[1], a3: ints[2], a4: ints[3],
		a5: ints[4], a6: ints[5], a7: ints[6], a8: ints[7],
		a9: ints[8], a10: ints[9], a11: ints[10], a12: ints[11],
		a13: ints[12], a14: ints[13], a15: ints[14], a16: ints[15],
		a17: ints[16], a18: ints[17], a19: ints[18], a20: ints[19],
		a21: ints[20], a22: ints[21], a23: ints[22], a24: ints[23],
		a25: ints[24], a26: ints[25], a27: ints[26], a28: ints[27],
		a29: ints[28], a30: ints[29], a31: ints[30], a32: ints[31],
		f1: floats[0], f2: floats[1], f3: floats[2], f4: floats[3],
		f5: floats[4], f6: floats[5], f7: floats[6], f8: floats[7],
		arm64_r8: 0,
	}
	runtime_cgocall(tramp, unsafe.Pointer(s))
	f1, f2 = s.f1, s.f2
	// vendor_sys_amd64.s only writes X0/X1 into s.f1/s.f2; leave f3/f4 zero on
	// amd64 so input floats[2..3] are not leaked back.
	if runtime.GOARCH != "amd64" {
		f3, f4 = s.f3, s.f4
	}
	syscallArgsPool.Put(s)
	return f1, f2, f3, f4
}

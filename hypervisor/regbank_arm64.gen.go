//go:build darwin && arm64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// FPState holds an arm64 vCPU's floating-point and SIMD register state.
//
// The field offsets (Q at 0, FPSR at 512, FPCR at 516) are depended on by
// regbank_arm64.gen.s.
type FPState struct {
	Q    [32][16]byte // offset 0..511
	FPSR uint32       // offset 512
	FPCR uint32       // offset 516
}

var (
	hvSaveGPRegsTrampolineABI0 uintptr
	hvLoadGPRegsTrampolineABI0 uintptr
	hvSaveFPRegsTrampolineABI0 uintptr
	hvLoadFPRegsTrampolineABI0 uintptr
)

var (
	_regbankGetRegSym       uintptr
	_regbankGetRegErr       error
	_regbankSetRegSym       uintptr
	_regbankSetRegErr       error
	_regbankGetSIMDFPRegSym uintptr
	_regbankGetSIMDFPRegErr error
	_regbankSetSIMDFPRegSym uintptr
	_regbankSetSIMDFPRegErr error
)

var hvRegbankSyscallPool = sync.Pool{
	New: func() any { return new([4]uintptr) },
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_regbankGetRegSym, &_regbankGetRegErr, frameworkHandle, "hv_vcpu_get_reg", "11.0")
	registerSymbol(&_regbankSetRegSym, &_regbankSetRegErr, frameworkHandle, "hv_vcpu_set_reg", "11.0")
	registerSymbol(&_regbankGetSIMDFPRegSym, &_regbankGetSIMDFPRegErr, frameworkHandle, "hv_vcpu_get_simd_fp_reg", "11.0")
	registerSymbol(&_regbankSetSIMDFPRegSym, &_regbankSetSIMDFPRegErr, frameworkHandle, "hv_vcpu_set_simd_fp_reg", "11.0")
}

//go:uintptrescapes
func hvRegbankSyscall3(buf *[4]uintptr, fn, a1, a2, a3 uintptr) uintptr {
	buf[0], buf[1], buf[2] = a1, a2, a3
	r1, _, _ := purego.SyscallN(fn, buf[:3]...)
	return r1
}

//go:uintptrescapes
func hvRegbankSyscall4(buf *[4]uintptr, fn, a1, a2, a3, a4 uintptr) uintptr {
	buf[0], buf[1], buf[2], buf[3] = a1, a2, a3, a4
	r1, _, _ := purego.SyscallN(fn, buf[:]...)
	return r1
}

// TrySaveGPRegs reads general-purpose registers X0..X30 of vcpu into regs
// in a single cgo transition. It returns an error if hv_vcpu_get_reg is
// unavailable at run time.
func TrySaveGPRegs(vcpu HVVCPU, regs *[31]uint64) (HVReturn, error) {
	if _regbankGetRegSym == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_reg", "11.0", _regbankGetRegErr)
	}
	if regs == nil {
		return HVBadArgument, nil
	}
	buf := hvRegbankSyscallPool.Get().(*[4]uintptr)
	r1 := hvRegbankSyscall3(buf, hvSaveGPRegsTrampolineABI0, _regbankGetRegSym, uintptr(vcpu), uintptr(unsafe.Pointer(regs)))
	runtime.KeepAlive(regs)
	hvRegbankSyscallPool.Put(buf)
	return HVReturn(int32(r1)), nil
}

// SaveGPRegs reads general-purpose registers X0..X30 of vcpu into regs in a
// single cgo transition. It panics if hv_vcpu_get_reg is unavailable at run time;
// use [TrySaveGPRegs] to get an error instead.
func SaveGPRegs(vcpu HVVCPU, regs *[31]uint64) HVReturn {
	result, callErr := TrySaveGPRegs(vcpu, regs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// TryLoadGPRegs writes general-purpose registers X0..X30 of vcpu from regs
// in a single cgo transition. It returns an error if hv_vcpu_set_reg is
// unavailable at run time.
func TryLoadGPRegs(vcpu HVVCPU, regs *[31]uint64) (HVReturn, error) {
	if _regbankSetRegSym == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_reg", "11.0", _regbankSetRegErr)
	}
	if regs == nil {
		return HVBadArgument, nil
	}
	buf := hvRegbankSyscallPool.Get().(*[4]uintptr)
	r1 := hvRegbankSyscall3(buf, hvLoadGPRegsTrampolineABI0, _regbankSetRegSym, uintptr(vcpu), uintptr(unsafe.Pointer(regs)))
	runtime.KeepAlive(regs)
	hvRegbankSyscallPool.Put(buf)
	return HVReturn(int32(r1)), nil
}

// LoadGPRegs writes general-purpose registers X0..X30 of vcpu from regs in a
// single cgo transition. It panics if hv_vcpu_set_reg is unavailable at run time;
// use [TryLoadGPRegs] to get an error instead.
func LoadGPRegs(vcpu HVVCPU, regs *[31]uint64) HVReturn {
	result, callErr := TryLoadGPRegs(vcpu, regs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// TrySaveFPRegs reads FPSR, FPCR, and Q0..Q31 of vcpu into state in a single
// cgo transition. It returns an error if hv_vcpu_get_reg or
// hv_vcpu_get_simd_fp_reg is unavailable at run time.
func TrySaveFPRegs(vcpu HVVCPU, state *FPState) (HVReturn, error) {
	if _regbankGetRegSym == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_reg", "11.0", _regbankGetRegErr)
	}
	if _regbankGetSIMDFPRegSym == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_simd_fp_reg", "11.0", _regbankGetSIMDFPRegErr)
	}
	if state == nil {
		return HVBadArgument, nil
	}
	buf := hvRegbankSyscallPool.Get().(*[4]uintptr)
	r1 := hvRegbankSyscall4(buf, hvSaveFPRegsTrampolineABI0, _regbankGetRegSym, _regbankGetSIMDFPRegSym, uintptr(vcpu), uintptr(unsafe.Pointer(state)))
	runtime.KeepAlive(state)
	hvRegbankSyscallPool.Put(buf)
	return HVReturn(int32(r1)), nil
}

// SaveFPRegs reads FPSR, FPCR, and Q0..Q31 of vcpu into state in a single cgo
// transition. It panics if hv_vcpu_get_reg or hv_vcpu_get_simd_fp_reg is
// unavailable at run time; use [TrySaveFPRegs] to get an error instead.
func SaveFPRegs(vcpu HVVCPU, state *FPState) HVReturn {
	result, callErr := TrySaveFPRegs(vcpu, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

// TryLoadFPRegs writes FPSR, FPCR, and Q0..Q31 of vcpu from state in a single
// cgo transition. It returns an error if hv_vcpu_set_reg or
// hv_vcpu_set_simd_fp_reg is unavailable at run time.
func TryLoadFPRegs(vcpu HVVCPU, state *FPState) (HVReturn, error) {
	if _regbankSetRegSym == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_reg", "11.0", _regbankSetRegErr)
	}
	if _regbankSetSIMDFPRegSym == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_simd_fp_reg", "11.0", _regbankSetSIMDFPRegErr)
	}
	if state == nil {
		return HVBadArgument, nil
	}
	buf := hvRegbankSyscallPool.Get().(*[4]uintptr)
	r1 := hvRegbankSyscall4(buf, hvLoadFPRegsTrampolineABI0, _regbankSetRegSym, _regbankSetSIMDFPRegSym, uintptr(vcpu), uintptr(unsafe.Pointer(state)))
	runtime.KeepAlive(state)
	hvRegbankSyscallPool.Put(buf)
	return HVReturn(int32(r1)), nil
}

// LoadFPRegs writes FPSR, FPCR, and Q0..Q31 of vcpu from state in a single cgo
// transition. It panics if hv_vcpu_set_reg or hv_vcpu_set_simd_fp_reg is
// unavailable at run time; use [TryLoadFPRegs] to get an error instead.
func LoadFPRegs(vcpu HVVCPU, state *FPState) HVReturn {
	result, callErr := TryLoadFPRegs(vcpu, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

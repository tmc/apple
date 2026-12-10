//go:build darwin && arm64

package hypervisor

import (
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
)

// hvSetSIMDFPRegTrampolineABI0 holds the ABI0 code address of
// hvSetSIMDFPRegTrampoline in simd_fp_arm64.s.
var hvSetSIMDFPRegTrampolineABI0 uintptr

var _hVVCPUSetSIMDFPRegSym uintptr
var _hVVCPUSetSIMDFPRegErr error

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_hVVCPUSetSIMDFPRegSym, &_hVVCPUSetSIMDFPRegErr, frameworkHandle, "hv_vcpu_set_simd_fp_reg", "11.0")
}

// TryHVVCPUSetSIMDFPReg is like [HVVCPUSetSIMDFPReg] but returns an error
// instead of panicking if hv_vcpu_set_simd_fp_reg is unavailable at run time.
//
// This binding is hand-written because hv_vcpu_set_simd_fp_reg takes
// hv_simd_fp_uchar16_t (a 128-bit SIMD vector) by value in register Q0/V0
// under arm64 AAPCS64, which purego.RegisterFunc cannot express (purego only
// loads 64-bit floating-point registers).
func TryHVVCPUSetSIMDFPReg(vcpu HVVCPU, reg HVSIMDFPReg, value [16]byte) (HVReturn, error) {
	if _hVVCPUSetSIMDFPRegSym == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_simd_fp_reg", "11.0", _hVVCPUSetSIMDFPRegErr)
	}
	r1, _, _ := purego.SyscallN(
		hvSetSIMDFPRegTrampolineABI0,
		_hVVCPUSetSIMDFPRegSym,
		uintptr(vcpu),
		uintptr(reg),
		uintptr(unsafe.Pointer(&value)),
	)
	runtime.KeepAlive(&value)
	return HVReturn(int32(r1)), nil
}

// HVVCPUSetSIMDFPReg sets the value of a vCPU SIMD&FP register.
//
// It panics if hv_vcpu_set_simd_fp_reg is unavailable at run time;
// use [TryHVVCPUSetSIMDFPReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_simd_fp_reg(_:_:_:)
func HVVCPUSetSIMDFPReg(vcpu HVVCPU, reg HVSIMDFPReg, value [16]byte) HVReturn {
	result, callErr := TryHVVCPUSetSIMDFPReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

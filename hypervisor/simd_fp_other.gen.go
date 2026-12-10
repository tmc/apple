//go:build !darwin || !arm64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

// TryHVVCPUSetSIMDFPReg is like [HVVCPUSetSIMDFPReg] but returns an error
// instead of panicking if hv_vcpu_set_simd_fp_reg is unavailable at run time.
func TryHVVCPUSetSIMDFPReg(vcpu HVVCPU, reg HVSIMDFPReg, value [16]byte) (HVReturn, error) {
	return *new(HVReturn), symbolCallError("hv_vcpu_set_simd_fp_reg", "11.0", nil)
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

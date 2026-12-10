//go:build !darwin || !arm64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

// HVVCPUSetSIMDFPReg sets the value of a vCPU SIMD&FP register.
//
// It returns [HVUnsupported] if hv_vcpu_set_simd_fp_reg is unavailable at run time.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_simd_fp_reg(_:_:_:)
func HVVCPUSetSIMDFPReg(vcpu HVVCPU, reg HVSIMDFPReg, value [16]byte) HVReturn {
	return HVUnsupported
}

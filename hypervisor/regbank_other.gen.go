//go:build !darwin || !arm64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

// FPState holds an arm64 vCPU's floating-point and SIMD register state.
type FPState struct {
	Q    [32][16]byte // offset 0..511
	FPSR uint32       // offset 512
	FPCR uint32       // offset 516
}

// SaveGPRegs reads general-purpose registers X0..X30 of vcpu into regs in a
// single cgo transition. It returns [HVUnsupported] if hv_vcpu_get_reg is
// unavailable at run time.
func SaveGPRegs(vcpu HVVCPU, regs *[31]uint64) HVReturn {
	return HVUnsupported
}

// LoadGPRegs writes general-purpose registers X0..X30 of vcpu from regs in a
// single cgo transition. It returns [HVUnsupported] if hv_vcpu_set_reg is
// unavailable at run time.
func LoadGPRegs(vcpu HVVCPU, regs *[31]uint64) HVReturn {
	return HVUnsupported
}

// SaveFPRegs reads FPSR, FPCR, and Q0..Q31 of vcpu into state in a single cgo
// transition. It returns [HVUnsupported] if hv_vcpu_get_reg or
// hv_vcpu_get_simd_fp_reg is unavailable at run time.
func SaveFPRegs(vcpu HVVCPU, state *FPState) HVReturn {
	return HVUnsupported
}

// LoadFPRegs writes FPSR, FPCR, and Q0..Q31 of vcpu from state in a single cgo
// transition. It returns [HVUnsupported] if hv_vcpu_set_reg or
// hv_vcpu_set_simd_fp_reg is unavailable at run time.
func LoadFPRegs(vcpu HVVCPU, state *FPState) HVReturn {
	return HVUnsupported
}

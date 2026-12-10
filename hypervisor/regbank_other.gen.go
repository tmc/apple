//go:build !darwin || !arm64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

// FPState holds an arm64 vCPU's floating-point and SIMD register state.
type FPState struct {
	Q    [32][16]byte // offset 0..511
	FPSR uint32       // offset 512
	FPCR uint32       // offset 516
}

// TrySaveGPRegs reads general-purpose registers X0..X30 of vcpu into regs
// in a single cgo transition. It returns an error if hv_vcpu_get_reg is
// unavailable at run time.
func TrySaveGPRegs(vcpu HVVCPU, regs *[31]uint64) (HVReturn, error) {
	return *new(HVReturn), symbolCallError("hv_vcpu_get_reg", "11.0", nil)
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
	return *new(HVReturn), symbolCallError("hv_vcpu_set_reg", "11.0", nil)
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
	return *new(HVReturn), symbolCallError("hv_vcpu_get_simd_fp_reg", "11.0", nil)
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
	return *new(HVReturn), symbolCallError("hv_vcpu_set_simd_fp_reg", "11.0", nil)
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

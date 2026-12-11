//go:build darwin && arm64

package hypervisor

import "github.com/tmc/apple/internal/appleffi"

var hvGetRegU64TrampolineABI0 uintptr

// GetReg reads a single general-purpose or special register of vcpu without
// heap-allocating an out-parameter. It returns [HVUnsupported] if
// hv_vcpu_get_reg is unavailable at run time.
func GetReg(vcpu HVVCPU, reg HVReg) (uint64, HVReturn) {
	if _hVVCPUGetRegSymbol == 0 {
		return 0, HVUnsupported
	}
	var args [appleffi.MaxArgs]uintptr
	args[0] = _hVVCPUGetRegSymbol
	args[1] = uintptr(vcpu)
	args[2] = uintptr(reg)
	r1, r2, _ := appleffi.Call(hvGetRegU64TrampolineABI0, 3, &args, 0)
	ret := HVReturn(int32(r1))
	if ret != HVSuccess {
		return 0, ret
	}
	return uint64(r2), HVSuccess
}

// GetSysReg reads a single system register of vcpu without heap-allocating an
// out-parameter. It returns [HVUnsupported] if hv_vcpu_get_sys_reg is
// unavailable at run time.
func GetSysReg(vcpu HVVCPU, reg HVSysReg) (uint64, HVReturn) {
	if _hVVCPUGetSysRegSymbol == 0 {
		return 0, HVUnsupported
	}
	var args [appleffi.MaxArgs]uintptr
	args[0] = _hVVCPUGetSysRegSymbol
	args[1] = uintptr(vcpu)
	args[2] = uintptr(reg)
	r1, r2, _ := appleffi.Call(hvGetRegU64TrampolineABI0, 3, &args, 0)
	ret := HVReturn(int32(r1))
	if ret != HVSuccess {
		return 0, ret
	}
	return uint64(r2), HVSuccess
}

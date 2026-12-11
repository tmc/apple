//go:build !darwin || !arm64

package hypervisor

// GetReg reads a single general-purpose or special register of vcpu without
// heap-allocating an out-parameter.
func GetReg(vcpu HVVCPU, reg HVReg) (uint64, HVReturn) {
	return 0, HVUnsupported
}

// GetSysReg reads a single system register of vcpu without heap-allocating an
// out-parameter.
func GetSysReg(vcpu HVVCPU, reg HVSysReg) (uint64, HVReturn) {
	return 0, HVUnsupported
}

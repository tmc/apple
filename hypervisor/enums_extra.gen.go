// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

// Additional macOS 27.0 arm64 Hypervisor enum constants from the macOS SDK
// headers (<Hypervisor/hv_vcpu_config.h> and <Hypervisor/hv_vcpu_types.h>)
// not yet present in Apple's DocC archive.
const (
	// HVFeatureRegIDAa64isar2El1: Instruction Set Attribute Register 2, EL1 (ISAR2_EL1).
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_config.h>).
	HVFeatureRegIDAa64isar2El1 HVFeatureReg = 14
	// HVFeatureRegIDAa64pfr2El1: Processor Feature Register 2, EL1 (PFR2_EL1).
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_config.h>).
	HVFeatureRegIDAa64pfr2El1 HVFeatureReg = 15
	// HVFeatureRegIDAa64mmfr3El1: Memory Model Feature Register 3, EL1 (MMFR3_EL1).
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_config.h>).
	HVFeatureRegIDAa64mmfr3El1 HVFeatureReg = 16
	// HVFeatureRegIDAa64mmfr4El1: Memory Model Feature Register 4, EL1 (MMFR4_EL1).
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_config.h>).
	HVFeatureRegIDAa64mmfr4El1 HVFeatureReg = 17
)

const (
	// HVSysRegIDAa64pfr2El1: AArch64 Processor Feature Register 2, EL1.
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_types.h>).
	HVSysRegIDAa64pfr2El1 HVSysReg = 0xc022
	// HVSysRegIDAa64isar2El1: AArch64 Instruction Set Attribute Register 2, EL1.
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_types.h>).
	HVSysRegIDAa64isar2El1 HVSysReg = 0xc032
	// HVSysRegIDAa64mmfr3El1: AArch64 Memory Model Feature Register 3, EL1.
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_types.h>).
	HVSysRegIDAa64mmfr3El1 HVSysReg = 0xc03b
	// HVSysRegIDAa64mmfr4El1: AArch64 Memory Model Feature Register 4, EL1.
	// Introduced in macOS 27.0 (<Hypervisor/hv_vcpu_types.h>).
	HVSysRegIDAa64mmfr4El1 HVSysReg = 0xc03c
)

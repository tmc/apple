// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated constructor names retained for compatibility with v0.6.18 and
// earlier. Run "go fix ./..." to rewrite callers to the current names.
// These wrappers are removed in v0.7.0.

package virtualization

import (
	"github.com/tmc/apple/objectivec"
)

// NewConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration is the pre-v0.6.19 name of NewVZConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration.
//
// Deprecated: use NewVZConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration.
//
//go:fix inline
func NewConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration(machine objectivec.IObject, index uint64, configuration objectivec.IObject) VZConsoleDevice {
	return NewVZConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration(machine, index, configuration)
}

// NewGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid is the pre-v0.6.19 name of NewVZGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid.
//
// Deprecated: use NewVZGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid.
//
//go:fix inline
func NewGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine objectivec.IObject, index uint64, index2 uint64, uuid objectivec.IObject) VZGraphicsDisplay {
	return NewVZGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine, index, index2, uuid)
}

// NewMacGraphicsDisplayWithConfigurationError is the pre-v0.6.19 name of NewVZMacGraphicsDisplayWithConfigurationError.
//
// Deprecated: use NewVZMacGraphicsDisplayWithConfigurationError.
//
//go:fix inline
func NewMacGraphicsDisplayWithConfigurationError(configuration objectivec.IObject) (VZMacGraphicsDisplay, error) {
	return NewVZMacGraphicsDisplayWithConfigurationError(configuration)
}

// NewMacGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid is the pre-v0.6.19 name of NewVZMacGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid.
//
// Deprecated: use NewVZMacGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid.
//
//go:fix inline
func NewMacGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine objectivec.IObject, index uint64, index2 uint64, uuid objectivec.IObject) VZMacGraphicsDisplay {
	return NewVZMacGraphicsDisplayWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine, index, index2, uuid)
}

// NewVirtioConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration is the pre-v0.6.19 name of NewVZVirtioConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration.
//
// Deprecated: use NewVZVirtioConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration.
//
//go:fix inline
func NewVirtioConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration(machine objectivec.IObject, index uint64, configuration objectivec.IObject) VZVirtioConsoleDevice {
	return NewVZVirtioConsoleDeviceWithVirtualMachineConsoleDeviceIndexConfiguration(machine, index, configuration)
}

// NewVirtioGraphicsScanoutWithConfigurationError is the pre-v0.6.19 name of NewVZVirtioGraphicsScanoutWithConfigurationError.
//
// Deprecated: use NewVZVirtioGraphicsScanoutWithConfigurationError.
//
//go:fix inline
func NewVirtioGraphicsScanoutWithConfigurationError(configuration objectivec.IObject) (VZVirtioGraphicsScanout, error) {
	return NewVZVirtioGraphicsScanoutWithConfigurationError(configuration)
}

// NewVirtioGraphicsScanoutWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid is the pre-v0.6.19 name of NewVZVirtioGraphicsScanoutWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid.
//
// Deprecated: use NewVZVirtioGraphicsScanoutWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid.
//
//go:fix inline
func NewVirtioGraphicsScanoutWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine objectivec.IObject, index uint64, index2 uint64, uuid objectivec.IObject) VZVirtioGraphicsScanout {
	return NewVZVirtioGraphicsScanoutWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine, index, index2, uuid)
}

// NewVirtualMachineViewWithCoder is the pre-v0.6.19 name of NewVZVirtualMachineViewWithCoder.
//
// Deprecated: use NewVZVirtualMachineViewWithCoder.
//
//go:fix inline
func NewVirtualMachineViewWithCoder(coder objectivec.IObject) VZVirtualMachineView {
	return NewVZVirtualMachineViewWithCoder(coder)
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZConsoleDevice extends [publicapi.VZConsoleDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZConsoleDevice{VZConsoleDevice: x}
//
// # Methods
//
//   - [VZConsoleDevice.InitWithVirtualMachineConsoleDeviceIndexConfiguration]
type VZConsoleDevice struct {
	publicapi.VZConsoleDevice
}

var _ publicapi.IVZConsoleDevice = VZConsoleDevice{}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZConsoleDevice) InitWithVirtualMachineConsoleDeviceIndexConfiguration(machine objectivec.IObject, index uint64, configuration objectivec.IObject) publicapi.VZConsoleDevice {
	rv := objc.SendIfResponds[publicapi.VZConsoleDevice](v.ID, objc.Sel("initWithVirtualMachine:consoleDeviceIndex:configuration:"), machine, index, configuration)
	return rv
}

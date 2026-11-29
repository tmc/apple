// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBMassStorageDeviceConfiguration extends [publicapi.VZUSBMassStorageDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZUSBMassStorageDeviceConfiguration{VZUSBMassStorageDeviceConfiguration: x}
//
// # Methods
//
//   - [VZUSBMassStorageDeviceConfiguration.IsDuplicateConfiguration]
//   - [VZUSBMassStorageDeviceConfiguration.MakeUSBDeviceWithVirtualMachine]
type VZUSBMassStorageDeviceConfiguration struct {
	publicapi.VZUSBMassStorageDeviceConfiguration
}

var _ publicapi.IVZUSBMassStorageDeviceConfiguration = VZUSBMassStorageDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDeviceConfiguration) IsDuplicateConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDuplicateConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDeviceConfiguration) MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeUSBDeviceWithVirtualMachine:"), machine)
	return objectivec.Object{ID: rv}
}

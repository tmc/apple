// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBMassStorageDevice extends [publicapi.VZUSBMassStorageDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZUSBMassStorageDevice{VZUSBMassStorageDevice: x}
//
// # Methods
//
//   - [VZUSBMassStorageDevice.Configuration]
//   - [VZUSBMassStorageDevice.SetConfiguration]
//   - [VZUSBMassStorageDevice.Hash]
//   - [VZUSBMassStorageDevice.IsPointingDevice]
//   - [VZUSBMassStorageDevice.Superclass]
//   - [VZUSBMassStorageDevice.SetUsbController]
//   - [VZUSBMassStorageDevice.UsbMassStorageConfiguration]
//   - [VZUSBMassStorageDevice.VirtualMachine]
//   - [VZUSBMassStorageDevice.SetVirtualMachine]
type VZUSBMassStorageDevice struct {
	publicapi.VZUSBMassStorageDevice
}

var _ publicapi.IVZUSBMassStorageDevice = VZUSBMassStorageDevice{}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) Configuration() publicapi.IVZUSBMassStorageDeviceConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("configuration"))
	return publicapi.VZUSBMassStorageDeviceConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) SetConfiguration(value publicapi.IVZUSBMassStorageDeviceConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) IsPointingDevice() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isPointingDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) SetUsbController(value publicapi.IVZUSBController) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUsbController:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) UsbMassStorageConfiguration() publicapi.IVZUSBMassStorageDeviceConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("usbMassStorageConfiguration"))
	return publicapi.VZUSBMassStorageDeviceConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) VirtualMachine() publicapi.IVZVirtualMachine {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("virtualMachine"))
	return publicapi.VZVirtualMachineFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBMassStorageDevice) SetVirtualMachine(value publicapi.IVZVirtualMachine) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVirtualMachine:"), value)
}

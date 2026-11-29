// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBControllerConfiguration extends [publicapi.VZUSBControllerConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZUSBControllerConfiguration{VZUSBControllerConfiguration: x}
//
// # Methods
//
//   - [VZUSBControllerConfiguration._init]
//   - [VZUSBControllerConfiguration.MakeUSBControllerForVirtualMachineUsbControllerIndexUsbDevices]
//   - [VZUSBControllerConfiguration._usbDevices]
//   - [VZUSBControllerConfiguration.CanUsbDevices]
//   - [VZUSBControllerConfiguration.Hash]
//   - [VZUSBControllerConfiguration.Superclass]
type VZUSBControllerConfiguration struct {
	publicapi.VZUSBControllerConfiguration
}

var _ publicapi.IVZUSBControllerConfiguration = VZUSBControllerConfiguration{}

func (v VZUSBControllerConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBControllerConfiguration) MakeUSBControllerForVirtualMachineUsbControllerIndexUsbDevices(machine objectivec.IObject, index uint64, devices objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeUSBControllerForVirtualMachine:usbControllerIndex:usbDevices:"), machine, index, devices)
	return objectivec.Object{ID: rv}
}

func (v VZUSBControllerConfiguration) _usbDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_usbDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUsbDevices reports whether the receiver responds to the private selector _usbDevices.
func (v VZUSBControllerConfiguration) CanUsbDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_usbDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBControllerConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBControllerConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPointingDeviceConfiguration extends [publicapi.VZPointingDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZPointingDeviceConfiguration{VZPointingDeviceConfiguration: x}
//
// # Methods
//
//   - [VZPointingDeviceConfiguration._init]
//   - [VZPointingDeviceConfiguration.MakePointingDeviceForVirtualMachinePointingDeviceIndex]
//   - [VZPointingDeviceConfiguration._pointingDevice]
//   - [VZPointingDeviceConfiguration.CanPointingDevice]
//   - [VZPointingDeviceConfiguration.PointingDevice]
//   - [VZPointingDeviceConfiguration.Hash]
//   - [VZPointingDeviceConfiguration.Superclass]
type VZPointingDeviceConfiguration struct {
	publicapi.VZPointingDeviceConfiguration
}

var _ publicapi.IVZPointingDeviceConfiguration = VZPointingDeviceConfiguration{}

func (v VZPointingDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDeviceConfiguration) MakePointingDeviceForVirtualMachinePointingDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makePointingDeviceForVirtualMachine:pointingDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

func (v VZPointingDeviceConfiguration) _pointingDevice() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("_pointingDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPointingDevice reports whether the receiver responds to the private selector _pointingDevice.
func (v VZPointingDeviceConfiguration) CanPointingDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_pointingDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PointingDevice is an exported wrapper for the private property _pointingDevice.
func (v VZPointingDeviceConfiguration) PointingDevice() (int32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_pointingDevice")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_pointingDevice"}
	}
	return v._pointingDevice(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

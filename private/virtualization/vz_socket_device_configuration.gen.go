// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSocketDeviceConfiguration extends [publicapi.VZSocketDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZSocketDeviceConfiguration{VZSocketDeviceConfiguration: x}
//
// # Methods
//
//   - [VZSocketDeviceConfiguration._init]
//   - [VZSocketDeviceConfiguration.MakeSocketDeviceForVirtualMachineIdentifier]
//   - [VZSocketDeviceConfiguration.Hash]
//   - [VZSocketDeviceConfiguration.Superclass]
type VZSocketDeviceConfiguration struct {
	publicapi.VZSocketDeviceConfiguration
}

var _ publicapi.IVZSocketDeviceConfiguration = VZSocketDeviceConfiguration{}

func (v VZSocketDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSocketDeviceConfiguration) MakeSocketDeviceForVirtualMachineIdentifier(machine objectivec.IObject, identifier uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeSocketDeviceForVirtualMachine:identifier:"), machine, identifier)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSocketDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSocketDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

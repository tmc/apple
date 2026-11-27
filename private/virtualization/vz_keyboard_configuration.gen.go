// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZKeyboardConfiguration extends [publicapi.VZKeyboardConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZKeyboardConfiguration{VZKeyboardConfiguration: x}
//
// # Methods
//
//   - [VZKeyboardConfiguration._init]
//   - [VZKeyboardConfiguration.MakeKeyboardForVirtualMachineDeviceIdentifier]
//   - [VZKeyboardConfiguration.Hash]
//   - [VZKeyboardConfiguration.Superclass]
type VZKeyboardConfiguration struct {
	publicapi.VZKeyboardConfiguration
}

var _ publicapi.IVZKeyboardConfiguration = VZKeyboardConfiguration{}

func (v VZKeyboardConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyboardConfiguration) MakeKeyboardForVirtualMachineDeviceIdentifier(machine objectivec.IObject, identifier uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeKeyboardForVirtualMachine:deviceIdentifier:"), machine, identifier)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyboardConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyboardConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

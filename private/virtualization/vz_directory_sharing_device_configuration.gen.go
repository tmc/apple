// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDirectorySharingDeviceConfiguration extends [publicapi.VZDirectorySharingDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZDirectorySharingDeviceConfiguration{VZDirectorySharingDeviceConfiguration: x}
//
// # Methods
//
//   - [VZDirectorySharingDeviceConfiguration._init]
//   - [VZDirectorySharingDeviceConfiguration._makeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex]
//   - [VZDirectorySharingDeviceConfiguration.MakeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex]
//   - [VZDirectorySharingDeviceConfiguration.CanMakeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex]
//   - [VZDirectorySharingDeviceConfiguration.Hash]
//   - [VZDirectorySharingDeviceConfiguration.Superclass]
type VZDirectorySharingDeviceConfiguration struct {
	publicapi.VZDirectorySharingDeviceConfiguration
}

var _ publicapi.IVZDirectorySharingDeviceConfiguration = VZDirectorySharingDeviceConfiguration{}

func (v VZDirectorySharingDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (v VZDirectorySharingDeviceConfiguration) _makeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_makeDirectorySharingDeviceForVirtualMachine:directorySharingDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MakeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex is an exported wrapper for the private method _makeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex.
func (v VZDirectorySharingDeviceConfiguration) MakeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex(machine objectivec.IObject, index uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_makeDirectorySharingDeviceForVirtualMachine:directorySharingDeviceIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_makeDirectorySharingDeviceForVirtualMachine:directorySharingDeviceIndex:"}
		return nil, err
	}
	return v._makeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex(machine, index), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMakeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex reports whether the receiver responds to the private selector _makeDirectorySharingDeviceForVirtualMachine:directorySharingDeviceIndex:.
func (v VZDirectorySharingDeviceConfiguration) CanMakeDirectorySharingDeviceForVirtualMachineDirectorySharingDeviceIndex() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_makeDirectorySharingDeviceForVirtualMachine:directorySharingDeviceIndex:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDirectorySharingDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDirectorySharingDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

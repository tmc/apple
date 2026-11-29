// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDirectorySharingDevice extends [publicapi.VZDirectorySharingDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZDirectorySharingDevice{VZDirectorySharingDevice: x}
//
// # Methods
//
//   - [VZDirectorySharingDevice._initWithVirtualMachineDirectorySharingDeviceIndex]
//   - [VZDirectorySharingDevice.InitWithVirtualMachineDirectorySharingDeviceIndex]
//   - [VZDirectorySharingDevice.CanInitWithVirtualMachineDirectorySharingDeviceIndex]
type VZDirectorySharingDevice struct {
	publicapi.VZDirectorySharingDevice
}

var _ publicapi.IVZDirectorySharingDevice = VZDirectorySharingDevice{}

func (v VZDirectorySharingDevice) _initWithVirtualMachineDirectorySharingDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithVirtualMachine:directorySharingDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithVirtualMachineDirectorySharingDeviceIndex is an exported wrapper for the private method _initWithVirtualMachineDirectorySharingDeviceIndex.
func (v VZDirectorySharingDevice) InitWithVirtualMachineDirectorySharingDeviceIndex(machine objectivec.IObject, index uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:directorySharingDeviceIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithVirtualMachine:directorySharingDeviceIndex:"}
		return nil, err
	}
	return v._initWithVirtualMachineDirectorySharingDeviceIndex(machine, index), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithVirtualMachineDirectorySharingDeviceIndex reports whether the receiver responds to the private selector _initWithVirtualMachine:directorySharingDeviceIndex:.
func (v VZDirectorySharingDevice) CanInitWithVirtualMachineDirectorySharingDeviceIndex() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:directorySharingDeviceIndex:"))
}

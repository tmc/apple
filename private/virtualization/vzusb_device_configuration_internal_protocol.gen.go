// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZUSBDeviceConfigurationInternal protocol.
type VZUSBDeviceConfigurationInternal interface {
	objectivec.IObject

	// IsDuplicateConfiguration protocol.
	IsDuplicateConfiguration(configuration objectivec.IObject) bool

	// MakeUSBDeviceWithVirtualMachine protocol.
	MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceConfigurationInternalObject wraps an existing Objective-C object that conforms to the VZUSBDeviceConfigurationInternal protocol.
type VZUSBDeviceConfigurationInternalObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationInternalObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceConfigurationInternalObjectFromID constructs a [VZUSBDeviceConfigurationInternalObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZUSBDeviceConfigurationInternalObjectFromID(id objc.ID) VZUSBDeviceConfigurationInternalObject {
	return VZUSBDeviceConfigurationInternalObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationInternalObject) IsDuplicateConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isDuplicateConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationInternalObject) MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("makeUSBDeviceWithVirtualMachine:"), machine)
	return objectivec.Object{ID: rv}
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceConfiguration protocol.
type VZUSBDeviceConfiguration interface {
	objectivec.IObject

	// SetUuid protocol.
	SetUuid(uuid objectivec.IObject)

	// Uuid protocol.
	Uuid() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceConfigurationObject wraps an existing Objective-C object that conforms to the VZUSBDeviceConfiguration protocol.
type VZUSBDeviceConfigurationObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceConfigurationObjectFromID constructs a [VZUSBDeviceConfigurationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZUSBDeviceConfigurationObjectFromID(id objc.ID) VZUSBDeviceConfigurationObject {
	return VZUSBDeviceConfigurationObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationObject) SetUuid(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setUuid:"), uuid)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationObject) Uuid() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("uuid"))
	return objectivec.Object{ID: rv}
}

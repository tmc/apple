// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDevice protocol.
type VZUSBDevice interface {
	objectivec.IObject

	// UsbController protocol.
	UsbController() objectivec.IObject

	// Uuid protocol.
	Uuid() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceObject wraps an existing Objective-C object that conforms to the VZUSBDevice protocol.
type VZUSBDeviceObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceObjectFromID constructs a [VZUSBDeviceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZUSBDeviceObjectFromID(id objc.ID) VZUSBDeviceObject {
	return VZUSBDeviceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceObject) UsbController() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("usbController"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceObject) Uuid() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("uuid"))
	return objectivec.Object{ID: rv}
}

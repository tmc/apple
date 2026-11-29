// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZUSBDeviceInternal protocol.
type VZUSBDeviceInternal interface {
	objectivec.IObject

	// Configuration protocol.
	Configuration() objectivec.IObject

	// IsPointingDevice protocol.
	IsPointingDevice() bool

	// SetUsbController protocol.
	SetUsbController(controller objectivec.IObject)

	// SetVirtualMachine protocol.
	SetVirtualMachine(machine objectivec.IObject)

	// UsbController protocol.
	UsbController() objectivec.IObject

	// VirtualMachine protocol.
	VirtualMachine() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceInternalObject wraps an existing Objective-C object that conforms to the VZUSBDeviceInternal protocol.
type VZUSBDeviceInternalObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceInternalObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceInternalObjectFromID constructs a [VZUSBDeviceInternalObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZUSBDeviceInternalObjectFromID(id objc.ID) VZUSBDeviceInternalObject {
	return VZUSBDeviceInternalObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceInternalObject) Configuration() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("configuration"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceInternalObject) IsPointingDevice() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isPointingDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceInternalObject) SetUsbController(controller objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setUsbController:"), controller)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceInternalObject) SetVirtualMachine(machine objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVirtualMachine:"), machine)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceInternalObject) UsbController() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("usbController"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceInternalObject) VirtualMachine() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("virtualMachine"))
	return objectivec.Object{ID: rv}
}

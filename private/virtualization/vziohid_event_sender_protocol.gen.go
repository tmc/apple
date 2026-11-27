// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZIOHIDEventSender protocol.
type VZIOHIDEventSender interface {
	objectivec.IObject

	// SendIOHIDEventsHidDeviceIndex protocol.
	SendIOHIDEventsHidDeviceIndex(iOHIDEvents VZOpaqueIOHIDEvents, index uint32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZIOHIDEventSenderObject wraps an existing Objective-C object that conforms to the VZIOHIDEventSender protocol.
type VZIOHIDEventSenderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZIOHIDEventSenderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZIOHIDEventSenderObjectFromID constructs a [VZIOHIDEventSenderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZIOHIDEventSenderObjectFromID(id objc.ID) VZIOHIDEventSenderObject {
	return VZIOHIDEventSenderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZIOHIDEventSenderObject) SendIOHIDEventsHidDeviceIndex(iOHIDEvents VZOpaqueIOHIDEvents, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendIOHIDEvents:hidDeviceIndex:"), iOHIDEvents.UnsafePointer(), index)
}

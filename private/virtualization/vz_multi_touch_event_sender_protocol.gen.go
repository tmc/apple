// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZMultiTouchEventSender protocol.
type VZMultiTouchEventSender interface {
	objectivec.IObject

	// SendMultiTouchEventsMultiTouchDeviceIndex protocol.
	SendMultiTouchEventsMultiTouchDeviceIndex(events unsafe.Pointer, index uint32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMultiTouchEventSenderObject wraps an existing Objective-C object that conforms to the VZMultiTouchEventSender protocol.
type VZMultiTouchEventSenderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZMultiTouchEventSenderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMultiTouchEventSenderObjectFromID constructs a [VZMultiTouchEventSenderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZMultiTouchEventSenderObjectFromID(id objc.ID) VZMultiTouchEventSenderObject {
	return VZMultiTouchEventSenderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZMultiTouchEventSenderObject) SendMultiTouchEventsMultiTouchDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMultiTouchEvents:multiTouchDeviceIndex:"), events, index)
}

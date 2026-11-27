// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZKeyboardEventSender protocol.
type VZKeyboardEventSender interface {
	objectivec.IObject

	// SendKeyboardEventsKeyboardID protocol.
	SendKeyboardEventsKeyboardID(events VZOpaqueKeyboardEvents, id uint32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZKeyboardEventSenderObject wraps an existing Objective-C object that conforms to the VZKeyboardEventSender protocol.
type VZKeyboardEventSenderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZKeyboardEventSenderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZKeyboardEventSenderObjectFromID constructs a [VZKeyboardEventSenderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZKeyboardEventSenderObjectFromID(id objc.ID) VZKeyboardEventSenderObject {
	return VZKeyboardEventSenderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZKeyboardEventSenderObject) SendKeyboardEventsKeyboardID(events VZOpaqueKeyboardEvents, id uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendKeyboardEvents:keyboardID:"), events.UnsafePointer(), id)
}

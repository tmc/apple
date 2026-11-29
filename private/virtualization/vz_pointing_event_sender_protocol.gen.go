// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZPointingEventSender protocol.
type VZPointingEventSender interface {
	objectivec.IObject

	// SendDigitizerEventsPointingDeviceIndex protocol.
	SendDigitizerEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)

	// SendMagnifyEventsPointingDeviceIndex protocol.
	SendMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)

	// SendMouseEventsPointingDeviceIndex protocol.
	SendMouseEventsPointingDeviceIndex(events VZOpaqueMouseEvents, index uint32)

	// SendPointerNSEventPointingDeviceIndex protocol.
	SendPointerNSEventPointingDeviceIndex(nSEvent objectivec.IObject, index uint32)

	// SendQuickLookEventsPointingDeviceIndex protocol.
	SendQuickLookEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)

	// SendRotationEventsPointingDeviceIndex protocol.
	SendRotationEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)

	// SendScrollWheelEventsPointingDeviceIndex protocol.
	SendScrollWheelEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)

	// SendSmartMagnifyEventsPointingDeviceIndex protocol.
	SendSmartMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPointingEventSenderObject wraps an existing Objective-C object that conforms to the VZPointingEventSender protocol.
type VZPointingEventSenderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPointingEventSenderObjectFromID constructs a [VZPointingEventSenderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZPointingEventSenderObjectFromID(id objc.ID) VZPointingEventSenderObject {
	return VZPointingEventSenderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendDigitizerEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendDigitizerEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMagnifyEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendMouseEventsPointingDeviceIndex(events VZOpaqueMouseEvents, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMouseEvents:pointingDeviceIndex:"), events.UnsafePointer(), index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendPointerNSEventPointingDeviceIndex(nSEvent objectivec.IObject, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendPointerNSEvent:pointingDeviceIndex:"), nSEvent, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendQuickLookEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendQuickLookEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendRotationEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendRotationEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendScrollWheelEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendScrollWheelEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPointingEventSenderObject) SendSmartMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendSmartMagnifyEvents:pointingDeviceIndex:"), events, index)
}

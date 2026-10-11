// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTPMServiceProtocol protocol.
type GTPMServiceProtocol interface {
	objectivec.IObject

	// ClearOccupancyWithReply protocol.
	ClearOccupancyWithReply(reply unsafe.Pointer)

	// GetOccupancyWithReply protocol.
	GetOccupancyWithReply(reply unsafe.Pointer)

	// SetControlModeWithReply protocol.
	SetControlModeWithReply(mode int, reply unsafe.Pointer)

	// SetStateWithReply protocol.
	SetStateWithReply(state int, reply unsafe.Pointer)
}

// GTPMServiceProtocolObject wraps an existing Objective-C object that conforms to the GTPMServiceProtocol protocol.
type GTPMServiceProtocolObject struct {
	objectivec.Object
}

func (o GTPMServiceProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTPMServiceProtocolObjectFromID constructs a [GTPMServiceProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTPMServiceProtocolObjectFromID(id objc.ID) GTPMServiceProtocolObject {
	return GTPMServiceProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTPMServiceProtocolObject) ClearOccupancyWithReply(reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("clearOccupancyWithReply:"), reply)
}
func (o GTPMServiceProtocolObject) GetOccupancyWithReply(reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getOccupancyWithReply:"), reply)
}
func (o GTPMServiceProtocolObject) SetControlModeWithReply(mode int, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setControlMode:withReply:"), mode, reply)
}
func (o GTPMServiceProtocolObject) SetStateWithReply(state int, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setState:withReply:"), state, reply)
}

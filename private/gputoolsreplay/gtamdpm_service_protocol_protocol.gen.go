// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTAMDPMServiceProtocol protocol.
type GTAMDPMServiceProtocol interface {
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

// GTAMDPMServiceProtocolObject wraps an existing Objective-C object that conforms to the GTAMDPMServiceProtocol protocol.
type GTAMDPMServiceProtocolObject struct {
	objectivec.Object
}

func (o GTAMDPMServiceProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTAMDPMServiceProtocolObjectFromID constructs a [GTAMDPMServiceProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTAMDPMServiceProtocolObjectFromID(id objc.ID) GTAMDPMServiceProtocolObject {
	return GTAMDPMServiceProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTAMDPMServiceProtocolObject) ClearOccupancyWithReply(reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("clearOccupancyWithReply:"), reply)
}
func (o GTAMDPMServiceProtocolObject) GetOccupancyWithReply(reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getOccupancyWithReply:"), reply)
}
func (o GTAMDPMServiceProtocolObject) SetControlModeWithReply(mode int, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setControlMode:withReply:"), mode, reply)
}
func (o GTAMDPMServiceProtocolObject) SetStateWithReply(state int, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setState:withReply:"), state, reply)
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIOCommandBufferSPI protocol.
type MTLIOCommandBufferSPI interface {
	objectivec.IObject

	// Barrier protocol.
	Barrier()

	// EncodeSignalEventValue protocol.
	EncodeSignalEventValue(event objectivec.IObject, value uint64)

	// EncodeWaitForEventValue protocol.
	EncodeWaitForEventValue(event objectivec.IObject, value uint64)

	// GlobalTraceObjectID protocol.
	GlobalTraceObjectID() uint64
}

// MTLIOCommandBufferSPIObject wraps an existing Objective-C object that conforms to the MTLIOCommandBufferSPI protocol.
type MTLIOCommandBufferSPIObject struct {
	objectivec.Object
}

func (o MTLIOCommandBufferSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIOCommandBufferSPIObjectFromID constructs a [MTLIOCommandBufferSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIOCommandBufferSPIObjectFromID(id objc.ID) MTLIOCommandBufferSPIObject {
	return MTLIOCommandBufferSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIOCommandBufferSPIObject) Barrier() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("barrier"))
}
func (o MTLIOCommandBufferSPIObject) EncodeSignalEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeSignalEvent:value:"), event, value)
}
func (o MTLIOCommandBufferSPIObject) EncodeWaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeWaitForEvent:value:"), event, value)
}
func (o MTLIOCommandBufferSPIObject) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalTraceObjectID"))
	return rv
}

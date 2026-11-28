// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIOCommandQueueSPI protocol.
type MTLIOCommandQueueSPI interface {
	objectivec.IObject

	// Barrier protocol.
	Barrier()

	// Device protocol.
	Device() objectivec.IObject

	// GlobalTraceObjectID protocol.
	GlobalTraceObjectID() uint64
}

// MTLIOCommandQueueSPIObject wraps an existing Objective-C object that conforms to the MTLIOCommandQueueSPI protocol.
type MTLIOCommandQueueSPIObject struct {
	objectivec.Object
}

func (o MTLIOCommandQueueSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIOCommandQueueSPIObjectFromID constructs a [MTLIOCommandQueueSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIOCommandQueueSPIObjectFromID(id objc.ID) MTLIOCommandQueueSPIObject {
	return MTLIOCommandQueueSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIOCommandQueueSPIObject) Barrier() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("barrier"))
}
func (o MTLIOCommandQueueSPIObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLIOCommandQueueSPIObject) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalTraceObjectID"))
	return rv
}

// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLSerializerObjectRefAllocator protocol.
type MTLSerializerObjectRefAllocator interface {
	objectivec.IObject

	// AllocateObjectRef protocol.
	AllocateObjectRef() uint32

	// ReleaseObjectRef protocol.
	ReleaseObjectRef(ref uint32)
}

// MTLSerializerObjectRefAllocatorObject wraps an existing Objective-C object that conforms to the MTLSerializerObjectRefAllocator protocol.
type MTLSerializerObjectRefAllocatorObject struct {
	objectivec.Object
}

func (o MTLSerializerObjectRefAllocatorObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLSerializerObjectRefAllocatorObjectFromID constructs a [MTLSerializerObjectRefAllocatorObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLSerializerObjectRefAllocatorObjectFromID(id objc.ID) MTLSerializerObjectRefAllocatorObject {
	return MTLSerializerObjectRefAllocatorObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLSerializerObjectRefAllocatorObject) AllocateObjectRef() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("allocateObjectRef"))
	return rv
}
func (o MTLSerializerObjectRefAllocatorObject) ReleaseObjectRef(ref uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("releaseObjectRef:"), ref)
}

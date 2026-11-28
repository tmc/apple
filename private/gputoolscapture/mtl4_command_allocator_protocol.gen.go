// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4CommandAllocator protocol.
type MTL4CommandAllocator interface {
	objectivec.IObject

	// AllocatedSize protocol.
	AllocatedSize() uint64

	// Device protocol.
	Device() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// Reset protocol.
	Reset()
}

// MTL4CommandAllocatorObject wraps an existing Objective-C object that conforms to the MTL4CommandAllocator protocol.
type MTL4CommandAllocatorObject struct {
	objectivec.Object
}

func (o MTL4CommandAllocatorObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4CommandAllocatorObjectFromID constructs a [MTL4CommandAllocatorObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4CommandAllocatorObjectFromID(id objc.ID) MTL4CommandAllocatorObject {
	return MTL4CommandAllocatorObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4CommandAllocatorObject) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("allocatedSize"))
	return rv
}
func (o MTL4CommandAllocatorObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandAllocatorObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandAllocatorObject) Reset() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reset"))
}

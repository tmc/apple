// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLResourceViewPool protocol.
type MTLResourceViewPool interface {
	objectivec.IObject

	// BaseResourceID protocol.
	BaseResourceID() metal.MTLResourceID

	// CopyResourceViewsFromPoolSourceRangeDestinationIndex protocol.
	CopyResourceViewsFromPoolSourceRangeDestinationIndex(pool objectivec.IObject, range_ foundation.NSRange, index uint64) metal.MTLResourceID

	// Device protocol.
	Device() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// ResourceViewCount protocol.
	ResourceViewCount() uint64
}

// MTLResourceViewPoolObject wraps an existing Objective-C object that conforms to the MTLResourceViewPool protocol.
type MTLResourceViewPoolObject struct {
	objectivec.Object
}

func (o MTLResourceViewPoolObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLResourceViewPoolObjectFromID constructs a [MTLResourceViewPoolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLResourceViewPoolObjectFromID(id objc.ID) MTLResourceViewPoolObject {
	return MTLResourceViewPoolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLResourceViewPoolObject) BaseResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("baseResourceID"))
	return rv
}
func (o MTLResourceViewPoolObject) CopyResourceViewsFromPoolSourceRangeDestinationIndex(pool objectivec.IObject, range_ foundation.NSRange, index uint64) metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("copyResourceViewsFromPool:sourceRange:destinationIndex:"), pool, range_, index)
	return rv
}
func (o MTLResourceViewPoolObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLResourceViewPoolObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLResourceViewPoolObject) ResourceViewCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceViewCount"))
	return rv
}

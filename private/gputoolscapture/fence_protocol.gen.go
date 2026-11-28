// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFence protocol.
type MTLFence interface {
	objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// SetLabel protocol.
	SetLabel(label objectivec.IObject)
}

// MTLFenceObject wraps an existing Objective-C object that conforms to the MTLFence protocol.
type MTLFenceObject struct {
	objectivec.Object
}

func (o MTLFenceObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFenceObjectFromID constructs a [MTLFenceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFenceObjectFromID(id objc.ID) MTLFenceObject {
	return MTLFenceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFenceObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLFenceObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLFenceObject) SetLabel(label objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLabel:"), label)
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIOFileHandle protocol.
type MTLIOFileHandle interface {
	objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// SetLabel protocol.
	SetLabel(label objectivec.IObject)
}

// MTLIOFileHandleObject wraps an existing Objective-C object that conforms to the MTLIOFileHandle protocol.
type MTLIOFileHandleObject struct {
	objectivec.Object
}

func (o MTLIOFileHandleObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIOFileHandleObjectFromID constructs a [MTLIOFileHandleObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIOFileHandleObjectFromID(id objc.ID) MTLIOFileHandleObject {
	return MTLIOFileHandleObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIOFileHandleObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLIOFileHandleObject) SetLabel(label objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLabel:"), label)
}

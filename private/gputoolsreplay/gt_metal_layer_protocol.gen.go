// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMetalLayer protocol.
type GTMetalLayer interface {
	objectivec.IObject

	// NextDrawable protocol.
	NextDrawable(drawable *uintptr) objectivec.IObject
}

// GTMetalLayerObject wraps an existing Objective-C object that conforms to the GTMetalLayer protocol.
type GTMetalLayerObject struct {
	objectivec.Object
}

func (o GTMetalLayerObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMetalLayerObjectFromID constructs a [GTMetalLayerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMetalLayerObjectFromID(id objc.ID) GTMetalLayerObject {
	return GTMetalLayerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMetalLayerObject) NextDrawable(drawable *uintptr) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("nextDrawable:"), drawable)
	return objectivec.Object{ID: rv}
}

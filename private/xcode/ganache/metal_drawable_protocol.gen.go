// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// CAMetalDrawable protocol.
type CAMetalDrawable interface {
	objectivec.IObject
}

// CAMetalDrawableObject wraps an existing Objective-C object that conforms to the CAMetalDrawable protocol.
type CAMetalDrawableObject struct {
	objectivec.Object
}

func (o CAMetalDrawableObject) BaseObject() objectivec.Object {
	return o.Object
}

// CAMetalDrawableObjectFromID constructs a [CAMetalDrawableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CAMetalDrawableObjectFromID(id objc.ID) CAMetalDrawableObject {
	return CAMetalDrawableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

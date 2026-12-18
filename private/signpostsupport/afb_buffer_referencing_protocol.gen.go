// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// AFBBufferReferencing protocol.
type AFBBufferReferencing interface {
	objectivec.IObject
}

// AFBBufferReferencingObject wraps an existing Objective-C object that conforms to the AFBBufferReferencing protocol.
type AFBBufferReferencingObject struct {
	objectivec.Object
}

func (o AFBBufferReferencingObject) BaseObject() objectivec.Object {
	return o.Object
}

// AFBBufferReferencingObjectFromID constructs a [AFBBufferReferencingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AFBBufferReferencingObjectFromID(id objc.ID) AFBBufferReferencingObject {
	return AFBBufferReferencingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

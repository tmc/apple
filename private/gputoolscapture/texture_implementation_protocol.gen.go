// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLTextureImplementation protocol.
type MTLTextureImplementation interface {
	objectivec.IObject

	// FormattedDescription protocol.
	FormattedDescription(description uint64) objectivec.IObject
}

// MTLTextureImplementationObject wraps an existing Objective-C object that conforms to the MTLTextureImplementation protocol.
type MTLTextureImplementationObject struct {
	objectivec.Object
}

func (o MTLTextureImplementationObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLTextureImplementationObjectFromID constructs a [MTLTextureImplementationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLTextureImplementationObjectFromID(id objc.ID) MTLTextureImplementationObject {
	return MTLTextureImplementationObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLTextureImplementationObject) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}

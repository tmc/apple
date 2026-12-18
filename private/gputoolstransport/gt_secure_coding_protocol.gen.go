// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTSecureCoding protocol.
type GTSecureCoding interface {
	objectivec.IObject

	// UnarchiverClasses protocol.
	UnarchiverClasses() objectivec.IObject
}

// GTSecureCodingObject wraps an existing Objective-C object that conforms to the GTSecureCoding protocol.
type GTSecureCodingObject struct {
	objectivec.Object
}

func (o GTSecureCodingObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTSecureCodingObjectFromID constructs a [GTSecureCodingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTSecureCodingObjectFromID(id objc.ID) GTSecureCodingObject {
	return GTSecureCodingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTSecureCodingObject) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

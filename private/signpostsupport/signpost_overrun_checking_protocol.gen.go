// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostOverrunChecking protocol.
type SignpostOverrunChecking interface {
	objectivec.IObject

	// IsPotentiallyLong protocol.
	IsPotentiallyLong() bool
}

// SignpostOverrunCheckingObject wraps an existing Objective-C object that conforms to the SignpostOverrunChecking protocol.
type SignpostOverrunCheckingObject struct {
	objectivec.Object
}

func (o SignpostOverrunCheckingObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostOverrunCheckingObjectFromID constructs a [SignpostOverrunCheckingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostOverrunCheckingObjectFromID(id objc.ID) SignpostOverrunCheckingObject {
	return SignpostOverrunCheckingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostOverrunCheckingObject) IsPotentiallyLong() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isPotentiallyLong"))
	return rv
}

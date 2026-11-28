// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalNDArrayConvolution2D protocol.
type MPSExternalNDArrayConvolution2D interface {
	objectivec.IObject
}

// MPSExternalNDArrayConvolution2DObject wraps an existing Objective-C object that conforms to the MPSExternalNDArrayConvolution2D protocol.
type MPSExternalNDArrayConvolution2DObject struct {
	objectivec.Object
}

func (o MPSExternalNDArrayConvolution2DObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalNDArrayConvolution2DObjectFromID constructs a [MPSExternalNDArrayConvolution2DObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalNDArrayConvolution2DObjectFromID(id objc.ID) MPSExternalNDArrayConvolution2DObject {
	return MPSExternalNDArrayConvolution2DObject{
		Object: objectivec.ObjectFromID(id),
	}
}

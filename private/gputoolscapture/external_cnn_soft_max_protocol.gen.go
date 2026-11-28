// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNSoftMax protocol.
type MPSExternalCNNSoftMax interface {
	objectivec.IObject
}

// MPSExternalCNNSoftMaxObject wraps an existing Objective-C object that conforms to the MPSExternalCNNSoftMax protocol.
type MPSExternalCNNSoftMaxObject struct {
	objectivec.Object
}

func (o MPSExternalCNNSoftMaxObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNSoftMaxObjectFromID constructs a [MPSExternalCNNSoftMaxObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNSoftMaxObjectFromID(id objc.ID) MPSExternalCNNSoftMaxObject {
	return MPSExternalCNNSoftMaxObject{
		Object: objectivec.ObjectFromID(id),
	}
}

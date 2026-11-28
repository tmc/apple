// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNDilatedPoolingMax protocol.
type MPSExternalCNNDilatedPoolingMax interface {
	objectivec.IObject
}

// MPSExternalCNNDilatedPoolingMaxObject wraps an existing Objective-C object that conforms to the MPSExternalCNNDilatedPoolingMax protocol.
type MPSExternalCNNDilatedPoolingMaxObject struct {
	objectivec.Object
}

func (o MPSExternalCNNDilatedPoolingMaxObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNDilatedPoolingMaxObjectFromID constructs a [MPSExternalCNNDilatedPoolingMaxObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNDilatedPoolingMaxObjectFromID(id objc.ID) MPSExternalCNNDilatedPoolingMaxObject {
	return MPSExternalCNNDilatedPoolingMaxObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNPoolingMax protocol.
type MPSExternalCNNPoolingMax interface {
	objectivec.IObject
}

// MPSExternalCNNPoolingMaxObject wraps an existing Objective-C object that conforms to the MPSExternalCNNPoolingMax protocol.
type MPSExternalCNNPoolingMaxObject struct {
	objectivec.Object
}

func (o MPSExternalCNNPoolingMaxObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNPoolingMaxObjectFromID constructs a [MPSExternalCNNPoolingMaxObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNPoolingMaxObjectFromID(id objc.ID) MPSExternalCNNPoolingMaxObject {
	return MPSExternalCNNPoolingMaxObject{
		Object: objectivec.ObjectFromID(id),
	}
}

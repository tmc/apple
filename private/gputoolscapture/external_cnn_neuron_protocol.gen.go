// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNNeuron protocol.
type MPSExternalCNNNeuron interface {
	objectivec.IObject
}

// MPSExternalCNNNeuronObject wraps an existing Objective-C object that conforms to the MPSExternalCNNNeuron protocol.
type MPSExternalCNNNeuronObject struct {
	objectivec.Object
}

func (o MPSExternalCNNNeuronObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNNeuronObjectFromID constructs a [MPSExternalCNNNeuronObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNNeuronObjectFromID(id objc.ID) MPSExternalCNNNeuronObject {
	return MPSExternalCNNNeuronObject{
		Object: objectivec.ObjectFromID(id),
	}
}

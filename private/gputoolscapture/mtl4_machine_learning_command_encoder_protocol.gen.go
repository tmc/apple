// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4MachineLearningCommandEncoder protocol.
type MTL4MachineLearningCommandEncoder interface {
	objectivec.IObject

	// DispatchNetworkWithIntermediatesHeap protocol.
	DispatchNetworkWithIntermediatesHeap(heap objectivec.IObject)

	// SetArgumentTable protocol.
	SetArgumentTable(table objectivec.IObject)

	// SetPipelineState protocol.
	SetPipelineState(state objectivec.IObject)
}

// MTL4MachineLearningCommandEncoderObject wraps an existing Objective-C object that conforms to the MTL4MachineLearningCommandEncoder protocol.
type MTL4MachineLearningCommandEncoderObject struct {
	objectivec.Object
}

func (o MTL4MachineLearningCommandEncoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4MachineLearningCommandEncoderObjectFromID constructs a [MTL4MachineLearningCommandEncoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4MachineLearningCommandEncoderObjectFromID(id objc.ID) MTL4MachineLearningCommandEncoderObject {
	return MTL4MachineLearningCommandEncoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4MachineLearningCommandEncoderObject) DispatchNetworkWithIntermediatesHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dispatchNetworkWithIntermediatesHeap:"), heap)
}
func (o MTL4MachineLearningCommandEncoderObject) SetArgumentTable(table objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setArgumentTable:"), table)
}
func (o MTL4MachineLearningCommandEncoderObject) SetPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPipelineState:"), state)
}

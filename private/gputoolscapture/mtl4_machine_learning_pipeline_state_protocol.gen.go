// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4MachineLearningPipelineState protocol.
type MTL4MachineLearningPipelineState interface {
	objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// IntermediatesHeapSize protocol.
	IntermediatesHeapSize() uint64

	// Label protocol.
	Label() objectivec.IObject

	// Reflection protocol.
	Reflection() objectivec.IObject
}

// MTL4MachineLearningPipelineStateObject wraps an existing Objective-C object that conforms to the MTL4MachineLearningPipelineState protocol.
type MTL4MachineLearningPipelineStateObject struct {
	objectivec.Object
}

func (o MTL4MachineLearningPipelineStateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4MachineLearningPipelineStateObjectFromID constructs a [MTL4MachineLearningPipelineStateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4MachineLearningPipelineStateObjectFromID(id objc.ID) MTL4MachineLearningPipelineStateObject {
	return MTL4MachineLearningPipelineStateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4MachineLearningPipelineStateObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTL4MachineLearningPipelineStateObject) IntermediatesHeapSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("intermediatesHeapSize"))
	return rv
}
func (o MTL4MachineLearningPipelineStateObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTL4MachineLearningPipelineStateObject) Reflection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflection"))
	return objectivec.Object{ID: rv}
}

// Code generated from Apple documentation for Metal. DO NOT EDIT.

package metal

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// Describes an object containing debug information from Metal to your app after completing a workload.
//
// See: https://developer.apple.com/documentation/Metal/MTL4CommitFeedback
type MTL4CommitFeedback interface {
	objectivec.IObject

	// A description of an error when the GPU encounters an issue as it runs the committed command buffers.
	//
	// See: https://developer.apple.com/documentation/Metal/MTL4CommitFeedback/error
	Error() foundation.NSError

	// The host time, in seconds, when the GPU finishes execution of the committed command buffers.
	//
	// See: https://developer.apple.com/documentation/Metal/MTL4CommitFeedback/gpuEndTime
	GPUEndTime() corefoundation.CFTimeInterval

	// The host time, in seconds, when the GPU starts execution of the committed command buffers.
	//
	// See: https://developer.apple.com/documentation/Metal/MTL4CommitFeedback/gpuStartTime
	GPUStartTime() corefoundation.CFTimeInterval
}

// MTL4CommitFeedbackObject wraps an existing Objective-C object that conforms to the MTL4CommitFeedback protocol.
type MTL4CommitFeedbackObject struct {
	objectivec.Object
}

func (o MTL4CommitFeedbackObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4CommitFeedbackObjectFromID constructs a [MTL4CommitFeedbackObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4CommitFeedbackObjectFromID(id objc.ID) MTL4CommitFeedbackObject {
	return MTL4CommitFeedbackObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// A description of an error when the GPU encounters an issue as it runs the
// committed command buffers.
//
// See: https://developer.apple.com/documentation/Metal/MTL4CommitFeedback/error
func (o MTL4CommitFeedbackObject) Error() foundation.NSError {
	rv := objc.Send[foundation.NSError](o.ID, objc.Sel("error"))
	return foundation.NSError(rv)
}

// The host time, in seconds, when the GPU finishes execution of the committed
// command buffers.
//
// See: https://developer.apple.com/documentation/Metal/MTL4CommitFeedback/gpuEndTime
func (o MTL4CommitFeedbackObject) GPUEndTime() corefoundation.CFTimeInterval {
	rv := objc.Send[corefoundation.CFTimeInterval](o.ID, objc.Sel("GPUEndTime"))
	return corefoundation.CFTimeInterval(rv)
}

// The host time, in seconds, when the GPU starts execution of the committed
// command buffers.
//
// See: https://developer.apple.com/documentation/Metal/MTL4CommitFeedback/gpuStartTime
func (o MTL4CommitFeedbackObject) GPUStartTime() corefoundation.CFTimeInterval {
	rv := objc.Send[corefoundation.CFTimeInterval](o.ID, objc.Sel("GPUStartTime"))
	return corefoundation.CFTimeInterval(rv)
}

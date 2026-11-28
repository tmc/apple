// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLMotionEstimationPipeline protocol.
type MTLMotionEstimationPipeline interface {
	objectivec.IObject

	// TextureHeight protocol.
	TextureHeight() uint64

	// TextureWidth protocol.
	TextureWidth() uint64
}

// MTLMotionEstimationPipelineObject wraps an existing Objective-C object that conforms to the MTLMotionEstimationPipeline protocol.
type MTLMotionEstimationPipelineObject struct {
	objectivec.Object
}

func (o MTLMotionEstimationPipelineObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLMotionEstimationPipelineObjectFromID constructs a [MTLMotionEstimationPipelineObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLMotionEstimationPipelineObjectFromID(id objc.ID) MTLMotionEstimationPipelineObject {
	return MTLMotionEstimationPipelineObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLMotionEstimationPipelineObject) TextureHeight() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("textureHeight"))
	return rv
}
func (o MTLMotionEstimationPipelineObject) TextureWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("textureWidth"))
	return rv
}

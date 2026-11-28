// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLVideoCommandEncoderSPI protocol.
type MTLVideoCommandEncoderSPI interface {
	objectivec.IObject

	// GenerateMotionVectorsForTexturePreviousTextureResultBufferBufferOffset protocol.
	GenerateMotionVectorsForTexturePreviousTextureResultBufferBufferOffset(texture objectivec.IObject, texture2 objectivec.IObject, buffer objectivec.IObject, offset uint64)

	// SetMotionEstimationPipeline protocol.
	SetMotionEstimationPipeline(pipeline objectivec.IObject)

	// UpdateFence protocol.
	UpdateFence(fence objectivec.IObject)

	// WaitForFence protocol.
	WaitForFence(fence objectivec.IObject)
}

// MTLVideoCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTLVideoCommandEncoderSPI protocol.
type MTLVideoCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTLVideoCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLVideoCommandEncoderSPIObjectFromID constructs a [MTLVideoCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLVideoCommandEncoderSPIObjectFromID(id objc.ID) MTLVideoCommandEncoderSPIObject {
	return MTLVideoCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLVideoCommandEncoderSPIObject) GenerateMotionVectorsForTexturePreviousTextureResultBufferBufferOffset(texture objectivec.IObject, texture2 objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("generateMotionVectorsForTexture:previousTexture:resultBuffer:bufferOffset:"), texture, texture2, buffer, offset)
}
func (o MTLVideoCommandEncoderSPIObject) SetMotionEstimationPipeline(pipeline objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMotionEstimationPipeline:"), pipeline)
}
func (o MTLVideoCommandEncoderSPIObject) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("updateFence:"), fence)
}
func (o MTLVideoCommandEncoderSPIObject) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForFence:"), fence)
}

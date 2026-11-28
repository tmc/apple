// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNPoolingAverage protocol.
type MPSExternalCNNPoolingAverage interface {
	objectivec.IObject

	// EncodeBatchToCommandBufferComputeCommandEncoderOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoZeroPadSizeXZeroPadSizeYPredicationBufferPredicationOffset protocol.
	EncodeBatchToCommandBufferComputeCommandEncoderOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoZeroPadSizeXZeroPadSizeYPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, x uint64, y uint64, buffer2 objectivec.IObject, offset uint64) uint64

	// EncodeToCommandBufferComputeCommandEncoderOptionsSourceTextureSourceInfoDestinationTextureDestinationInfoZeroPadSizeXZeroPadSizeY protocol.
	EncodeToCommandBufferComputeCommandEncoderOptionsSourceTextureSourceInfoDestinationTextureDestinationInfoZeroPadSizeXZeroPadSizeY(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, texture objectivec.IObject, info unsafe.Pointer, texture2 objectivec.IObject, info2 unsafe.Pointer, x uint64, y uint64) uint64
}

// MPSExternalCNNPoolingAverageObject wraps an existing Objective-C object that conforms to the MPSExternalCNNPoolingAverage protocol.
type MPSExternalCNNPoolingAverageObject struct {
	objectivec.Object
}

func (o MPSExternalCNNPoolingAverageObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNPoolingAverageObjectFromID constructs a [MPSExternalCNNPoolingAverageObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNPoolingAverageObjectFromID(id objc.ID) MPSExternalCNNPoolingAverageObject {
	return MPSExternalCNNPoolingAverageObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalCNNPoolingAverageObject) EncodeBatchToCommandBufferComputeCommandEncoderOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoZeroPadSizeXZeroPadSizeYPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, x uint64, y uint64, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeBatchToCommandBuffer:computeCommandEncoder:options:sourceTextures:sourceInfo:destinationTextures:destinationInfo:zeroPadSizeX:zeroPadSizeY:predicationBuffer:predicationOffset:"), buffer, encoder, options, textures, info, textures2, info2, x, y, buffer2, offset)
	return rv
}
func (o MPSExternalCNNPoolingAverageObject) EncodeToCommandBufferComputeCommandEncoderOptionsSourceTextureSourceInfoDestinationTextureDestinationInfoZeroPadSizeXZeroPadSizeY(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, texture objectivec.IObject, info unsafe.Pointer, texture2 objectivec.IObject, info2 unsafe.Pointer, x uint64, y uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeToCommandBuffer:computeCommandEncoder:options:sourceTexture:sourceInfo:destinationTexture:destinationInfo:zeroPadSizeX:zeroPadSizeY:"), buffer, encoder, options, texture, info, texture2, info2, x, y)
	return rv
}

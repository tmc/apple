// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNUnary protocol.
type MPSExternalCNNUnary interface {
	objectivec.IObject

	// EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset protocol.
	EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64
}

// MPSExternalCNNUnaryObject wraps an existing Objective-C object that conforms to the MPSExternalCNNUnary protocol.
type MPSExternalCNNUnaryObject struct {
	objectivec.Object
}

func (o MPSExternalCNNUnaryObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNUnaryObjectFromID constructs a [MPSExternalCNNUnaryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNUnaryObjectFromID(id objc.ID) MPSExternalCNNUnaryObject {
	return MPSExternalCNNUnaryObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalCNNUnaryObject) EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeBatchToCommandBuffer:computeCommandEncoder:options:pluginOptions:sourceTextures:sourceInfo:destinationTextures:destinationInfo:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, textures, info, textures2, info2, buffer2, offset)
	return rv
}

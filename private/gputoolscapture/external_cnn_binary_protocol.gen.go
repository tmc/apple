// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNBinary protocol.
type MPSExternalCNNBinary interface {
	objectivec.IObject

	// EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset protocol.
	EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, textures3 objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64
}

// MPSExternalCNNBinaryObject wraps an existing Objective-C object that conforms to the MPSExternalCNNBinary protocol.
type MPSExternalCNNBinaryObject struct {
	objectivec.Object
}

func (o MPSExternalCNNBinaryObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNBinaryObjectFromID constructs a [MPSExternalCNNBinaryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNBinaryObjectFromID(id objc.ID) MPSExternalCNNBinaryObject {
	return MPSExternalCNNBinaryObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalCNNBinaryObject) EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, textures3 objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeBatchToCommandBuffer:computeCommandEncoder:options:pluginOptions:primaryTextures:primaryInfo:secondaryTextures:secondaryInfo:destinationTextures:destinationInfo:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, textures, info, textures2, info2, textures3, info3, buffer2, offset)
	return rv
}

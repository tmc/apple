// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNConvolutionGradient protocol.
type MPSExternalCNNConvolutionGradient interface {
	objectivec.IObject

	// EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoWeightsGradientBiasesGradientAccumulatePredicationBufferPredicationOffset protocol.
	EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoWeightsGradientBiasesGradientAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, gradient2 objectivec.IObject, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64

	// ReloadWeights protocol.
	ReloadWeights(weights *MPSPluginCNNConvolutionData)

	// ReloadWeightsWithCommandBufferEncoderWeightsWeightsDataTypePredicationBufferPredicationOffset protocol.
	ReloadWeightsWithCommandBufferEncoderWeightsWeightsDataTypePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, buffer2 objectivec.IObject, offset uint64)
}

// MPSExternalCNNConvolutionGradientObject wraps an existing Objective-C object that conforms to the MPSExternalCNNConvolutionGradient protocol.
type MPSExternalCNNConvolutionGradientObject struct {
	objectivec.Object
}

func (o MPSExternalCNNConvolutionGradientObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNConvolutionGradientObjectFromID constructs a [MPSExternalCNNConvolutionGradientObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNConvolutionGradientObjectFromID(id objc.ID) MPSExternalCNNConvolutionGradientObject {
	return MPSExternalCNNConvolutionGradientObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalCNNConvolutionGradientObject) EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoWeightsGradientBiasesGradientAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, gradient2 objectivec.IObject, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeBatchToCommandBuffer:computeCommandEncoder:options:pluginOptions:primaryTextures:primaryInfo:secondaryTextures:secondaryInfo:weightsGradient:biasesGradient:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, textures, info, textures2, info2, gradient, gradient2, accumulate, buffer2, offset)
	return rv
}
func (o MPSExternalCNNConvolutionGradientObject) ReloadWeights(weights *MPSPluginCNNConvolutionData) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reloadWeights:"), unsafe.Pointer(weights))
}
func (o MPSExternalCNNConvolutionGradientObject) ReloadWeightsWithCommandBufferEncoderWeightsWeightsDataTypePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reloadWeightsWithCommandBuffer:encoder:weights:weightsDataType:predicationBuffer:predicationOffset:"), buffer, encoder, weights, type_, buffer2, offset)
}

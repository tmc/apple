// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalCNNConvolution protocol.
type MPSExternalCNNConvolution interface {
	objectivec.IObject

	// ExportWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset protocol.
	ExportWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64)

	// ReloadWeightsAndBiases protocol.
	ReloadWeightsAndBiases(biases *MPSPluginCNNConvolutionData)

	// ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset protocol.
	ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
}

// MPSExternalCNNConvolutionObject wraps an existing Objective-C object that conforms to the MPSExternalCNNConvolution protocol.
type MPSExternalCNNConvolutionObject struct {
	objectivec.Object
}

func (o MPSExternalCNNConvolutionObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalCNNConvolutionObjectFromID constructs a [MPSExternalCNNConvolutionObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalCNNConvolutionObjectFromID(id objc.ID) MPSExternalCNNConvolutionObject {
	return MPSExternalCNNConvolutionObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalCNNConvolutionObject) ExportWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("exportWeightsAndBiasesWithCommandBuffer:encoder:weights:weightsDataType:biases:predicationBuffer:predicationOffset:"), buffer, encoder, weights, type_, biases, buffer2, offset)
}
func (o MPSExternalCNNConvolutionObject) ReloadWeightsAndBiases(biases *MPSPluginCNNConvolutionData) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reloadWeightsAndBiases:"), unsafe.Pointer(biases))
}
func (o MPSExternalCNNConvolutionObject) ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reloadWeightsAndBiasesWithCommandBuffer:encoder:weights:weightsDataType:biases:predicationBuffer:predicationOffset:"), buffer, encoder, weights, type_, biases, buffer2, offset)
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalMatrixFullyConnected protocol.
type MPSExternalMatrixFullyConnected interface {
	objectivec.IObject

	// EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterCPredicationBufferPredicationOffset protocol.
	EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterCPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, info unsafe.Pointer, matrix2 objectivec.IObject, info2 unsafe.Pointer, vector objectivec.IObject, info3 unsafe.Pointer, matrix3 objectivec.IObject, info4 unsafe.Pointer, alpha float64, vectors uint64, channels uint64, channels2 uint64, type_ int32, a float32, b float32, c float32, buffer2 objectivec.IObject, offset uint64) uint64
}

// MPSExternalMatrixFullyConnectedObject wraps an existing Objective-C object that conforms to the MPSExternalMatrixFullyConnected protocol.
type MPSExternalMatrixFullyConnectedObject struct {
	objectivec.Object
}

func (o MPSExternalMatrixFullyConnectedObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalMatrixFullyConnectedObjectFromID constructs a [MPSExternalMatrixFullyConnectedObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalMatrixFullyConnectedObjectFromID(id objc.ID) MPSExternalMatrixFullyConnectedObject {
	return MPSExternalMatrixFullyConnectedObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalMatrixFullyConnectedObject) EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterCPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, info unsafe.Pointer, matrix2 objectivec.IObject, info2 unsafe.Pointer, vector objectivec.IObject, info3 unsafe.Pointer, matrix3 objectivec.IObject, info4 unsafe.Pointer, alpha float64, vectors uint64, channels uint64, channels2 uint64, type_ int32, a float32, b float32, c float32, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:inputMatrix:inputMatrixInfo:weightMatrix:weightMatrixInfo:biasVector:biasVectorInfo:resultMatrix:resultMatrixInfo:alpha:numberOfFeatureVectors:inputFeatureChannels:outputFeatureChannels:neuronType:neuronParameterA:neuronParameterB:neuronParameterC:predicationBuffer:predicationOffset:"), buffer, encoder, options, size, matrix, info, matrix2, info2, vector, info3, matrix3, info4, alpha, vectors, channels, channels2, type_, a, b, c, buffer2, offset)
	return rv
}

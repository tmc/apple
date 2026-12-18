// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalMatrixFullyConnected] class.
var (
	_CaptureMPSExternalMatrixFullyConnectedClass     CaptureMPSExternalMatrixFullyConnectedClass
	_CaptureMPSExternalMatrixFullyConnectedClassOnce sync.Once
)

func getCaptureMPSExternalMatrixFullyConnectedClass() CaptureMPSExternalMatrixFullyConnectedClass {
	_CaptureMPSExternalMatrixFullyConnectedClassOnce.Do(func() {
		_CaptureMPSExternalMatrixFullyConnectedClass = CaptureMPSExternalMatrixFullyConnectedClass{class: objc.GetClass("CaptureMPSExternalMatrixFullyConnected")}
	})
	return _CaptureMPSExternalMatrixFullyConnectedClass
}

// GetCaptureMPSExternalMatrixFullyConnectedClass returns the class object for CaptureMPSExternalMatrixFullyConnected.
func GetCaptureMPSExternalMatrixFullyConnectedClass() CaptureMPSExternalMatrixFullyConnectedClass {
	return getCaptureMPSExternalMatrixFullyConnectedClass()
}

type CaptureMPSExternalMatrixFullyConnectedClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalMatrixFullyConnectedClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalMatrixFullyConnectedClass) Alloc() CaptureMPSExternalMatrixFullyConnected {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalMatrixFullyConnected.EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC]
//   - [CaptureMPSExternalMatrixFullyConnected.EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterCPredicationBufferPredicationOffset]
type CaptureMPSExternalMatrixFullyConnected struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalMatrixFullyConnectedFromID constructs a [CaptureMPSExternalMatrixFullyConnected] from an objc.ID.
func CaptureMPSExternalMatrixFullyConnectedFromID(id objc.ID) CaptureMPSExternalMatrixFullyConnected {
	return CaptureMPSExternalMatrixFullyConnected{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalMatrixFullyConnected implements ICaptureMPSExternalMatrixFullyConnected.
var _ ICaptureMPSExternalMatrixFullyConnected = CaptureMPSExternalMatrixFullyConnected{}

// An interface definition for the [CaptureMPSExternalMatrixFullyConnected] class.
//
// # Methods
//
//   - [ICaptureMPSExternalMatrixFullyConnected.EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC]
//   - [ICaptureMPSExternalMatrixFullyConnected.EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterCPredicationBufferPredicationOffset]
type ICaptureMPSExternalMatrixFullyConnected interface {
	ICaptureMPSExternalPluginBase

	// Topic: Methods

	EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, info unsafe.Pointer, matrix2 objectivec.IObject, info2 unsafe.Pointer, vector objectivec.IObject, info3 unsafe.Pointer, matrix3 objectivec.IObject, info4 unsafe.Pointer, alpha float64, vectors uint64, channels uint64, channels2 uint64, type_ int32, a float32, b float32, c float32) uint64
	EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterCPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, info unsafe.Pointer, matrix2 objectivec.IObject, info2 unsafe.Pointer, vector objectivec.IObject, info3 unsafe.Pointer, matrix3 objectivec.IObject, info4 unsafe.Pointer, alpha float64, vectors uint64, channels uint64, channels2 uint64, type_ int32, a float32, b float32, c float32, buffer2 objectivec.IObject, offset uint64) uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalMatrixFullyConnected) Init() CaptureMPSExternalMatrixFullyConnected {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalMatrixFullyConnected) Autorelease() CaptureMPSExternalMatrixFullyConnected {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalMatrixFullyConnected creates a new CaptureMPSExternalMatrixFullyConnected instance.
func NewCaptureMPSExternalMatrixFullyConnected() CaptureMPSExternalMatrixFullyConnected {
	class := getCaptureMPSExternalMatrixFullyConnectedClass()
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalMatrixFullyConnectedWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalMatrixFullyConnected {
	instance := getCaptureMPSExternalMatrixFullyConnectedClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalMatrixFullyConnected{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalMatrixFullyConnectedFromID(rv)
}

func (c_ CaptureMPSExternalMatrixFullyConnected) EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, info unsafe.Pointer, matrix2 objectivec.IObject, info2 unsafe.Pointer, vector objectivec.IObject, info3 unsafe.Pointer, matrix3 objectivec.IObject, info4 unsafe.Pointer, alpha float64, vectors uint64, channels uint64, channels2 uint64, type_ int32, a float32, b float32, c float32) uint64 {
	rv := objc.SendIfResponds[uint64](c_.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:inputMatrix:inputMatrixInfo:weightMatrix:weightMatrixInfo:biasVector:biasVectorInfo:resultMatrix:resultMatrixInfo:alpha:numberOfFeatureVectors:inputFeatureChannels:outputFeatureChannels:neuronType:neuronParameterA:neuronParameterB:neuronParameterC:"), buffer, encoder, options, size, matrix, info, matrix2, info2, vector, info3, matrix3, info4, alpha, vectors, channels, channels2, type_, a, b, c)
	return rv
}
func (c_ CaptureMPSExternalMatrixFullyConnected) EncodeToCommandBufferEncoderOptionsBatchSizeInputMatrixInputMatrixInfoWeightMatrixWeightMatrixInfoBiasVectorBiasVectorInfoResultMatrixResultMatrixInfoAlphaNumberOfFeatureVectorsInputFeatureChannelsOutputFeatureChannelsNeuronTypeNeuronParameterANeuronParameterBNeuronParameterCPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, info unsafe.Pointer, matrix2 objectivec.IObject, info2 unsafe.Pointer, vector objectivec.IObject, info3 unsafe.Pointer, matrix3 objectivec.IObject, info4 unsafe.Pointer, alpha float64, vectors uint64, channels uint64, channels2 uint64, type_ int32, a float32, b float32, c float32, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c_.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:inputMatrix:inputMatrixInfo:weightMatrix:weightMatrixInfo:biasVector:biasVectorInfo:resultMatrix:resultMatrixInfo:alpha:numberOfFeatureVectors:inputFeatureChannels:outputFeatureChannels:neuronType:neuronParameterA:neuronParameterB:neuronParameterC:predicationBuffer:predicationOffset:"), buffer, encoder, options, size, matrix, info, matrix2, info2, vector, info3, matrix3, info4, alpha, vectors, channels, channels2, type_, a, b, c, buffer2, offset)
	return rv
}

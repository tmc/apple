// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNConvolution] class.
var (
	_CaptureMPSExternalCNNConvolutionClass     CaptureMPSExternalCNNConvolutionClass
	_CaptureMPSExternalCNNConvolutionClassOnce sync.Once
)

func getCaptureMPSExternalCNNConvolutionClass() CaptureMPSExternalCNNConvolutionClass {
	_CaptureMPSExternalCNNConvolutionClassOnce.Do(func() {
		_CaptureMPSExternalCNNConvolutionClass = CaptureMPSExternalCNNConvolutionClass{class: objc.GetClass("CaptureMPSExternalCNNConvolution")}
	})
	return _CaptureMPSExternalCNNConvolutionClass
}

// GetCaptureMPSExternalCNNConvolutionClass returns the class object for CaptureMPSExternalCNNConvolution.
func GetCaptureMPSExternalCNNConvolutionClass() CaptureMPSExternalCNNConvolutionClass {
	return getCaptureMPSExternalCNNConvolutionClass()
}

type CaptureMPSExternalCNNConvolutionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNConvolutionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNConvolutionClass) Alloc() CaptureMPSExternalCNNConvolution {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolution](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalCNNConvolution.ExportWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNConvolution.ExportWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNConvolution.OutputFeatureChannels]
//   - [CaptureMPSExternalCNNConvolution.SetOutputFeatureChannels]
//   - [CaptureMPSExternalCNNConvolution.ReloadWeightsAndBiases]
//   - [CaptureMPSExternalCNNConvolution.ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNConvolution.ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNConvolution.WeightsLength]
//   - [CaptureMPSExternalCNNConvolution.SetWeightsLength]
type CaptureMPSExternalCNNConvolution struct {
	CaptureMPSExternalCNNUnary
}

// CaptureMPSExternalCNNConvolutionFromID constructs a [CaptureMPSExternalCNNConvolution] from an objc.ID.
func CaptureMPSExternalCNNConvolutionFromID(id objc.ID) CaptureMPSExternalCNNConvolution {
	return CaptureMPSExternalCNNConvolution{CaptureMPSExternalCNNUnary: CaptureMPSExternalCNNUnaryFromID(id)}
}

// Ensure CaptureMPSExternalCNNConvolution implements ICaptureMPSExternalCNNConvolution.
var _ ICaptureMPSExternalCNNConvolution = CaptureMPSExternalCNNConvolution{}

// An interface definition for the [CaptureMPSExternalCNNConvolution] class.
//
// # Methods
//
//   - [ICaptureMPSExternalCNNConvolution.ExportWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNConvolution.ExportWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNConvolution.OutputFeatureChannels]
//   - [ICaptureMPSExternalCNNConvolution.SetOutputFeatureChannels]
//   - [ICaptureMPSExternalCNNConvolution.ReloadWeightsAndBiases]
//   - [ICaptureMPSExternalCNNConvolution.ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNConvolution.ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNConvolution.WeightsLength]
//   - [ICaptureMPSExternalCNNConvolution.SetWeightsLength]
type ICaptureMPSExternalCNNConvolution interface {
	ICaptureMPSExternalCNNUnary

	// Topic: Methods

	ExportWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	ExportWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	OutputFeatureChannels() uint64
	SetOutputFeatureChannels(value uint64)
	ReloadWeightsAndBiases(biases *MPSPluginCNNConvolutionData)
	ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	WeightsLength() uint64
	SetWeightsLength(value uint64)
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNConvolution) Init() CaptureMPSExternalCNNConvolution {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolution](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNConvolution) Autorelease() CaptureMPSExternalCNNConvolution {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolution](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNConvolution creates a new CaptureMPSExternalCNNConvolution instance.
func NewCaptureMPSExternalCNNConvolution() CaptureMPSExternalCNNConvolution {
	class := getCaptureMPSExternalCNNConvolutionClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolution](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNConvolutionWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNConvolution {
	instance := getCaptureMPSExternalCNNConvolutionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalCNNConvolution{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNConvolutionFromID(rv)
}

func (c CaptureMPSExternalCNNConvolution) ExportWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("exportWeightsAndBiasesWithCommandBuffer:encoder:weights:biases:predicationBuffer:predicationOffset:"), buffer, encoder, weights, biases, buffer2, offset)
}
func (c CaptureMPSExternalCNNConvolution) ExportWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("exportWeightsAndBiasesWithCommandBuffer:encoder:weights:weightsDataType:biases:predicationBuffer:predicationOffset:"), buffer, encoder, weights, type_, biases, buffer2, offset)
}
func (c CaptureMPSExternalCNNConvolution) ReloadWeightsAndBiases(biases *MPSPluginCNNConvolutionData) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reloadWeightsAndBiases:"), unsafe.Pointer(biases))
}
func (c CaptureMPSExternalCNNConvolution) ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reloadWeightsAndBiasesWithCommandBuffer:encoder:weights:biases:predicationBuffer:predicationOffset:"), buffer, encoder, weights, biases, buffer2, offset)
}
func (c CaptureMPSExternalCNNConvolution) ReloadWeightsAndBiasesWithCommandBufferEncoderWeightsWeightsDataTypeBiasesPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, biases objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reloadWeightsAndBiasesWithCommandBuffer:encoder:weights:weightsDataType:biases:predicationBuffer:predicationOffset:"), buffer, encoder, weights, type_, biases, buffer2, offset)
}

func (c CaptureMPSExternalCNNConvolution) OutputFeatureChannels() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputFeatureChannels"))
	return rv
}
func (c CaptureMPSExternalCNNConvolution) SetOutputFeatureChannels(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputFeatureChannels:"), value)
}
func (c CaptureMPSExternalCNNConvolution) WeightsLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("weightsLength"))
	return rv
}
func (c CaptureMPSExternalCNNConvolution) SetWeightsLength(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setWeightsLength:"), value)
}

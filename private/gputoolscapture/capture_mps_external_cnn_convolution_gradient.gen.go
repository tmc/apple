// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNConvolutionGradient] class.
var (
	_CaptureMPSExternalCNNConvolutionGradientClass     CaptureMPSExternalCNNConvolutionGradientClass
	_CaptureMPSExternalCNNConvolutionGradientClassOnce sync.Once
)

func getCaptureMPSExternalCNNConvolutionGradientClass() CaptureMPSExternalCNNConvolutionGradientClass {
	_CaptureMPSExternalCNNConvolutionGradientClassOnce.Do(func() {
		_CaptureMPSExternalCNNConvolutionGradientClass = CaptureMPSExternalCNNConvolutionGradientClass{class: objc.GetClass("CaptureMPSExternalCNNConvolutionGradient")}
	})
	return _CaptureMPSExternalCNNConvolutionGradientClass
}

// GetCaptureMPSExternalCNNConvolutionGradientClass returns the class object for CaptureMPSExternalCNNConvolutionGradient.
func GetCaptureMPSExternalCNNConvolutionGradientClass() CaptureMPSExternalCNNConvolutionGradientClass {
	return getCaptureMPSExternalCNNConvolutionGradientClass()
}

type CaptureMPSExternalCNNConvolutionGradientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNConvolutionGradientClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNConvolutionGradientClass) Alloc() CaptureMPSExternalCNNConvolutionGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolutionGradient](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalCNNConvolutionGradient.EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoWeightsGradientBiasesGradientAccumulatePredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNConvolutionGradient.OutputFeatureChannels]
//   - [CaptureMPSExternalCNNConvolutionGradient.SetOutputFeatureChannels]
//   - [CaptureMPSExternalCNNConvolutionGradient.ReloadWeights]
//   - [CaptureMPSExternalCNNConvolutionGradient.ReloadWeightsWithCommandBufferEncoderWeightsPredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNConvolutionGradient.ReloadWeightsWithCommandBufferEncoderWeightsWeightsDataTypePredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNConvolutionGradient.WeightsLength]
//   - [CaptureMPSExternalCNNConvolutionGradient.SetWeightsLength]
type CaptureMPSExternalCNNConvolutionGradient struct {
	CaptureMPSExternalCNNBinary
}

// CaptureMPSExternalCNNConvolutionGradientFromID constructs a [CaptureMPSExternalCNNConvolutionGradient] from an objc.ID.
func CaptureMPSExternalCNNConvolutionGradientFromID(id objc.ID) CaptureMPSExternalCNNConvolutionGradient {
	return CaptureMPSExternalCNNConvolutionGradient{CaptureMPSExternalCNNBinary: CaptureMPSExternalCNNBinaryFromID(id)}
}

// Ensure CaptureMPSExternalCNNConvolutionGradient implements ICaptureMPSExternalCNNConvolutionGradient.
var _ ICaptureMPSExternalCNNConvolutionGradient = CaptureMPSExternalCNNConvolutionGradient{}

// An interface definition for the [CaptureMPSExternalCNNConvolutionGradient] class.
//
// # Methods
//
//   - [ICaptureMPSExternalCNNConvolutionGradient.EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoWeightsGradientBiasesGradientAccumulatePredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNConvolutionGradient.OutputFeatureChannels]
//   - [ICaptureMPSExternalCNNConvolutionGradient.SetOutputFeatureChannels]
//   - [ICaptureMPSExternalCNNConvolutionGradient.ReloadWeights]
//   - [ICaptureMPSExternalCNNConvolutionGradient.ReloadWeightsWithCommandBufferEncoderWeightsPredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNConvolutionGradient.ReloadWeightsWithCommandBufferEncoderWeightsWeightsDataTypePredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNConvolutionGradient.WeightsLength]
//   - [ICaptureMPSExternalCNNConvolutionGradient.SetWeightsLength]
type ICaptureMPSExternalCNNConvolutionGradient interface {
	ICaptureMPSExternalCNNBinary

	// Topic: Methods

	EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoWeightsGradientBiasesGradientAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, gradient2 objectivec.IObject, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64
	OutputFeatureChannels() uint64
	SetOutputFeatureChannels(value uint64)
	ReloadWeights(weights *MPSPluginCNNConvolutionData)
	ReloadWeightsWithCommandBufferEncoderWeightsPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	ReloadWeightsWithCommandBufferEncoderWeightsWeightsDataTypePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, buffer2 objectivec.IObject, offset uint64)
	WeightsLength() uint64
	SetWeightsLength(value uint64)
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNConvolutionGradient) Init() CaptureMPSExternalCNNConvolutionGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolutionGradient](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNConvolutionGradient) Autorelease() CaptureMPSExternalCNNConvolutionGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolutionGradient](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNConvolutionGradient creates a new CaptureMPSExternalCNNConvolutionGradient instance.
func NewCaptureMPSExternalCNNConvolutionGradient() CaptureMPSExternalCNNConvolutionGradient {
	class := getCaptureMPSExternalCNNConvolutionGradientClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNConvolutionGradient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNConvolutionGradientWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNConvolutionGradient {
	instance := getCaptureMPSExternalCNNConvolutionGradientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalCNNConvolutionGradient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNConvolutionGradientFromID(rv)
}

func (c CaptureMPSExternalCNNConvolutionGradient) EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsPrimaryTexturesPrimaryInfoSecondaryTexturesSecondaryInfoWeightsGradientBiasesGradientAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, gradient2 objectivec.IObject, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeBatchToCommandBuffer:computeCommandEncoder:options:pluginOptions:primaryTextures:primaryInfo:secondaryTextures:secondaryInfo:weightsGradient:biasesGradient:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, textures, info, textures2, info2, gradient, gradient2, accumulate, buffer2, offset)
	return rv
}
func (c CaptureMPSExternalCNNConvolutionGradient) ReloadWeights(weights *MPSPluginCNNConvolutionData) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reloadWeights:"), unsafe.Pointer(weights))
}
func (c CaptureMPSExternalCNNConvolutionGradient) ReloadWeightsWithCommandBufferEncoderWeightsPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reloadWeightsWithCommandBuffer:encoder:weights:predicationBuffer:predicationOffset:"), buffer, encoder, weights, buffer2, offset)
}
func (c CaptureMPSExternalCNNConvolutionGradient) ReloadWeightsWithCommandBufferEncoderWeightsWeightsDataTypePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, weights objectivec.IObject, type_ uint32, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reloadWeightsWithCommandBuffer:encoder:weights:weightsDataType:predicationBuffer:predicationOffset:"), buffer, encoder, weights, type_, buffer2, offset)
}

func (c CaptureMPSExternalCNNConvolutionGradient) OutputFeatureChannels() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("outputFeatureChannels"))
	return rv
}
func (c CaptureMPSExternalCNNConvolutionGradient) SetOutputFeatureChannels(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setOutputFeatureChannels:"), value)
}
func (c CaptureMPSExternalCNNConvolutionGradient) WeightsLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("weightsLength"))
	return rv
}
func (c CaptureMPSExternalCNNConvolutionGradient) SetWeightsLength(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setWeightsLength:"), value)
}

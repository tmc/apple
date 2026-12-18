// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNUnary] class.
var (
	_CaptureMPSExternalCNNUnaryClass     CaptureMPSExternalCNNUnaryClass
	_CaptureMPSExternalCNNUnaryClassOnce sync.Once
)

func getCaptureMPSExternalCNNUnaryClass() CaptureMPSExternalCNNUnaryClass {
	_CaptureMPSExternalCNNUnaryClassOnce.Do(func() {
		_CaptureMPSExternalCNNUnaryClass = CaptureMPSExternalCNNUnaryClass{class: objc.GetClass("CaptureMPSExternalCNNUnary")}
	})
	return _CaptureMPSExternalCNNUnaryClass
}

// GetCaptureMPSExternalCNNUnaryClass returns the class object for CaptureMPSExternalCNNUnary.
func GetCaptureMPSExternalCNNUnaryClass() CaptureMPSExternalCNNUnaryClass {
	return getCaptureMPSExternalCNNUnaryClass()
}

type CaptureMPSExternalCNNUnaryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNUnaryClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNUnaryClass) Alloc() CaptureMPSExternalCNNUnary {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNUnary](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalCNNUnary.EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset]
//   - [CaptureMPSExternalCNNUnary.EncodeToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo]
//   - [CaptureMPSExternalCNNUnary.EncodeToCommandBufferComputeCommandEncoderOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo]
//   - [CaptureMPSExternalCNNUnary.MaxBatchSize]
type CaptureMPSExternalCNNUnary struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalCNNUnaryFromID constructs a [CaptureMPSExternalCNNUnary] from an objc.ID.
func CaptureMPSExternalCNNUnaryFromID(id objc.ID) CaptureMPSExternalCNNUnary {
	return CaptureMPSExternalCNNUnary{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalCNNUnary implements ICaptureMPSExternalCNNUnary.
var _ ICaptureMPSExternalCNNUnary = CaptureMPSExternalCNNUnary{}

// An interface definition for the [CaptureMPSExternalCNNUnary] class.
//
// # Methods
//
//   - [ICaptureMPSExternalCNNUnary.EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalCNNUnary.EncodeToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo]
//   - [ICaptureMPSExternalCNNUnary.EncodeToCommandBufferComputeCommandEncoderOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo]
//   - [ICaptureMPSExternalCNNUnary.MaxBatchSize]
type ICaptureMPSExternalCNNUnary interface {
	ICaptureMPSExternalPluginBase

	// Topic: Methods

	EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64
	EncodeToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, texture objectivec.IObject, info unsafe.Pointer, texture2 objectivec.IObject, info2 unsafe.Pointer) uint64
	EncodeToCommandBufferComputeCommandEncoderOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, texture objectivec.IObject, info unsafe.Pointer, texture2 objectivec.IObject, info2 unsafe.Pointer) uint64
	MaxBatchSize() uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNUnary) Init() CaptureMPSExternalCNNUnary {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNUnary](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNUnary) Autorelease() CaptureMPSExternalCNNUnary {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNUnary](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNUnary creates a new CaptureMPSExternalCNNUnary instance.
func NewCaptureMPSExternalCNNUnary() CaptureMPSExternalCNNUnary {
	class := getCaptureMPSExternalCNNUnaryClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNUnary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNUnaryWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNUnary {
	instance := getCaptureMPSExternalCNNUnaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalCNNUnary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNUnaryFromID(rv)
}

func (c CaptureMPSExternalCNNUnary) EncodeBatchToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTexturesSourceInfoDestinationTexturesDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, textures objectivec.IObject, info unsafe.Pointer, textures2 objectivec.IObject, info2 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeBatchToCommandBuffer:computeCommandEncoder:options:pluginOptions:sourceTextures:sourceInfo:destinationTextures:destinationInfo:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, textures, info, textures2, info2, buffer2, offset)
	return rv
}
func (c CaptureMPSExternalCNNUnary) EncodeToCommandBufferComputeCommandEncoderOptionsPluginOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, texture objectivec.IObject, info unsafe.Pointer, texture2 objectivec.IObject, info2 unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeToCommandBuffer:computeCommandEncoder:options:pluginOptions:sourceTexture:sourceInfo:destinationTexture:destinationInfo:"), buffer, encoder, options, options2, texture, info, texture2, info2)
	return rv
}
func (c CaptureMPSExternalCNNUnary) EncodeToCommandBufferComputeCommandEncoderOptionsSourceTextureSourceInfoDestinationTextureDestinationInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, texture objectivec.IObject, info unsafe.Pointer, texture2 objectivec.IObject, info2 unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeToCommandBuffer:computeCommandEncoder:options:sourceTexture:sourceInfo:destinationTexture:destinationInfo:"), buffer, encoder, options, texture, info, texture2, info2)
	return rv
}
func (c CaptureMPSExternalCNNUnary) MaxBatchSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxBatchSize"))
	return rv
}

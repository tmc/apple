// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalNDArrayConvolution2DGradient] class.
var (
	_CaptureMPSExternalNDArrayConvolution2DGradientClass     CaptureMPSExternalNDArrayConvolution2DGradientClass
	_CaptureMPSExternalNDArrayConvolution2DGradientClassOnce sync.Once
)

func getCaptureMPSExternalNDArrayConvolution2DGradientClass() CaptureMPSExternalNDArrayConvolution2DGradientClass {
	_CaptureMPSExternalNDArrayConvolution2DGradientClassOnce.Do(func() {
		_CaptureMPSExternalNDArrayConvolution2DGradientClass = CaptureMPSExternalNDArrayConvolution2DGradientClass{class: objc.GetClass("CaptureMPSExternalNDArrayConvolution2DGradient")}
	})
	return _CaptureMPSExternalNDArrayConvolution2DGradientClass
}

// GetCaptureMPSExternalNDArrayConvolution2DGradientClass returns the class object for CaptureMPSExternalNDArrayConvolution2DGradient.
func GetCaptureMPSExternalNDArrayConvolution2DGradientClass() CaptureMPSExternalNDArrayConvolution2DGradientClass {
	return getCaptureMPSExternalNDArrayConvolution2DGradientClass()
}

type CaptureMPSExternalNDArrayConvolution2DGradientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalNDArrayConvolution2DGradientClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalNDArrayConvolution2DGradientClass) Alloc() CaptureMPSExternalNDArrayConvolution2DGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2DGradient](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalNDArrayConvolution2DGradient.EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
//   - [CaptureMPSExternalNDArrayConvolution2DGradient.EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
type CaptureMPSExternalNDArrayConvolution2DGradient struct {
	CaptureMPSExternalNDArrayBinaryGradient
}

// CaptureMPSExternalNDArrayConvolution2DGradientFromID constructs a [CaptureMPSExternalNDArrayConvolution2DGradient] from an objc.ID.
func CaptureMPSExternalNDArrayConvolution2DGradientFromID(id objc.ID) CaptureMPSExternalNDArrayConvolution2DGradient {
	return CaptureMPSExternalNDArrayConvolution2DGradient{CaptureMPSExternalNDArrayBinaryGradient: CaptureMPSExternalNDArrayBinaryGradientFromID(id)}
}

// Ensure CaptureMPSExternalNDArrayConvolution2DGradient implements ICaptureMPSExternalNDArrayConvolution2DGradient.
var _ ICaptureMPSExternalNDArrayConvolution2DGradient = CaptureMPSExternalNDArrayConvolution2DGradient{}

// An interface definition for the [CaptureMPSExternalNDArrayConvolution2DGradient] class.
//
// # Methods
//
//   - [ICaptureMPSExternalNDArrayConvolution2DGradient.EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalNDArrayConvolution2DGradient.EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
type ICaptureMPSExternalNDArrayConvolution2DGradient interface {
	ICaptureMPSExternalNDArrayBinaryGradient

	// Topic: Methods

	EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64
	EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalNDArrayConvolution2DGradient) Init() CaptureMPSExternalNDArrayConvolution2DGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2DGradient](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalNDArrayConvolution2DGradient) Autorelease() CaptureMPSExternalNDArrayConvolution2DGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2DGradient](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalNDArrayConvolution2DGradient creates a new CaptureMPSExternalNDArrayConvolution2DGradient instance.
func NewCaptureMPSExternalNDArrayConvolution2DGradient() CaptureMPSExternalNDArrayConvolution2DGradient {
	class := getCaptureMPSExternalNDArrayConvolution2DGradientClass()
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2DGradient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalNDArrayConvolution2DGradientWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalNDArrayConvolution2DGradient {
	instance := getCaptureMPSExternalNDArrayConvolution2DGradientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalNDArrayConvolution2DGradient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalNDArrayConvolution2DGradientFromID(rv)
}

func (c CaptureMPSExternalNDArrayConvolution2DGradient) EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodePrimaryGradientToCommandBuffer:encoder:options:pluginOptions:primary:primaryInfo:secondary:secondaryInfo:gradient:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, primary, info, secondary, info2, gradient, info3, destination, info4, accumulate, buffer2, offset)
	return rv
}
func (c CaptureMPSExternalNDArrayConvolution2DGradient) EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeSecondaryGradientToCommandBuffer:encoder:options:pluginOptions:primary:primaryInfo:secondary:secondaryInfo:gradient:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, primary, info, secondary, info2, gradient, info3, destination, info4, accumulate, buffer2, offset)
	return rv
}

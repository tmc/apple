// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalNDArrayBinaryGradient] class.
var (
	_CaptureMPSExternalNDArrayBinaryGradientClass     CaptureMPSExternalNDArrayBinaryGradientClass
	_CaptureMPSExternalNDArrayBinaryGradientClassOnce sync.Once
)

func getCaptureMPSExternalNDArrayBinaryGradientClass() CaptureMPSExternalNDArrayBinaryGradientClass {
	_CaptureMPSExternalNDArrayBinaryGradientClassOnce.Do(func() {
		_CaptureMPSExternalNDArrayBinaryGradientClass = CaptureMPSExternalNDArrayBinaryGradientClass{class: objc.GetClass("CaptureMPSExternalNDArrayBinaryGradient")}
	})
	return _CaptureMPSExternalNDArrayBinaryGradientClass
}

// GetCaptureMPSExternalNDArrayBinaryGradientClass returns the class object for CaptureMPSExternalNDArrayBinaryGradient.
func GetCaptureMPSExternalNDArrayBinaryGradientClass() CaptureMPSExternalNDArrayBinaryGradientClass {
	return getCaptureMPSExternalNDArrayBinaryGradientClass()
}

type CaptureMPSExternalNDArrayBinaryGradientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalNDArrayBinaryGradientClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalNDArrayBinaryGradientClass) Alloc() CaptureMPSExternalNDArrayBinaryGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinaryGradient](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalNDArrayBinaryGradient.EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
//   - [CaptureMPSExternalNDArrayBinaryGradient.EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
type CaptureMPSExternalNDArrayBinaryGradient struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalNDArrayBinaryGradientFromID constructs a [CaptureMPSExternalNDArrayBinaryGradient] from an objc.ID.
func CaptureMPSExternalNDArrayBinaryGradientFromID(id objc.ID) CaptureMPSExternalNDArrayBinaryGradient {
	return CaptureMPSExternalNDArrayBinaryGradient{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalNDArrayBinaryGradient implements ICaptureMPSExternalNDArrayBinaryGradient.
var _ ICaptureMPSExternalNDArrayBinaryGradient = CaptureMPSExternalNDArrayBinaryGradient{}

// An interface definition for the [CaptureMPSExternalNDArrayBinaryGradient] class.
//
// # Methods
//
//   - [ICaptureMPSExternalNDArrayBinaryGradient.EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalNDArrayBinaryGradient.EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset]
type ICaptureMPSExternalNDArrayBinaryGradient interface {
	ICaptureMPSExternalPluginBase

	// Topic: Methods

	EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64
	EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalNDArrayBinaryGradient) Init() CaptureMPSExternalNDArrayBinaryGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinaryGradient](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalNDArrayBinaryGradient) Autorelease() CaptureMPSExternalNDArrayBinaryGradient {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinaryGradient](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalNDArrayBinaryGradient creates a new CaptureMPSExternalNDArrayBinaryGradient instance.
func NewCaptureMPSExternalNDArrayBinaryGradient() CaptureMPSExternalNDArrayBinaryGradient {
	class := getCaptureMPSExternalNDArrayBinaryGradientClass()
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinaryGradient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalNDArrayBinaryGradientWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalNDArrayBinaryGradient {
	instance := getCaptureMPSExternalNDArrayBinaryGradientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalNDArrayBinaryGradient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalNDArrayBinaryGradientFromID(rv)
}

func (c CaptureMPSExternalNDArrayBinaryGradient) EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodePrimaryGradientToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:gradientBuffer:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, destination, info4, accumulate, buffer5, offset)
	return rv
}
func (c CaptureMPSExternalNDArrayBinaryGradient) EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeSecondaryGradientToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:gradientBuffer:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, destination, info4, accumulate, buffer5, offset)
	return rv
}

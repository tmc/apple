// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalNDArrayConvolution2DGradient protocol.
type MPSExternalNDArrayConvolution2DGradient interface {
	objectivec.IObject

	// EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset protocol.
	EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64

	// EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset protocol.
	EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64
}

// MPSExternalNDArrayConvolution2DGradientObject wraps an existing Objective-C object that conforms to the MPSExternalNDArrayConvolution2DGradient protocol.
type MPSExternalNDArrayConvolution2DGradientObject struct {
	objectivec.Object
}

func (o MPSExternalNDArrayConvolution2DGradientObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalNDArrayConvolution2DGradientObjectFromID constructs a [MPSExternalNDArrayConvolution2DGradientObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalNDArrayConvolution2DGradientObjectFromID(id objc.ID) MPSExternalNDArrayConvolution2DGradientObject {
	return MPSExternalNDArrayConvolution2DGradientObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalNDArrayConvolution2DGradientObject) EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodePrimaryGradientToCommandBuffer:encoder:options:pluginOptions:primary:primaryInfo:secondary:secondaryInfo:gradient:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, primary, info, secondary, info2, gradient, info3, destination, info4, accumulate, buffer2, offset)
	return rv
}
func (o MPSExternalNDArrayConvolution2DGradientObject) EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryPrimaryInfoSecondarySecondaryInfoGradientGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, primary objectivec.IObject, info unsafe.Pointer, secondary objectivec.IObject, info2 unsafe.Pointer, gradient objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeSecondaryGradientToCommandBuffer:encoder:options:pluginOptions:primary:primaryInfo:secondary:secondaryInfo:gradient:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, primary, info, secondary, info2, gradient, info3, destination, info4, accumulate, buffer2, offset)
	return rv
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalNDArrayBinaryGradient protocol.
type MPSExternalNDArrayBinaryGradient interface {
	objectivec.IObject

	// EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset protocol.
	EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64

	// EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoPaddingAccumulatePredicationBufferPredicationOffset protocol.
	EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoPaddingAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, padding unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64

	// EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset protocol.
	EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64

	// EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoPaddingAccumulatePredicationBufferPredicationOffset protocol.
	EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoPaddingAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, padding unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64
}

// MPSExternalNDArrayBinaryGradientObject wraps an existing Objective-C object that conforms to the MPSExternalNDArrayBinaryGradient protocol.
type MPSExternalNDArrayBinaryGradientObject struct {
	objectivec.Object
}

func (o MPSExternalNDArrayBinaryGradientObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalNDArrayBinaryGradientObjectFromID constructs a [MPSExternalNDArrayBinaryGradientObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalNDArrayBinaryGradientObjectFromID(id objc.ID) MPSExternalNDArrayBinaryGradientObject {
	return MPSExternalNDArrayBinaryGradientObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalNDArrayBinaryGradientObject) EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodePrimaryGradientToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:gradientBuffer:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, destination, info4, accumulate, buffer5, offset)
	return rv
}
func (o MPSExternalNDArrayBinaryGradientObject) EncodePrimaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoPaddingAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, padding unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodePrimaryGradientToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:gradientBuffer:gradientInfo:destination:destinationInfo:padding:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, destination, info4, padding, accumulate, buffer5, offset)
	return rv
}
func (o MPSExternalNDArrayBinaryGradientObject) EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeSecondaryGradientToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:gradientBuffer:gradientInfo:destination:destinationInfo:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, destination, info4, accumulate, buffer5, offset)
	return rv
}
func (o MPSExternalNDArrayBinaryGradientObject) EncodeSecondaryGradientToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoGradientBufferGradientInfoDestinationDestinationInfoPaddingAccumulatePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, destination objectivec.IObject, info4 unsafe.Pointer, padding unsafe.Pointer, accumulate bool, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeSecondaryGradientToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:gradientBuffer:gradientInfo:destination:destinationInfo:padding:accumulate:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, destination, info4, padding, accumulate, buffer5, offset)
	return rv
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalNDArrayBinary protocol.
type MPSExternalNDArrayBinary interface {
	objectivec.IObject

	// EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPaddingPredicationBufferPredicationOffset protocol.
	EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPaddingPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, padding unsafe.Pointer, buffer5 objectivec.IObject, offset uint64) uint64

	// EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPredicationBufferPredicationOffset protocol.
	EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, buffer5 objectivec.IObject, offset uint64) uint64
}

// MPSExternalNDArrayBinaryObject wraps an existing Objective-C object that conforms to the MPSExternalNDArrayBinary protocol.
type MPSExternalNDArrayBinaryObject struct {
	objectivec.Object
}

func (o MPSExternalNDArrayBinaryObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalNDArrayBinaryObjectFromID constructs a [MPSExternalNDArrayBinaryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalNDArrayBinaryObjectFromID(id objc.ID) MPSExternalNDArrayBinaryObject {
	return MPSExternalNDArrayBinaryObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalNDArrayBinaryObject) EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPaddingPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, padding unsafe.Pointer, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:destinationBuffer:destinationInfo:padding:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, padding, buffer5, offset)
	return rv
}
func (o MPSExternalNDArrayBinaryObject) EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:destinationBuffer:destinationInfo:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, buffer5, offset)
	return rv
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLBlitCommandEncoder protocol.
type MTLBlitCommandEncoder interface {
	objectivec.IObject

	// CopyFromBufferSourceOffsetToBufferDestinationOffsetSize protocol.
	CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64)

	// CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane protocol.
	CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject, plane2 int64)

	// CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions protocol.
	CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject)

	// CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount protocol.
	CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64)

	// CopyFromTextureToTexture protocol.
	CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject)

	// CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex protocol.
	CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64)

	// FillBufferRangeValue protocol.
	FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte)

	// GenerateMipmapsForTexture protocol.
	GenerateMipmapsForTexture(texture objectivec.IObject)

	// OptimizeContentsForCPUAccess protocol.
	OptimizeContentsForCPUAccess(cPUAccess objectivec.IObject)

	// OptimizeContentsForCPUAccessSliceLevel protocol.
	OptimizeContentsForCPUAccessSliceLevel(cPUAccess objectivec.IObject, slice uint64, level uint64)

	// OptimizeContentsForGPUAccess protocol.
	OptimizeContentsForGPUAccess(gPUAccess objectivec.IObject)

	// OptimizeContentsForGPUAccessSliceLevel protocol.
	OptimizeContentsForGPUAccessSliceLevel(gPUAccess objectivec.IObject, slice uint64, level uint64)

	// OptimizeIndirectCommandBufferWithRange protocol.
	OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)

	// ResetCommandsInBufferWithRange protocol.
	ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)

	// ResolveCountersInRangeDestinationBufferDestinationOffset protocol.
	ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ foundation.NSRange, buffer objectivec.IObject, offset uint64)

	// SampleCountersInBufferAtSampleIndexWithBarrier protocol.
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)

	// SynchronizeResource protocol.
	SynchronizeResource(resource objectivec.IObject)

	// SynchronizeTextureSliceLevel protocol.
	SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64)

	// UpdateFence protocol.
	UpdateFence(fence objectivec.IObject)

	// WaitForFence protocol.
	WaitForFence(fence objectivec.IObject)
}

// MTLBlitCommandEncoderObject wraps an existing Objective-C object that conforms to the MTLBlitCommandEncoder protocol.
type MTLBlitCommandEncoderObject struct {
	objectivec.Object
}

func (o MTLBlitCommandEncoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLBlitCommandEncoderObjectFromID constructs a [MTLBlitCommandEncoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLBlitCommandEncoderObjectFromID(id objc.ID) MTLBlitCommandEncoderObject {
	return MTLBlitCommandEncoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLBlitCommandEncoderObject) CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:"), buffer, offset, buffer2, offset2, size)
}
func (o MTLBlitCommandEncoderObject) CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject, plane2 int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTensor:sourceOrigin:sourceDimensions:sourcePlane:toTensor:destinationOrigin:destinationDimensions:destinationPlane:"), tensor, origin, dimensions, plane, tensor2, origin2, dimensions2, plane2)
}
func (o MTLBlitCommandEncoderObject) CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTensor:sourceOrigin:sourceDimensions:toTensor:destinationOrigin:destinationDimensions:"), tensor, origin, dimensions, tensor2, origin2, dimensions2)
}
func (o MTLBlitCommandEncoderObject) CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:toTexture:destinationSlice:destinationLevel:sliceCount:levelCount:"), texture, slice, level, texture2, slice2, level2, count, count2)
}
func (o MTLBlitCommandEncoderObject) CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTexture:toTexture:"), texture, texture2)
}
func (o MTLBlitCommandEncoderObject) CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyIndirectCommandBuffer:sourceRange:destination:destinationIndex:"), buffer, range_, destination, index)
}
func (o MTLBlitCommandEncoderObject) FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fillBuffer:range:value:"), buffer, range_, value)
}
func (o MTLBlitCommandEncoderObject) GenerateMipmapsForTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("generateMipmapsForTexture:"), texture)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForCPUAccess(cPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForCPUAccess:"), cPUAccess)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForCPUAccessSliceLevel(cPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForCPUAccess:slice:level:"), cPUAccess, slice, level)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForGPUAccess(gPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForGPUAccess:"), gPUAccess)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForGPUAccessSliceLevel(gPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForGPUAccess:slice:level:"), gPUAccess, slice, level)
}
func (o MTLBlitCommandEncoderObject) OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeIndirectCommandBuffer:withRange:"), buffer, range_)
}
func (o MTLBlitCommandEncoderObject) ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetCommandsInBuffer:withRange:"), buffer, range_)
}
func (o MTLBlitCommandEncoderObject) ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ foundation.NSRange, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resolveCounters:inRange:destinationBuffer:destinationOffset:"), counters, range_, buffer, offset)
}
func (o MTLBlitCommandEncoderObject) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (o MTLBlitCommandEncoderObject) SynchronizeResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("synchronizeResource:"), resource)
}
func (o MTLBlitCommandEncoderObject) SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("synchronizeTexture:slice:level:"), texture, slice, level)
}
func (o MTLBlitCommandEncoderObject) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("updateFence:"), fence)
}
func (o MTLBlitCommandEncoderObject) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForFence:"), fence)
}

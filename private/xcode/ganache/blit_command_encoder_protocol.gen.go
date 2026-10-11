// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLBlitCommandEncoder protocol.
type MTLBlitCommandEncoder interface {
	objectivec.IObject

	// SynchronizeResource protocol.
	SynchronizeResource(resource objectivec.IObject)

	// SynchronizeTextureSliceLevel protocol.
	SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64)

	// CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin protocol.
	CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, texture2 objectivec.IObject, slice2 uint64, level2 uint64, origin2 unsafe.Pointer)

	// CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin protocol.
	CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer)

	// CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions protocol.
	CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, options uint64)

	// CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage protocol.
	CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64)

	// CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImageOptions protocol.
	CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImageOptions(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64, options uint64)

	// GenerateMipmapsForTexture protocol.
	GenerateMipmapsForTexture(texture objectivec.IObject)

	// FillBufferRangeValue protocol.
	FillBufferRangeValue(buffer objectivec.IObject, range_ unsafe.Pointer, value byte)

	// CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount protocol.
	CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64)

	// CopyFromTextureToTexture protocol.
	CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject)

	// CopyFromBufferSourceOffsetToBufferDestinationOffsetSize protocol.
	CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64)

	// UpdateFence protocol.
	UpdateFence(fence objectivec.IObject)

	// WaitForFence protocol.
	WaitForFence(fence objectivec.IObject)

	// OptimizeContentsForGPUAccess protocol.
	OptimizeContentsForGPUAccess(gpuaccess objectivec.IObject)

	// OptimizeContentsForGPUAccessSliceLevel protocol.
	OptimizeContentsForGPUAccessSliceLevel(gpuaccess objectivec.IObject, slice uint64, level uint64)

	// OptimizeContentsForCPUAccess protocol.
	OptimizeContentsForCPUAccess(cpuaccess objectivec.IObject)

	// OptimizeContentsForCPUAccessSliceLevel protocol.
	OptimizeContentsForCPUAccessSliceLevel(cpuaccess objectivec.IObject, slice uint64, level uint64)

	// ResetCommandsInBufferWithRange protocol.
	ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer)

	// CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex protocol.
	CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ unsafe.Pointer, destination objectivec.IObject, index uint64)

	// OptimizeIndirectCommandBufferWithRange protocol.
	OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer)

	// SampleCountersInBufferAtSampleIndexWithBarrier protocol.
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)

	// ResolveCountersInRangeDestinationBufferDestinationOffset protocol.
	ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ unsafe.Pointer, buffer objectivec.IObject, offset uint64)

	// CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions protocol.
	CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject)

	// GetTextureAccessCountersRegionMipLevelSliceResetCountersCountersBufferCountersBufferOffset protocol.
	GetTextureAccessCountersRegionMipLevelSliceResetCountersCountersBufferCountersBufferOffset(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64, counters2 bool, buffer objectivec.IObject, offset uint64)

	// ResetTextureAccessCountersRegionMipLevelSlice protocol.
	ResetTextureAccessCountersRegionMipLevelSlice(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64)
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

func (o MTLBlitCommandEncoderObject) SynchronizeResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("synchronizeResource:"), resource)
}
func (o MTLBlitCommandEncoderObject) SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("synchronizeTexture:slice:level:"), texture, slice, level)
}
func (o MTLBlitCommandEncoderObject) CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, texture2 objectivec.IObject, slice2 uint64, level2 uint64, origin2 unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:"), texture, slice, level, origin, size, texture2, slice2, level2, origin2)
}
func (o MTLBlitCommandEncoderObject) CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromBuffer:sourceOffset:sourceBytesPerRow:sourceBytesPerImage:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:"), buffer, offset, row, image, size, texture, slice, level, origin)
}
func (o MTLBlitCommandEncoderObject) CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromBuffer:sourceOffset:sourceBytesPerRow:sourceBytesPerImage:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:options:"), buffer, offset, row, image, size, texture, slice, level, origin, options)
}
func (o MTLBlitCommandEncoderObject) CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:"), texture, slice, level, origin, size, buffer, offset, row, image)
}
func (o MTLBlitCommandEncoderObject) CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImageOptions(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64, options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:options:"), texture, slice, level, origin, size, buffer, offset, row, image, options)
}
func (o MTLBlitCommandEncoderObject) GenerateMipmapsForTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("generateMipmapsForTexture:"), texture)
}
func (o MTLBlitCommandEncoderObject) FillBufferRangeValue(buffer objectivec.IObject, range_ unsafe.Pointer, value byte) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fillBuffer:range:value:"), buffer, range_, value)
}
func (o MTLBlitCommandEncoderObject) CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:toTexture:destinationSlice:destinationLevel:sliceCount:levelCount:"), texture, slice, level, texture2, slice2, level2, count, count2)
}
func (o MTLBlitCommandEncoderObject) CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTexture:toTexture:"), texture, texture2)
}
func (o MTLBlitCommandEncoderObject) CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:"), buffer, offset, buffer2, offset2, size)
}
func (o MTLBlitCommandEncoderObject) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("updateFence:"), fence)
}
func (o MTLBlitCommandEncoderObject) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForFence:"), fence)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForGPUAccess(gpuaccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForGPUAccess:"), gpuaccess)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForGPUAccessSliceLevel(gpuaccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForGPUAccess:slice:level:"), gpuaccess, slice, level)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForCPUAccess(cpuaccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForCPUAccess:"), cpuaccess)
}
func (o MTLBlitCommandEncoderObject) OptimizeContentsForCPUAccessSliceLevel(cpuaccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeContentsForCPUAccess:slice:level:"), cpuaccess, slice, level)
}
func (o MTLBlitCommandEncoderObject) ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetCommandsInBuffer:withRange:"), buffer, range_)
}
func (o MTLBlitCommandEncoderObject) CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ unsafe.Pointer, destination objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyIndirectCommandBuffer:sourceRange:destination:destinationIndex:"), buffer, range_, destination, index)
}
func (o MTLBlitCommandEncoderObject) OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("optimizeIndirectCommandBuffer:withRange:"), buffer, range_)
}
func (o MTLBlitCommandEncoderObject) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (o MTLBlitCommandEncoderObject) ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ unsafe.Pointer, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resolveCounters:inRange:destinationBuffer:destinationOffset:"), counters, range_, buffer, offset)
}
func (o MTLBlitCommandEncoderObject) CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyFromTensor:sourceOrigin:sourceDimensions:toTensor:destinationOrigin:destinationDimensions:"), tensor, origin, dimensions, tensor2, origin2, dimensions2)
}
func (o MTLBlitCommandEncoderObject) GetTextureAccessCountersRegionMipLevelSliceResetCountersCountersBufferCountersBufferOffset(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64, counters2 bool, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getTextureAccessCounters:region:mipLevel:slice:resetCounters:countersBuffer:countersBufferOffset:"), counters, region, level, slice, counters2, buffer, offset)
}
func (o MTLBlitCommandEncoderObject) ResetTextureAccessCountersRegionMipLevelSlice(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetTextureAccessCounters:region:mipLevel:slice:"), counters, region, level, slice)
}

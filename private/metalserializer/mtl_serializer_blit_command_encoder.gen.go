// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLSerializerBlitCommandEncoder] class.
var (
	_MTLSerializerBlitCommandEncoderClass     MTLSerializerBlitCommandEncoderClass
	_MTLSerializerBlitCommandEncoderClassOnce sync.Once
)

func getMTLSerializerBlitCommandEncoderClass() MTLSerializerBlitCommandEncoderClass {
	_MTLSerializerBlitCommandEncoderClassOnce.Do(func() {
		_MTLSerializerBlitCommandEncoderClass = MTLSerializerBlitCommandEncoderClass{class: objc.GetClass("MTLSerializerBlitCommandEncoder")}
	})
	return _MTLSerializerBlitCommandEncoderClass
}

// GetMTLSerializerBlitCommandEncoderClass returns the class object for MTLSerializerBlitCommandEncoder.
func GetMTLSerializerBlitCommandEncoderClass() MTLSerializerBlitCommandEncoderClass {
	return getMTLSerializerBlitCommandEncoderClass()
}

type MTLSerializerBlitCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLSerializerBlitCommandEncoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLSerializerBlitCommandEncoderClass) Alloc() MTLSerializerBlitCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerBlitCommandEncoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLSerializerBlitCommandEncoder.GetType]
//   - [MTLSerializerBlitCommandEncoder.FillTextureLevelSliceRegionColor]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccess]
//   - [MTLSerializerBlitCommandEncoder.SynchronizeTextureSliceLevel]
//   - [MTLSerializerBlitCommandEncoder.SynchronizeResource]
//   - [MTLSerializerBlitCommandEncoder.FillBufferRangePattern4]
//   - [MTLSerializerBlitCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccess]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [MTLSerializerBlitCommandEncoder.FillTextureLevelSliceRegionBytesLength]
//   - [MTLSerializerBlitCommandEncoder.ResetCommandsInBufferWithRange]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [MTLSerializerBlitCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [MTLSerializerBlitCommandEncoder.UpdateFence]
//   - [MTLSerializerBlitCommandEncoder.ResolveCountersInRangeDestinationBufferDestinationOffset]
//   - [MTLSerializerBlitCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureToTexture]
//   - [MTLSerializerBlitCommandEncoder.WaitForFence]
//   - [MTLSerializerBlitCommandEncoder.FillTextureLevelSliceRegionColorPixelFormat]
//   - [MTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin]
//   - [MTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions]
//   - [MTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImageOptions]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions]
//   - [MTLSerializerBlitCommandEncoder.FillBufferRangeValue]
//   - [MTLSerializerBlitCommandEncoder.GenerateMipmapsForTexture]
//   - [MTLSerializerBlitCommandEncoder.GetTextureAccessCountersRegionMipLevelSliceResetCountersCountersBufferCountersBufferOffset]
//   - [MTLSerializerBlitCommandEncoder.ResetTextureAccessCountersRegionMipLevelSlice]
//   - [MTLSerializerBlitCommandEncoder.OptimizeSliceLevelWithCommand]
//   - [MTLSerializerBlitCommandEncoder.OptimizeWithCommand]
//   - [MTLSerializerBlitCommandEncoder.OptimizeResetWithRangeWithCommand]
//   - [MTLSerializerBlitCommandEncoder.InitWithCommandBufferDescriptorSerializer]
type MTLSerializerBlitCommandEncoder struct {
	MTLSerializerCommandEncoder
}

// MTLSerializerBlitCommandEncoderFromID constructs a [MTLSerializerBlitCommandEncoder] from an objc.ID.
func MTLSerializerBlitCommandEncoderFromID(id objc.ID) MTLSerializerBlitCommandEncoder {
	return MTLSerializerBlitCommandEncoder{MTLSerializerCommandEncoder: MTLSerializerCommandEncoderFromID(id)}
}

// Ensure MTLSerializerBlitCommandEncoder implements IMTLSerializerBlitCommandEncoder.
var _ IMTLSerializerBlitCommandEncoder = MTLSerializerBlitCommandEncoder{}

// An interface definition for the [MTLSerializerBlitCommandEncoder] class.
//
// # Methods
//
//   - [IMTLSerializerBlitCommandEncoder.GetType]
//   - [IMTLSerializerBlitCommandEncoder.FillTextureLevelSliceRegionColor]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccess]
//   - [IMTLSerializerBlitCommandEncoder.SynchronizeTextureSliceLevel]
//   - [IMTLSerializerBlitCommandEncoder.SynchronizeResource]
//   - [IMTLSerializerBlitCommandEncoder.FillBufferRangePattern4]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccess]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [IMTLSerializerBlitCommandEncoder.FillTextureLevelSliceRegionBytesLength]
//   - [IMTLSerializerBlitCommandEncoder.ResetCommandsInBufferWithRange]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [IMTLSerializerBlitCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [IMTLSerializerBlitCommandEncoder.UpdateFence]
//   - [IMTLSerializerBlitCommandEncoder.ResolveCountersInRangeDestinationBufferDestinationOffset]
//   - [IMTLSerializerBlitCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureToTexture]
//   - [IMTLSerializerBlitCommandEncoder.WaitForFence]
//   - [IMTLSerializerBlitCommandEncoder.FillTextureLevelSliceRegionColorPixelFormat]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImageOptions]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions]
//   - [IMTLSerializerBlitCommandEncoder.FillBufferRangeValue]
//   - [IMTLSerializerBlitCommandEncoder.GenerateMipmapsForTexture]
//   - [IMTLSerializerBlitCommandEncoder.GetTextureAccessCountersRegionMipLevelSliceResetCountersCountersBufferCountersBufferOffset]
//   - [IMTLSerializerBlitCommandEncoder.ResetTextureAccessCountersRegionMipLevelSlice]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeSliceLevelWithCommand]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeWithCommand]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeResetWithRangeWithCommand]
//   - [IMTLSerializerBlitCommandEncoder.InitWithCommandBufferDescriptorSerializer]
type IMTLSerializerBlitCommandEncoder interface {
	IMTLSerializerCommandEncoder

	// Topic: Methods

	GetType() uint64
	FillTextureLevelSliceRegionColor(texture objectivec.IObject, level uint64, slice uint64, region unsafe.Pointer, color unsafe.Pointer)
	OptimizeContentsForGPUAccessSliceLevel(gpuaccess objectivec.IObject, slice uint64, level uint64)
	OptimizeContentsForGPUAccess(gpuaccess objectivec.IObject)
	SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64)
	SynchronizeResource(resource objectivec.IObject)
	FillBufferRangePattern4(buffer objectivec.IObject, range_ unsafe.Pointer, pattern4 uint32)
	OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer)
	OptimizeContentsForCPUAccess(cpuaccess objectivec.IObject)
	CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64)
	FillTextureLevelSliceRegionBytesLength(texture objectivec.IObject, level uint64, slice uint64, region unsafe.Pointer, bytes []byte)
	ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer)
	OptimizeContentsForCPUAccessSliceLevel(cpuaccess objectivec.IObject, slice uint64, level uint64)
	CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ unsafe.Pointer, destination objectivec.IObject, index uint64)
	UpdateFence(fence objectivec.IObject)
	ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ unsafe.Pointer, buffer objectivec.IObject, offset uint64)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject)
	WaitForFence(fence objectivec.IObject)
	FillTextureLevelSliceRegionColorPixelFormat(texture objectivec.IObject, level uint64, slice uint64, region unsafe.Pointer, color unsafe.Pointer, format uint64)
	CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer)
	CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, options uint64)
	CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64)
	CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64)
	CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImageOptions(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64, options uint64)
	CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, texture2 objectivec.IObject, slice2 uint64, level2 uint64, origin2 unsafe.Pointer)
	CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, texture2 objectivec.IObject, slice2 uint64, level2 uint64, origin2 unsafe.Pointer, options uint64)
	FillBufferRangeValue(buffer objectivec.IObject, range_ unsafe.Pointer, value byte)
	GenerateMipmapsForTexture(texture objectivec.IObject)
	GetTextureAccessCountersRegionMipLevelSliceResetCountersCountersBufferCountersBufferOffset(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64, counters2 bool, buffer objectivec.IObject, offset uint64)
	ResetTextureAccessCountersRegionMipLevelSlice(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64)
	OptimizeSliceLevelWithCommand(optimize objectivec.IObject, slice uint64, level uint64, command uint32)
	OptimizeWithCommand(optimize objectivec.IObject, command uint32)
	OptimizeResetWithRangeWithCommand(reset objectivec.IObject, range_ unsafe.Pointer, command uint32)
	InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerBlitCommandEncoder
}

// Init initializes the instance.
func (m MTLSerializerBlitCommandEncoder) Init() MTLSerializerBlitCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerBlitCommandEncoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLSerializerBlitCommandEncoder) Autorelease() MTLSerializerBlitCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerBlitCommandEncoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLSerializerBlitCommandEncoder creates a new MTLSerializerBlitCommandEncoder instance.
func NewMTLSerializerBlitCommandEncoder() MTLSerializerBlitCommandEncoder {
	class := getMTLSerializerBlitCommandEncoderClass()
	rv := objc.SendIfResponds[MTLSerializerBlitCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSerializerBlitCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	instance := getMTLSerializerBlitCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerBlitCommandEncoderFromID(rv)
}

func NewSerializerBlitCommandEncoderWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	instance := getMTLSerializerBlitCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerBlitCommandEncoderFromID(rv)
}

func NewSerializerBlitCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	instance := getMTLSerializerBlitCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerBlitCommandEncoderFromID(rv)
}

func (m MTLSerializerBlitCommandEncoder) GetType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("getType"))
	return rv
}
func (m MTLSerializerBlitCommandEncoder) FillTextureLevelSliceRegionColor(texture objectivec.IObject, level uint64, slice uint64, region unsafe.Pointer, color unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fillTexture:level:slice:region:color:"), texture, level, slice, region, color)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForGPUAccessSliceLevel(gpuaccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimizeContentsForGPUAccess:slice:level:"), gpuaccess, slice, level)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForGPUAccess(gpuaccess objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimizeContentsForGPUAccess:"), gpuaccess)
}
func (m MTLSerializerBlitCommandEncoder) SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("synchronizeTexture:slice:level:"), texture, slice, level)
}
func (m MTLSerializerBlitCommandEncoder) SynchronizeResource(resource objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("synchronizeResource:"), resource)
}
func (m MTLSerializerBlitCommandEncoder) FillBufferRangePattern4(buffer objectivec.IObject, range_ unsafe.Pointer, pattern4 uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fillBuffer:range:pattern4:"), buffer, range_, pattern4)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimizeIndirectCommandBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForCPUAccess(cpuaccess objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimizeContentsForCPUAccess:"), cpuaccess)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:toTexture:destinationSlice:destinationLevel:sliceCount:levelCount:"), texture, slice, level, texture2, slice2, level2, count, count2)
}
func (m MTLSerializerBlitCommandEncoder) FillTextureLevelSliceRegionBytesLength(texture objectivec.IObject, level uint64, slice uint64, region unsafe.Pointer, bytes []byte) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fillTexture:level:slice:region:bytes:length:"), texture, level, slice, region, objc.BytesPointer(bytes), uint(len(bytes)))
}
func (m MTLSerializerBlitCommandEncoder) ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resetCommandsInBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForCPUAccessSliceLevel(cpuaccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimizeContentsForCPUAccess:slice:level:"), cpuaccess, slice, level)
}
func (m MTLSerializerBlitCommandEncoder) CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ unsafe.Pointer, destination objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyIndirectCommandBuffer:sourceRange:destination:destinationIndex:"), buffer, range_, destination, index)
}
func (m MTLSerializerBlitCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updateFence:"), fence)
}
func (m MTLSerializerBlitCommandEncoder) ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ unsafe.Pointer, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resolveCounters:inRange:destinationBuffer:destinationOffset:"), counters, range_, buffer, offset)
}
func (m MTLSerializerBlitCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromTexture:toTexture:"), texture, texture2)
}
func (m MTLSerializerBlitCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("waitForFence:"), fence)
}
func (m MTLSerializerBlitCommandEncoder) FillTextureLevelSliceRegionColorPixelFormat(texture objectivec.IObject, level uint64, slice uint64, region unsafe.Pointer, color unsafe.Pointer, format uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fillTexture:level:slice:region:color:pixelFormat:"), texture, level, slice, region, color, format)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromBuffer:sourceOffset:sourceBytesPerRow:sourceBytesPerImage:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:"), buffer, offset, row, image, size, texture, slice, level, origin)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions(buffer objectivec.IObject, offset uint64, row uint64, image uint64, size unsafe.Pointer, texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, options uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromBuffer:sourceOffset:sourceBytesPerRow:sourceBytesPerImage:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:options:"), buffer, offset, row, image, size, texture, slice, level, origin, options)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:"), buffer, offset, buffer2, offset2, size)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:"), texture, slice, level, origin, size, buffer, offset, row, image)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImageOptions(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, buffer objectivec.IObject, offset uint64, row uint64, image uint64, options uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:options:"), texture, slice, level, origin, size, buffer, offset, row, image, options)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, texture2 objectivec.IObject, slice2 uint64, level2 uint64, origin2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:"), texture, slice, level, origin, size, texture2, slice2, level2, origin2)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOriginOptions(texture objectivec.IObject, slice uint64, level uint64, origin unsafe.Pointer, size unsafe.Pointer, texture2 objectivec.IObject, slice2 uint64, level2 uint64, origin2 unsafe.Pointer, options uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:options:"), texture, slice, level, origin, size, texture2, slice2, level2, origin2, options)
}
func (m MTLSerializerBlitCommandEncoder) FillBufferRangeValue(buffer objectivec.IObject, range_ unsafe.Pointer, value byte) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fillBuffer:range:value:"), buffer, range_, value)
}
func (m MTLSerializerBlitCommandEncoder) GenerateMipmapsForTexture(texture objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("generateMipmapsForTexture:"), texture)
}
func (m MTLSerializerBlitCommandEncoder) GetTextureAccessCountersRegionMipLevelSliceResetCountersCountersBufferCountersBufferOffset(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64, counters2 bool, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getTextureAccessCounters:region:mipLevel:slice:resetCounters:countersBuffer:countersBufferOffset:"), counters, region, level, slice, counters2, buffer, offset)
}
func (m MTLSerializerBlitCommandEncoder) ResetTextureAccessCountersRegionMipLevelSlice(counters objectivec.IObject, region unsafe.Pointer, level uint64, slice uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resetTextureAccessCounters:region:mipLevel:slice:"), counters, region, level, slice)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeSliceLevelWithCommand(optimize objectivec.IObject, slice uint64, level uint64, command uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimize:slice:level:withCommand:"), optimize, slice, level, command)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeWithCommand(optimize objectivec.IObject, command uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimize:withCommand:"), optimize, command)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeResetWithRangeWithCommand(reset objectivec.IObject, range_ unsafe.Pointer, command uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optimizeReset:withRange:withCommand:"), reset, range_, command)
}
func (m MTLSerializerBlitCommandEncoder) InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerBlitCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return rv
}

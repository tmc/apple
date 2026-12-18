// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"

	"github.com/tmc/apple/foundation"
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
//   - [MTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [MTLSerializerBlitCommandEncoder.CopyFromTextureToTexture]
//   - [MTLSerializerBlitCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [MTLSerializerBlitCommandEncoder.FillBufferRangePattern4]
//   - [MTLSerializerBlitCommandEncoder.FillBufferRangeValue]
//   - [MTLSerializerBlitCommandEncoder.GenerateMipmapsForTexture]
//   - [MTLSerializerBlitCommandEncoder.GetType]
//   - [MTLSerializerBlitCommandEncoder.OptimizeSliceLevelWithCommand]
//   - [MTLSerializerBlitCommandEncoder.OptimizeWithCommand]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccess]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccess]
//   - [MTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [MTLSerializerBlitCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [MTLSerializerBlitCommandEncoder.OptimizeResetWithRangeWithCommand]
//   - [MTLSerializerBlitCommandEncoder.ResetCommandsInBufferWithRange]
//   - [MTLSerializerBlitCommandEncoder.ResolveCountersInRangeDestinationBufferDestinationOffset]
//   - [MTLSerializerBlitCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [MTLSerializerBlitCommandEncoder.SynchronizeResource]
//   - [MTLSerializerBlitCommandEncoder.SynchronizeTextureSliceLevel]
//   - [MTLSerializerBlitCommandEncoder.UpdateFence]
//   - [MTLSerializerBlitCommandEncoder.WaitForFence]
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
//   - [IMTLSerializerBlitCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [IMTLSerializerBlitCommandEncoder.CopyFromTextureToTexture]
//   - [IMTLSerializerBlitCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [IMTLSerializerBlitCommandEncoder.FillBufferRangePattern4]
//   - [IMTLSerializerBlitCommandEncoder.FillBufferRangeValue]
//   - [IMTLSerializerBlitCommandEncoder.GenerateMipmapsForTexture]
//   - [IMTLSerializerBlitCommandEncoder.GetType]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeSliceLevelWithCommand]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeWithCommand]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccess]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccess]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [IMTLSerializerBlitCommandEncoder.OptimizeResetWithRangeWithCommand]
//   - [IMTLSerializerBlitCommandEncoder.ResetCommandsInBufferWithRange]
//   - [IMTLSerializerBlitCommandEncoder.ResolveCountersInRangeDestinationBufferDestinationOffset]
//   - [IMTLSerializerBlitCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [IMTLSerializerBlitCommandEncoder.SynchronizeResource]
//   - [IMTLSerializerBlitCommandEncoder.SynchronizeTextureSliceLevel]
//   - [IMTLSerializerBlitCommandEncoder.UpdateFence]
//   - [IMTLSerializerBlitCommandEncoder.WaitForFence]
//   - [IMTLSerializerBlitCommandEncoder.InitWithCommandBufferDescriptorSerializer]
type IMTLSerializerBlitCommandEncoder interface {
	IMTLSerializerCommandEncoder

	// Topic: Methods

	CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64)
	CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64)
	CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject)
	CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64)
	FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32)
	FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte)
	GenerateMipmapsForTexture(texture objectivec.IObject)
	GetType() uint64
	OptimizeSliceLevelWithCommand(optimize objectivec.IObject, slice uint64, level uint64, command uint32)
	OptimizeWithCommand(optimize objectivec.IObject, command uint32)
	OptimizeContentsForCPUAccess(cPUAccess objectivec.IObject)
	OptimizeContentsForCPUAccessSliceLevel(cPUAccess objectivec.IObject, slice uint64, level uint64)
	OptimizeContentsForGPUAccess(gPUAccess objectivec.IObject)
	OptimizeContentsForGPUAccessSliceLevel(gPUAccess objectivec.IObject, slice uint64, level uint64)
	OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	OptimizeResetWithRangeWithCommand(reset objectivec.IObject, range_ foundation.NSRange, command uint32)
	ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ foundation.NSRange, buffer objectivec.IObject, offset uint64)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	SynchronizeResource(resource objectivec.IObject)
	SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64)
	UpdateFence(fence objectivec.IObject)
	WaitForFence(fence objectivec.IObject)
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

func NewMTLSerializerBlitCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	instance := getMTLSerializerBlitCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerBlitCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerBlitCommandEncoderFromID(rv)
}

func NewMTLSerializerBlitCommandEncoderWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	instance := getMTLSerializerBlitCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerBlitCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerBlitCommandEncoderFromID(rv)
}

func NewMTLSerializerBlitCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	instance := getMTLSerializerBlitCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerBlitCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerBlitCommandEncoderFromID(rv)
}

func (m MTLSerializerBlitCommandEncoder) CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:"), buffer, offset, buffer2, offset2, size)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:toTexture:destinationSlice:destinationLevel:sliceCount:levelCount:"), texture, slice, level, texture2, slice2, level2, count, count2)
}
func (m MTLSerializerBlitCommandEncoder) CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyFromTexture:toTexture:"), texture, texture2)
}
func (m MTLSerializerBlitCommandEncoder) CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyIndirectCommandBuffer:sourceRange:destination:destinationIndex:"), buffer, range_, destination, index)
}
func (m MTLSerializerBlitCommandEncoder) FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("fillBuffer:range:pattern4:"), buffer, range_, pattern4)
}
func (m MTLSerializerBlitCommandEncoder) FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("fillBuffer:range:value:"), buffer, range_, value)
}
func (m MTLSerializerBlitCommandEncoder) GenerateMipmapsForTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("generateMipmapsForTexture:"), texture)
}
func (m MTLSerializerBlitCommandEncoder) GetType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("getType"))
	return rv
}
func (m MTLSerializerBlitCommandEncoder) OptimizeSliceLevelWithCommand(optimize objectivec.IObject, slice uint64, level uint64, command uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimize:slice:level:withCommand:"), optimize, slice, level, command)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeWithCommand(optimize objectivec.IObject, command uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimize:withCommand:"), optimize, command)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForCPUAccess(cPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimizeContentsForCPUAccess:"), cPUAccess)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForCPUAccessSliceLevel(cPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimizeContentsForCPUAccess:slice:level:"), cPUAccess, slice, level)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForGPUAccess(gPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimizeContentsForGPUAccess:"), gPUAccess)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeContentsForGPUAccessSliceLevel(gPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimizeContentsForGPUAccess:slice:level:"), gPUAccess, slice, level)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimizeIndirectCommandBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerBlitCommandEncoder) OptimizeResetWithRangeWithCommand(reset objectivec.IObject, range_ foundation.NSRange, command uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("optimizeReset:withRange:withCommand:"), reset, range_, command)
}
func (m MTLSerializerBlitCommandEncoder) ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resetCommandsInBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerBlitCommandEncoder) ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ foundation.NSRange, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resolveCounters:inRange:destinationBuffer:destinationOffset:"), counters, range_, buffer, offset)
}
func (m MTLSerializerBlitCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (m MTLSerializerBlitCommandEncoder) SynchronizeResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("synchronizeResource:"), resource)
}
func (m MTLSerializerBlitCommandEncoder) SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("synchronizeTexture:slice:level:"), texture, slice, level)
}
func (m MTLSerializerBlitCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateFence:"), fence)
}
func (m MTLSerializerBlitCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("waitForFence:"), fence)
}
func (m MTLSerializerBlitCommandEncoder) InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerBlitCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerBlitCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return rv
}

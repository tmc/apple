// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLSerializerComputeCommandEncoder] class.
var (
	_MTLSerializerComputeCommandEncoderClass     MTLSerializerComputeCommandEncoderClass
	_MTLSerializerComputeCommandEncoderClassOnce sync.Once
)

func getMTLSerializerComputeCommandEncoderClass() MTLSerializerComputeCommandEncoderClass {
	_MTLSerializerComputeCommandEncoderClassOnce.Do(func() {
		_MTLSerializerComputeCommandEncoderClass = MTLSerializerComputeCommandEncoderClass{class: objc.GetClass("MTLSerializerComputeCommandEncoder")}
	})
	return _MTLSerializerComputeCommandEncoderClass
}

// GetMTLSerializerComputeCommandEncoderClass returns the class object for MTLSerializerComputeCommandEncoder.
func GetMTLSerializerComputeCommandEncoderClass() MTLSerializerComputeCommandEncoderClass {
	return getMTLSerializerComputeCommandEncoderClass()
}

type MTLSerializerComputeCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLSerializerComputeCommandEncoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLSerializerComputeCommandEncoderClass) Alloc() MTLSerializerComputeCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLSerializerComputeCommandEncoder.DispatchType]
//   - [MTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [MTLSerializerComputeCommandEncoder.FlushWrites]
//   - [MTLSerializerComputeCommandEncoder.GetType]
//   - [MTLSerializerComputeCommandEncoder.HandleSplits]
//   - [MTLSerializerComputeCommandEncoder.MemoryBarrierWithResourcesCount]
//   - [MTLSerializerComputeCommandEncoder.MemoryBarrierWithScope]
//   - [MTLSerializerComputeCommandEncoder.NeedsWrites]
//   - [MTLSerializerComputeCommandEncoder.SetNeedsWrites]
//   - [MTLSerializerComputeCommandEncoder.NewKernelDebugInfo]
//   - [MTLSerializerComputeCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [MTLSerializerComputeCommandEncoder.SetAccelerationStructureAtBufferIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBufferWithOffsetAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBufferWithOffsetAttributeStrideAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBufferOffsetAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBufferOffsetAttributeStrideAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBuffersOffsetsAttributeStridesWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetBuffersOffsetsWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetBytesLengthAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBytesLengthAttributeStrideAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetComputePipelineState]
//   - [MTLSerializerComputeCommandEncoder.SetImageblockWidthHeight]
//   - [MTLSerializerComputeCommandEncoder.SetIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerComputeCommandEncoder.SetIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStateAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStatesWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetStageInRegionWithIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerComputeCommandEncoder.SetTextureAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetTexturesWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerComputeCommandEncoder.SetVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerComputeCommandEncoder.Split]
//   - [MTLSerializerComputeCommandEncoder.UpdateFence]
//   - [MTLSerializerComputeCommandEncoder.WaitForFence]
//   - [MTLSerializerComputeCommandEncoder.InitWithCommandBufferDescriptorSerializer]
//   - [MTLSerializerComputeCommandEncoder.InitWithCommandBufferDispatchType]
type MTLSerializerComputeCommandEncoder struct {
	MTLSerializerCommandEncoder
}

// MTLSerializerComputeCommandEncoderFromID constructs a [MTLSerializerComputeCommandEncoder] from an objc.ID.
func MTLSerializerComputeCommandEncoderFromID(id objc.ID) MTLSerializerComputeCommandEncoder {
	return MTLSerializerComputeCommandEncoder{MTLSerializerCommandEncoder: MTLSerializerCommandEncoderFromID(id)}
}

// Ensure MTLSerializerComputeCommandEncoder implements IMTLSerializerComputeCommandEncoder.
var _ IMTLSerializerComputeCommandEncoder = MTLSerializerComputeCommandEncoder{}

// An interface definition for the [MTLSerializerComputeCommandEncoder] class.
//
// # Methods
//
//   - [IMTLSerializerComputeCommandEncoder.DispatchType]
//   - [IMTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [IMTLSerializerComputeCommandEncoder.FlushWrites]
//   - [IMTLSerializerComputeCommandEncoder.GetType]
//   - [IMTLSerializerComputeCommandEncoder.HandleSplits]
//   - [IMTLSerializerComputeCommandEncoder.MemoryBarrierWithResourcesCount]
//   - [IMTLSerializerComputeCommandEncoder.MemoryBarrierWithScope]
//   - [IMTLSerializerComputeCommandEncoder.NeedsWrites]
//   - [IMTLSerializerComputeCommandEncoder.SetNeedsWrites]
//   - [IMTLSerializerComputeCommandEncoder.NewKernelDebugInfo]
//   - [IMTLSerializerComputeCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [IMTLSerializerComputeCommandEncoder.SetAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferWithOffsetAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferWithOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferOffsetAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBuffersOffsetsAttributeStridesWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetBuffersOffsetsWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetBytesLengthAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBytesLengthAttributeStrideAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetComputePipelineState]
//   - [IMTLSerializerComputeCommandEncoder.SetImageblockWidthHeight]
//   - [IMTLSerializerComputeCommandEncoder.SetIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStateAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStatesWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetStageInRegionWithIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerComputeCommandEncoder.SetTextureAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetTexturesWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerComputeCommandEncoder.Split]
//   - [IMTLSerializerComputeCommandEncoder.UpdateFence]
//   - [IMTLSerializerComputeCommandEncoder.WaitForFence]
//   - [IMTLSerializerComputeCommandEncoder.InitWithCommandBufferDescriptorSerializer]
//   - [IMTLSerializerComputeCommandEncoder.InitWithCommandBufferDispatchType]
type IMTLSerializerComputeCommandEncoder interface {
	IMTLSerializerCommandEncoder

	// Topic: Methods

	DispatchType() uint64
	ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	FlushWrites()
	GetType() uint64
	HandleSplits() bool
	MemoryBarrierWithResourcesCount(resources []objectivec.IObject, count uint64)
	MemoryBarrierWithScope(scope uint64)
	NeedsWrites() bool
	SetNeedsWrites(value bool)
	NewKernelDebugInfo() objectivec.IObject
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	SetAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)
	SetBufferOffsetAtIndex(offset uint64, index uint64)
	SetBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64)
	SetBuffersOffsetsAttributeStridesWithRange(buffers *objc.ID, offsets *uint64, strides *uint64, range_ foundation.NSRange)
	SetBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange)
	SetBytesLengthAtIndex(bytes []byte, index uint64)
	SetBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64)
	SetComputePipelineState(state objectivec.IObject)
	SetImageblockWidthHeight(width uint64, height uint64)
	SetIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange)
	SetStageInRegionWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64)
	SetTextureAtIndex(texture objectivec.IObject, index uint64)
	SetTexturesWithRange(textures *objc.ID, range_ foundation.NSRange)
	SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	Split()
	UpdateFence(fence objectivec.IObject)
	WaitForFence(fence objectivec.IObject)
	InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder
	InitWithCommandBufferDispatchType(buffer objectivec.IObject, type_ uint64) MTLSerializerComputeCommandEncoder
}

// Init initializes the instance.
func (m MTLSerializerComputeCommandEncoder) Init() MTLSerializerComputeCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLSerializerComputeCommandEncoder) Autorelease() MTLSerializerComputeCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLSerializerComputeCommandEncoder creates a new MTLSerializerComputeCommandEncoder instance.
func NewMTLSerializerComputeCommandEncoder() MTLSerializerComputeCommandEncoder {
	class := getMTLSerializerComputeCommandEncoderClass()
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMTLSerializerComputeCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerComputeCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func NewMTLSerializerComputeCommandEncoderWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerComputeCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func NewMTLSerializerComputeCommandEncoderWithCommandBufferDispatchType(buffer objectivec.IObject, type_ uint64) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:dispatchType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerComputeCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:dispatchType:"), buffer, type_)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func NewMTLSerializerComputeCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerComputeCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func (m MTLSerializerComputeCommandEncoder) ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:indirectBufferOffset:"), buffer, buffer2, offset)
}
func (m MTLSerializerComputeCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerComputeCommandEncoder) FlushWrites() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("flushWrites"))
}
func (m MTLSerializerComputeCommandEncoder) GetType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("getType"))
	return rv
}
func (m MTLSerializerComputeCommandEncoder) HandleSplits() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("handleSplits"))
	return rv
}
func (m MTLSerializerComputeCommandEncoder) MemoryBarrierWithResourcesCount(resources []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("memoryBarrierWithResources:count:"), objc.CArray(resources), count)
}
func (m MTLSerializerComputeCommandEncoder) MemoryBarrierWithScope(scope uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("memoryBarrierWithScope:"), scope)
}
func (m MTLSerializerComputeCommandEncoder) NewKernelDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newKernelDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (m MTLSerializerComputeCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (m MTLSerializerComputeCommandEncoder) SetAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBufferOffset:attributeStride:atIndex:"), offset, stride, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBuffersOffsetsAttributeStridesWithRange(buffers *objc.ID, offsets *uint64, strides *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBuffers:offsets:attributeStrides:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), unsafe.Pointer(strides), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBuffers:offsets:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerComputeCommandEncoder) SetBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBytes:length:attributeStride:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), stride, index)
}
func (m MTLSerializerComputeCommandEncoder) SetComputePipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setComputePipelineState:"), state)
}
func (m MTLSerializerComputeCommandEncoder) SetImageblockWidthHeight(width uint64, height uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setImageblockWidth:height:"), width, height)
}
func (m MTLSerializerComputeCommandEncoder) SetIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerComputeCommandEncoder) SetIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setIntersectionFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), unsafe.Pointer(states), clamps, clamps2, range_)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSamplerStates:withRange:"), unsafe.Pointer(states), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetStageInRegionWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setStageInRegionWithIndirectBuffer:indirectBufferOffset:"), buffer, offset)
}
func (m MTLSerializerComputeCommandEncoder) SetTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTexture:atIndex:"), texture, index)
}
func (m MTLSerializerComputeCommandEncoder) SetTexturesWithRange(textures *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTextures:withRange:"), unsafe.Pointer(textures), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setThreadgroupMemoryLength:atIndex:"), length, index)
}
func (m MTLSerializerComputeCommandEncoder) SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerComputeCommandEncoder) SetVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerComputeCommandEncoder) Split() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("split"))
}
func (m MTLSerializerComputeCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateFence:"), fence)
}
func (m MTLSerializerComputeCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("waitForFence:"), fence)
}
func (m MTLSerializerComputeCommandEncoder) InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return rv
}
func (m MTLSerializerComputeCommandEncoder) InitWithCommandBufferDispatchType(buffer objectivec.IObject, type_ uint64) MTLSerializerComputeCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:dispatchType:"), buffer, type_)
	return rv
}

func (m MTLSerializerComputeCommandEncoder) DispatchType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("dispatchType"))
	return rv
}
func (m MTLSerializerComputeCommandEncoder) NeedsWrites() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("needsWrites"))
	return rv
}
func (m MTLSerializerComputeCommandEncoder) SetNeedsWrites(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNeedsWrites:"), value)
}

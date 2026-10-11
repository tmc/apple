// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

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
//   - [MTLSerializerComputeCommandEncoder.GetType]
//   - [MTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerComputeCommandEncoder.SetVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerComputeCommandEncoder.DispatchThreadsThreadsPerThreadgroup]
//   - [MTLSerializerComputeCommandEncoder.MemoryBarrierWithScope]
//   - [MTLSerializerComputeCommandEncoder.SetBuffersOffsetsWithRange]
//   - [MTLSerializerComputeCommandEncoder.FlushWrites]
//   - [MTLSerializerComputeCommandEncoder.SetIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerComputeCommandEncoder.MemoryBarrierWithResourcesCount]
//   - [MTLSerializerComputeCommandEncoder.SetBufferWithOffsetAtIndex]
//   - [MTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerComputeCommandEncoder.SetAccelerationStructureAtBufferIndex]
//   - [MTLSerializerComputeCommandEncoder.SetComputePipelineState]
//   - [MTLSerializerComputeCommandEncoder.SetVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerComputeCommandEncoder.UpdateFence]
//   - [MTLSerializerComputeCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [MTLSerializerComputeCommandEncoder.DispatchThreadgroupsThreadsPerThreadgroup]
//   - [MTLSerializerComputeCommandEncoder.WaitForFence]
//   - [MTLSerializerComputeCommandEncoder.DispatchThreadgroupsWithIndirectBufferIndirectBufferOffsetThreadsPerThreadgroup]
//   - [MTLSerializerComputeCommandEncoder.NewKernelDebugInfo]
//   - [MTLSerializerComputeCommandEncoder.SetBufferWithOffsetAttributeStrideAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBufferOffsetAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBufferOffsetAttributeStrideAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBuffersOffsetsAttributeStridesWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetBytesLengthAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetBytesLengthAttributeStrideAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetImageblockWidthHeight]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStateAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetSamplerStatesWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetStageInRegion]
//   - [MTLSerializerComputeCommandEncoder.SetStageInRegionWithIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerComputeCommandEncoder.SetTextureAtIndex]
//   - [MTLSerializerComputeCommandEncoder.SetTexturesWithRange]
//   - [MTLSerializerComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [MTLSerializerComputeCommandEncoder.Split]
//   - [MTLSerializerComputeCommandEncoder.HandleSplits]
//   - [MTLSerializerComputeCommandEncoder.InitWithCommandBufferDescriptorSerializer]
//   - [MTLSerializerComputeCommandEncoder.InitWithCommandBufferDispatchType]
//   - [MTLSerializerComputeCommandEncoder.NeedsWrites]
//   - [MTLSerializerComputeCommandEncoder.SetNeedsWrites]
//   - [MTLSerializerComputeCommandEncoder.DispatchType]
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
//   - [IMTLSerializerComputeCommandEncoder.GetType]
//   - [IMTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerComputeCommandEncoder.DispatchThreadsThreadsPerThreadgroup]
//   - [IMTLSerializerComputeCommandEncoder.MemoryBarrierWithScope]
//   - [IMTLSerializerComputeCommandEncoder.SetBuffersOffsetsWithRange]
//   - [IMTLSerializerComputeCommandEncoder.FlushWrites]
//   - [IMTLSerializerComputeCommandEncoder.SetIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerComputeCommandEncoder.MemoryBarrierWithResourcesCount]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferWithOffsetAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerComputeCommandEncoder.SetAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetComputePipelineState]
//   - [IMTLSerializerComputeCommandEncoder.SetVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerComputeCommandEncoder.UpdateFence]
//   - [IMTLSerializerComputeCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [IMTLSerializerComputeCommandEncoder.DispatchThreadgroupsThreadsPerThreadgroup]
//   - [IMTLSerializerComputeCommandEncoder.WaitForFence]
//   - [IMTLSerializerComputeCommandEncoder.DispatchThreadgroupsWithIndirectBufferIndirectBufferOffsetThreadsPerThreadgroup]
//   - [IMTLSerializerComputeCommandEncoder.NewKernelDebugInfo]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferWithOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferOffsetAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBufferOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBuffersOffsetsAttributeStridesWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetBytesLengthAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetBytesLengthAttributeStrideAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetImageblockWidthHeight]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStateAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetSamplerStatesWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetStageInRegion]
//   - [IMTLSerializerComputeCommandEncoder.SetStageInRegionWithIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerComputeCommandEncoder.SetTextureAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.SetTexturesWithRange]
//   - [IMTLSerializerComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [IMTLSerializerComputeCommandEncoder.Split]
//   - [IMTLSerializerComputeCommandEncoder.HandleSplits]
//   - [IMTLSerializerComputeCommandEncoder.InitWithCommandBufferDescriptorSerializer]
//   - [IMTLSerializerComputeCommandEncoder.InitWithCommandBufferDispatchType]
//   - [IMTLSerializerComputeCommandEncoder.NeedsWrites]
//   - [IMTLSerializerComputeCommandEncoder.SetNeedsWrites]
//   - [IMTLSerializerComputeCommandEncoder.DispatchType]
type IMTLSerializerComputeCommandEncoder interface {
	IMTLSerializerCommandEncoder

	// Topic: Methods

	GetType() uint64
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer)
	SetIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	DispatchThreadsThreadsPerThreadgroup(threads unsafe.Pointer, threadgroup unsafe.Pointer)
	MemoryBarrierWithScope(scope uint64)
	SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer)
	FlushWrites()
	SetIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	MemoryBarrierWithResourcesCount(resources []objectivec.IObject, count uint64)
	SetBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	SetAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetComputePipelineState(state objectivec.IObject)
	SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	UpdateFence(fence objectivec.IObject)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	DispatchThreadgroupsThreadsPerThreadgroup(threadgroups unsafe.Pointer, threadgroup unsafe.Pointer)
	WaitForFence(fence objectivec.IObject)
	DispatchThreadgroupsWithIndirectBufferIndirectBufferOffsetThreadsPerThreadgroup(buffer objectivec.IObject, offset uint64, threadgroup unsafe.Pointer)
	NewKernelDebugInfo() objectivec.IObject
	SetBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)
	SetBufferOffsetAtIndex(offset uint64, index uint64)
	SetBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64)
	SetBuffersOffsetsAttributeStridesWithRange(buffers []objectivec.IObject, offsets *uint64, strides *uint64, range_ unsafe.Pointer)
	SetBytesLengthAtIndex(bytes []byte, index uint64)
	SetBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64)
	SetImageblockWidthHeight(width uint64, height uint64)
	SetSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer)
	SetSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer)
	SetStageInRegion(region unsafe.Pointer)
	SetStageInRegionWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64)
	SetTextureAtIndex(texture objectivec.IObject, index uint64)
	SetTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer)
	SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	Split()
	HandleSplits() bool
	InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder
	InitWithCommandBufferDispatchType(buffer objectivec.IObject, type_ uint64) MTLSerializerComputeCommandEncoder
	NeedsWrites() bool
	SetNeedsWrites(value bool)
	DispatchType() uint64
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

func NewSerializerComputeCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func NewSerializerComputeCommandEncoderWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func NewSerializerComputeCommandEncoderWithCommandBufferDispatchType(buffer objectivec.IObject, type_ uint64) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:dispatchType:"), buffer, type_)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func NewSerializerComputeCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	instance := getMTLSerializerComputeCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerComputeCommandEncoderFromID(rv)
}

func (m MTLSerializerComputeCommandEncoder) GetType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("getType"))
	return rv
}
func (m MTLSerializerComputeCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerComputeCommandEncoder) SetIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerComputeCommandEncoder) SetVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerComputeCommandEncoder) DispatchThreadsThreadsPerThreadgroup(threads unsafe.Pointer, threadgroup unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dispatchThreads:threadsPerThreadgroup:"), threads, threadgroup)
}
func (m MTLSerializerComputeCommandEncoder) MemoryBarrierWithScope(scope uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("memoryBarrierWithScope:"), scope)
}
func (m MTLSerializerComputeCommandEncoder) SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerComputeCommandEncoder) FlushWrites() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("flushWrites"))
}
func (m MTLSerializerComputeCommandEncoder) SetIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerComputeCommandEncoder) MemoryBarrierWithResourcesCount(resources []objectivec.IObject, count uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("memoryBarrierWithResources:count:"), objc.CArray(resources), count)
}
func (m MTLSerializerComputeCommandEncoder) SetBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerComputeCommandEncoder) ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:indirectBufferOffset:"), buffer, buffer2, offset)
}
func (m MTLSerializerComputeCommandEncoder) SetAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerComputeCommandEncoder) SetComputePipelineState(state objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setComputePipelineState:"), state)
}
func (m MTLSerializerComputeCommandEncoder) SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerComputeCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updateFence:"), fence)
}
func (m MTLSerializerComputeCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (m MTLSerializerComputeCommandEncoder) DispatchThreadgroupsThreadsPerThreadgroup(threadgroups unsafe.Pointer, threadgroup unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dispatchThreadgroups:threadsPerThreadgroup:"), threadgroups, threadgroup)
}
func (m MTLSerializerComputeCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("waitForFence:"), fence)
}
func (m MTLSerializerComputeCommandEncoder) DispatchThreadgroupsWithIndirectBufferIndirectBufferOffsetThreadsPerThreadgroup(buffer objectivec.IObject, offset uint64, threadgroup unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dispatchThreadgroupsWithIndirectBuffer:indirectBufferOffset:threadsPerThreadgroup:"), buffer, offset, threadgroup)
}
func (m MTLSerializerComputeCommandEncoder) NewKernelDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newKernelDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (m MTLSerializerComputeCommandEncoder) SetBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBufferOffset:attributeStride:atIndex:"), offset, stride, index)
}
func (m MTLSerializerComputeCommandEncoder) SetBuffersOffsetsAttributeStridesWithRange(buffers []objectivec.IObject, offsets *uint64, strides *uint64, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBuffers:offsets:attributeStrides:withRange:"), objectivec.IObjectSliceToNSArray(buffers), unsafe.Pointer(offsets), unsafe.Pointer(strides), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerComputeCommandEncoder) SetBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBytes:length:attributeStride:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), stride, index)
}
func (m MTLSerializerComputeCommandEncoder) SetImageblockWidthHeight(width uint64, height uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setImageblockWidth:height:"), width, height)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (m MTLSerializerComputeCommandEncoder) SetSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetStageInRegion(region unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStageInRegion:"), region)
}
func (m MTLSerializerComputeCommandEncoder) SetStageInRegionWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStageInRegionWithIndirectBuffer:indirectBufferOffset:"), buffer, offset)
}
func (m MTLSerializerComputeCommandEncoder) SetTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTexture:atIndex:"), texture, index)
}
func (m MTLSerializerComputeCommandEncoder) SetTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (m MTLSerializerComputeCommandEncoder) SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setThreadgroupMemoryLength:atIndex:"), length, index)
}
func (m MTLSerializerComputeCommandEncoder) Split() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("split"))
}
func (m MTLSerializerComputeCommandEncoder) HandleSplits() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("handleSplits"))
	return rv
}
func (m MTLSerializerComputeCommandEncoder) InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerComputeCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return rv
}
func (m MTLSerializerComputeCommandEncoder) InitWithCommandBufferDispatchType(buffer objectivec.IObject, type_ uint64) MTLSerializerComputeCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerComputeCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:dispatchType:"), buffer, type_)
	return rv
}

func (m MTLSerializerComputeCommandEncoder) NeedsWrites() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("needsWrites"))
	return rv
}
func (m MTLSerializerComputeCommandEncoder) SetNeedsWrites(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNeedsWrites:"), value)
}
func (m MTLSerializerComputeCommandEncoder) DispatchType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("dispatchType"))
	return rv
}

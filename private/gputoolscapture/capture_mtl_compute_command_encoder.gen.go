// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLComputeCommandEncoder] class.
var (
	_CaptureMTLComputeCommandEncoderClass     CaptureMTLComputeCommandEncoderClass
	_CaptureMTLComputeCommandEncoderClassOnce sync.Once
)

func getCaptureMTLComputeCommandEncoderClass() CaptureMTLComputeCommandEncoderClass {
	_CaptureMTLComputeCommandEncoderClassOnce.Do(func() {
		_CaptureMTLComputeCommandEncoderClass = CaptureMTLComputeCommandEncoderClass{class: objc.GetClass("CaptureMTLComputeCommandEncoder")}
	})
	return _CaptureMTLComputeCommandEncoderClass
}

// GetCaptureMTLComputeCommandEncoderClass returns the class object for CaptureMTLComputeCommandEncoder.
func GetCaptureMTLComputeCommandEncoderClass() CaptureMTLComputeCommandEncoderClass {
	return getCaptureMTLComputeCommandEncoderClass()
}

type CaptureMTLComputeCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLComputeCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLComputeCommandEncoderClass) Alloc() CaptureMTLComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLComputeCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLComputeCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [CaptureMTLComputeCommandEncoder.GetBaseObject]
//   - [CaptureMTLComputeCommandEncoder.BeginVirtualSubstream]
//   - [CaptureMTLComputeCommandEncoder.Device]
//   - [CaptureMTLComputeCommandEncoder.DispatchThreadsWithIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLComputeCommandEncoder.DispatchType]
//   - [CaptureMTLComputeCommandEncoder.EnableNullBufferBinds]
//   - [CaptureMTLComputeCommandEncoder.EncodeEndDoWhileOffsetComparisonReferenceValue]
//   - [CaptureMTLComputeCommandEncoder.EncodeEndIf]
//   - [CaptureMTLComputeCommandEncoder.EncodeEndWhile]
//   - [CaptureMTLComputeCommandEncoder.EncodeStartDoWhile]
//   - [CaptureMTLComputeCommandEncoder.EncodeStartElse]
//   - [CaptureMTLComputeCommandEncoder.EncodeStartIfOffsetComparisonReferenceValue]
//   - [CaptureMTLComputeCommandEncoder.EncodeStartWhileOffsetComparisonReferenceValue]
//   - [CaptureMTLComputeCommandEncoder.EndEncoding]
//   - [CaptureMTLComputeCommandEncoder.EndVirtualSubstream]
//   - [CaptureMTLComputeCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [CaptureMTLComputeCommandEncoder.InsertCompressedTextureReinterpretationFlush]
//   - [CaptureMTLComputeCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTLComputeCommandEncoder.InsertSplit]
//   - [CaptureMTLComputeCommandEncoder.Label]
//   - [CaptureMTLComputeCommandEncoder.SetLabel]
//   - [CaptureMTLComputeCommandEncoder.MemoryBarrierWithResourcesCount]
//   - [CaptureMTLComputeCommandEncoder.MemoryBarrierWithScope]
//   - [CaptureMTLComputeCommandEncoder.NewKernelDebugInfo]
//   - [CaptureMTLComputeCommandEncoder.NextVirtualSubstream]
//   - [CaptureMTLComputeCommandEncoder.OriginalObject]
//   - [CaptureMTLComputeCommandEncoder.PopDebugGroup]
//   - [CaptureMTLComputeCommandEncoder.PushDebugGroup]
//   - [CaptureMTLComputeCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [CaptureMTLComputeCommandEncoder.SetAccelerationStructureAtBufferIndex]
//   - [CaptureMTLComputeCommandEncoder.SetBufferWithOffsetAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetBufferWithOffsetAttributeStrideAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetBufferOffsetAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetBufferOffsetAttributeStrideAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetBuffersOffsetsAttributeStridesWithRange]
//   - [CaptureMTLComputeCommandEncoder.SetBuffersOffsetsWithRange]
//   - [CaptureMTLComputeCommandEncoder.SetBytesLengthAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetBytesLengthAttributeStrideAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetComputePipelineState]
//   - [CaptureMTLComputeCommandEncoder.SetImageblockWidthHeight]
//   - [CaptureMTLComputeCommandEncoder.SetIntersectionFunctionTableAtBufferIndex]
//   - [CaptureMTLComputeCommandEncoder.SetIntersectionFunctionTablesWithBufferRange]
//   - [CaptureMTLComputeCommandEncoder.SetSamplerStateAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [CaptureMTLComputeCommandEncoder.SetSamplerStatesWithRange]
//   - [CaptureMTLComputeCommandEncoder.SetStageInRegionWithIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLComputeCommandEncoder.SetSubstream]
//   - [CaptureMTLComputeCommandEncoder.SetTextureAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetTexturesWithRange]
//   - [CaptureMTLComputeCommandEncoder.SetThreadgroupDistributionMode]
//   - [CaptureMTLComputeCommandEncoder.SetThreadgroupDistributionModeWithClusterGroupIndex]
//   - [CaptureMTLComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetThreadgroupPackingDisabled]
//   - [CaptureMTLComputeCommandEncoder.SetToolsDispatchBufferSPIAtIndex]
//   - [CaptureMTLComputeCommandEncoder.SetVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLComputeCommandEncoder.SetVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLComputeCommandEncoder.SignalProgress]
//   - [CaptureMTLComputeCommandEncoder.StreamReference]
//   - [CaptureMTLComputeCommandEncoder.Touch]
//   - [CaptureMTLComputeCommandEncoder.TraceContext]
//   - [CaptureMTLComputeCommandEncoder.TraceStream]
//   - [CaptureMTLComputeCommandEncoder.UpdateFence]
//   - [CaptureMTLComputeCommandEncoder.UseHeap]
//   - [CaptureMTLComputeCommandEncoder.UseHeapsCount]
//   - [CaptureMTLComputeCommandEncoder.UseResidencySet]
//   - [CaptureMTLComputeCommandEncoder.UseResidencySetsCount]
//   - [CaptureMTLComputeCommandEncoder.UseResourceUsage]
//   - [CaptureMTLComputeCommandEncoder.UseResourceGroupUsage]
//   - [CaptureMTLComputeCommandEncoder.UseResourcesCountUsage]
//   - [CaptureMTLComputeCommandEncoder.WaitForFence]
//   - [CaptureMTLComputeCommandEncoder.WaitForProgress]
//   - [CaptureMTLComputeCommandEncoder.WaitForVirtualSubstream]
//   - [CaptureMTLComputeCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTLComputeCommandEncoder.DebugDescription]
//   - [CaptureMTLComputeCommandEncoder.Description]
//   - [CaptureMTLComputeCommandEncoder.Hash]
//   - [CaptureMTLComputeCommandEncoder.Superclass]
type CaptureMTLComputeCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLComputeCommandEncoderFromID constructs a [CaptureMTLComputeCommandEncoder] from an objc.ID.
func CaptureMTLComputeCommandEncoderFromID(id objc.ID) CaptureMTLComputeCommandEncoder {
	return CaptureMTLComputeCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLComputeCommandEncoder implements ICaptureMTLComputeCommandEncoder.
var _ ICaptureMTLComputeCommandEncoder = CaptureMTLComputeCommandEncoder{}

// An interface definition for the [CaptureMTLComputeCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLComputeCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [ICaptureMTLComputeCommandEncoder.GetBaseObject]
//   - [ICaptureMTLComputeCommandEncoder.BeginVirtualSubstream]
//   - [ICaptureMTLComputeCommandEncoder.Device]
//   - [ICaptureMTLComputeCommandEncoder.DispatchThreadsWithIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLComputeCommandEncoder.DispatchType]
//   - [ICaptureMTLComputeCommandEncoder.EnableNullBufferBinds]
//   - [ICaptureMTLComputeCommandEncoder.EncodeEndDoWhileOffsetComparisonReferenceValue]
//   - [ICaptureMTLComputeCommandEncoder.EncodeEndIf]
//   - [ICaptureMTLComputeCommandEncoder.EncodeEndWhile]
//   - [ICaptureMTLComputeCommandEncoder.EncodeStartDoWhile]
//   - [ICaptureMTLComputeCommandEncoder.EncodeStartElse]
//   - [ICaptureMTLComputeCommandEncoder.EncodeStartIfOffsetComparisonReferenceValue]
//   - [ICaptureMTLComputeCommandEncoder.EncodeStartWhileOffsetComparisonReferenceValue]
//   - [ICaptureMTLComputeCommandEncoder.EndEncoding]
//   - [ICaptureMTLComputeCommandEncoder.EndVirtualSubstream]
//   - [ICaptureMTLComputeCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [ICaptureMTLComputeCommandEncoder.InsertCompressedTextureReinterpretationFlush]
//   - [ICaptureMTLComputeCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTLComputeCommandEncoder.InsertSplit]
//   - [ICaptureMTLComputeCommandEncoder.Label]
//   - [ICaptureMTLComputeCommandEncoder.SetLabel]
//   - [ICaptureMTLComputeCommandEncoder.MemoryBarrierWithResourcesCount]
//   - [ICaptureMTLComputeCommandEncoder.MemoryBarrierWithScope]
//   - [ICaptureMTLComputeCommandEncoder.NewKernelDebugInfo]
//   - [ICaptureMTLComputeCommandEncoder.NextVirtualSubstream]
//   - [ICaptureMTLComputeCommandEncoder.OriginalObject]
//   - [ICaptureMTLComputeCommandEncoder.PopDebugGroup]
//   - [ICaptureMTLComputeCommandEncoder.PushDebugGroup]
//   - [ICaptureMTLComputeCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [ICaptureMTLComputeCommandEncoder.SetAccelerationStructureAtBufferIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetBufferWithOffsetAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetBufferWithOffsetAttributeStrideAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetBufferOffsetAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetBufferOffsetAttributeStrideAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetBuffersOffsetsAttributeStridesWithRange]
//   - [ICaptureMTLComputeCommandEncoder.SetBuffersOffsetsWithRange]
//   - [ICaptureMTLComputeCommandEncoder.SetBytesLengthAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetBytesLengthAttributeStrideAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetComputePipelineState]
//   - [ICaptureMTLComputeCommandEncoder.SetImageblockWidthHeight]
//   - [ICaptureMTLComputeCommandEncoder.SetIntersectionFunctionTableAtBufferIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetIntersectionFunctionTablesWithBufferRange]
//   - [ICaptureMTLComputeCommandEncoder.SetSamplerStateAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [ICaptureMTLComputeCommandEncoder.SetSamplerStatesWithRange]
//   - [ICaptureMTLComputeCommandEncoder.SetStageInRegionWithIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLComputeCommandEncoder.SetSubstream]
//   - [ICaptureMTLComputeCommandEncoder.SetTextureAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetTexturesWithRange]
//   - [ICaptureMTLComputeCommandEncoder.SetThreadgroupDistributionMode]
//   - [ICaptureMTLComputeCommandEncoder.SetThreadgroupDistributionModeWithClusterGroupIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetThreadgroupPackingDisabled]
//   - [ICaptureMTLComputeCommandEncoder.SetToolsDispatchBufferSPIAtIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLComputeCommandEncoder.SetVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLComputeCommandEncoder.SignalProgress]
//   - [ICaptureMTLComputeCommandEncoder.StreamReference]
//   - [ICaptureMTLComputeCommandEncoder.Touch]
//   - [ICaptureMTLComputeCommandEncoder.TraceContext]
//   - [ICaptureMTLComputeCommandEncoder.TraceStream]
//   - [ICaptureMTLComputeCommandEncoder.UpdateFence]
//   - [ICaptureMTLComputeCommandEncoder.UseHeap]
//   - [ICaptureMTLComputeCommandEncoder.UseHeapsCount]
//   - [ICaptureMTLComputeCommandEncoder.UseResidencySet]
//   - [ICaptureMTLComputeCommandEncoder.UseResidencySetsCount]
//   - [ICaptureMTLComputeCommandEncoder.UseResourceUsage]
//   - [ICaptureMTLComputeCommandEncoder.UseResourceGroupUsage]
//   - [ICaptureMTLComputeCommandEncoder.UseResourcesCountUsage]
//   - [ICaptureMTLComputeCommandEncoder.WaitForFence]
//   - [ICaptureMTLComputeCommandEncoder.WaitForProgress]
//   - [ICaptureMTLComputeCommandEncoder.WaitForVirtualSubstream]
//   - [ICaptureMTLComputeCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTLComputeCommandEncoder.DebugDescription]
//   - [ICaptureMTLComputeCommandEncoder.Description]
//   - [ICaptureMTLComputeCommandEncoder.Hash]
//   - [ICaptureMTLComputeCommandEncoder.Superclass]
type ICaptureMTLComputeCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)
	GetBaseObject() unsafe.Pointer
	BeginVirtualSubstream()
	Device() unsafe.Pointer
	DispatchThreadsWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64)
	DispatchType() uint64
	EnableNullBufferBinds(binds bool)
	EncodeEndDoWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32) bool
	EncodeEndIf() bool
	EncodeEndWhile() bool
	EncodeStartDoWhile()
	EncodeStartElse()
	EncodeStartIfOffsetComparisonReferenceValue(if_ objectivec.IObject, offset uint64, comparison uint64, value uint32)
	EncodeStartWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32)
	EndEncoding()
	EndVirtualSubstream()
	ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	InsertCompressedTextureReinterpretationFlush()
	InsertDebugSignpost(signpost objectivec.IObject)
	InsertSplit()
	Label() string
	SetLabel(value string)
	MemoryBarrierWithResourcesCount(resources []objectivec.IObject, count uint64)
	MemoryBarrierWithScope(scope uint64)
	NewKernelDebugInfo() objectivec.IObject
	NextVirtualSubstream() uint64
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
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
	SetSubstream(substream uint32)
	SetTextureAtIndex(texture objectivec.IObject, index uint64)
	SetTexturesWithRange(textures *objc.ID, range_ foundation.NSRange)
	SetThreadgroupDistributionMode(mode int64)
	SetThreadgroupDistributionModeWithClusterGroupIndex(index uint32)
	SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	SetThreadgroupPackingDisabled(disabled bool)
	SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64)
	SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SignalProgress(progress uint32)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFence(fence objectivec.IObject)
	UseHeap(heap objectivec.IObject)
	UseHeapsCount(heaps []objectivec.IObject, count uint64)
	UseResidencySet(set objectivec.IObject)
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)
	UseResourceUsage(resource objectivec.IObject, usage uint64)
	UseResourceGroupUsage(group objectivec.IObject, usage uint64)
	UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64)
	WaitForFence(fence objectivec.IObject)
	WaitForProgress(progress uint32)
	WaitForVirtualSubstream(substream uint64)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLComputeCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLComputeCommandEncoder) Init() CaptureMTLComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLComputeCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLComputeCommandEncoder) Autorelease() CaptureMTLComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLComputeCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLComputeCommandEncoder creates a new CaptureMTLComputeCommandEncoder instance.
func NewCaptureMTLComputeCommandEncoder() CaptureMTLComputeCommandEncoder {
	class := getCaptureMTLComputeCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLComputeCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLComputeCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLComputeCommandEncoder {
	instance := getCaptureMTLComputeCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputeCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTLComputeCommandEncoderFromID(rv)
}

func (c CaptureMTLComputeCommandEncoder) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (c CaptureMTLComputeCommandEncoder) BeginVirtualSubstream() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("beginVirtualSubstream"))
}
func (c CaptureMTLComputeCommandEncoder) DispatchThreadsWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dispatchThreadsWithIndirectBuffer:indirectBufferOffset:"), buffer, offset)
}
func (c CaptureMTLComputeCommandEncoder) EnableNullBufferBinds(binds bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("enableNullBufferBinds:"), binds)
}
func (c CaptureMTLComputeCommandEncoder) EncodeEndDoWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("encodeEndDoWhile:offset:comparison:referenceValue:"), while, offset, comparison, value)
	return rv
}
func (c CaptureMTLComputeCommandEncoder) EncodeEndIf() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("encodeEndIf"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) EncodeEndWhile() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("encodeEndWhile"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) EncodeStartDoWhile() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeStartDoWhile"))
}
func (c CaptureMTLComputeCommandEncoder) EncodeStartElse() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeStartElse"))
}
func (c CaptureMTLComputeCommandEncoder) EncodeStartIfOffsetComparisonReferenceValue(if_ objectivec.IObject, offset uint64, comparison uint64, value uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeStartIf:offset:comparison:referenceValue:"), if_, offset, comparison, value)
}
func (c CaptureMTLComputeCommandEncoder) EncodeStartWhileOffsetComparisonReferenceValue(while objectivec.IObject, offset uint64, comparison uint64, value uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeStartWhile:offset:comparison:referenceValue:"), while, offset, comparison, value)
}
func (c CaptureMTLComputeCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTLComputeCommandEncoder) EndVirtualSubstream() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endVirtualSubstream"))
}
func (c CaptureMTLComputeCommandEncoder) ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:indirectBufferOffset:"), buffer, buffer2, offset)
}
func (c CaptureMTLComputeCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTLComputeCommandEncoder) InsertCompressedTextureReinterpretationFlush() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertCompressedTextureReinterpretationFlush"))
}
func (c CaptureMTLComputeCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTLComputeCommandEncoder) InsertSplit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertSplit"))
}
func (c CaptureMTLComputeCommandEncoder) MemoryBarrierWithResourcesCount(resources []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("memoryBarrierWithResources:count:"), objc.CArray(resources), count)
}
func (c CaptureMTLComputeCommandEncoder) MemoryBarrierWithScope(scope uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("memoryBarrierWithScope:"), scope)
}
func (c CaptureMTLComputeCommandEncoder) NewKernelDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newKernelDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputeCommandEncoder) NextVirtualSubstream() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("nextVirtualSubstream"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputeCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLComputeCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLComputeCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (c CaptureMTLComputeCommandEncoder) SetAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setAccelerationStructure:atBufferIndex:"), structure, index)
}
func (c CaptureMTLComputeCommandEncoder) SetBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLComputeCommandEncoder) SetBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (c CaptureMTLComputeCommandEncoder) SetBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBufferOffset:atIndex:"), offset, index)
}
func (c CaptureMTLComputeCommandEncoder) SetBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBufferOffset:attributeStride:atIndex:"), offset, stride, index)
}
func (c CaptureMTLComputeCommandEncoder) SetBuffersOffsetsAttributeStridesWithRange(buffers *objc.ID, offsets *uint64, strides *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffers:offsets:attributeStrides:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), unsafe.Pointer(strides), range_)
}
func (c CaptureMTLComputeCommandEncoder) SetBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBuffers:offsets:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_)
}
func (c CaptureMTLComputeCommandEncoder) SetBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (c CaptureMTLComputeCommandEncoder) SetBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBytes:length:attributeStride:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), stride, index)
}
func (c CaptureMTLComputeCommandEncoder) SetComputePipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setComputePipelineState:"), state)
}
func (c CaptureMTLComputeCommandEncoder) SetImageblockWidthHeight(width uint64, height uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setImageblockWidth:height:"), width, height)
}
func (c CaptureMTLComputeCommandEncoder) SetIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLComputeCommandEncoder) SetIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setIntersectionFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (c CaptureMTLComputeCommandEncoder) SetSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSamplerState:atIndex:"), state, index)
}
func (c CaptureMTLComputeCommandEncoder) SetSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (c CaptureMTLComputeCommandEncoder) SetSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), unsafe.Pointer(states), clamps, clamps2, range_)
}
func (c CaptureMTLComputeCommandEncoder) SetSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSamplerStates:withRange:"), unsafe.Pointer(states), range_)
}
func (c CaptureMTLComputeCommandEncoder) SetStageInRegionWithIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStageInRegionWithIndirectBuffer:indirectBufferOffset:"), buffer, offset)
}
func (c CaptureMTLComputeCommandEncoder) SetSubstream(substream uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSubstream:"), substream)
}
func (c CaptureMTLComputeCommandEncoder) SetTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTexture:atIndex:"), texture, index)
}
func (c CaptureMTLComputeCommandEncoder) SetTexturesWithRange(textures *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTextures:withRange:"), unsafe.Pointer(textures), range_)
}
func (c CaptureMTLComputeCommandEncoder) SetThreadgroupDistributionMode(mode int64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setThreadgroupDistributionMode:"), mode)
}
func (c CaptureMTLComputeCommandEncoder) SetThreadgroupDistributionModeWithClusterGroupIndex(index uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setThreadgroupDistributionModeWithClusterGroupIndex:"), index)
}
func (c CaptureMTLComputeCommandEncoder) SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setThreadgroupMemoryLength:atIndex:"), length, index)
}
func (c CaptureMTLComputeCommandEncoder) SetThreadgroupPackingDisabled(disabled bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setThreadgroupPackingDisabled:"), disabled)
}
func (c CaptureMTLComputeCommandEncoder) SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:"), spi, index)
}
func (c CaptureMTLComputeCommandEncoder) SetVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLComputeCommandEncoder) SetVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (c CaptureMTLComputeCommandEncoder) SignalProgress(progress uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("signalProgress:"), progress)
}
func (c CaptureMTLComputeCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLComputeCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:"), fence)
}
func (c CaptureMTLComputeCommandEncoder) UseHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useHeap:"), heap)
}
func (c CaptureMTLComputeCommandEncoder) UseHeapsCount(heaps []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useHeaps:count:"), objc.CArray(heaps), count)
}
func (c CaptureMTLComputeCommandEncoder) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResidencySet:"), set)
}
func (c CaptureMTLComputeCommandEncoder) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTLComputeCommandEncoder) UseResourceUsage(resource objectivec.IObject, usage uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResource:usage:"), resource, usage)
}
func (c CaptureMTLComputeCommandEncoder) UseResourceGroupUsage(group objectivec.IObject, usage uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResourceGroup:usage:"), group, usage)
}
func (c CaptureMTLComputeCommandEncoder) UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResources:count:usage:"), objc.CArray(resources), count, usage)
}
func (c CaptureMTLComputeCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:"), fence)
}
func (c CaptureMTLComputeCommandEncoder) WaitForProgress(progress uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForProgress:"), progress)
}
func (c CaptureMTLComputeCommandEncoder) WaitForVirtualSubstream(substream uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForVirtualSubstream:"), substream)
}
func (c CaptureMTLComputeCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLComputeCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTLComputeCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLComputeCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLComputeCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) DispatchType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("dispatchType"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLComputeCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLComputeCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLComputeCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLComputeCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

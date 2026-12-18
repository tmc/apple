// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLBlitCommandEncoder] class.
var (
	_CaptureMTLBlitCommandEncoderClass     CaptureMTLBlitCommandEncoderClass
	_CaptureMTLBlitCommandEncoderClassOnce sync.Once
)

func getCaptureMTLBlitCommandEncoderClass() CaptureMTLBlitCommandEncoderClass {
	_CaptureMTLBlitCommandEncoderClassOnce.Do(func() {
		_CaptureMTLBlitCommandEncoderClass = CaptureMTLBlitCommandEncoderClass{class: objc.GetClass("CaptureMTLBlitCommandEncoder")}
	})
	return _CaptureMTLBlitCommandEncoderClass
}

// GetCaptureMTLBlitCommandEncoderClass returns the class object for CaptureMTLBlitCommandEncoder.
func GetCaptureMTLBlitCommandEncoderClass() CaptureMTLBlitCommandEncoderClass {
	return getCaptureMTLBlitCommandEncoderClass()
}

type CaptureMTLBlitCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLBlitCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLBlitCommandEncoderClass) Alloc() CaptureMTLBlitCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLBlitCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLBlitCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [CaptureMTLBlitCommandEncoder.GetBaseObject]
//   - [CaptureMTLBlitCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [CaptureMTLBlitCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane]
//   - [CaptureMTLBlitCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions]
//   - [CaptureMTLBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [CaptureMTLBlitCommandEncoder.CopyFromTextureToTexture]
//   - [CaptureMTLBlitCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [CaptureMTLBlitCommandEncoder.Device]
//   - [CaptureMTLBlitCommandEncoder.EndEncoding]
//   - [CaptureMTLBlitCommandEncoder.FillBufferRangePattern4]
//   - [CaptureMTLBlitCommandEncoder.FillBufferRangeValue]
//   - [CaptureMTLBlitCommandEncoder.GenerateMipmapsForTexture]
//   - [CaptureMTLBlitCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTLBlitCommandEncoder.InsertSplit]
//   - [CaptureMTLBlitCommandEncoder.InvalidateCompressedTexture]
//   - [CaptureMTLBlitCommandEncoder.InvalidateCompressedTextureSliceLevel]
//   - [CaptureMTLBlitCommandEncoder.Label]
//   - [CaptureMTLBlitCommandEncoder.SetLabel]
//   - [CaptureMTLBlitCommandEncoder.OptimizeContentsForCPUAccess]
//   - [CaptureMTLBlitCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [CaptureMTLBlitCommandEncoder.OptimizeContentsForGPUAccess]
//   - [CaptureMTLBlitCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [CaptureMTLBlitCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [CaptureMTLBlitCommandEncoder.OriginalObject]
//   - [CaptureMTLBlitCommandEncoder.PopDebugGroup]
//   - [CaptureMTLBlitCommandEncoder.PushDebugGroup]
//   - [CaptureMTLBlitCommandEncoder.ResetCommandsInBufferWithRange]
//   - [CaptureMTLBlitCommandEncoder.ResolveCountersInRangeDestinationBufferDestinationOffset]
//   - [CaptureMTLBlitCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [CaptureMTLBlitCommandEncoder.StreamReference]
//   - [CaptureMTLBlitCommandEncoder.SynchronizeResource]
//   - [CaptureMTLBlitCommandEncoder.SynchronizeTextureSliceLevel]
//   - [CaptureMTLBlitCommandEncoder.Touch]
//   - [CaptureMTLBlitCommandEncoder.TraceContext]
//   - [CaptureMTLBlitCommandEncoder.TraceStream]
//   - [CaptureMTLBlitCommandEncoder.UpdateFence]
//   - [CaptureMTLBlitCommandEncoder.WaitForFence]
//   - [CaptureMTLBlitCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTLBlitCommandEncoder.DebugDescription]
//   - [CaptureMTLBlitCommandEncoder.Description]
//   - [CaptureMTLBlitCommandEncoder.Hash]
//   - [CaptureMTLBlitCommandEncoder.Superclass]
type CaptureMTLBlitCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLBlitCommandEncoderFromID constructs a [CaptureMTLBlitCommandEncoder] from an objc.ID.
func CaptureMTLBlitCommandEncoderFromID(id objc.ID) CaptureMTLBlitCommandEncoder {
	return CaptureMTLBlitCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLBlitCommandEncoder implements ICaptureMTLBlitCommandEncoder.
var _ ICaptureMTLBlitCommandEncoder = CaptureMTLBlitCommandEncoder{}

// An interface definition for the [CaptureMTLBlitCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLBlitCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [ICaptureMTLBlitCommandEncoder.GetBaseObject]
//   - [ICaptureMTLBlitCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [ICaptureMTLBlitCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane]
//   - [ICaptureMTLBlitCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions]
//   - [ICaptureMTLBlitCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [ICaptureMTLBlitCommandEncoder.CopyFromTextureToTexture]
//   - [ICaptureMTLBlitCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [ICaptureMTLBlitCommandEncoder.Device]
//   - [ICaptureMTLBlitCommandEncoder.EndEncoding]
//   - [ICaptureMTLBlitCommandEncoder.FillBufferRangePattern4]
//   - [ICaptureMTLBlitCommandEncoder.FillBufferRangeValue]
//   - [ICaptureMTLBlitCommandEncoder.GenerateMipmapsForTexture]
//   - [ICaptureMTLBlitCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTLBlitCommandEncoder.InsertSplit]
//   - [ICaptureMTLBlitCommandEncoder.InvalidateCompressedTexture]
//   - [ICaptureMTLBlitCommandEncoder.InvalidateCompressedTextureSliceLevel]
//   - [ICaptureMTLBlitCommandEncoder.Label]
//   - [ICaptureMTLBlitCommandEncoder.SetLabel]
//   - [ICaptureMTLBlitCommandEncoder.OptimizeContentsForCPUAccess]
//   - [ICaptureMTLBlitCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [ICaptureMTLBlitCommandEncoder.OptimizeContentsForGPUAccess]
//   - [ICaptureMTLBlitCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [ICaptureMTLBlitCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [ICaptureMTLBlitCommandEncoder.OriginalObject]
//   - [ICaptureMTLBlitCommandEncoder.PopDebugGroup]
//   - [ICaptureMTLBlitCommandEncoder.PushDebugGroup]
//   - [ICaptureMTLBlitCommandEncoder.ResetCommandsInBufferWithRange]
//   - [ICaptureMTLBlitCommandEncoder.ResolveCountersInRangeDestinationBufferDestinationOffset]
//   - [ICaptureMTLBlitCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [ICaptureMTLBlitCommandEncoder.StreamReference]
//   - [ICaptureMTLBlitCommandEncoder.SynchronizeResource]
//   - [ICaptureMTLBlitCommandEncoder.SynchronizeTextureSliceLevel]
//   - [ICaptureMTLBlitCommandEncoder.Touch]
//   - [ICaptureMTLBlitCommandEncoder.TraceContext]
//   - [ICaptureMTLBlitCommandEncoder.TraceStream]
//   - [ICaptureMTLBlitCommandEncoder.UpdateFence]
//   - [ICaptureMTLBlitCommandEncoder.WaitForFence]
//   - [ICaptureMTLBlitCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTLBlitCommandEncoder.DebugDescription]
//   - [ICaptureMTLBlitCommandEncoder.Description]
//   - [ICaptureMTLBlitCommandEncoder.Hash]
//   - [ICaptureMTLBlitCommandEncoder.Superclass]
type ICaptureMTLBlitCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)
	GetBaseObject() unsafe.Pointer
	CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64)
	CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject, plane2 int64)
	CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject)
	CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64)
	CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject)
	CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64)
	Device() unsafe.Pointer
	EndEncoding()
	FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32)
	FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte)
	GenerateMipmapsForTexture(texture objectivec.IObject)
	InsertDebugSignpost(signpost objectivec.IObject)
	InsertSplit()
	InvalidateCompressedTexture(texture objectivec.IObject)
	InvalidateCompressedTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64)
	Label() string
	SetLabel(value string)
	OptimizeContentsForCPUAccess(cPUAccess objectivec.IObject)
	OptimizeContentsForCPUAccessSliceLevel(cPUAccess objectivec.IObject, slice uint64, level uint64)
	OptimizeContentsForGPUAccess(gPUAccess objectivec.IObject)
	OptimizeContentsForGPUAccessSliceLevel(gPUAccess objectivec.IObject, slice uint64, level uint64)
	OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ foundation.NSRange, buffer objectivec.IObject, offset uint64)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	StreamReference() uint64
	SynchronizeResource(resource objectivec.IObject)
	SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64)
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFence(fence objectivec.IObject)
	WaitForFence(fence objectivec.IObject)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLBlitCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLBlitCommandEncoder) Init() CaptureMTLBlitCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLBlitCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLBlitCommandEncoder) Autorelease() CaptureMTLBlitCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLBlitCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLBlitCommandEncoder creates a new CaptureMTLBlitCommandEncoder instance.
func NewCaptureMTLBlitCommandEncoder() CaptureMTLBlitCommandEncoder {
	class := getCaptureMTLBlitCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLBlitCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLBlitCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLBlitCommandEncoder {
	instance := getCaptureMTLBlitCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLBlitCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTLBlitCommandEncoderFromID(rv)
}

func (c CaptureMTLBlitCommandEncoder) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (c CaptureMTLBlitCommandEncoder) CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:"), buffer, offset, buffer2, offset2, size)
}
func (c CaptureMTLBlitCommandEncoder) CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject, plane2 int64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTensor:sourceOrigin:sourceDimensions:sourcePlane:toTensor:destinationOrigin:destinationDimensions:destinationPlane:"), tensor, origin, dimensions, plane, tensor2, origin2, dimensions2, plane2)
}
func (c CaptureMTLBlitCommandEncoder) CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTensor:sourceOrigin:sourceDimensions:toTensor:destinationOrigin:destinationDimensions:"), tensor, origin, dimensions, tensor2, origin2, dimensions2)
}
func (c CaptureMTLBlitCommandEncoder) CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:toTexture:destinationSlice:destinationLevel:sliceCount:levelCount:"), texture, slice, level, texture2, slice2, level2, count, count2)
}
func (c CaptureMTLBlitCommandEncoder) CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTexture:toTexture:"), texture, texture2)
}
func (c CaptureMTLBlitCommandEncoder) CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyIndirectCommandBuffer:sourceRange:destination:destinationIndex:"), buffer, range_, destination, index)
}
func (c CaptureMTLBlitCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTLBlitCommandEncoder) FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("fillBuffer:range:pattern4:"), buffer, range_, pattern4)
}
func (c CaptureMTLBlitCommandEncoder) FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("fillBuffer:range:value:"), buffer, range_, value)
}
func (c CaptureMTLBlitCommandEncoder) GenerateMipmapsForTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("generateMipmapsForTexture:"), texture)
}
func (c CaptureMTLBlitCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTLBlitCommandEncoder) InsertSplit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertSplit"))
}
func (c CaptureMTLBlitCommandEncoder) InvalidateCompressedTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("invalidateCompressedTexture:"), texture)
}
func (c CaptureMTLBlitCommandEncoder) InvalidateCompressedTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("invalidateCompressedTexture:slice:level:"), texture, slice, level)
}
func (c CaptureMTLBlitCommandEncoder) OptimizeContentsForCPUAccess(cPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForCPUAccess:"), cPUAccess)
}
func (c CaptureMTLBlitCommandEncoder) OptimizeContentsForCPUAccessSliceLevel(cPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForCPUAccess:slice:level:"), cPUAccess, slice, level)
}
func (c CaptureMTLBlitCommandEncoder) OptimizeContentsForGPUAccess(gPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForGPUAccess:"), gPUAccess)
}
func (c CaptureMTLBlitCommandEncoder) OptimizeContentsForGPUAccessSliceLevel(gPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForGPUAccess:slice:level:"), gPUAccess, slice, level)
}
func (c CaptureMTLBlitCommandEncoder) OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeIndirectCommandBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTLBlitCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLBlitCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLBlitCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLBlitCommandEncoder) ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("resetCommandsInBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTLBlitCommandEncoder) ResolveCountersInRangeDestinationBufferDestinationOffset(counters objectivec.IObject, range_ foundation.NSRange, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("resolveCounters:inRange:destinationBuffer:destinationOffset:"), counters, range_, buffer, offset)
}
func (c CaptureMTLBlitCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (c CaptureMTLBlitCommandEncoder) SynchronizeResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("synchronizeResource:"), resource)
}
func (c CaptureMTLBlitCommandEncoder) SynchronizeTextureSliceLevel(texture objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("synchronizeTexture:slice:level:"), texture, slice, level)
}
func (c CaptureMTLBlitCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLBlitCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:"), fence)
}
func (c CaptureMTLBlitCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:"), fence)
}
func (c CaptureMTLBlitCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLBlitCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLBlitCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTLBlitCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLBlitCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBlitCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBlitCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLBlitCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLBlitCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLBlitCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLBlitCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLBlitCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLBlitCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLBlitCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

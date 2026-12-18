// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLAccelerationStructureCommandEncoder] class.
var (
	_CaptureMTLAccelerationStructureCommandEncoderClass     CaptureMTLAccelerationStructureCommandEncoderClass
	_CaptureMTLAccelerationStructureCommandEncoderClassOnce sync.Once
)

func getCaptureMTLAccelerationStructureCommandEncoderClass() CaptureMTLAccelerationStructureCommandEncoderClass {
	_CaptureMTLAccelerationStructureCommandEncoderClassOnce.Do(func() {
		_CaptureMTLAccelerationStructureCommandEncoderClass = CaptureMTLAccelerationStructureCommandEncoderClass{class: objc.GetClass("CaptureMTLAccelerationStructureCommandEncoder")}
	})
	return _CaptureMTLAccelerationStructureCommandEncoderClass
}

// GetCaptureMTLAccelerationStructureCommandEncoderClass returns the class object for CaptureMTLAccelerationStructureCommandEncoder.
func GetCaptureMTLAccelerationStructureCommandEncoderClass() CaptureMTLAccelerationStructureCommandEncoderClass {
	return getCaptureMTLAccelerationStructureCommandEncoderClass()
}

type CaptureMTLAccelerationStructureCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLAccelerationStructureCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLAccelerationStructureCommandEncoderClass) Alloc() CaptureMTLAccelerationStructureCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructureCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLAccelerationStructureCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [CaptureMTLAccelerationStructureCommandEncoder.GetBaseObject]
//   - [CaptureMTLAccelerationStructureCommandEncoder.BuildAccelerationStructureDescriptorScratchBufferScratchBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.CopyAccelerationStructureToAccelerationStructure]
//   - [CaptureMTLAccelerationStructureCommandEncoder.CopyAndCompactAccelerationStructureToAccelerationStructure]
//   - [CaptureMTLAccelerationStructureCommandEncoder.DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffsetWithDescriptor]
//   - [CaptureMTLAccelerationStructureCommandEncoder.DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffsetWithDescriptor]
//   - [CaptureMTLAccelerationStructureCommandEncoder.Device]
//   - [CaptureMTLAccelerationStructureCommandEncoder.EndEncoding]
//   - [CaptureMTLAccelerationStructureCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTLAccelerationStructureCommandEncoder.InsertSplit]
//   - [CaptureMTLAccelerationStructureCommandEncoder.Label]
//   - [CaptureMTLAccelerationStructureCommandEncoder.SetLabel]
//   - [CaptureMTLAccelerationStructureCommandEncoder.OriginalObject]
//   - [CaptureMTLAccelerationStructureCommandEncoder.PopDebugGroup]
//   - [CaptureMTLAccelerationStructureCommandEncoder.PushDebugGroup]
//   - [CaptureMTLAccelerationStructureCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffsetOptions]
//   - [CaptureMTLAccelerationStructureCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [CaptureMTLAccelerationStructureCommandEncoder.SerializeInstanceAccelerationStructurePrimitiveAccelerationStructuresToBufferSerializedBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.SerializePrimitiveAccelerationStructureToBufferSerializedBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.StreamReference]
//   - [CaptureMTLAccelerationStructureCommandEncoder.Touch]
//   - [CaptureMTLAccelerationStructureCommandEncoder.TraceContext]
//   - [CaptureMTLAccelerationStructureCommandEncoder.TraceStream]
//   - [CaptureMTLAccelerationStructureCommandEncoder.UpdateFence]
//   - [CaptureMTLAccelerationStructureCommandEncoder.UseHeap]
//   - [CaptureMTLAccelerationStructureCommandEncoder.UseHeapsCount]
//   - [CaptureMTLAccelerationStructureCommandEncoder.UseResourceUsage]
//   - [CaptureMTLAccelerationStructureCommandEncoder.UseResourcesCountUsage]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WaitForFence]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteAccelerationStructureSerializationDataToBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteAccelerationStructureTraversalDepthToBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteCompactedAccelerationStructureSizeToBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteCompactedAccelerationStructureSizeToBufferOffsetSizeDataType]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteDeserializedAccelerationStructureSizeSerializedOffsetToBufferSizeBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteDeserializedPrimitiveAccelerationStructureSizesSerializedOffsetToBufferSizesBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteGenericBVHStructureOfAccelerationStructureInto]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteGenericBVHStructureSizesOfAccelerationStructureInto]
//   - [CaptureMTLAccelerationStructureCommandEncoder.WriteSerializedAccelerationStructureSizeToBufferSizeBufferOffset]
//   - [CaptureMTLAccelerationStructureCommandEncoder.InitWithBaseObjectCaptureCommandBufferCopyEventValue]
//   - [CaptureMTLAccelerationStructureCommandEncoder.DebugDescription]
//   - [CaptureMTLAccelerationStructureCommandEncoder.Description]
//   - [CaptureMTLAccelerationStructureCommandEncoder.Hash]
//   - [CaptureMTLAccelerationStructureCommandEncoder.Superclass]
type CaptureMTLAccelerationStructureCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLAccelerationStructureCommandEncoderFromID constructs a [CaptureMTLAccelerationStructureCommandEncoder] from an objc.ID.
func CaptureMTLAccelerationStructureCommandEncoderFromID(id objc.ID) CaptureMTLAccelerationStructureCommandEncoder {
	return CaptureMTLAccelerationStructureCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLAccelerationStructureCommandEncoder implements ICaptureMTLAccelerationStructureCommandEncoder.
var _ ICaptureMTLAccelerationStructureCommandEncoder = CaptureMTLAccelerationStructureCommandEncoder{}

// An interface definition for the [CaptureMTLAccelerationStructureCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLAccelerationStructureCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.GetBaseObject]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.BuildAccelerationStructureDescriptorScratchBufferScratchBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.CopyAccelerationStructureToAccelerationStructure]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.CopyAndCompactAccelerationStructureToAccelerationStructure]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffsetWithDescriptor]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffsetWithDescriptor]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.Device]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.EndEncoding]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.InsertSplit]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.Label]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.SetLabel]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.OriginalObject]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.PopDebugGroup]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.PushDebugGroup]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffsetOptions]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.SerializeInstanceAccelerationStructurePrimitiveAccelerationStructuresToBufferSerializedBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.SerializePrimitiveAccelerationStructureToBufferSerializedBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.StreamReference]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.Touch]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.TraceContext]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.TraceStream]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.UpdateFence]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.UseHeap]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.UseHeapsCount]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.UseResourceUsage]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.UseResourcesCountUsage]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WaitForFence]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteAccelerationStructureSerializationDataToBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteAccelerationStructureTraversalDepthToBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteCompactedAccelerationStructureSizeToBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteCompactedAccelerationStructureSizeToBufferOffsetSizeDataType]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteDeserializedAccelerationStructureSizeSerializedOffsetToBufferSizeBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteDeserializedPrimitiveAccelerationStructureSizesSerializedOffsetToBufferSizesBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteGenericBVHStructureOfAccelerationStructureInto]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteGenericBVHStructureSizesOfAccelerationStructureInto]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.WriteSerializedAccelerationStructureSizeToBufferSizeBufferOffset]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.InitWithBaseObjectCaptureCommandBufferCopyEventValue]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.DebugDescription]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.Description]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.Hash]
//   - [ICaptureMTLAccelerationStructureCommandEncoder.Superclass]
type ICaptureMTLAccelerationStructureCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)
	GetBaseObject() unsafe.Pointer
	BuildAccelerationStructureDescriptorScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, buffer objectivec.IObject, offset uint64)
	CopyAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject)
	CopyAndCompactAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject)
	DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffset(structure objectivec.IObject, structures objectivec.IObject, buffer objectivec.IObject, offset uint64)
	DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffsetWithDescriptor(structure objectivec.IObject, structures objectivec.IObject, buffer objectivec.IObject, offset uint64, descriptor objectivec.IObject)
	DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffset(structure objectivec.IObject, buffer objectivec.IObject, offset uint64)
	DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffsetWithDescriptor(structure objectivec.IObject, buffer objectivec.IObject, offset uint64, descriptor objectivec.IObject)
	Device() unsafe.Pointer
	EndEncoding()
	InsertDebugSignpost(signpost objectivec.IObject)
	InsertSplit()
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64)
	RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffsetOptions(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64, options uint64)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	SerializeInstanceAccelerationStructurePrimitiveAccelerationStructuresToBufferSerializedBufferOffset(structure objectivec.IObject, structures objectivec.IObject, buffer objectivec.IObject, offset uint64)
	SerializePrimitiveAccelerationStructureToBufferSerializedBufferOffset(structure objectivec.IObject, buffer objectivec.IObject, offset uint64)
	StreamReference() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	UpdateFence(fence objectivec.IObject)
	UseHeap(heap objectivec.IObject)
	UseHeapsCount(heaps []objectivec.IObject, count uint64)
	UseResourceUsage(resource objectivec.IObject, usage uint64)
	UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64)
	WaitForFence(fence objectivec.IObject)
	WriteAccelerationStructureSerializationDataToBufferOffset(data objectivec.IObject, buffer objectivec.IObject, offset uint64)
	WriteAccelerationStructureTraversalDepthToBufferOffset(depth objectivec.IObject, buffer objectivec.IObject, offset uint64)
	WriteCompactedAccelerationStructureSizeToBufferOffset(size objectivec.IObject, buffer objectivec.IObject, offset uint64)
	WriteCompactedAccelerationStructureSizeToBufferOffsetSizeDataType(size objectivec.IObject, buffer objectivec.IObject, offset uint64, type_ uint64)
	WriteDeserializedAccelerationStructureSizeSerializedOffsetToBufferSizeBufferOffset(size objectivec.IObject, offset uint64, buffer objectivec.IObject, offset2 uint64)
	WriteDeserializedPrimitiveAccelerationStructureSizesSerializedOffsetToBufferSizesBufferOffset(sizes objectivec.IObject, offset uint64, buffer objectivec.IObject, offset2 uint64)
	WriteGenericBVHStructureOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool
	WriteGenericBVHStructureSizesOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool
	WriteSerializedAccelerationStructureSizeToBufferSizeBufferOffset(size objectivec.IObject, buffer objectivec.IObject, offset uint64)
	InitWithBaseObjectCaptureCommandBufferCopyEventValue(object objectivec.IObject, buffer objectivec.IObject, value uint64) CaptureMTLAccelerationStructureCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLAccelerationStructureCommandEncoder) Init() CaptureMTLAccelerationStructureCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructureCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLAccelerationStructureCommandEncoder) Autorelease() CaptureMTLAccelerationStructureCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructureCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLAccelerationStructureCommandEncoder creates a new CaptureMTLAccelerationStructureCommandEncoder instance.
func NewCaptureMTLAccelerationStructureCommandEncoder() CaptureMTLAccelerationStructureCommandEncoder {
	class := getCaptureMTLAccelerationStructureCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructureCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLAccelerationStructureCommandEncoderWithBaseObjectCaptureCommandBufferCopyEventValue(object objectivec.IObject, buffer objectivec.IObject, value uint64) CaptureMTLAccelerationStructureCommandEncoder {
	instance := getCaptureMTLAccelerationStructureCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:copyEventValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLAccelerationStructureCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:copyEventValue:"), object, buffer, value)
	return CaptureMTLAccelerationStructureCommandEncoderFromID(rv)
}

func (c CaptureMTLAccelerationStructureCommandEncoder) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) BuildAccelerationStructureDescriptorScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("buildAccelerationStructure:descriptor:scratchBuffer:scratchBufferOffset:"), structure, descriptor, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) CopyAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyAccelerationStructure:toAccelerationStructure:"), structure, structure2)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) CopyAndCompactAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyAndCompactAccelerationStructure:toAccelerationStructure:"), structure, structure2)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffset(structure objectivec.IObject, structures objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializeInstanceAccelerationStructure:primitiveAccelerationStructures:fromBuffer:serializedBufferOffset:"), structure, structures, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) DeserializeInstanceAccelerationStructurePrimitiveAccelerationStructuresFromBufferSerializedBufferOffsetWithDescriptor(structure objectivec.IObject, structures objectivec.IObject, buffer objectivec.IObject, offset uint64, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializeInstanceAccelerationStructure:primitiveAccelerationStructures:fromBuffer:serializedBufferOffset:withDescriptor:"), structure, structures, buffer, offset, descriptor)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffset(structure objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializePrimitiveAccelerationStructure:fromBuffer:serializedBufferOffset:"), structure, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) DeserializePrimitiveAccelerationStructureFromBufferSerializedBufferOffsetWithDescriptor(structure objectivec.IObject, buffer objectivec.IObject, offset uint64, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializePrimitiveAccelerationStructure:fromBuffer:serializedBufferOffset:withDescriptor:"), structure, buffer, offset, descriptor)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTLAccelerationStructureCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) InsertSplit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertSplit"))
}
func (c CaptureMTLAccelerationStructureCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLAccelerationStructureCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLAccelerationStructureCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("refitAccelerationStructure:descriptor:destination:scratchBuffer:scratchBufferOffset:"), structure, descriptor, destination, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffsetOptions(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("refitAccelerationStructure:descriptor:destination:scratchBuffer:scratchBufferOffset:options:"), structure, descriptor, destination, buffer, offset, options)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) SerializeInstanceAccelerationStructurePrimitiveAccelerationStructuresToBufferSerializedBufferOffset(structure objectivec.IObject, structures objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("serializeInstanceAccelerationStructure:primitiveAccelerationStructures:toBuffer:serializedBufferOffset:"), structure, structures, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) SerializePrimitiveAccelerationStructureToBufferSerializedBufferOffset(structure objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("serializePrimitiveAccelerationStructure:toBuffer:serializedBufferOffset:"), structure, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLAccelerationStructureCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:"), fence)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) UseHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useHeap:"), heap)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) UseHeapsCount(heaps []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useHeaps:count:"), objc.CArray(heaps), count)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) UseResourceUsage(resource objectivec.IObject, usage uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResource:usage:"), resource, usage)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResources:count:usage:"), objc.CArray(resources), count, usage)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:"), fence)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteAccelerationStructureSerializationDataToBufferOffset(data objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeAccelerationStructureSerializationData:toBuffer:offset:"), data, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteAccelerationStructureTraversalDepthToBufferOffset(depth objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeAccelerationStructureTraversalDepth:toBuffer:offset:"), depth, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteCompactedAccelerationStructureSizeToBufferOffset(size objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeCompactedAccelerationStructureSize:toBuffer:offset:"), size, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteCompactedAccelerationStructureSizeToBufferOffsetSizeDataType(size objectivec.IObject, buffer objectivec.IObject, offset uint64, type_ uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeCompactedAccelerationStructureSize:toBuffer:offset:sizeDataType:"), size, buffer, offset, type_)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteDeserializedAccelerationStructureSizeSerializedOffsetToBufferSizeBufferOffset(size objectivec.IObject, offset uint64, buffer objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeDeserializedAccelerationStructureSize:serializedOffset:toBuffer:sizeBufferOffset:"), size, offset, buffer, offset2)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteDeserializedPrimitiveAccelerationStructureSizesSerializedOffsetToBufferSizesBufferOffset(sizes objectivec.IObject, offset uint64, buffer objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeDeserializedPrimitiveAccelerationStructureSizes:serializedOffset:toBuffer:sizesBufferOffset:"), sizes, offset, buffer, offset2)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteGenericBVHStructureOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("writeGenericBVHStructureOfAccelerationStructure:into:"), structure, into)
	return rv
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteGenericBVHStructureSizesOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("writeGenericBVHStructureSizesOfAccelerationStructure:into:"), structure, into)
	return rv
}
func (c CaptureMTLAccelerationStructureCommandEncoder) WriteSerializedAccelerationStructureSizeToBufferSizeBufferOffset(size objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeSerializedAccelerationStructureSize:toBuffer:sizeBufferOffset:"), size, buffer, offset)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) InitWithBaseObjectCaptureCommandBufferCopyEventValue(object objectivec.IObject, buffer objectivec.IObject, value uint64) CaptureMTLAccelerationStructureCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLAccelerationStructureCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:copyEventValue:"), object, buffer, value)
	return rv
}

func (c CaptureMTLAccelerationStructureCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLAccelerationStructureCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLAccelerationStructureCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLAccelerationStructureCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLAccelerationStructureCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLAccelerationStructureCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLAccelerationStructureCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLAccelerationStructureCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLAccelerationStructureCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLAccelerationStructureCommandEncoder) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLAccelerationStructureCommandEncoder) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}

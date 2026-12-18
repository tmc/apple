// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4ComputeCommandEncoder] class.
var (
	_CaptureMTL4ComputeCommandEncoderClass     CaptureMTL4ComputeCommandEncoderClass
	_CaptureMTL4ComputeCommandEncoderClassOnce sync.Once
)

func getCaptureMTL4ComputeCommandEncoderClass() CaptureMTL4ComputeCommandEncoderClass {
	_CaptureMTL4ComputeCommandEncoderClassOnce.Do(func() {
		_CaptureMTL4ComputeCommandEncoderClass = CaptureMTL4ComputeCommandEncoderClass{class: objc.GetClass("CaptureMTL4ComputeCommandEncoder")}
	})
	return _CaptureMTL4ComputeCommandEncoderClass
}

// GetCaptureMTL4ComputeCommandEncoderClass returns the class object for CaptureMTL4ComputeCommandEncoder.
func GetCaptureMTL4ComputeCommandEncoderClass() CaptureMTL4ComputeCommandEncoderClass {
	return getCaptureMTL4ComputeCommandEncoderClass()
}

type CaptureMTL4ComputeCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4ComputeCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4ComputeCommandEncoderClass) Alloc() CaptureMTL4ComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4ComputeCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4ComputeCommandEncoder.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions]
//   - [CaptureMTL4ComputeCommandEncoder.BarrierAfterQueueStagesBeforeStagesVisibilityOptions]
//   - [CaptureMTL4ComputeCommandEncoder.BarrierAfterStagesBeforeQueueStagesVisibilityOptions]
//   - [CaptureMTL4ComputeCommandEncoder.GetBaseObject]
//   - [CaptureMTL4ComputeCommandEncoder.BuildAccelerationStructureDescriptorScratchBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.CaptureDevice]
//   - [CaptureMTL4ComputeCommandEncoder.CommandBatchIdOffset]
//   - [CaptureMTL4ComputeCommandEncoder.CommandBatchIdRangeMinMax]
//   - [CaptureMTL4ComputeCommandEncoder.CommandBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.CopyAccelerationStructureToAccelerationStructure]
//   - [CaptureMTL4ComputeCommandEncoder.CopyAndCompactAccelerationStructureToAccelerationStructure]
//   - [CaptureMTL4ComputeCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [CaptureMTL4ComputeCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane]
//   - [CaptureMTL4ComputeCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions]
//   - [CaptureMTL4ComputeCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [CaptureMTL4ComputeCommandEncoder.CopyFromTextureToTexture]
//   - [CaptureMTL4ComputeCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [CaptureMTL4ComputeCommandEncoder.CurrentState]
//   - [CaptureMTL4ComputeCommandEncoder.DescriptorDownloader]
//   - [CaptureMTL4ComputeCommandEncoder.DeserializeInstanceAccelerationStructureReferencedAccelerationStructuresFromBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.DeserializePrimitiveAccelerationStructureFromBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.DispatchThreadsWithIndirectBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.DispatchWithDevicePipelineStateArgumentTable]
//   - [CaptureMTL4ComputeCommandEncoder.EncodeICBRangeSnapshotEncoderSrcDst]
//   - [CaptureMTL4ComputeCommandEncoder.EncodeICBSnapshotEncoderSrcDst]
//   - [CaptureMTL4ComputeCommandEncoder.EndEncoding]
//   - [CaptureMTL4ComputeCommandEncoder.EndEncodingAndRetrieveProgramAddressTable]
//   - [CaptureMTL4ComputeCommandEncoder.ExecuteCommandsInBufferIndirectBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [CaptureMTL4ComputeCommandEncoder.FillBufferRangePattern4]
//   - [CaptureMTL4ComputeCommandEncoder.FillBufferRangeValue]
//   - [CaptureMTL4ComputeCommandEncoder.FilterCounterRangeWithFirstBatchLastBatchFilterIndex]
//   - [CaptureMTL4ComputeCommandEncoder.GenerateMipmapsForTexture]
//   - [CaptureMTL4ComputeCommandEncoder.IcbSnapshotResidencySet]
//   - [CaptureMTL4ComputeCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTL4ComputeCommandEncoder.Label]
//   - [CaptureMTL4ComputeCommandEncoder.SetLabel]
//   - [CaptureMTL4ComputeCommandEncoder.OptimizeContentsForCPUAccess]
//   - [CaptureMTL4ComputeCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [CaptureMTL4ComputeCommandEncoder.OptimizeContentsForGPUAccess]
//   - [CaptureMTL4ComputeCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [CaptureMTL4ComputeCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [CaptureMTL4ComputeCommandEncoder.OriginalObject]
//   - [CaptureMTL4ComputeCommandEncoder.PopDebugGroup]
//   - [CaptureMTL4ComputeCommandEncoder.PushDebugGroup]
//   - [CaptureMTL4ComputeCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBufferOptions]
//   - [CaptureMTL4ComputeCommandEncoder.ResetCommandsInBufferWithRange]
//   - [CaptureMTL4ComputeCommandEncoder.SerializeInstanceAccelerationStructureReferencedAccelerationStructuresToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.SerializePrimitiveAccelerationStructureToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.SetArgumentTable]
//   - [CaptureMTL4ComputeCommandEncoder.SetComputePipelineState]
//   - [CaptureMTL4ComputeCommandEncoder.SetImageblockWidthHeight]
//   - [CaptureMTL4ComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [CaptureMTL4ComputeCommandEncoder.SetToolsDispatchBufferSPIAtIndex]
//   - [CaptureMTL4ComputeCommandEncoder.Stages]
//   - [CaptureMTL4ComputeCommandEncoder.StreamReference]
//   - [CaptureMTL4ComputeCommandEncoder.TakeICBSnapshotRangeBufferTraceEncoder]
//   - [CaptureMTL4ComputeCommandEncoder.TakeICBSnapshotTraceEncoder]
//   - [CaptureMTL4ComputeCommandEncoder.Touch]
//   - [CaptureMTL4ComputeCommandEncoder.TraceContext]
//   - [CaptureMTL4ComputeCommandEncoder.TraceStream]
//   - [CaptureMTL4ComputeCommandEncoder.UpdateFenceAfterEncoderStages]
//   - [CaptureMTL4ComputeCommandEncoder.WaitForFenceBeforeEncoderStages]
//   - [CaptureMTL4ComputeCommandEncoder.WriteAccelerationStructureSerializationDataToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.WriteAccelerationStructureTraversalDepthToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.WriteCompactedAccelerationStructureSizeToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.WriteDeserializedAccelerationStructureSizeToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.WriteGenericBVHStructureOfAccelerationStructureInto]
//   - [CaptureMTL4ComputeCommandEncoder.WriteGenericBVHStructureSizesOfAccelerationStructureInto]
//   - [CaptureMTL4ComputeCommandEncoder.WriteGenericBVHStructureSizesOfAccelerationStructureToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.WriteSerializedAccelerationStructureSizeToBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTL4ComputeCommandEncoder.DebugDescription]
//   - [CaptureMTL4ComputeCommandEncoder.Description]
//   - [CaptureMTL4ComputeCommandEncoder.Hash]
//   - [CaptureMTL4ComputeCommandEncoder.Superclass]
type CaptureMTL4ComputeCommandEncoder struct {
	objectivec.Object
}

// CaptureMTL4ComputeCommandEncoderFromID constructs a [CaptureMTL4ComputeCommandEncoder] from an objc.ID.
func CaptureMTL4ComputeCommandEncoderFromID(id objc.ID) CaptureMTL4ComputeCommandEncoder {
	return CaptureMTL4ComputeCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4ComputeCommandEncoder implements ICaptureMTL4ComputeCommandEncoder.
var _ ICaptureMTL4ComputeCommandEncoder = CaptureMTL4ComputeCommandEncoder{}

// An interface definition for the [CaptureMTL4ComputeCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTL4ComputeCommandEncoder.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions]
//   - [ICaptureMTL4ComputeCommandEncoder.BarrierAfterQueueStagesBeforeStagesVisibilityOptions]
//   - [ICaptureMTL4ComputeCommandEncoder.BarrierAfterStagesBeforeQueueStagesVisibilityOptions]
//   - [ICaptureMTL4ComputeCommandEncoder.GetBaseObject]
//   - [ICaptureMTL4ComputeCommandEncoder.BuildAccelerationStructureDescriptorScratchBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.CaptureDevice]
//   - [ICaptureMTL4ComputeCommandEncoder.CommandBatchIdOffset]
//   - [ICaptureMTL4ComputeCommandEncoder.CommandBatchIdRangeMinMax]
//   - [ICaptureMTL4ComputeCommandEncoder.CommandBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyAccelerationStructureToAccelerationStructure]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyAndCompactAccelerationStructureToAccelerationStructure]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyFromBufferSourceOffsetToBufferDestinationOffsetSize]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyFromTextureToTexture]
//   - [ICaptureMTL4ComputeCommandEncoder.CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex]
//   - [ICaptureMTL4ComputeCommandEncoder.CurrentState]
//   - [ICaptureMTL4ComputeCommandEncoder.DescriptorDownloader]
//   - [ICaptureMTL4ComputeCommandEncoder.DeserializeInstanceAccelerationStructureReferencedAccelerationStructuresFromBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.DeserializePrimitiveAccelerationStructureFromBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.DispatchThreadsWithIndirectBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.DispatchWithDevicePipelineStateArgumentTable]
//   - [ICaptureMTL4ComputeCommandEncoder.EncodeICBRangeSnapshotEncoderSrcDst]
//   - [ICaptureMTL4ComputeCommandEncoder.EncodeICBSnapshotEncoderSrcDst]
//   - [ICaptureMTL4ComputeCommandEncoder.EndEncoding]
//   - [ICaptureMTL4ComputeCommandEncoder.EndEncodingAndRetrieveProgramAddressTable]
//   - [ICaptureMTL4ComputeCommandEncoder.ExecuteCommandsInBufferIndirectBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [ICaptureMTL4ComputeCommandEncoder.FillBufferRangePattern4]
//   - [ICaptureMTL4ComputeCommandEncoder.FillBufferRangeValue]
//   - [ICaptureMTL4ComputeCommandEncoder.FilterCounterRangeWithFirstBatchLastBatchFilterIndex]
//   - [ICaptureMTL4ComputeCommandEncoder.GenerateMipmapsForTexture]
//   - [ICaptureMTL4ComputeCommandEncoder.IcbSnapshotResidencySet]
//   - [ICaptureMTL4ComputeCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTL4ComputeCommandEncoder.Label]
//   - [ICaptureMTL4ComputeCommandEncoder.SetLabel]
//   - [ICaptureMTL4ComputeCommandEncoder.OptimizeContentsForCPUAccess]
//   - [ICaptureMTL4ComputeCommandEncoder.OptimizeContentsForCPUAccessSliceLevel]
//   - [ICaptureMTL4ComputeCommandEncoder.OptimizeContentsForGPUAccess]
//   - [ICaptureMTL4ComputeCommandEncoder.OptimizeContentsForGPUAccessSliceLevel]
//   - [ICaptureMTL4ComputeCommandEncoder.OptimizeIndirectCommandBufferWithRange]
//   - [ICaptureMTL4ComputeCommandEncoder.OriginalObject]
//   - [ICaptureMTL4ComputeCommandEncoder.PopDebugGroup]
//   - [ICaptureMTL4ComputeCommandEncoder.PushDebugGroup]
//   - [ICaptureMTL4ComputeCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.RefitAccelerationStructureDescriptorDestinationScratchBufferOptions]
//   - [ICaptureMTL4ComputeCommandEncoder.ResetCommandsInBufferWithRange]
//   - [ICaptureMTL4ComputeCommandEncoder.SerializeInstanceAccelerationStructureReferencedAccelerationStructuresToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.SerializePrimitiveAccelerationStructureToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.SetArgumentTable]
//   - [ICaptureMTL4ComputeCommandEncoder.SetComputePipelineState]
//   - [ICaptureMTL4ComputeCommandEncoder.SetImageblockWidthHeight]
//   - [ICaptureMTL4ComputeCommandEncoder.SetThreadgroupMemoryLengthAtIndex]
//   - [ICaptureMTL4ComputeCommandEncoder.SetToolsDispatchBufferSPIAtIndex]
//   - [ICaptureMTL4ComputeCommandEncoder.Stages]
//   - [ICaptureMTL4ComputeCommandEncoder.StreamReference]
//   - [ICaptureMTL4ComputeCommandEncoder.TakeICBSnapshotRangeBufferTraceEncoder]
//   - [ICaptureMTL4ComputeCommandEncoder.TakeICBSnapshotTraceEncoder]
//   - [ICaptureMTL4ComputeCommandEncoder.Touch]
//   - [ICaptureMTL4ComputeCommandEncoder.TraceContext]
//   - [ICaptureMTL4ComputeCommandEncoder.TraceStream]
//   - [ICaptureMTL4ComputeCommandEncoder.UpdateFenceAfterEncoderStages]
//   - [ICaptureMTL4ComputeCommandEncoder.WaitForFenceBeforeEncoderStages]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteAccelerationStructureSerializationDataToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteAccelerationStructureTraversalDepthToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteCompactedAccelerationStructureSizeToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteDeserializedAccelerationStructureSizeToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteGenericBVHStructureOfAccelerationStructureInto]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteGenericBVHStructureSizesOfAccelerationStructureInto]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteGenericBVHStructureSizesOfAccelerationStructureToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.WriteSerializedAccelerationStructureSizeToBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTL4ComputeCommandEncoder.DebugDescription]
//   - [ICaptureMTL4ComputeCommandEncoder.Description]
//   - [ICaptureMTL4ComputeCommandEncoder.Hash]
//   - [ICaptureMTL4ComputeCommandEncoder.Superclass]
type ICaptureMTL4ComputeCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	BarrierAfterQueueStagesBeforeStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	BarrierAfterStagesBeforeQueueStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	GetBaseObject() unsafe.Pointer
	BuildAccelerationStructureDescriptorScratchBuffer(structure objectivec.IObject, descriptor objectivec.IObject, buffer metal.MTL4BufferRange)
	CaptureDevice() ICaptureMTLDevice
	CommandBatchIdOffset() uint32
	CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool
	CommandBuffer() unsafe.Pointer
	CopyAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject)
	CopyAndCompactAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject)
	CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64)
	CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject, plane2 int64)
	CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject)
	CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64)
	CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject)
	CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64)
	CurrentState(state AprPoolTRef) GTSMMTLCommandEncoder
	DescriptorDownloader() GTAccelerationStructureDescriptorDownloaderMTL4Ref
	DeserializeInstanceAccelerationStructureReferencedAccelerationStructuresFromBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange)
	DeserializePrimitiveAccelerationStructureFromBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange)
	DispatchThreadsWithIndirectBuffer(buffer uint64)
	DispatchWithDevicePipelineStateArgumentTable(state objectivec.IObject, table objectivec.IObject)
	EncodeICBRangeSnapshotEncoderSrcDst(snapshot objectivec.IObject, encoder objectivec.IObject, src uint64, dst objectivec.IObject)
	EncodeICBSnapshotEncoderSrcDst(iCBSnapshot objectivec.IObject, encoder objectivec.IObject, src objectivec.IObject, dst objectivec.IObject)
	EndEncoding()
	EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject
	ExecuteCommandsInBufferIndirectBuffer(buffer objectivec.IObject, buffer2 uint64)
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32)
	FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte)
	FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32)
	GenerateMipmapsForTexture(texture objectivec.IObject)
	IcbSnapshotResidencySet() objectivec.IObject
	InsertDebugSignpost(signpost objectivec.IObject)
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
	RefitAccelerationStructureDescriptorDestinationScratchBuffer(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer metal.MTL4BufferRange)
	RefitAccelerationStructureDescriptorDestinationScratchBufferOptions(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer metal.MTL4BufferRange, options uint64)
	ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	SerializeInstanceAccelerationStructureReferencedAccelerationStructuresToBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange)
	SerializePrimitiveAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange)
	SetArgumentTable(table objectivec.IObject)
	SetComputePipelineState(state objectivec.IObject)
	SetImageblockWidthHeight(width uint64, height uint64)
	SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64)
	Stages() uint64
	StreamReference() uint64
	TakeICBSnapshotRangeBufferTraceEncoder(iCBSnapshot objectivec.IObject, buffer uint64, encoder *GTTraceEncoder) objectivec.IObject
	TakeICBSnapshotTraceEncoder(iCBSnapshot objectivec.IObject, encoder *GTTraceEncoder) objectivec.IObject
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFenceAfterEncoderStages(fence objectivec.IObject, stages uint64)
	WaitForFenceBeforeEncoderStages(fence objectivec.IObject, stages uint64)
	WriteAccelerationStructureSerializationDataToBuffer(data objectivec.IObject, buffer metal.MTL4BufferRange)
	WriteAccelerationStructureTraversalDepthToBuffer(depth objectivec.IObject, buffer metal.MTL4BufferRange)
	WriteCompactedAccelerationStructureSizeToBuffer(size objectivec.IObject, buffer metal.MTL4BufferRange)
	WriteDeserializedAccelerationStructureSizeToBuffer(size metal.MTL4BufferRange, buffer metal.MTL4BufferRange)
	WriteGenericBVHStructureOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool
	WriteGenericBVHStructureSizesOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool
	WriteGenericBVHStructureSizesOfAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange)
	WriteSerializedAccelerationStructureSizeToBuffer(size objectivec.IObject, buffer metal.MTL4BufferRange)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4ComputeCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4ComputeCommandEncoder) Init() CaptureMTL4ComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4ComputeCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4ComputeCommandEncoder) Autorelease() CaptureMTL4ComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4ComputeCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4ComputeCommandEncoder creates a new CaptureMTL4ComputeCommandEncoder instance.
func NewCaptureMTL4ComputeCommandEncoder() CaptureMTL4ComputeCommandEncoder {
	class := getCaptureMTL4ComputeCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTL4ComputeCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4ComputeCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4ComputeCommandEncoder {
	instance := getCaptureMTL4ComputeCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4ComputeCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTL4ComputeCommandEncoderFromID(rv)
}

func (c CaptureMTL4ComputeCommandEncoder) BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterEncoderStages:beforeEncoderStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4ComputeCommandEncoder) BarrierAfterQueueStagesBeforeStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4ComputeCommandEncoder) BarrierAfterStagesBeforeQueueStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterStages:beforeQueueStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4ComputeCommandEncoder) BuildAccelerationStructureDescriptorScratchBuffer(structure objectivec.IObject, descriptor objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("buildAccelerationStructure:descriptor:scratchBuffer:"), structure, descriptor, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) CommandBatchIdOffset() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("commandBatchIdOffset"))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("commandBatchIdRangeMin:max:"), unsafe.Pointer(min), unsafe.Pointer(max))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) CopyAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyAccelerationStructure:toAccelerationStructure:"), structure, structure2)
}
func (c CaptureMTL4ComputeCommandEncoder) CopyAndCompactAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyAndCompactAccelerationStructure:toAccelerationStructure:"), structure, structure2)
}
func (c CaptureMTL4ComputeCommandEncoder) CopyFromBufferSourceOffsetToBufferDestinationOffsetSize(buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, size uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:"), buffer, offset, buffer2, offset2, size)
}
func (c CaptureMTL4ComputeCommandEncoder) CopyFromTensorSourceOriginSourceDimensionsSourcePlaneToTensorDestinationOriginDestinationDimensionsDestinationPlane(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, plane int64, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject, plane2 int64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTensor:sourceOrigin:sourceDimensions:sourcePlane:toTensor:destinationOrigin:destinationDimensions:destinationPlane:"), tensor, origin, dimensions, plane, tensor2, origin2, dimensions2, plane2)
}
func (c CaptureMTL4ComputeCommandEncoder) CopyFromTensorSourceOriginSourceDimensionsToTensorDestinationOriginDestinationDimensions(tensor objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject, tensor2 objectivec.IObject, origin2 objectivec.IObject, dimensions2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTensor:sourceOrigin:sourceDimensions:toTensor:destinationOrigin:destinationDimensions:"), tensor, origin, dimensions, tensor2, origin2, dimensions2)
}
func (c CaptureMTL4ComputeCommandEncoder) CopyFromTextureSourceSliceSourceLevelToTextureDestinationSliceDestinationLevelSliceCountLevelCount(texture objectivec.IObject, slice uint64, level uint64, texture2 objectivec.IObject, slice2 uint64, level2 uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTexture:sourceSlice:sourceLevel:toTexture:destinationSlice:destinationLevel:sliceCount:levelCount:"), texture, slice, level, texture2, slice2, level2, count, count2)
}
func (c CaptureMTL4ComputeCommandEncoder) CopyFromTextureToTexture(texture objectivec.IObject, texture2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyFromTexture:toTexture:"), texture, texture2)
}
func (c CaptureMTL4ComputeCommandEncoder) CopyIndirectCommandBufferSourceRangeDestinationDestinationIndex(buffer objectivec.IObject, range_ foundation.NSRange, destination objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyIndirectCommandBuffer:sourceRange:destination:destinationIndex:"), buffer, range_, destination, index)
}
func (c CaptureMTL4ComputeCommandEncoder) CurrentState(state AprPoolTRef) GTSMMTLCommandEncoder {
	rv := objc.SendIfResponds[GTSMMTLCommandEncoder](c.ID, objc.Sel("currentState:"), state)
	return GTSMMTLCommandEncoder(rv)
}
func (c CaptureMTL4ComputeCommandEncoder) DescriptorDownloader() GTAccelerationStructureDescriptorDownloaderMTL4Ref {
	rv := objc.SendIfResponds[GTAccelerationStructureDescriptorDownloaderMTL4Ref](c.ID, objc.Sel("descriptorDownloader"))
	return GTAccelerationStructureDescriptorDownloaderMTL4Ref(rv)
}
func (c CaptureMTL4ComputeCommandEncoder) DeserializeInstanceAccelerationStructureReferencedAccelerationStructuresFromBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializeInstanceAccelerationStructure:referencedAccelerationStructures:fromBuffer:"), structure, structures, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) DeserializePrimitiveAccelerationStructureFromBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializePrimitiveAccelerationStructure:fromBuffer:"), structure, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) DispatchThreadsWithIndirectBuffer(buffer uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dispatchThreadsWithIndirectBuffer:"), buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) DispatchWithDevicePipelineStateArgumentTable(state objectivec.IObject, table objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dispatchWithDevicePipelineState:argumentTable:"), state, table)
}
func (c CaptureMTL4ComputeCommandEncoder) EncodeICBRangeSnapshotEncoderSrcDst(snapshot objectivec.IObject, encoder objectivec.IObject, src uint64, dst objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeICBRangeSnapshot:encoder:src:dst:"), snapshot, encoder, src, dst)
}
func (c CaptureMTL4ComputeCommandEncoder) EncodeICBSnapshotEncoderSrcDst(iCBSnapshot objectivec.IObject, encoder objectivec.IObject, src objectivec.IObject, dst objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeICBSnapshot:encoder:src:dst:"), iCBSnapshot, encoder, src, dst)
}
func (c CaptureMTL4ComputeCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTL4ComputeCommandEncoder) EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("endEncodingAndRetrieveProgramAddressTable"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4ComputeCommandEncoder) ExecuteCommandsInBufferIndirectBuffer(buffer objectivec.IObject, buffer2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:"), buffer, buffer2)
}
func (c CaptureMTL4ComputeCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTL4ComputeCommandEncoder) FillBufferRangePattern4(buffer objectivec.IObject, range_ foundation.NSRange, pattern4 uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("fillBuffer:range:pattern4:"), buffer, range_, pattern4)
}
func (c CaptureMTL4ComputeCommandEncoder) FillBufferRangeValue(buffer objectivec.IObject, range_ foundation.NSRange, value byte) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("fillBuffer:range:value:"), buffer, range_, value)
}
func (c CaptureMTL4ComputeCommandEncoder) FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("filterCounterRangeWithFirstBatch:lastBatch:filterIndex:"), batch, batch2, index)
}
func (c CaptureMTL4ComputeCommandEncoder) GenerateMipmapsForTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("generateMipmapsForTexture:"), texture)
}
func (c CaptureMTL4ComputeCommandEncoder) IcbSnapshotResidencySet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("icbSnapshotResidencySet"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4ComputeCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTL4ComputeCommandEncoder) OptimizeContentsForCPUAccess(cPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForCPUAccess:"), cPUAccess)
}
func (c CaptureMTL4ComputeCommandEncoder) OptimizeContentsForCPUAccessSliceLevel(cPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForCPUAccess:slice:level:"), cPUAccess, slice, level)
}
func (c CaptureMTL4ComputeCommandEncoder) OptimizeContentsForGPUAccess(gPUAccess objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForGPUAccess:"), gPUAccess)
}
func (c CaptureMTL4ComputeCommandEncoder) OptimizeContentsForGPUAccessSliceLevel(gPUAccess objectivec.IObject, slice uint64, level uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeContentsForGPUAccess:slice:level:"), gPUAccess, slice, level)
}
func (c CaptureMTL4ComputeCommandEncoder) OptimizeIndirectCommandBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("optimizeIndirectCommandBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTL4ComputeCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4ComputeCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTL4ComputeCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTL4ComputeCommandEncoder) RefitAccelerationStructureDescriptorDestinationScratchBuffer(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("refitAccelerationStructure:descriptor:destination:scratchBuffer:"), structure, descriptor, destination, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) RefitAccelerationStructureDescriptorDestinationScratchBufferOptions(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer metal.MTL4BufferRange, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("refitAccelerationStructure:descriptor:destination:scratchBuffer:options:"), structure, descriptor, destination, buffer, options)
}
func (c CaptureMTL4ComputeCommandEncoder) ResetCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("resetCommandsInBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTL4ComputeCommandEncoder) SerializeInstanceAccelerationStructureReferencedAccelerationStructuresToBuffer(structure objectivec.IObject, structures objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("serializeInstanceAccelerationStructure:referencedAccelerationStructures:toBuffer:"), structure, structures, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) SerializePrimitiveAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("serializePrimitiveAccelerationStructure:toBuffer:"), structure, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) SetArgumentTable(table objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setArgumentTable:"), table)
}
func (c CaptureMTL4ComputeCommandEncoder) SetComputePipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setComputePipelineState:"), state)
}
func (c CaptureMTL4ComputeCommandEncoder) SetImageblockWidthHeight(width uint64, height uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setImageblockWidth:height:"), width, height)
}
func (c CaptureMTL4ComputeCommandEncoder) SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setThreadgroupMemoryLength:atIndex:"), length, index)
}
func (c CaptureMTL4ComputeCommandEncoder) SetToolsDispatchBufferSPIAtIndex(spi uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:"), spi, index)
}
func (c CaptureMTL4ComputeCommandEncoder) Stages() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("stages"))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) TakeICBSnapshotRangeBufferTraceEncoder(iCBSnapshot objectivec.IObject, buffer uint64, encoder *GTTraceEncoder) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("takeICBSnapshot:rangeBuffer:traceEncoder:"), iCBSnapshot, buffer, unsafe.Pointer(encoder))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4ComputeCommandEncoder) TakeICBSnapshotTraceEncoder(iCBSnapshot objectivec.IObject, encoder *GTTraceEncoder) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("takeICBSnapshot:traceEncoder:"), iCBSnapshot, unsafe.Pointer(encoder))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4ComputeCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4ComputeCommandEncoder) UpdateFenceAfterEncoderStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:afterEncoderStages:"), fence, stages)
}
func (c CaptureMTL4ComputeCommandEncoder) WaitForFenceBeforeEncoderStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:beforeEncoderStages:"), fence, stages)
}
func (c CaptureMTL4ComputeCommandEncoder) WriteAccelerationStructureSerializationDataToBuffer(data objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeAccelerationStructureSerializationData:toBuffer:"), data, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) WriteAccelerationStructureTraversalDepthToBuffer(depth objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeAccelerationStructureTraversalDepth:toBuffer:"), depth, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) WriteCompactedAccelerationStructureSizeToBuffer(size objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeCompactedAccelerationStructureSize:toBuffer:"), size, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) WriteDeserializedAccelerationStructureSizeToBuffer(size metal.MTL4BufferRange, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeDeserializedAccelerationStructureSize:toBuffer:"), size, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) WriteGenericBVHStructureOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("writeGenericBVHStructureOfAccelerationStructure:into:"), structure, into)
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) WriteGenericBVHStructureSizesOfAccelerationStructureInto(structure objectivec.IObject, into objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("writeGenericBVHStructureSizesOfAccelerationStructure:into:"), structure, into)
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) WriteGenericBVHStructureSizesOfAccelerationStructureToBuffer(structure objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeGenericBVHStructureSizesOfAccelerationStructure:toBuffer:"), structure, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) WriteSerializedAccelerationStructureSizeToBuffer(size objectivec.IObject, buffer metal.MTL4BufferRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeSerializedAccelerationStructureSize:toBuffer:"), size, buffer)
}
func (c CaptureMTL4ComputeCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4ComputeCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4ComputeCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTL4ComputeCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) CaptureDevice() ICaptureMTLDevice {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureDevice"))
	return CaptureMTLDeviceFromID(objc.ID(rv))
}
func (c CaptureMTL4ComputeCommandEncoder) CommandBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("commandBuffer"))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4ComputeCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4ComputeCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4ComputeCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTL4ComputeCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4ComputeCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4ComputeCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

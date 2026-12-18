// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4RenderCommandEncoder] class.
var (
	_CaptureMTL4RenderCommandEncoderClass     CaptureMTL4RenderCommandEncoderClass
	_CaptureMTL4RenderCommandEncoderClassOnce sync.Once
)

func getCaptureMTL4RenderCommandEncoderClass() CaptureMTL4RenderCommandEncoderClass {
	_CaptureMTL4RenderCommandEncoderClassOnce.Do(func() {
		_CaptureMTL4RenderCommandEncoderClass = CaptureMTL4RenderCommandEncoderClass{class: objc.GetClass("CaptureMTL4RenderCommandEncoder")}
	})
	return _CaptureMTL4RenderCommandEncoderClass
}

// GetCaptureMTL4RenderCommandEncoderClass returns the class object for CaptureMTL4RenderCommandEncoder.
func GetCaptureMTL4RenderCommandEncoderClass() CaptureMTL4RenderCommandEncoderClass {
	return getCaptureMTL4RenderCommandEncoderClass()
}

type CaptureMTL4RenderCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4RenderCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4RenderCommandEncoderClass) Alloc() CaptureMTL4RenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4RenderCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4RenderCommandEncoder.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions]
//   - [CaptureMTL4RenderCommandEncoder.BarrierAfterQueueStagesBeforeStagesVisibilityOptions]
//   - [CaptureMTL4RenderCommandEncoder.BarrierAfterStagesBeforeQueueStagesVisibilityOptions]
//   - [CaptureMTL4RenderCommandEncoder.GetBaseObject]
//   - [CaptureMTL4RenderCommandEncoder.CommandBatchIdOffset]
//   - [CaptureMTL4RenderCommandEncoder.CommandBatchIdRangeMinMax]
//   - [CaptureMTL4RenderCommandEncoder.CommandBuffer]
//   - [CaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLength]
//   - [CaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCount]
//   - [CaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCountBaseVertexBaseInstance]
//   - [CaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferLengthIndirectBuffer]
//   - [CaptureMTL4RenderCommandEncoder.DrawPrimitivesIndirectBuffer]
//   - [CaptureMTL4RenderCommandEncoder.DrawPrimitivesVertexStartVertexCount]
//   - [CaptureMTL4RenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCount]
//   - [CaptureMTL4RenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [CaptureMTL4RenderCommandEncoder.EncodeICBRangeSnapshotEncoderSrcDst]
//   - [CaptureMTL4RenderCommandEncoder.EncodeICBSnapshotEncoderSrcDst]
//   - [CaptureMTL4RenderCommandEncoder.EndEncoding]
//   - [CaptureMTL4RenderCommandEncoder.EndEncodingAndRetrieveProgramAddressTable]
//   - [CaptureMTL4RenderCommandEncoder.ExecuteCommandsInBufferIndirectBuffer]
//   - [CaptureMTL4RenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [CaptureMTL4RenderCommandEncoder.FilterCounterRangeWithFirstBatchLastBatchFilterIndex]
//   - [CaptureMTL4RenderCommandEncoder.IcbSnapshotResidencySet]
//   - [CaptureMTL4RenderCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTL4RenderCommandEncoder.Label]
//   - [CaptureMTL4RenderCommandEncoder.SetLabel]
//   - [CaptureMTL4RenderCommandEncoder.OriginalObject]
//   - [CaptureMTL4RenderCommandEncoder.PopDebugGroup]
//   - [CaptureMTL4RenderCommandEncoder.PushDebugGroup]
//   - [CaptureMTL4RenderCommandEncoder.RestoreAfterIcbSnapshot]
//   - [CaptureMTL4RenderCommandEncoder.SetArgumentTableAtStages]
//   - [CaptureMTL4RenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [CaptureMTL4RenderCommandEncoder.SetColorAttachmentMap]
//   - [CaptureMTL4RenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [CaptureMTL4RenderCommandEncoder.SetCullMode]
//   - [CaptureMTL4RenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [CaptureMTL4RenderCommandEncoder.SetDepthClipMode]
//   - [CaptureMTL4RenderCommandEncoder.SetDepthStencilState]
//   - [CaptureMTL4RenderCommandEncoder.SetDepthStoreAction]
//   - [CaptureMTL4RenderCommandEncoder.SetDepthTestMinBoundMaxBound]
//   - [CaptureMTL4RenderCommandEncoder.SetFrontFacingWinding]
//   - [CaptureMTL4RenderCommandEncoder.SetLineWidth]
//   - [CaptureMTL4RenderCommandEncoder.SetObjectThreadgroupMemoryLengthAtIndex]
//   - [CaptureMTL4RenderCommandEncoder.SetRenderPipelineState]
//   - [CaptureMTL4RenderCommandEncoder.SetScissorRectsCount]
//   - [CaptureMTL4RenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [CaptureMTL4RenderCommandEncoder.SetStencilReferenceValue]
//   - [CaptureMTL4RenderCommandEncoder.SetStencilStoreAction]
//   - [CaptureMTL4RenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [CaptureMTL4RenderCommandEncoder.SetToolsDispatchBufferSPIAtIndexStages]
//   - [CaptureMTL4RenderCommandEncoder.SetTriangleFillMode]
//   - [CaptureMTL4RenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [CaptureMTL4RenderCommandEncoder.SetViewportsCount]
//   - [CaptureMTL4RenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [CaptureMTL4RenderCommandEncoder.StreamReference]
//   - [CaptureMTL4RenderCommandEncoder.TakeICBSnapshotRangeBufferTraceEncoder]
//   - [CaptureMTL4RenderCommandEncoder.TakeICBSnapshotTraceEncoder]
//   - [CaptureMTL4RenderCommandEncoder.TileHeight]
//   - [CaptureMTL4RenderCommandEncoder.TileWidth]
//   - [CaptureMTL4RenderCommandEncoder.Touch]
//   - [CaptureMTL4RenderCommandEncoder.TraceContext]
//   - [CaptureMTL4RenderCommandEncoder.TraceStream]
//   - [CaptureMTL4RenderCommandEncoder.UpdateFenceAfterEncoderStages]
//   - [CaptureMTL4RenderCommandEncoder.WaitForFenceBeforeEncoderStages]
//   - [CaptureMTL4RenderCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTL4RenderCommandEncoder.DebugDescription]
//   - [CaptureMTL4RenderCommandEncoder.Description]
//   - [CaptureMTL4RenderCommandEncoder.Hash]
//   - [CaptureMTL4RenderCommandEncoder.Superclass]
type CaptureMTL4RenderCommandEncoder struct {
	objectivec.Object
}

// CaptureMTL4RenderCommandEncoderFromID constructs a [CaptureMTL4RenderCommandEncoder] from an objc.ID.
func CaptureMTL4RenderCommandEncoderFromID(id objc.ID) CaptureMTL4RenderCommandEncoder {
	return CaptureMTL4RenderCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4RenderCommandEncoder implements ICaptureMTL4RenderCommandEncoder.
var _ ICaptureMTL4RenderCommandEncoder = CaptureMTL4RenderCommandEncoder{}

// An interface definition for the [CaptureMTL4RenderCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTL4RenderCommandEncoder.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions]
//   - [ICaptureMTL4RenderCommandEncoder.BarrierAfterQueueStagesBeforeStagesVisibilityOptions]
//   - [ICaptureMTL4RenderCommandEncoder.BarrierAfterStagesBeforeQueueStagesVisibilityOptions]
//   - [ICaptureMTL4RenderCommandEncoder.GetBaseObject]
//   - [ICaptureMTL4RenderCommandEncoder.CommandBatchIdOffset]
//   - [ICaptureMTL4RenderCommandEncoder.CommandBatchIdRangeMinMax]
//   - [ICaptureMTL4RenderCommandEncoder.CommandBuffer]
//   - [ICaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLength]
//   - [ICaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCount]
//   - [ICaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCountBaseVertexBaseInstance]
//   - [ICaptureMTL4RenderCommandEncoder.DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferLengthIndirectBuffer]
//   - [ICaptureMTL4RenderCommandEncoder.DrawPrimitivesIndirectBuffer]
//   - [ICaptureMTL4RenderCommandEncoder.DrawPrimitivesVertexStartVertexCount]
//   - [ICaptureMTL4RenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCount]
//   - [ICaptureMTL4RenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [ICaptureMTL4RenderCommandEncoder.EncodeICBRangeSnapshotEncoderSrcDst]
//   - [ICaptureMTL4RenderCommandEncoder.EncodeICBSnapshotEncoderSrcDst]
//   - [ICaptureMTL4RenderCommandEncoder.EndEncoding]
//   - [ICaptureMTL4RenderCommandEncoder.EndEncodingAndRetrieveProgramAddressTable]
//   - [ICaptureMTL4RenderCommandEncoder.ExecuteCommandsInBufferIndirectBuffer]
//   - [ICaptureMTL4RenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [ICaptureMTL4RenderCommandEncoder.FilterCounterRangeWithFirstBatchLastBatchFilterIndex]
//   - [ICaptureMTL4RenderCommandEncoder.IcbSnapshotResidencySet]
//   - [ICaptureMTL4RenderCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTL4RenderCommandEncoder.Label]
//   - [ICaptureMTL4RenderCommandEncoder.SetLabel]
//   - [ICaptureMTL4RenderCommandEncoder.OriginalObject]
//   - [ICaptureMTL4RenderCommandEncoder.PopDebugGroup]
//   - [ICaptureMTL4RenderCommandEncoder.PushDebugGroup]
//   - [ICaptureMTL4RenderCommandEncoder.RestoreAfterIcbSnapshot]
//   - [ICaptureMTL4RenderCommandEncoder.SetArgumentTableAtStages]
//   - [ICaptureMTL4RenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [ICaptureMTL4RenderCommandEncoder.SetColorAttachmentMap]
//   - [ICaptureMTL4RenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [ICaptureMTL4RenderCommandEncoder.SetCullMode]
//   - [ICaptureMTL4RenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [ICaptureMTL4RenderCommandEncoder.SetDepthClipMode]
//   - [ICaptureMTL4RenderCommandEncoder.SetDepthStencilState]
//   - [ICaptureMTL4RenderCommandEncoder.SetDepthStoreAction]
//   - [ICaptureMTL4RenderCommandEncoder.SetDepthTestMinBoundMaxBound]
//   - [ICaptureMTL4RenderCommandEncoder.SetFrontFacingWinding]
//   - [ICaptureMTL4RenderCommandEncoder.SetLineWidth]
//   - [ICaptureMTL4RenderCommandEncoder.SetObjectThreadgroupMemoryLengthAtIndex]
//   - [ICaptureMTL4RenderCommandEncoder.SetRenderPipelineState]
//   - [ICaptureMTL4RenderCommandEncoder.SetScissorRectsCount]
//   - [ICaptureMTL4RenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [ICaptureMTL4RenderCommandEncoder.SetStencilReferenceValue]
//   - [ICaptureMTL4RenderCommandEncoder.SetStencilStoreAction]
//   - [ICaptureMTL4RenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [ICaptureMTL4RenderCommandEncoder.SetToolsDispatchBufferSPIAtIndexStages]
//   - [ICaptureMTL4RenderCommandEncoder.SetTriangleFillMode]
//   - [ICaptureMTL4RenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [ICaptureMTL4RenderCommandEncoder.SetViewportsCount]
//   - [ICaptureMTL4RenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [ICaptureMTL4RenderCommandEncoder.StreamReference]
//   - [ICaptureMTL4RenderCommandEncoder.TakeICBSnapshotRangeBufferTraceEncoder]
//   - [ICaptureMTL4RenderCommandEncoder.TakeICBSnapshotTraceEncoder]
//   - [ICaptureMTL4RenderCommandEncoder.TileHeight]
//   - [ICaptureMTL4RenderCommandEncoder.TileWidth]
//   - [ICaptureMTL4RenderCommandEncoder.Touch]
//   - [ICaptureMTL4RenderCommandEncoder.TraceContext]
//   - [ICaptureMTL4RenderCommandEncoder.TraceStream]
//   - [ICaptureMTL4RenderCommandEncoder.UpdateFenceAfterEncoderStages]
//   - [ICaptureMTL4RenderCommandEncoder.WaitForFenceBeforeEncoderStages]
//   - [ICaptureMTL4RenderCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTL4RenderCommandEncoder.DebugDescription]
//   - [ICaptureMTL4RenderCommandEncoder.Description]
//   - [ICaptureMTL4RenderCommandEncoder.Hash]
//   - [ICaptureMTL4RenderCommandEncoder.Superclass]
type ICaptureMTL4RenderCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	BarrierAfterQueueStagesBeforeStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	BarrierAfterStagesBeforeQueueStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	GetBaseObject() unsafe.Pointer
	CommandBatchIdOffset() uint32
	CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool
	CommandBuffer() unsafe.Pointer
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLength(primitives uint64, count uint64, type_ uint64, buffer uint64, length uint64)
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCount(primitives uint64, count uint64, type_ uint64, buffer uint64, length uint64, count2 uint64)
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer uint64, length uint64, count2 uint64, vertex int64, instance uint64)
	DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferLengthIndirectBuffer(primitives uint64, type_ uint64, buffer uint64, length uint64, buffer2 uint64)
	DrawPrimitivesIndirectBuffer(primitives uint64, buffer uint64)
	DrawPrimitivesVertexStartVertexCount(primitives uint64, start uint64, count uint64)
	DrawPrimitivesVertexStartVertexCountInstanceCount(primitives uint64, start uint64, count uint64, count2 uint64)
	DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64)
	EncodeICBRangeSnapshotEncoderSrcDst(snapshot objectivec.IObject, encoder objectivec.IObject, src uint64, dst objectivec.IObject)
	EncodeICBSnapshotEncoderSrcDst(iCBSnapshot objectivec.IObject, encoder objectivec.IObject, src objectivec.IObject, dst objectivec.IObject)
	EndEncoding()
	EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject
	ExecuteCommandsInBufferIndirectBuffer(buffer objectivec.IObject, buffer2 uint64)
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32)
	IcbSnapshotResidencySet() objectivec.IObject
	InsertDebugSignpost(signpost objectivec.IObject)
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	RestoreAfterIcbSnapshot()
	SetArgumentTableAtStages(table objectivec.IObject, stages uint64)
	SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32)
	SetColorAttachmentMap(map_ objectivec.IObject)
	SetColorStoreActionAtIndex(action uint64, index uint64)
	SetCullMode(mode uint64)
	SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32)
	SetDepthClipMode(mode uint64)
	SetDepthStencilState(state objectivec.IObject)
	SetDepthStoreAction(action uint64)
	SetDepthTestMinBoundMaxBound(bound float32, bound2 float32)
	SetFrontFacingWinding(winding uint64)
	SetLineWidth(width float32)
	SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	SetRenderPipelineState(state objectivec.IObject)
	SetScissorRectsCount(rects unsafe.Pointer, count uint64)
	SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32)
	SetStencilReferenceValue(value uint32)
	SetStencilStoreAction(action uint64)
	SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64)
	SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64)
	SetTriangleFillMode(mode uint64)
	SetVertexAmplificationCountViewMappings(count uint64, mappings unsafe.Pointer)
	SetViewportsCount(viewports unsafe.Pointer, count uint64)
	SetVisibilityResultModeOffset(mode uint64, offset uint64)
	StreamReference() uint64
	TakeICBSnapshotRangeBufferTraceEncoder(iCBSnapshot objectivec.IObject, buffer uint64, encoder *GTTraceEncoder) objectivec.IObject
	TakeICBSnapshotTraceEncoder(iCBSnapshot objectivec.IObject, encoder *GTTraceEncoder) objectivec.IObject
	TileHeight() uint64
	TileWidth() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFenceAfterEncoderStages(fence objectivec.IObject, stages uint64)
	WaitForFenceBeforeEncoderStages(fence objectivec.IObject, stages uint64)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4RenderCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4RenderCommandEncoder) Init() CaptureMTL4RenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4RenderCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4RenderCommandEncoder) Autorelease() CaptureMTL4RenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4RenderCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4RenderCommandEncoder creates a new CaptureMTL4RenderCommandEncoder instance.
func NewCaptureMTL4RenderCommandEncoder() CaptureMTL4RenderCommandEncoder {
	class := getCaptureMTL4RenderCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTL4RenderCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4RenderCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4RenderCommandEncoder {
	instance := getCaptureMTL4RenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4RenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTL4RenderCommandEncoderFromID(rv)
}

func (c CaptureMTL4RenderCommandEncoder) BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterEncoderStages:beforeEncoderStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4RenderCommandEncoder) BarrierAfterQueueStagesBeforeStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4RenderCommandEncoder) BarrierAfterStagesBeforeQueueStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterStages:beforeQueueStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4RenderCommandEncoder) CommandBatchIdOffset() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("commandBatchIdOffset"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("commandBatchIdRangeMin:max:"), unsafe.Pointer(min), unsafe.Pointer(max))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLength(primitives uint64, count uint64, type_ uint64, buffer uint64, length uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferLength:"), primitives, count, type_, buffer, length)
}
func (c CaptureMTL4RenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCount(primitives uint64, count uint64, type_ uint64, buffer uint64, length uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferLength:instanceCount:"), primitives, count, type_, buffer, length, count2)
}
func (c CaptureMTL4RenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer uint64, length uint64, count2 uint64, vertex int64, instance uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferLength:instanceCount:baseVertex:baseInstance:"), primitives, count, type_, buffer, length, count2, vertex, instance)
}
func (c CaptureMTL4RenderCommandEncoder) DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferLengthIndirectBuffer(primitives uint64, type_ uint64, buffer uint64, length uint64, buffer2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawIndexedPrimitives:indexType:indexBuffer:indexBufferLength:indirectBuffer:"), primitives, type_, buffer, length, buffer2)
}
func (c CaptureMTL4RenderCommandEncoder) DrawPrimitivesIndirectBuffer(primitives uint64, buffer uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawPrimitives:indirectBuffer:"), primitives, buffer)
}
func (c CaptureMTL4RenderCommandEncoder) DrawPrimitivesVertexStartVertexCount(primitives uint64, start uint64, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:"), primitives, start, count)
}
func (c CaptureMTL4RenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCount(primitives uint64, start uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:"), primitives, start, count, count2)
}
func (c CaptureMTL4RenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:baseInstance:"), primitives, start, count, count2, instance)
}
func (c CaptureMTL4RenderCommandEncoder) EncodeICBRangeSnapshotEncoderSrcDst(snapshot objectivec.IObject, encoder objectivec.IObject, src uint64, dst objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeICBRangeSnapshot:encoder:src:dst:"), snapshot, encoder, src, dst)
}
func (c CaptureMTL4RenderCommandEncoder) EncodeICBSnapshotEncoderSrcDst(iCBSnapshot objectivec.IObject, encoder objectivec.IObject, src objectivec.IObject, dst objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("encodeICBSnapshot:encoder:src:dst:"), iCBSnapshot, encoder, src, dst)
}
func (c CaptureMTL4RenderCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTL4RenderCommandEncoder) EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("endEncodingAndRetrieveProgramAddressTable"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4RenderCommandEncoder) ExecuteCommandsInBufferIndirectBuffer(buffer objectivec.IObject, buffer2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:"), buffer, buffer2)
}
func (c CaptureMTL4RenderCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTL4RenderCommandEncoder) FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("filterCounterRangeWithFirstBatch:lastBatch:filterIndex:"), batch, batch2, index)
}
func (c CaptureMTL4RenderCommandEncoder) IcbSnapshotResidencySet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("icbSnapshotResidencySet"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4RenderCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTL4RenderCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4RenderCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTL4RenderCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTL4RenderCommandEncoder) RestoreAfterIcbSnapshot() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("restoreAfterIcbSnapshot"))
}
func (c CaptureMTL4RenderCommandEncoder) SetArgumentTableAtStages(table objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setArgumentTable:atStages:"), table, stages)
}
func (c CaptureMTL4RenderCommandEncoder) SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBlendColorRed:green:blue:alpha:"), red, green, blue, alpha)
}
func (c CaptureMTL4RenderCommandEncoder) SetColorAttachmentMap(map_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorAttachmentMap:"), map_)
}
func (c CaptureMTL4RenderCommandEncoder) SetColorStoreActionAtIndex(action uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorStoreAction:atIndex:"), action, index)
}
func (c CaptureMTL4RenderCommandEncoder) SetCullMode(mode uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCullMode:"), mode)
}
func (c CaptureMTL4RenderCommandEncoder) SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthBias:slopeScale:clamp:"), bias, scale, clamp)
}
func (c CaptureMTL4RenderCommandEncoder) SetDepthClipMode(mode uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthClipMode:"), mode)
}
func (c CaptureMTL4RenderCommandEncoder) SetDepthStencilState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthStencilState:"), state)
}
func (c CaptureMTL4RenderCommandEncoder) SetDepthStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthStoreAction:"), action)
}
func (c CaptureMTL4RenderCommandEncoder) SetDepthTestMinBoundMaxBound(bound float32, bound2 float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTestMinBound:maxBound:"), bound, bound2)
}
func (c CaptureMTL4RenderCommandEncoder) SetFrontFacingWinding(winding uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFrontFacingWinding:"), winding)
}
func (c CaptureMTL4RenderCommandEncoder) SetLineWidth(width float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLineWidth:"), width)
}
func (c CaptureMTL4RenderCommandEncoder) SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setObjectThreadgroupMemoryLength:atIndex:"), length, index)
}
func (c CaptureMTL4RenderCommandEncoder) SetRenderPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRenderPipelineState:"), state)
}
func (c CaptureMTL4RenderCommandEncoder) SetScissorRectsCount(rects unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setScissorRects:count:"), objc.CArray(rects), count)
}
func (c CaptureMTL4RenderCommandEncoder) SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStencilFrontReferenceValue:backReferenceValue:"), value, value2)
}
func (c CaptureMTL4RenderCommandEncoder) SetStencilReferenceValue(value uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStencilReferenceValue:"), value)
}
func (c CaptureMTL4RenderCommandEncoder) SetStencilStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStencilStoreAction:"), action)
}
func (c CaptureMTL4RenderCommandEncoder) SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setThreadgroupMemoryLength:offset:atIndex:"), length, offset, index)
}
func (c CaptureMTL4RenderCommandEncoder) SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:stages:"), spi, index, stages)
}
func (c CaptureMTL4RenderCommandEncoder) SetTriangleFillMode(mode uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTriangleFillMode:"), mode)
}
func (c CaptureMTL4RenderCommandEncoder) SetVertexAmplificationCountViewMappings(count uint64, mappings unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVertexAmplificationCount:viewMappings:"), count, mappings)
}
func (c CaptureMTL4RenderCommandEncoder) SetViewportsCount(viewports unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setViewports:count:"), objc.CArray(viewports), count)
}
func (c CaptureMTL4RenderCommandEncoder) SetVisibilityResultModeOffset(mode uint64, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVisibilityResultMode:offset:"), mode, offset)
}
func (c CaptureMTL4RenderCommandEncoder) TakeICBSnapshotRangeBufferTraceEncoder(iCBSnapshot objectivec.IObject, buffer uint64, encoder *GTTraceEncoder) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("takeICBSnapshot:rangeBuffer:traceEncoder:"), iCBSnapshot, buffer, unsafe.Pointer(encoder))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4RenderCommandEncoder) TakeICBSnapshotTraceEncoder(iCBSnapshot objectivec.IObject, encoder *GTTraceEncoder) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("takeICBSnapshot:traceEncoder:"), iCBSnapshot, unsafe.Pointer(encoder))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4RenderCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4RenderCommandEncoder) UpdateFenceAfterEncoderStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:afterEncoderStages:"), fence, stages)
}
func (c CaptureMTL4RenderCommandEncoder) WaitForFenceBeforeEncoderStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:beforeEncoderStages:"), fence, stages)
}
func (c CaptureMTL4RenderCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4RenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4RenderCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTL4RenderCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) CommandBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("commandBuffer"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4RenderCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4RenderCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4RenderCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTL4RenderCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) TileHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tileHeight"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) TileWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tileWidth"))
	return rv
}
func (c CaptureMTL4RenderCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4RenderCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

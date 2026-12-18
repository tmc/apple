// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIndirectRenderCommand] class.
var (
	_CaptureMTLIndirectRenderCommandClass     CaptureMTLIndirectRenderCommandClass
	_CaptureMTLIndirectRenderCommandClassOnce sync.Once
)

func getCaptureMTLIndirectRenderCommandClass() CaptureMTLIndirectRenderCommandClass {
	_CaptureMTLIndirectRenderCommandClassOnce.Do(func() {
		_CaptureMTLIndirectRenderCommandClass = CaptureMTLIndirectRenderCommandClass{class: objc.GetClass("CaptureMTLIndirectRenderCommand")}
	})
	return _CaptureMTLIndirectRenderCommandClass
}

// GetCaptureMTLIndirectRenderCommandClass returns the class object for CaptureMTLIndirectRenderCommand.
func GetCaptureMTLIndirectRenderCommandClass() CaptureMTLIndirectRenderCommandClass {
	return getCaptureMTLIndirectRenderCommandClass()
}

type CaptureMTLIndirectRenderCommandClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIndirectRenderCommandClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIndirectRenderCommandClass) Alloc() CaptureMTLIndirectRenderCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectRenderCommand](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIndirectRenderCommand.GetBaseObject]
//   - [CaptureMTLIndirectRenderCommand.ClearBarrier]
//   - [CaptureMTLIndirectRenderCommand.DrawArguments]
//   - [CaptureMTLIndirectRenderCommand.DrawIndexedArguments]
//   - [CaptureMTLIndirectRenderCommand.DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride]
//   - [CaptureMTLIndirectRenderCommand.DrawIndexedPatchesArguments]
//   - [CaptureMTLIndirectRenderCommand.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance]
//   - [CaptureMTLIndirectRenderCommand.DrawMeshThreadgroupsArguments]
//   - [CaptureMTLIndirectRenderCommand.DrawMeshThreadsArguments]
//   - [CaptureMTLIndirectRenderCommand.DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride]
//   - [CaptureMTLIndirectRenderCommand.DrawPatchesArguments]
//   - [CaptureMTLIndirectRenderCommand.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [CaptureMTLIndirectRenderCommand.GetBlendColor]
//   - [CaptureMTLIndirectRenderCommand.GetCommandType]
//   - [CaptureMTLIndirectRenderCommand.GetCullMode]
//   - [CaptureMTLIndirectRenderCommand.GetDepthBiasInfo]
//   - [CaptureMTLIndirectRenderCommand.GetDepthClipMode]
//   - [CaptureMTLIndirectRenderCommand.GetDepthStencilState]
//   - [CaptureMTLIndirectRenderCommand.GetDepthStencilStateUniqueIdentifier]
//   - [CaptureMTLIndirectRenderCommand.GetDepthTestBounds]
//   - [CaptureMTLIndirectRenderCommand.GetFragmentBufferAddressAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetFragmentBufferAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetFrontFacingWinding]
//   - [CaptureMTLIndirectRenderCommand.GetMeshBufferAddressAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetObjectBufferAddressAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetObjectThreadgroupMemoryLengthAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetOptimizedStatus]
//   - [CaptureMTLIndirectRenderCommand.GetPipelineStateUniqueIdentifier]
//   - [CaptureMTLIndirectRenderCommand.GetScissorRects]
//   - [CaptureMTLIndirectRenderCommand.GetStencilReferenceValues]
//   - [CaptureMTLIndirectRenderCommand.GetTessellationFactorArguments]
//   - [CaptureMTLIndirectRenderCommand.GetTriangleFillMode]
//   - [CaptureMTLIndirectRenderCommand.GetVertexAttributeStrideAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetVertexBufferAddressAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetVertexBufferAtIndex]
//   - [CaptureMTLIndirectRenderCommand.GetViewports]
//   - [CaptureMTLIndirectRenderCommand.HasBarrier]
//   - [CaptureMTLIndirectRenderCommand.OriginalObject]
//   - [CaptureMTLIndirectRenderCommand.Reset]
//   - [CaptureMTLIndirectRenderCommand.SetBarrier]
//   - [CaptureMTLIndirectRenderCommand.SetBlendColorRedGreenBlueAlpha]
//   - [CaptureMTLIndirectRenderCommand.SetCullMode]
//   - [CaptureMTLIndirectRenderCommand.SetDepthBiasSlopeScaleClamp]
//   - [CaptureMTLIndirectRenderCommand.SetDepthClipMode]
//   - [CaptureMTLIndirectRenderCommand.SetDepthStencilState]
//   - [CaptureMTLIndirectRenderCommand.SetDepthTestMinBoundMaxBound]
//   - [CaptureMTLIndirectRenderCommand.SetFragmentBufferOffsetAtIndex]
//   - [CaptureMTLIndirectRenderCommand.SetFrontFacingWinding]
//   - [CaptureMTLIndirectRenderCommand.SetMeshBufferOffsetAtIndex]
//   - [CaptureMTLIndirectRenderCommand.SetObjectBufferOffsetAtIndex]
//   - [CaptureMTLIndirectRenderCommand.SetObjectThreadgroupMemoryLengthAtIndex]
//   - [CaptureMTLIndirectRenderCommand.SetRenderPipelineState]
//   - [CaptureMTLIndirectRenderCommand.SetScissorRectsCount]
//   - [CaptureMTLIndirectRenderCommand.SetStencilFrontReferenceValueBackReferenceValue]
//   - [CaptureMTLIndirectRenderCommand.SetStencilReferenceValue]
//   - [CaptureMTLIndirectRenderCommand.SetToolsDispatchBufferSPIAtIndexStages]
//   - [CaptureMTLIndirectRenderCommand.SetTriangleFillMode]
//   - [CaptureMTLIndirectRenderCommand.SetVertexBufferOffsetAtIndex]
//   - [CaptureMTLIndirectRenderCommand.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [CaptureMTLIndirectRenderCommand.SetViewportsCount]
//   - [CaptureMTLIndirectRenderCommand.StreamReference]
//   - [CaptureMTLIndirectRenderCommand.Touch]
//   - [CaptureMTLIndirectRenderCommand.TraceContext]
//   - [CaptureMTLIndirectRenderCommand.TraceStream]
//   - [CaptureMTLIndirectRenderCommand.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLIndirectRenderCommand.DebugDescription]
//   - [CaptureMTLIndirectRenderCommand.Description]
//   - [CaptureMTLIndirectRenderCommand.Hash]
//   - [CaptureMTLIndirectRenderCommand.Superclass]
type CaptureMTLIndirectRenderCommand struct {
	objectivec.Object
}

// CaptureMTLIndirectRenderCommandFromID constructs a [CaptureMTLIndirectRenderCommand] from an objc.ID.
func CaptureMTLIndirectRenderCommandFromID(id objc.ID) CaptureMTLIndirectRenderCommand {
	return CaptureMTLIndirectRenderCommand{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIndirectRenderCommand implements ICaptureMTLIndirectRenderCommand.
var _ ICaptureMTLIndirectRenderCommand = CaptureMTLIndirectRenderCommand{}

// An interface definition for the [CaptureMTLIndirectRenderCommand] class.
//
// # Methods
//
//   - [ICaptureMTLIndirectRenderCommand.GetBaseObject]
//   - [ICaptureMTLIndirectRenderCommand.ClearBarrier]
//   - [ICaptureMTLIndirectRenderCommand.DrawArguments]
//   - [ICaptureMTLIndirectRenderCommand.DrawIndexedArguments]
//   - [ICaptureMTLIndirectRenderCommand.DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride]
//   - [ICaptureMTLIndirectRenderCommand.DrawIndexedPatchesArguments]
//   - [ICaptureMTLIndirectRenderCommand.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance]
//   - [ICaptureMTLIndirectRenderCommand.DrawMeshThreadgroupsArguments]
//   - [ICaptureMTLIndirectRenderCommand.DrawMeshThreadsArguments]
//   - [ICaptureMTLIndirectRenderCommand.DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride]
//   - [ICaptureMTLIndirectRenderCommand.DrawPatchesArguments]
//   - [ICaptureMTLIndirectRenderCommand.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [ICaptureMTLIndirectRenderCommand.GetBlendColor]
//   - [ICaptureMTLIndirectRenderCommand.GetCommandType]
//   - [ICaptureMTLIndirectRenderCommand.GetCullMode]
//   - [ICaptureMTLIndirectRenderCommand.GetDepthBiasInfo]
//   - [ICaptureMTLIndirectRenderCommand.GetDepthClipMode]
//   - [ICaptureMTLIndirectRenderCommand.GetDepthStencilState]
//   - [ICaptureMTLIndirectRenderCommand.GetDepthStencilStateUniqueIdentifier]
//   - [ICaptureMTLIndirectRenderCommand.GetDepthTestBounds]
//   - [ICaptureMTLIndirectRenderCommand.GetFragmentBufferAddressAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetFragmentBufferAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetFrontFacingWinding]
//   - [ICaptureMTLIndirectRenderCommand.GetMeshBufferAddressAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetObjectBufferAddressAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetObjectThreadgroupMemoryLengthAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetOptimizedStatus]
//   - [ICaptureMTLIndirectRenderCommand.GetPipelineStateUniqueIdentifier]
//   - [ICaptureMTLIndirectRenderCommand.GetScissorRects]
//   - [ICaptureMTLIndirectRenderCommand.GetStencilReferenceValues]
//   - [ICaptureMTLIndirectRenderCommand.GetTessellationFactorArguments]
//   - [ICaptureMTLIndirectRenderCommand.GetTriangleFillMode]
//   - [ICaptureMTLIndirectRenderCommand.GetVertexAttributeStrideAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetVertexBufferAddressAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetVertexBufferAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.GetViewports]
//   - [ICaptureMTLIndirectRenderCommand.HasBarrier]
//   - [ICaptureMTLIndirectRenderCommand.OriginalObject]
//   - [ICaptureMTLIndirectRenderCommand.Reset]
//   - [ICaptureMTLIndirectRenderCommand.SetBarrier]
//   - [ICaptureMTLIndirectRenderCommand.SetBlendColorRedGreenBlueAlpha]
//   - [ICaptureMTLIndirectRenderCommand.SetCullMode]
//   - [ICaptureMTLIndirectRenderCommand.SetDepthBiasSlopeScaleClamp]
//   - [ICaptureMTLIndirectRenderCommand.SetDepthClipMode]
//   - [ICaptureMTLIndirectRenderCommand.SetDepthStencilState]
//   - [ICaptureMTLIndirectRenderCommand.SetDepthTestMinBoundMaxBound]
//   - [ICaptureMTLIndirectRenderCommand.SetFragmentBufferOffsetAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.SetFrontFacingWinding]
//   - [ICaptureMTLIndirectRenderCommand.SetMeshBufferOffsetAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.SetObjectBufferOffsetAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.SetObjectThreadgroupMemoryLengthAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.SetRenderPipelineState]
//   - [ICaptureMTLIndirectRenderCommand.SetScissorRectsCount]
//   - [ICaptureMTLIndirectRenderCommand.SetStencilFrontReferenceValueBackReferenceValue]
//   - [ICaptureMTLIndirectRenderCommand.SetStencilReferenceValue]
//   - [ICaptureMTLIndirectRenderCommand.SetToolsDispatchBufferSPIAtIndexStages]
//   - [ICaptureMTLIndirectRenderCommand.SetTriangleFillMode]
//   - [ICaptureMTLIndirectRenderCommand.SetVertexBufferOffsetAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [ICaptureMTLIndirectRenderCommand.SetViewportsCount]
//   - [ICaptureMTLIndirectRenderCommand.StreamReference]
//   - [ICaptureMTLIndirectRenderCommand.Touch]
//   - [ICaptureMTLIndirectRenderCommand.TraceContext]
//   - [ICaptureMTLIndirectRenderCommand.TraceStream]
//   - [ICaptureMTLIndirectRenderCommand.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLIndirectRenderCommand.DebugDescription]
//   - [ICaptureMTLIndirectRenderCommand.Description]
//   - [ICaptureMTLIndirectRenderCommand.Hash]
//   - [ICaptureMTLIndirectRenderCommand.Superclass]
type ICaptureMTLIndirectRenderCommand interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	ClearBarrier()
	DrawArguments() objectivec.IObject
	DrawIndexedArguments() objectivec.IObject
	DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64, buffer3 objectivec.IObject, offset3 uint64, stride uint64)
	DrawIndexedPatchesArguments() objectivec.IObject
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64)
	DrawMeshThreadgroupsArguments() objectivec.IObject
	DrawMeshThreadsArguments() objectivec.IObject
	DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64, buffer2 objectivec.IObject, offset2 uint64, stride uint64)
	DrawPatchesArguments() objectivec.IObject
	DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64)
	GetBlendColor() objectivec.IObject
	GetCommandType() uint64
	GetCullMode() uint64
	GetDepthBiasInfo() objectivec.IObject
	GetDepthClipMode() uint64
	GetDepthStencilState() objectivec.IObject
	GetDepthStencilStateUniqueIdentifier() uint64
	GetDepthTestBounds() objectivec.IObject
	GetFragmentBufferAddressAtIndex(index uint64) uint64
	GetFragmentBufferAtIndex(index uint64) unsafe.Pointer
	GetFrontFacingWinding() uint64
	GetMeshBufferAddressAtIndex(index uint64) uint64
	GetObjectBufferAddressAtIndex(index uint64) uint64
	GetObjectThreadgroupMemoryLengthAtIndex(index uint64) uint64
	GetOptimizedStatus() uint64
	GetPipelineStateUniqueIdentifier() uint64
	GetScissorRects() objectivec.IObject
	GetStencilReferenceValues() objectivec.IObject
	GetTessellationFactorArguments() objectivec.IObject
	GetTriangleFillMode() uint64
	GetVertexAttributeStrideAtIndex(index uint64) uint64
	GetVertexBufferAddressAtIndex(index uint64) uint64
	GetVertexBufferAtIndex(index uint64) unsafe.Pointer
	GetViewports() objectivec.IObject
	HasBarrier() bool
	OriginalObject() objectivec.IObject
	Reset()
	SetBarrier()
	SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32)
	SetCullMode(mode uint64)
	SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32)
	SetDepthClipMode(mode uint64)
	SetDepthStencilState(state objectivec.IObject)
	SetDepthTestMinBoundMaxBound(bound float32, bound2 float32)
	SetFragmentBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetFrontFacingWinding(winding uint64)
	SetMeshBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetObjectBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	SetRenderPipelineState(state objectivec.IObject)
	SetScissorRectsCount(rects unsafe.Pointer, count uint64)
	SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32)
	SetStencilReferenceValue(value uint32)
	SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64)
	SetTriangleFillMode(mode uint64)
	SetVertexBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetVertexBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)
	SetViewportsCount(viewports unsafe.Pointer, count uint64)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIndirectRenderCommand
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIndirectRenderCommand) Init() CaptureMTLIndirectRenderCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectRenderCommand](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIndirectRenderCommand) Autorelease() CaptureMTLIndirectRenderCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectRenderCommand](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIndirectRenderCommand creates a new CaptureMTLIndirectRenderCommand instance.
func NewCaptureMTLIndirectRenderCommand() CaptureMTLIndirectRenderCommand {
	class := getCaptureMTLIndirectRenderCommandClass()
	rv := objc.SendIfResponds[CaptureMTLIndirectRenderCommand](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIndirectRenderCommandWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIndirectRenderCommand {
	instance := getCaptureMTLIndirectRenderCommandClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIndirectRenderCommand{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLIndirectRenderCommandFromID(rv)
}

func (c CaptureMTLIndirectRenderCommand) ClearBarrier() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("clearBarrier"))
}
func (c CaptureMTLIndirectRenderCommand) DrawArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawArguments"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) DrawIndexedArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedArguments"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64, buffer3 objectivec.IObject, offset3 uint64, stride uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawIndexedPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:instanceCount:baseInstance:tessellationFactorBuffer:tessellationFactorBufferOffset:tessellationFactorBufferInstanceStride:"), patches, start, count, buffer, offset, buffer2, offset2, count2, instance, buffer3, offset3, stride)
}
func (c CaptureMTLIndirectRenderCommand) DrawIndexedPatchesArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedPatchesArguments"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:baseVertex:baseInstance:"), primitives, count, type_, buffer, offset, count2, vertex, instance)
}
func (c CaptureMTLIndirectRenderCommand) DrawMeshThreadgroupsArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawMeshThreadgroupsArguments"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) DrawMeshThreadsArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawMeshThreadsArguments"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64, buffer2 objectivec.IObject, offset2 uint64, stride uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:instanceCount:baseInstance:tessellationFactorBuffer:tessellationFactorBufferOffset:tessellationFactorBufferInstanceStride:"), patches, start, count, buffer, offset, count2, instance, buffer2, offset2, stride)
}
func (c CaptureMTLIndirectRenderCommand) DrawPatchesArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawPatchesArguments"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:baseInstance:"), primitives, start, count, count2, instance)
}
func (c CaptureMTLIndirectRenderCommand) GetBlendColor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getBlendColor"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) GetCommandType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getCommandType"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetCullMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getCullMode"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetDepthBiasInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getDepthBiasInfo"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) GetDepthClipMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getDepthClipMode"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetDepthStencilState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getDepthStencilState"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) GetDepthStencilStateUniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getDepthStencilStateUniqueIdentifier"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetDepthTestBounds() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getDepthTestBounds"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) GetFragmentBufferAddressAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getFragmentBufferAddressAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetFragmentBufferAtIndex(index uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("getFragmentBufferAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetFrontFacingWinding() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getFrontFacingWinding"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetMeshBufferAddressAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getMeshBufferAddressAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetObjectBufferAddressAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getObjectBufferAddressAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetObjectThreadgroupMemoryLengthAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getObjectThreadgroupMemoryLengthAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetOptimizedStatus() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getOptimizedStatus"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetPipelineStateUniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getPipelineStateUniqueIdentifier"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetScissorRects() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getScissorRects"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) GetStencilReferenceValues() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getStencilReferenceValues"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) GetTessellationFactorArguments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getTessellationFactorArguments"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) GetTriangleFillMode() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getTriangleFillMode"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetVertexAttributeStrideAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getVertexAttributeStrideAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetVertexBufferAddressAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("getVertexBufferAddressAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetVertexBufferAtIndex(index uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("getVertexBufferAtIndex:"), index)
	return rv
}
func (c CaptureMTLIndirectRenderCommand) GetViewports() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getViewports"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) HasBarrier() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("hasBarrier"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIndirectRenderCommand) Reset() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reset"))
}
func (c CaptureMTLIndirectRenderCommand) SetBarrier() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBarrier"))
}
func (c CaptureMTLIndirectRenderCommand) SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setBlendColorRed:green:blue:alpha:"), red, green, blue, alpha)
}
func (c CaptureMTLIndirectRenderCommand) SetCullMode(mode uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCullMode:"), mode)
}
func (c CaptureMTLIndirectRenderCommand) SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthBias:slopeScale:clamp:"), bias, scale, clamp)
}
func (c CaptureMTLIndirectRenderCommand) SetDepthClipMode(mode uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthClipMode:"), mode)
}
func (c CaptureMTLIndirectRenderCommand) SetDepthStencilState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthStencilState:"), state)
}
func (c CaptureMTLIndirectRenderCommand) SetDepthTestMinBoundMaxBound(bound float32, bound2 float32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthTestMinBound:maxBound:"), bound, bound2)
}
func (c CaptureMTLIndirectRenderCommand) SetFragmentBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFragmentBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLIndirectRenderCommand) SetFrontFacingWinding(winding uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFrontFacingWinding:"), winding)
}
func (c CaptureMTLIndirectRenderCommand) SetMeshBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMeshBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLIndirectRenderCommand) SetObjectBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setObjectBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLIndirectRenderCommand) SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setObjectThreadgroupMemoryLength:atIndex:"), length, index)
}
func (c CaptureMTLIndirectRenderCommand) SetRenderPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRenderPipelineState:"), state)
}
func (c CaptureMTLIndirectRenderCommand) SetScissorRectsCount(rects unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setScissorRects:count:"), objc.CArray(rects), count)
}
func (c CaptureMTLIndirectRenderCommand) SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStencilFrontReferenceValue:backReferenceValue:"), value, value2)
}
func (c CaptureMTLIndirectRenderCommand) SetStencilReferenceValue(value uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStencilReferenceValue:"), value)
}
func (c CaptureMTLIndirectRenderCommand) SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:stages:"), spi, index, stages)
}
func (c CaptureMTLIndirectRenderCommand) SetTriangleFillMode(mode uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTriangleFillMode:"), mode)
}
func (c CaptureMTLIndirectRenderCommand) SetVertexBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVertexBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLIndirectRenderCommand) SetVertexBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setVertexBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (c CaptureMTLIndirectRenderCommand) SetViewportsCount(viewports unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setViewports:count:"), objc.CArray(viewports), count)
}
func (c CaptureMTLIndirectRenderCommand) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIndirectRenderCommand) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIndirectRenderCommand {
	rv := objc.SendIfResponds[CaptureMTLIndirectRenderCommand](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLIndirectRenderCommand) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIndirectRenderCommand) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIndirectRenderCommand) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIndirectRenderCommand) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIndirectRenderCommand) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIndirectRenderCommand protocol.
type MTLIndirectRenderCommand interface {
	objectivec.IObject

	// ClearBarrier protocol.
	ClearBarrier()

	// DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride protocol.
	DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64, buffer3 objectivec.IObject, offset3 uint64, stride uint64)

	// DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance protocol.
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64)

	// DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride protocol.
	DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64, buffer2 objectivec.IObject, offset2 uint64, stride uint64)

	// DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance protocol.
	DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64)

	// Reset protocol.
	Reset()

	// SetBarrier protocol.
	SetBarrier()

	// SetCullMode protocol.
	SetCullMode(mode uint64)

	// SetDepthBiasSlopeScaleClamp protocol.
	SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32)

	// SetDepthClipMode protocol.
	SetDepthClipMode(mode uint64)

	// SetDepthStencilState protocol.
	SetDepthStencilState(state objectivec.IObject)

	// SetFragmentBufferOffsetAtIndex protocol.
	SetFragmentBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetFrontFacingWinding protocol.
	SetFrontFacingWinding(winding uint64)

	// SetMeshBufferOffsetAtIndex protocol.
	SetMeshBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetObjectBufferOffsetAtIndex protocol.
	SetObjectBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetObjectThreadgroupMemoryLengthAtIndex protocol.
	SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64)

	// SetRenderPipelineState protocol.
	SetRenderPipelineState(state objectivec.IObject)

	// SetTriangleFillMode protocol.
	SetTriangleFillMode(mode uint64)

	// SetVertexBufferOffsetAtIndex protocol.
	SetVertexBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetVertexBufferOffsetAttributeStrideAtIndex protocol.
	SetVertexBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)
}

// MTLIndirectRenderCommandObject wraps an existing Objective-C object that conforms to the MTLIndirectRenderCommand protocol.
type MTLIndirectRenderCommandObject struct {
	objectivec.Object
}

func (o MTLIndirectRenderCommandObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIndirectRenderCommandObjectFromID constructs a [MTLIndirectRenderCommandObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIndirectRenderCommandObjectFromID(id objc.ID) MTLIndirectRenderCommandObject {
	return MTLIndirectRenderCommandObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIndirectRenderCommandObject) ClearBarrier() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("clearBarrier"))
}
func (o MTLIndirectRenderCommandObject) DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64, buffer3 objectivec.IObject, offset3 uint64, stride uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("drawIndexedPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:instanceCount:baseInstance:tessellationFactorBuffer:tessellationFactorBufferOffset:tessellationFactorBufferInstanceStride:"), patches, start, count, buffer, offset, buffer2, offset2, count2, instance, buffer3, offset3, stride)
}
func (o MTLIndirectRenderCommandObject) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:baseVertex:baseInstance:"), primitives, count, type_, buffer, offset, count2, vertex, instance)
}
func (o MTLIndirectRenderCommandObject) DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstanceTessellationFactorBufferTessellationFactorBufferOffsetTessellationFactorBufferInstanceStride(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64, buffer2 objectivec.IObject, offset2 uint64, stride uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("drawPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:instanceCount:baseInstance:tessellationFactorBuffer:tessellationFactorBufferOffset:tessellationFactorBufferInstanceStride:"), patches, start, count, buffer, offset, count2, instance, buffer2, offset2, stride)
}
func (o MTLIndirectRenderCommandObject) DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:baseInstance:"), primitives, start, count, count2, instance)
}
func (o MTLIndirectRenderCommandObject) Reset() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reset"))
}
func (o MTLIndirectRenderCommandObject) SetBarrier() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBarrier"))
}
func (o MTLIndirectRenderCommandObject) SetCullMode(mode uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCullMode:"), mode)
}
func (o MTLIndirectRenderCommandObject) SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthBias:slopeScale:clamp:"), bias, scale, clamp)
}
func (o MTLIndirectRenderCommandObject) SetDepthClipMode(mode uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthClipMode:"), mode)
}
func (o MTLIndirectRenderCommandObject) SetDepthStencilState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthStencilState:"), state)
}
func (o MTLIndirectRenderCommandObject) SetFragmentBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFragmentBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLIndirectRenderCommandObject) SetFrontFacingWinding(winding uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFrontFacingWinding:"), winding)
}
func (o MTLIndirectRenderCommandObject) SetMeshBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLIndirectRenderCommandObject) SetObjectBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLIndirectRenderCommandObject) SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectThreadgroupMemoryLength:atIndex:"), length, index)
}
func (o MTLIndirectRenderCommandObject) SetRenderPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRenderPipelineState:"), state)
}
func (o MTLIndirectRenderCommandObject) SetTriangleFillMode(mode uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTriangleFillMode:"), mode)
}
func (o MTLIndirectRenderCommandObject) SetVertexBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVertexBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLIndirectRenderCommandObject) SetVertexBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVertexBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}

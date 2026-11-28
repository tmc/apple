// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLArgumentEncoder protocol.
type MTLArgumentEncoder interface {
	objectivec.IObject

	// Alignment protocol.
	Alignment() uint64

	// ConstantDataAtIndex protocol.
	ConstantDataAtIndex(index uint64) unsafe.Pointer

	// Device protocol.
	Device() objectivec.IObject

	// EncodedLength protocol.
	EncodedLength() uint64

	// Label protocol.
	Label() objectivec.IObject

	// NewArgumentEncoderForBufferAtIndex protocol.
	NewArgumentEncoderForBufferAtIndex(index uint64) objectivec.IObject

	// SetAccelerationStructureAtIndex protocol.
	SetAccelerationStructureAtIndex(structure objectivec.IObject, index uint64)

	// SetArgumentBufferOffset protocol.
	SetArgumentBufferOffset(buffer objectivec.IObject, offset uint64)

	// SetArgumentBufferStartOffsetArrayElement protocol.
	SetArgumentBufferStartOffsetArrayElement(buffer objectivec.IObject, offset uint64, element uint64)

	// SetBufferOffsetAtIndex protocol.
	SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetBuffersOffsetsWithRange protocol.
	SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)

	// SetComputePipelineStateAtIndex protocol.
	SetComputePipelineStateAtIndex(state objectivec.IObject, index uint64)

	// SetComputePipelineStatesWithRange protocol.
	SetComputePipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)

	// SetDepthStencilStateAtIndex protocol.
	SetDepthStencilStateAtIndex(state objectivec.IObject, index uint64)

	// SetDepthStencilStatesWithRange protocol.
	SetDepthStencilStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)

	// SetIndirectCommandBufferAtIndex protocol.
	SetIndirectCommandBufferAtIndex(buffer objectivec.IObject, index uint64)

	// SetIndirectCommandBuffersWithRange protocol.
	SetIndirectCommandBuffersWithRange(buffers []objectivec.IObject, range_ foundation.NSRange)

	// SetIntersectionFunctionTableAtIndex protocol.
	SetIntersectionFunctionTableAtIndex(table objectivec.IObject, index uint64)

	// SetIntersectionFunctionTablesWithRange protocol.
	SetIntersectionFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange)

	// SetLabel protocol.
	SetLabel(label objectivec.IObject)

	// SetRenderPipelineStateAtIndex protocol.
	SetRenderPipelineStateAtIndex(state objectivec.IObject, index uint64)

	// SetRenderPipelineStatesWithRange protocol.
	SetRenderPipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)

	// SetSamplerStateAtIndex protocol.
	SetSamplerStateAtIndex(state objectivec.IObject, index uint64)

	// SetSamplerStatesWithRange protocol.
	SetSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)

	// SetTextureAtIndex protocol.
	SetTextureAtIndex(texture objectivec.IObject, index uint64)

	// SetTexturesWithRange protocol.
	SetTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)

	// SetVisibleFunctionTableAtIndex protocol.
	SetVisibleFunctionTableAtIndex(table objectivec.IObject, index uint64)

	// SetVisibleFunctionTablesWithRange protocol.
	SetVisibleFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange)
}

// MTLArgumentEncoderObject wraps an existing Objective-C object that conforms to the MTLArgumentEncoder protocol.
type MTLArgumentEncoderObject struct {
	objectivec.Object
}

func (o MTLArgumentEncoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLArgumentEncoderObjectFromID constructs a [MTLArgumentEncoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLArgumentEncoderObjectFromID(id objc.ID) MTLArgumentEncoderObject {
	return MTLArgumentEncoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLArgumentEncoderObject) Alignment() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("alignment"))
	return rv
}
func (o MTLArgumentEncoderObject) ConstantDataAtIndex(index uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("constantDataAtIndex:"), index)
	return rv
}
func (o MTLArgumentEncoderObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLArgumentEncoderObject) EncodedLength() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodedLength"))
	return rv
}
func (o MTLArgumentEncoderObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLArgumentEncoderObject) NewArgumentEncoderForBufferAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newArgumentEncoderForBufferAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (o MTLArgumentEncoderObject) SetAccelerationStructureAtIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setAccelerationStructure:atIndex:"), structure, index)
}
func (o MTLArgumentEncoderObject) SetArgumentBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setArgumentBuffer:offset:"), buffer, offset)
}
func (o MTLArgumentEncoderObject) SetArgumentBufferStartOffsetArrayElement(buffer objectivec.IObject, offset uint64, element uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setArgumentBuffer:startOffset:arrayElement:"), buffer, offset, element)
}
func (o MTLArgumentEncoderObject) SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLArgumentEncoderObject) SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (o MTLArgumentEncoderObject) SetComputePipelineStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setComputePipelineState:atIndex:"), state, index)
}
func (o MTLArgumentEncoderObject) SetComputePipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setComputePipelineStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (o MTLArgumentEncoderObject) SetDepthStencilStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthStencilState:atIndex:"), state, index)
}
func (o MTLArgumentEncoderObject) SetDepthStencilStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthStencilStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (o MTLArgumentEncoderObject) SetIndirectCommandBufferAtIndex(buffer objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setIndirectCommandBuffer:atIndex:"), buffer, index)
}
func (o MTLArgumentEncoderObject) SetIndirectCommandBuffersWithRange(buffers []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setIndirectCommandBuffers:withRange:"), objectivec.IObjectSliceToNSArray(buffers), range_)
}
func (o MTLArgumentEncoderObject) SetIntersectionFunctionTableAtIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setIntersectionFunctionTable:atIndex:"), table, index)
}
func (o MTLArgumentEncoderObject) SetIntersectionFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setIntersectionFunctionTables:withRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (o MTLArgumentEncoderObject) SetLabel(label objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLabel:"), label)
}
func (o MTLArgumentEncoderObject) SetRenderPipelineStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRenderPipelineState:atIndex:"), state, index)
}
func (o MTLArgumentEncoderObject) SetRenderPipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRenderPipelineStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (o MTLArgumentEncoderObject) SetSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSamplerState:atIndex:"), state, index)
}
func (o MTLArgumentEncoderObject) SetSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (o MTLArgumentEncoderObject) SetTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTexture:atIndex:"), texture, index)
}
func (o MTLArgumentEncoderObject) SetTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (o MTLArgumentEncoderObject) SetVisibleFunctionTableAtIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVisibleFunctionTable:atIndex:"), table, index)
}
func (o MTLArgumentEncoderObject) SetVisibleFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVisibleFunctionTables:withRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}

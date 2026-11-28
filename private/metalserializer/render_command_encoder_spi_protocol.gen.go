// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLRenderCommandEncoderSPI protocol.
type MTLRenderCommandEncoderSPI interface {
	objectivec.IObject

	// EnableNullBufferBinds protocol.
	EnableNullBufferBinds(binds bool)

	// IsMemorylessRender protocol.
	IsMemorylessRender() bool

	// ResetTileCondition protocol.
	ResetTileCondition()

	// SetAlphaTestReferenceValue protocol.
	SetAlphaTestReferenceValue(value float32)

	// SetClipPlaneP2P3P4AtIndex protocol.
	SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64)

	// SetColorResolveTextureSliceDepthPlaneLevelAtIndex protocol.
	SetColorResolveTextureSliceDepthPlaneLevelAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, index uint64)

	// SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex protocol.
	SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64)

	// SetCommandDataCorruptModeSPI protocol.
	SetCommandDataCorruptModeSPI(spi uint64)

	// SetDepthCleared protocol.
	SetDepthCleared()

	// SetDepthClipModeSPI protocol.
	SetDepthClipModeSPI(spi uint64)

	// SetDepthResolveTextureSliceDepthPlaneLevel protocol.
	SetDepthResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64)

	// SetDepthResolveTextureSliceDepthPlaneLevelYInvert protocol.
	SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)

	// SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex protocol.
	SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)

	// SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex protocol.
	SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64)

	// SetLineWidth protocol.
	SetLineWidth(width float32)

	// SetMeshAccelerationStructureAtBufferIndex protocol.
	SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)

	// SetMeshBufferOffsetAtIndex protocol.
	SetMeshBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetMeshBufferOffsetAtIndex protocol.
	SetMeshBufferOffsetAtIndex(offset uint64, index uint64)

	// SetMeshBuffersOffsetsWithRange protocol.
	SetMeshBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)

	// SetMeshBytesLengthAtIndex protocol.
	SetMeshBytesLengthAtIndex(bytes []byte, index uint64)

	// SetMeshIntersectionFunctionTableAtBufferIndex protocol.
	SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)

	// SetMeshIntersectionFunctionTablesWithBufferRange protocol.
	SetMeshIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)

	// SetMeshSamplerStateAtIndex protocol.
	SetMeshSamplerStateAtIndex(state objectivec.IObject, index uint64)

	// SetMeshSamplerStateLodMinClampLodMaxClampAtIndex protocol.
	SetMeshSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)

	// SetMeshSamplerStatesLodMinClampsLodMaxClampsWithRange protocol.
	SetMeshSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange)

	// SetMeshSamplerStatesWithRange protocol.
	SetMeshSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)

	// SetMeshTextureAtIndex protocol.
	SetMeshTextureAtIndex(texture objectivec.IObject, index uint64)

	// SetMeshTexturesWithRange protocol.
	SetMeshTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)

	// SetMeshVisibleFunctionTableAtBufferIndex protocol.
	SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)

	// SetMeshVisibleFunctionTablesWithBufferRange protocol.
	SetMeshVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)

	// SetObjectAccelerationStructureAtBufferIndex protocol.
	SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)

	// SetObjectBufferOffsetAtIndex protocol.
	SetObjectBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetObjectBufferOffsetAtIndex protocol.
	SetObjectBufferOffsetAtIndex(offset uint64, index uint64)

	// SetObjectBuffersOffsetsWithRange protocol.
	SetObjectBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)

	// SetObjectBytesLengthAtIndex protocol.
	SetObjectBytesLengthAtIndex(bytes []byte, index uint64)

	// SetObjectIntersectionFunctionTableAtBufferIndex protocol.
	SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)

	// SetObjectIntersectionFunctionTablesWithBufferRange protocol.
	SetObjectIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)

	// SetObjectSamplerStateAtIndex protocol.
	SetObjectSamplerStateAtIndex(state objectivec.IObject, index uint64)

	// SetObjectSamplerStateLodMinClampLodMaxClampAtIndex protocol.
	SetObjectSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)

	// SetObjectSamplerStatesLodMinClampsLodMaxClampsWithRange protocol.
	SetObjectSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange)

	// SetObjectSamplerStatesWithRange protocol.
	SetObjectSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)

	// SetObjectTextureAtIndex protocol.
	SetObjectTextureAtIndex(texture objectivec.IObject, index uint64)

	// SetObjectTexturesWithRange protocol.
	SetObjectTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)

	// SetObjectThreadgroupMemoryLengthAtIndex protocol.
	SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64)

	// SetObjectVisibleFunctionTableAtBufferIndex protocol.
	SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)

	// SetObjectVisibleFunctionTablesWithBufferRange protocol.
	SetObjectVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)

	// SetPointSize protocol.
	SetPointSize(size float32)

	// SetPrimitiveRestartEnabled protocol.
	SetPrimitiveRestartEnabled(enabled bool)

	// SetPrimitiveRestartEnabledIndex protocol.
	SetPrimitiveRestartEnabledIndex(enabled bool, index uint64)

	// SetProvokingVertexMode protocol.
	SetProvokingVertexMode(mode uint64)

	// SetStencilCleared protocol.
	SetStencilCleared()

	// SetStencilResolveTextureSliceDepthPlaneLevel protocol.
	SetStencilResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64)

	// SetStencilResolveTextureSliceDepthPlaneLevelYInvert protocol.
	SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)

	// SetToolsDispatchBufferSPIAtIndexStages protocol.
	SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64)

	// SetTransformFeedbackState protocol.
	SetTransformFeedbackState(state uint64)

	// SetTriangleFrontFillModeBackFillMode protocol.
	SetTriangleFrontFillModeBackFillMode(mode uint64, mode2 uint64)

	// SetVertexAmplificationModeValue protocol.
	SetVertexAmplificationModeValue(mode uint64, value uint64)

	// SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex protocol.
	SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)

	// SetViewportTransformEnabled protocol.
	SetViewportTransformEnabled(enabled bool)

	// UseResidencySet protocol.
	UseResidencySet(set objectivec.IObject)

	// UseResidencySetsCount protocol.
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)

	// UseResourceGroupUsageStages protocol.
	UseResourceGroupUsageStages(group objectivec.IObject, usage uint64, stages uint64)
}

// MTLRenderCommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTLRenderCommandEncoderSPI protocol.
type MTLRenderCommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTLRenderCommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLRenderCommandEncoderSPIObjectFromID constructs a [MTLRenderCommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLRenderCommandEncoderSPIObjectFromID(id objc.ID) MTLRenderCommandEncoderSPIObject {
	return MTLRenderCommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLRenderCommandEncoderSPIObject) EnableNullBufferBinds(binds bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enableNullBufferBinds:"), binds)
}
func (o MTLRenderCommandEncoderSPIObject) IsMemorylessRender() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isMemorylessRender"))
	return rv
}
func (o MTLRenderCommandEncoderSPIObject) ResetTileCondition() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetTileCondition"))
}
func (o MTLRenderCommandEncoderSPIObject) SetAlphaTestReferenceValue(value float32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setAlphaTestReferenceValue:"), value)
}
func (o MTLRenderCommandEncoderSPIObject) SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setClipPlane:p2:p3:p4:atIndex:"), plane, p2, p3, p4, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetColorResolveTextureSliceDepthPlaneLevelAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorResolveTexture:slice:depthPlane:level:atIndex:"), texture, slice, plane, level, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorResolveTexture:slice:depthPlane:level:yInvert:atIndex:"), texture, slice, plane, level, invert, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetCommandDataCorruptModeSPI(spi uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCommandDataCorruptModeSPI:"), spi)
}
func (o MTLRenderCommandEncoderSPIObject) SetDepthCleared() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthCleared"))
}
func (o MTLRenderCommandEncoderSPIObject) SetDepthClipModeSPI(spi uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthClipModeSPI:"), spi)
}
func (o MTLRenderCommandEncoderSPIObject) SetDepthResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthResolveTexture:slice:depthPlane:level:"), texture, slice, plane, level)
}
func (o MTLRenderCommandEncoderSPIObject) SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (o MTLRenderCommandEncoderSPIObject) SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFragmentSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFragmentTexture:atTextureIndex:samplerState:atSamplerIndex:"), texture, index, state, index2)
}
func (o MTLRenderCommandEncoderSPIObject) SetLineWidth(width float32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLineWidth:"), width)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshAccelerationStructure:atBufferIndex:"), structure, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshBufferOffset:atIndex:"), offset, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshSamplerState:atIndex:"), state, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshTexture:atIndex:"), texture, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetMeshVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectAccelerationStructure:atBufferIndex:"), structure, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectBufferOffset:atIndex:"), offset, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectSamplerState:atIndex:"), state, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectTexture:atIndex:"), texture, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectThreadgroupMemoryLength:atIndex:"), length, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetObjectVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (o MTLRenderCommandEncoderSPIObject) SetPointSize(size float32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPointSize:"), size)
}
func (o MTLRenderCommandEncoderSPIObject) SetPrimitiveRestartEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPrimitiveRestartEnabled:"), enabled)
}
func (o MTLRenderCommandEncoderSPIObject) SetPrimitiveRestartEnabledIndex(enabled bool, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPrimitiveRestartEnabled:index:"), enabled, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetProvokingVertexMode(mode uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProvokingVertexMode:"), mode)
}
func (o MTLRenderCommandEncoderSPIObject) SetStencilCleared() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStencilCleared"))
}
func (o MTLRenderCommandEncoderSPIObject) SetStencilResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStencilResolveTexture:slice:depthPlane:level:"), texture, slice, plane, level)
}
func (o MTLRenderCommandEncoderSPIObject) SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStencilResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (o MTLRenderCommandEncoderSPIObject) SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:stages:"), spi, index, stages)
}
func (o MTLRenderCommandEncoderSPIObject) SetTransformFeedbackState(state uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTransformFeedbackState:"), state)
}
func (o MTLRenderCommandEncoderSPIObject) SetTriangleFrontFillModeBackFillMode(mode uint64, mode2 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTriangleFrontFillMode:backFillMode:"), mode, mode2)
}
func (o MTLRenderCommandEncoderSPIObject) SetVertexAmplificationModeValue(mode uint64, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVertexAmplificationMode:value:"), mode, value)
}
func (o MTLRenderCommandEncoderSPIObject) SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVertexSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (o MTLRenderCommandEncoderSPIObject) SetViewportTransformEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setViewportTransformEnabled:"), enabled)
}
func (o MTLRenderCommandEncoderSPIObject) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySet:"), set)
}
func (o MTLRenderCommandEncoderSPIObject) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
func (o MTLRenderCommandEncoderSPIObject) UseResourceGroupUsageStages(group objectivec.IObject, usage uint64, stages uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResourceGroup:usage:stages:"), group, usage, stages)
}

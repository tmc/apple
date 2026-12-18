// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLDeserializerRenderDecoder] class.
var (
	_MTLDeserializerRenderDecoderClass     MTLDeserializerRenderDecoderClass
	_MTLDeserializerRenderDecoderClassOnce sync.Once
)

func getMTLDeserializerRenderDecoderClass() MTLDeserializerRenderDecoderClass {
	_MTLDeserializerRenderDecoderClassOnce.Do(func() {
		_MTLDeserializerRenderDecoderClass = MTLDeserializerRenderDecoderClass{class: objc.GetClass("MTLDeserializerRenderDecoder")}
	})
	return _MTLDeserializerRenderDecoderClass
}

// GetMTLDeserializerRenderDecoderClass returns the class object for MTLDeserializerRenderDecoder.
func GetMTLDeserializerRenderDecoderClass() MTLDeserializerRenderDecoderClass {
	return getMTLDeserializerRenderDecoderClass()
}

type MTLDeserializerRenderDecoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLDeserializerRenderDecoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLDeserializerRenderDecoderClass) Alloc() MTLDeserializerRenderDecoder {
	rv := objc.SendIfResponds[MTLDeserializerRenderDecoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives16_2WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives64_2WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedPrimitives16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedPrimitives64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedPatches16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedPatches64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedPatchesIndirectWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedPrimitives16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedPrimitives64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawIndexedPrimitivesIndirectWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawInstancedBasePrimitives16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawInstancedBasePrimitives64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawInstancedPrimitives16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawInstancedPrimitives64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawPatches16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawPatches64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawPatchesIndirectWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawPrimitives16WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawPrimitives64WithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeDrawPrimitivesIndirectWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeExecuteCommandsInBufferWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeExecuteCommandsInBufferRangedWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeRenderBarrierResourcesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeRenderBarrierScopeWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeRenderUpdateFenceWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeRenderWaitForFenceWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetAlphaTestReferenceValueWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetBlendColorWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetClipPlaneWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetColorResolveTextureWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetColorStoreActionWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetColorStoreActionOptionsWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetCullModeWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetDepthBiasWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetDepthClearedWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetDepthClipModeWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetDepthResolveTextureWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetDepthStencilStateWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetDepthStoreActionWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetDepthStoreActionOptionsWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetFragmentBufferOffsetWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetFragmentBuffersWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetFragmentSamplerStateWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetFragmentSamplerStatesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetFragmentSamplerStatesLODClampWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetFragmentTexturesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetFrontFacingWindingWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetLineWidthWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetPointSizeWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetPrimitiveRestartIndexEnabledWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetProvokingVertexModeWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetRenderPipelineStateWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetScissorRectWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetScissorRectsWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetStencilClearedWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetStencilRefWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetStencilResolveTextureWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetStencilStoreActionWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetStencilStoreActionOptionsWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetTesselationFactorBufferWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetTesselationFactorScaleWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetTransformFeedbackStateWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetTriangleFillModeWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetTriangleFillModeFrontBackWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetVertexBufferOffsetWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetVertexBuffersWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetVertexSamplerStateWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetVertexSamplerStatesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetVertexSamplerStatesLODClampWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetVertexTexturesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetViewportWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetViewportTransformEnabledWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetViewportsWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeSetVisibilityResultModeWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeTextureBarrierWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeUseHeapsWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeUseHeapsWithStagesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeUseResourcesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeUseResourcesWithStagesWithIterator]
//   - [MTLDeserializerRenderDecoder.DecodeWithHeaderWithIterator]
//   - [MTLDeserializerRenderDecoder.Fault]
//   - [MTLDeserializerRenderDecoder.NewDescriptor]
//   - [MTLDeserializerRenderDecoder.NewDescriptorFromVersion1WithIterator]
//   - [MTLDeserializerRenderDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [MTLDeserializerRenderDecoder.ReadVariableCommandWithIteratorMaxExpectedSizeInto]
//   - [MTLDeserializerRenderDecoder.Type]
//   - [MTLDeserializerRenderDecoder.InitWithDeserializerCommandBuffer]
//   - [MTLDeserializerRenderDecoder.DebugDescription]
//   - [MTLDeserializerRenderDecoder.Description]
//   - [MTLDeserializerRenderDecoder.Hash]
//   - [MTLDeserializerRenderDecoder.Superclass]
type MTLDeserializerRenderDecoder struct {
	objectivec.Object
}

// MTLDeserializerRenderDecoderFromID constructs a [MTLDeserializerRenderDecoder] from an objc.ID.
func MTLDeserializerRenderDecoderFromID(id objc.ID) MTLDeserializerRenderDecoder {
	return MTLDeserializerRenderDecoder{objectivec.Object{ID: id}}
}

// Ensure MTLDeserializerRenderDecoder implements IMTLDeserializerRenderDecoder.
var _ IMTLDeserializerRenderDecoder = MTLDeserializerRenderDecoder{}

// An interface definition for the [MTLDeserializerRenderDecoder] class.
//
// # Methods
//
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives16_2WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedBasePrimitives64_2WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedPrimitives16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedInstancedPrimitives64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedPatches16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedPatches64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedPatchesIndirectWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedPrimitives16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedPrimitives64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawIndexedPrimitivesIndirectWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawInstancedBasePrimitives16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawInstancedBasePrimitives64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawInstancedPrimitives16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawInstancedPrimitives64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawPatches16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawPatches64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawPatchesIndirectWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawPrimitives16WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawPrimitives64WithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeDrawPrimitivesIndirectWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeExecuteCommandsInBufferWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeExecuteCommandsInBufferRangedWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeRenderBarrierResourcesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeRenderBarrierScopeWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeRenderUpdateFenceWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeRenderWaitForFenceWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetAlphaTestReferenceValueWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetBlendColorWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetClipPlaneWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetColorResolveTextureWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetColorStoreActionWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetColorStoreActionOptionsWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetCullModeWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetDepthBiasWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetDepthClearedWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetDepthClipModeWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetDepthResolveTextureWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetDepthStencilStateWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetDepthStoreActionWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetDepthStoreActionOptionsWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetFragmentBufferOffsetWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetFragmentBuffersWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetFragmentSamplerStateWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetFragmentSamplerStatesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetFragmentSamplerStatesLODClampWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetFragmentTexturesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetFrontFacingWindingWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetLineWidthWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetPointSizeWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetPrimitiveRestartIndexEnabledWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetProvokingVertexModeWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetRenderPipelineStateWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetScissorRectWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetScissorRectsWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetStencilClearedWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetStencilRefWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetStencilResolveTextureWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetStencilStoreActionWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetStencilStoreActionOptionsWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetTesselationFactorBufferWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetTesselationFactorScaleWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetTransformFeedbackStateWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetTriangleFillModeWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetTriangleFillModeFrontBackWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetVertexBufferOffsetWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetVertexBuffersWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetVertexSamplerStateWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetVertexSamplerStatesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetVertexSamplerStatesLODClampWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetVertexTexturesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetViewportWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetViewportTransformEnabledWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetViewportsWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeSetVisibilityResultModeWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeTextureBarrierWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeUseHeapsWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeUseHeapsWithStagesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeUseResourcesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeUseResourcesWithStagesWithIterator]
//   - [IMTLDeserializerRenderDecoder.DecodeWithHeaderWithIterator]
//   - [IMTLDeserializerRenderDecoder.Fault]
//   - [IMTLDeserializerRenderDecoder.NewDescriptor]
//   - [IMTLDeserializerRenderDecoder.NewDescriptorFromVersion1WithIterator]
//   - [IMTLDeserializerRenderDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [IMTLDeserializerRenderDecoder.ReadVariableCommandWithIteratorMaxExpectedSizeInto]
//   - [IMTLDeserializerRenderDecoder.Type]
//   - [IMTLDeserializerRenderDecoder.InitWithDeserializerCommandBuffer]
//   - [IMTLDeserializerRenderDecoder.DebugDescription]
//   - [IMTLDeserializerRenderDecoder.Description]
//   - [IMTLDeserializerRenderDecoder.Hash]
//   - [IMTLDeserializerRenderDecoder.Superclass]
type IMTLDeserializerRenderDecoder interface {
	objectivec.IObject

	// Topic: Methods

	DecodeDrawIndexedInstancedBasePrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedInstancedBasePrimitives16_2WithIterator(primitives16_2 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedInstancedBasePrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedInstancedBasePrimitives64_2WithIterator(primitives64_2 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedInstancedPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedInstancedPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedPatches16WithIterator(patches16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedPatches64WithIterator(patches64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedPatchesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawIndexedPrimitivesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawInstancedBasePrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawInstancedBasePrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawInstancedPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawInstancedPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawPatches16WithIterator(patches16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawPatches64WithIterator(patches64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawPatchesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject)
	DecodeDrawPrimitivesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject)
	DecodeExecuteCommandsInBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject)
	DecodeExecuteCommandsInBufferRangedWithIterator(ranged unsafe.Pointer, iterator objectivec.IObject)
	DecodeRenderBarrierResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject)
	DecodeRenderBarrierScopeWithIterator(scope unsafe.Pointer, iterator objectivec.IObject)
	DecodeRenderUpdateFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject)
	DecodeRenderWaitForFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetAlphaTestReferenceValueWithIterator(value unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetBlendColorWithIterator(color unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetClipPlaneWithIterator(plane unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetColorResolveTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetColorStoreActionWithIterator(action unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetColorStoreActionOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetCullModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetDepthBiasWithIterator(bias unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetDepthClearedWithIterator(cleared unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetDepthClipModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetDepthResolveTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetDepthStencilStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetDepthStoreActionWithIterator(action unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetDepthStoreActionOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetFragmentBufferOffsetWithIterator(offset unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetFragmentBuffersWithIterator(buffers unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetFragmentSamplerStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetFragmentSamplerStatesWithIterator(states unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetFragmentSamplerStatesLODClampWithIterator(lODClamp unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetFragmentTexturesWithIterator(textures unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetFrontFacingWindingWithIterator(winding unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetLineWidthWithIterator(width unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetPointSizeWithIterator(size unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetPrimitiveRestartIndexEnabledWithIterator(enabled unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetProvokingVertexModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetRenderPipelineStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetScissorRectWithIterator(rect unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetScissorRectsWithIterator(rects unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetStencilClearedWithIterator(cleared unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetStencilRefWithIterator(ref unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetStencilResolveTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetStencilStoreActionWithIterator(action unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetStencilStoreActionOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetTesselationFactorBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetTesselationFactorScaleWithIterator(scale unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetTransformFeedbackStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetTriangleFillModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetTriangleFillModeFrontBackWithIterator(back unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetVertexBufferOffsetWithIterator(offset unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetVertexBuffersWithIterator(buffers unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetVertexSamplerStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetVertexSamplerStatesWithIterator(states unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetVertexSamplerStatesLODClampWithIterator(lODClamp unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetVertexTexturesWithIterator(textures unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetViewportWithIterator(viewport unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetViewportTransformEnabledWithIterator(enabled unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetViewportsWithIterator(viewports unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetVisibilityResultModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject)
	DecodeTextureBarrierWithIterator(barrier unsafe.Pointer, iterator objectivec.IObject)
	DecodeUseHeapsWithIterator(heaps unsafe.Pointer, iterator objectivec.IObject)
	DecodeUseHeapsWithStagesWithIterator(stages unsafe.Pointer, iterator objectivec.IObject)
	DecodeUseResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject)
	DecodeUseResourcesWithStagesWithIterator(stages unsafe.Pointer, iterator objectivec.IObject)
	DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject)
	Fault()
	NewDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewDescriptorFromVersion1WithIterator(version1 unsafe.Pointer, iterator objectivec.IObject) objectivec.IObject
	ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer)
	ReadVariableCommandWithIteratorMaxExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer)
	Type() byte
	InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerRenderDecoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (m MTLDeserializerRenderDecoder) Init() MTLDeserializerRenderDecoder {
	rv := objc.SendIfResponds[MTLDeserializerRenderDecoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLDeserializerRenderDecoder) Autorelease() MTLDeserializerRenderDecoder {
	rv := objc.SendIfResponds[MTLDeserializerRenderDecoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLDeserializerRenderDecoder creates a new MTLDeserializerRenderDecoder instance.
func NewMTLDeserializerRenderDecoder() MTLDeserializerRenderDecoder {
	class := getMTLDeserializerRenderDecoderClass()
	rv := objc.SendIfResponds[MTLDeserializerRenderDecoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMTLDeserializerRenderDecoderWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerRenderDecoder {
	instance := getMTLDeserializerRenderDecoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDeserializer:commandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLDeserializerRenderDecoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return MTLDeserializerRenderDecoderFromID(rv)
}

func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedInstancedBasePrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedInstancedBasePrimitives16:withIterator:"), primitives16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedInstancedBasePrimitives16_2WithIterator(primitives16_2 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedInstancedBasePrimitives16_2:withIterator:"), primitives16_2, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedInstancedBasePrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedInstancedBasePrimitives64:withIterator:"), primitives64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedInstancedBasePrimitives64_2WithIterator(primitives64_2 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedInstancedBasePrimitives64_2:withIterator:"), primitives64_2, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedInstancedPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedInstancedPrimitives16:withIterator:"), primitives16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedInstancedPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedInstancedPrimitives64:withIterator:"), primitives64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedPatches16WithIterator(patches16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedPatches16:withIterator:"), patches16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedPatches64WithIterator(patches64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedPatches64:withIterator:"), patches64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedPatchesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedPatchesIndirect:withIterator:"), indirect, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedPrimitives16:withIterator:"), primitives16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedPrimitives64:withIterator:"), primitives64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawIndexedPrimitivesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawIndexedPrimitivesIndirect:withIterator:"), indirect, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawInstancedBasePrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawInstancedBasePrimitives16:withIterator:"), primitives16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawInstancedBasePrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawInstancedBasePrimitives64:withIterator:"), primitives64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawInstancedPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawInstancedPrimitives16:withIterator:"), primitives16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawInstancedPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawInstancedPrimitives64:withIterator:"), primitives64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawPatches16WithIterator(patches16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawPatches16:withIterator:"), patches16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawPatches64WithIterator(patches64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawPatches64:withIterator:"), patches64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawPatchesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawPatchesIndirect:withIterator:"), indirect, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawPrimitives16WithIterator(primitives16 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawPrimitives16:withIterator:"), primitives16, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawPrimitives64WithIterator(primitives64 unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawPrimitives64:withIterator:"), primitives64, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeDrawPrimitivesIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeDrawPrimitivesIndirect:withIterator:"), indirect, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeExecuteCommandsInBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeExecuteCommandsInBuffer:withIterator:"), buffer, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeExecuteCommandsInBufferRangedWithIterator(ranged unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeExecuteCommandsInBufferRanged:withIterator:"), ranged, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeRenderBarrierResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeRenderBarrierResources:withIterator:"), resources, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeRenderBarrierScopeWithIterator(scope unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeRenderBarrierScope:withIterator:"), scope, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeRenderUpdateFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeRenderUpdateFence:withIterator:"), fence, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeRenderWaitForFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeRenderWaitForFence:withIterator:"), fence, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetAlphaTestReferenceValueWithIterator(value unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetAlphaTestReferenceValue:withIterator:"), value, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetBlendColorWithIterator(color unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetBlendColor:withIterator:"), color, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetClipPlaneWithIterator(plane unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetClipPlane:withIterator:"), plane, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetColorResolveTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetColorResolveTexture:withIterator:"), texture, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetColorStoreActionWithIterator(action unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetColorStoreAction:withIterator:"), action, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetColorStoreActionOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetColorStoreActionOptions:withIterator:"), options, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetCullModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetCullMode:withIterator:"), mode, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetDepthBiasWithIterator(bias unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetDepthBias:withIterator:"), bias, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetDepthClearedWithIterator(cleared unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetDepthCleared:withIterator:"), cleared, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetDepthClipModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetDepthClipMode:withIterator:"), mode, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetDepthResolveTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetDepthResolveTexture:withIterator:"), texture, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetDepthStencilStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetDepthStencilState:withIterator:"), state, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetDepthStoreActionWithIterator(action unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetDepthStoreAction:withIterator:"), action, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetDepthStoreActionOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetDepthStoreActionOptions:withIterator:"), options, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetFragmentBufferOffsetWithIterator(offset unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetFragmentBufferOffset:withIterator:"), offset, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetFragmentBuffersWithIterator(buffers unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetFragmentBuffers:withIterator:"), buffers, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetFragmentSamplerStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetFragmentSamplerState:withIterator:"), state, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetFragmentSamplerStatesWithIterator(states unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetFragmentSamplerStates:withIterator:"), states, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetFragmentSamplerStatesLODClampWithIterator(lODClamp unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetFragmentSamplerStatesLODClamp:withIterator:"), lODClamp, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetFragmentTexturesWithIterator(textures unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetFragmentTextures:withIterator:"), textures, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetFrontFacingWindingWithIterator(winding unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetFrontFacingWinding:withIterator:"), winding, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetLineWidthWithIterator(width unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetLineWidth:withIterator:"), width, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetPointSizeWithIterator(size unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetPointSize:withIterator:"), size, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetPrimitiveRestartIndexEnabledWithIterator(enabled unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetPrimitiveRestartIndexEnabled:withIterator:"), enabled, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetProvokingVertexModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetProvokingVertexMode:withIterator:"), mode, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetRenderPipelineStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetRenderPipelineState:withIterator:"), state, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetScissorRectWithIterator(rect unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetScissorRect:withIterator:"), rect, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetScissorRectsWithIterator(rects unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetScissorRects:withIterator:"), rects, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetStencilClearedWithIterator(cleared unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetStencilCleared:withIterator:"), cleared, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetStencilRefWithIterator(ref unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetStencilRef:withIterator:"), ref, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetStencilResolveTextureWithIterator(texture unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetStencilResolveTexture:withIterator:"), texture, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetStencilStoreActionWithIterator(action unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetStencilStoreAction:withIterator:"), action, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetStencilStoreActionOptionsWithIterator(options unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetStencilStoreActionOptions:withIterator:"), options, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetTesselationFactorBufferWithIterator(buffer unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetTesselationFactorBuffer:withIterator:"), buffer, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetTesselationFactorScaleWithIterator(scale unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetTesselationFactorScale:withIterator:"), scale, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetTransformFeedbackStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetTransformFeedbackState:withIterator:"), state, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetTriangleFillModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetTriangleFillMode:withIterator:"), mode, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetTriangleFillModeFrontBackWithIterator(back unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetTriangleFillModeFrontBack:withIterator:"), back, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetVertexBufferOffsetWithIterator(offset unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetVertexBufferOffset:withIterator:"), offset, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetVertexBuffersWithIterator(buffers unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetVertexBuffers:withIterator:"), buffers, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetVertexSamplerStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetVertexSamplerState:withIterator:"), state, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetVertexSamplerStatesWithIterator(states unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetVertexSamplerStates:withIterator:"), states, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetVertexSamplerStatesLODClampWithIterator(lODClamp unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetVertexSamplerStatesLODClamp:withIterator:"), lODClamp, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetVertexTexturesWithIterator(textures unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetVertexTextures:withIterator:"), textures, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetViewportWithIterator(viewport unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetViewport:withIterator:"), viewport, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetViewportTransformEnabledWithIterator(enabled unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetViewportTransformEnabled:withIterator:"), enabled, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetViewportsWithIterator(viewports unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetViewports:withIterator:"), viewports, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeSetVisibilityResultModeWithIterator(mode unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSetVisibilityResultMode:withIterator:"), mode, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeTextureBarrierWithIterator(barrier unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeTextureBarrier:withIterator:"), barrier, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeUseHeapsWithIterator(heaps unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeUseHeaps:withIterator:"), heaps, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeUseHeapsWithStagesWithIterator(stages unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeUseHeapsWithStages:withIterator:"), stages, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeUseResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeUseResources:withIterator:"), resources, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeUseResourcesWithStagesWithIterator(stages unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeUseResourcesWithStages:withIterator:"), stages, iterator)
}
func (m MTLDeserializerRenderDecoder) DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeWithHeader:withIterator:"), header, iterator)
}
func (m MTLDeserializerRenderDecoder) Fault() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("fault"))
}
func (m MTLDeserializerRenderDecoder) NewDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerRenderDecoder) NewDescriptorFromVersion1WithIterator(version1 unsafe.Pointer, iterator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newDescriptorFromVersion1:withIterator:"), version1, iterator)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializerRenderDecoder) ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("readCommand:withIterator:expectedSize:into:"), command, iterator, size, into)
}
func (m MTLDeserializerRenderDecoder) ReadVariableCommandWithIteratorMaxExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("readVariableCommand:withIterator:maxExpectedSize:into:"), command, iterator, size, into)
}
func (m MTLDeserializerRenderDecoder) InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerRenderDecoder {
	rv := objc.SendIfResponds[MTLDeserializerRenderDecoder](m.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return rv
}

func (m MTLDeserializerRenderDecoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerRenderDecoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerRenderDecoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLDeserializerRenderDecoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
func (m MTLDeserializerRenderDecoder) Type() byte {
	rv := objc.SendIfResponds[byte](m.ID, objc.Sel("type"))
	return rv
}

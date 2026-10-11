// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLSerializerRenderCommandEncoder] class.
var (
	_MTLSerializerRenderCommandEncoderClass     MTLSerializerRenderCommandEncoderClass
	_MTLSerializerRenderCommandEncoderClassOnce sync.Once
)

func getMTLSerializerRenderCommandEncoderClass() MTLSerializerRenderCommandEncoderClass {
	_MTLSerializerRenderCommandEncoderClassOnce.Do(func() {
		_MTLSerializerRenderCommandEncoderClass = MTLSerializerRenderCommandEncoderClass{class: objc.GetClass("MTLSerializerRenderCommandEncoder")}
	})
	return _MTLSerializerRenderCommandEncoderClass
}

// GetMTLSerializerRenderCommandEncoderClass returns the class object for MTLSerializerRenderCommandEncoder.
func GetMTLSerializerRenderCommandEncoderClass() MTLSerializerRenderCommandEncoderClass {
	return getMTLSerializerRenderCommandEncoderClass()
}

type MTLSerializerRenderCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLSerializerRenderCommandEncoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLSerializerRenderCommandEncoderClass) Alloc() MTLSerializerRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerRenderCommandEncoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLSerializerRenderCommandEncoder.GetType]
//   - [MTLSerializerRenderCommandEncoder.SetLineWidth]
//   - [MTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetPointSize]
//   - [MTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [MTLSerializerRenderCommandEncoder.MemoryBarrierWithScopeAfterStagesBeforeStages]
//   - [MTLSerializerRenderCommandEncoder.SetStencilStoreAction]
//   - [MTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.IsMemorylessRender]
//   - [MTLSerializerRenderCommandEncoder.SetDepthStoreAction]
//   - [MTLSerializerRenderCommandEncoder.UseResourcesCountUsageStages]
//   - [MTLSerializerRenderCommandEncoder.MemoryBarrierWithResourcesCountAfterStagesBeforeStages]
//   - [MTLSerializerRenderCommandEncoder.FlushWrites]
//   - [MTLSerializerRenderCommandEncoder.SetMeshAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.UseHeapStages]
//   - [MTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [MTLSerializerRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.WaitForFenceBeforeStages]
//   - [MTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.TextureBarrier]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.UseHeapsCountStages]
//   - [MTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetStencilCleared]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetDepthCleared]
//   - [MTLSerializerRenderCommandEncoder.UpdateFenceAfterStages]
//   - [MTLSerializerRenderCommandEncoder.SetDepthClipModeSPI]
//   - [MTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [MTLSerializerRenderCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [MTLSerializerRenderCommandEncoder.UseResourceUsageStages]
//   - [MTLSerializerRenderCommandEncoder.SetVertexAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetViewport]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetObjectAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetScissorRect]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStatesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [MTLSerializerRenderCommandEncoder.AddSplitHandler]
//   - [MTLSerializerRenderCommandEncoder.DispatchThreadsPerTile]
//   - [MTLSerializerRenderCommandEncoder.DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerRenderCommandEncoder.DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance]
//   - [MTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset]
//   - [MTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount]
//   - [MTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance]
//   - [MTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerRenderCommandEncoder.DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerRenderCommandEncoder.DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance]
//   - [MTLSerializerRenderCommandEncoder.DrawPrimitivesIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerRenderCommandEncoder.DrawPrimitivesVertexStartVertexCount]
//   - [MTLSerializerRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCount]
//   - [MTLSerializerRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [MTLSerializerRenderCommandEncoder.SetAlphaTestReferenceValue]
//   - [MTLSerializerRenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [MTLSerializerRenderCommandEncoder.SetClipPlaneP2P3P4AtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetCullMode]
//   - [MTLSerializerRenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [MTLSerializerRenderCommandEncoder.SetDepthClipMode]
//   - [MTLSerializerRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevelYInvert]
//   - [MTLSerializerRenderCommandEncoder.SetDepthStencilState]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBufferWithOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBufferOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBuffersOffsetsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBytesLengthAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStateAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentTextureAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentTexturesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFrontFacingWinding]
//   - [MTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabled]
//   - [MTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabledIndex]
//   - [MTLSerializerRenderCommandEncoder.SetProvokingVertexMode]
//   - [MTLSerializerRenderCommandEncoder.SetRenderPipelineState]
//   - [MTLSerializerRenderCommandEncoder.SetScissorRectsCount]
//   - [MTLSerializerRenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [MTLSerializerRenderCommandEncoder.SetStencilReferenceValue]
//   - [MTLSerializerRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevelYInvert]
//   - [MTLSerializerRenderCommandEncoder.SetTessellationFactorBufferOffsetInstanceStride]
//   - [MTLSerializerRenderCommandEncoder.SetTessellationFactorScale]
//   - [MTLSerializerRenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileBufferWithOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileBufferOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileBuffersOffsetsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetTileBytesLengthAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStateAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetTileTextureAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileTexturesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetTransformFeedbackState]
//   - [MTLSerializerRenderCommandEncoder.SetTriangleFillMode]
//   - [MTLSerializerRenderCommandEncoder.SetTriangleFrontFillModeBackFillMode]
//   - [MTLSerializerRenderCommandEncoder.SetVertexAmplificationModeValue]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAttributeStrideAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsAttributeStridesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBytesLengthAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBytesLengthAttributeStrideAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStateAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStatesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexTextureAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexTexturesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetViewportTransformEnabled]
//   - [MTLSerializerRenderCommandEncoder.SetViewportsCount]
//   - [MTLSerializerRenderCommandEncoder.Split]
//   - [MTLSerializerRenderCommandEncoder.AddRenderTargetReferences]
//   - [MTLSerializerRenderCommandEncoder.WriteDescriptor]
//   - [MTLSerializerRenderCommandEncoder.FixStoreActions]
//   - [MTLSerializerRenderCommandEncoder.ForceLoadActions]
//   - [MTLSerializerRenderCommandEncoder.ForceStoreActionsForPosition]
//   - [MTLSerializerRenderCommandEncoder.HandleSplits]
//   - [MTLSerializerRenderCommandEncoder.SetEncoderPosition]
//   - [MTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptor]
//   - [MTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptorSerializer]
//   - [MTLSerializerRenderCommandEncoder.NeedsWrites]
//   - [MTLSerializerRenderCommandEncoder.SetNeedsWrites]
//   - [MTLSerializerRenderCommandEncoder.TileWidth]
//   - [MTLSerializerRenderCommandEncoder.TileHeight]
type MTLSerializerRenderCommandEncoder struct {
	MTLSerializerCommandEncoder
}

// MTLSerializerRenderCommandEncoderFromID constructs a [MTLSerializerRenderCommandEncoder] from an objc.ID.
func MTLSerializerRenderCommandEncoderFromID(id objc.ID) MTLSerializerRenderCommandEncoder {
	return MTLSerializerRenderCommandEncoder{MTLSerializerCommandEncoder: MTLSerializerCommandEncoderFromID(id)}
}

// Ensure MTLSerializerRenderCommandEncoder implements IMTLSerializerRenderCommandEncoder.
var _ IMTLSerializerRenderCommandEncoder = MTLSerializerRenderCommandEncoder{}

// An interface definition for the [MTLSerializerRenderCommandEncoder] class.
//
// # Methods
//
//   - [IMTLSerializerRenderCommandEncoder.GetType]
//   - [IMTLSerializerRenderCommandEncoder.SetLineWidth]
//   - [IMTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetPointSize]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [IMTLSerializerRenderCommandEncoder.MemoryBarrierWithScopeAfterStagesBeforeStages]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilStoreAction]
//   - [IMTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.IsMemorylessRender]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthStoreAction]
//   - [IMTLSerializerRenderCommandEncoder.UseResourcesCountUsageStages]
//   - [IMTLSerializerRenderCommandEncoder.MemoryBarrierWithResourcesCountAfterStagesBeforeStages]
//   - [IMTLSerializerRenderCommandEncoder.FlushWrites]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.UseHeapStages]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [IMTLSerializerRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.WaitForFenceBeforeStages]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.TextureBarrier]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.UseHeapsCountStages]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilCleared]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthCleared]
//   - [IMTLSerializerRenderCommandEncoder.UpdateFenceAfterStages]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthClipModeSPI]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [IMTLSerializerRenderCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [IMTLSerializerRenderCommandEncoder.UseResourceUsageStages]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetViewport]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetScissorRect]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStatesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [IMTLSerializerRenderCommandEncoder.AddSplitHandler]
//   - [IMTLSerializerRenderCommandEncoder.DispatchThreadsPerTile]
//   - [IMTLSerializerRenderCommandEncoder.DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerRenderCommandEncoder.DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance]
//   - [IMTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset]
//   - [IMTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount]
//   - [IMTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance]
//   - [IMTLSerializerRenderCommandEncoder.DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerRenderCommandEncoder.DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerRenderCommandEncoder.DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance]
//   - [IMTLSerializerRenderCommandEncoder.DrawPrimitivesIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerRenderCommandEncoder.DrawPrimitivesVertexStartVertexCount]
//   - [IMTLSerializerRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCount]
//   - [IMTLSerializerRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [IMTLSerializerRenderCommandEncoder.SetAlphaTestReferenceValue]
//   - [IMTLSerializerRenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [IMTLSerializerRenderCommandEncoder.SetClipPlaneP2P3P4AtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetCullMode]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthClipMode]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevelYInvert]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthStencilState]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBufferWithOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBufferOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBuffersOffsetsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBytesLengthAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStateAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentTextureAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentTexturesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFrontFacingWinding]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabled]
//   - [IMTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabledIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetProvokingVertexMode]
//   - [IMTLSerializerRenderCommandEncoder.SetRenderPipelineState]
//   - [IMTLSerializerRenderCommandEncoder.SetScissorRectsCount]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilReferenceValue]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevelYInvert]
//   - [IMTLSerializerRenderCommandEncoder.SetTessellationFactorBufferOffsetInstanceStride]
//   - [IMTLSerializerRenderCommandEncoder.SetTessellationFactorScale]
//   - [IMTLSerializerRenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBufferWithOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBufferOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBuffersOffsetsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBytesLengthAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStateAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTileTextureAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileTexturesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTransformFeedbackState]
//   - [IMTLSerializerRenderCommandEncoder.SetTriangleFillMode]
//   - [IMTLSerializerRenderCommandEncoder.SetTriangleFrontFillModeBackFillMode]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexAmplificationModeValue]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsAttributeStridesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBytesLengthAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBytesLengthAttributeStrideAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStateAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStatesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexTextureAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexTexturesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetViewportTransformEnabled]
//   - [IMTLSerializerRenderCommandEncoder.SetViewportsCount]
//   - [IMTLSerializerRenderCommandEncoder.Split]
//   - [IMTLSerializerRenderCommandEncoder.AddRenderTargetReferences]
//   - [IMTLSerializerRenderCommandEncoder.WriteDescriptor]
//   - [IMTLSerializerRenderCommandEncoder.FixStoreActions]
//   - [IMTLSerializerRenderCommandEncoder.ForceLoadActions]
//   - [IMTLSerializerRenderCommandEncoder.ForceStoreActionsForPosition]
//   - [IMTLSerializerRenderCommandEncoder.HandleSplits]
//   - [IMTLSerializerRenderCommandEncoder.SetEncoderPosition]
//   - [IMTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptor]
//   - [IMTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptorSerializer]
//   - [IMTLSerializerRenderCommandEncoder.NeedsWrites]
//   - [IMTLSerializerRenderCommandEncoder.SetNeedsWrites]
//   - [IMTLSerializerRenderCommandEncoder.TileWidth]
//   - [IMTLSerializerRenderCommandEncoder.TileHeight]
type IMTLSerializerRenderCommandEncoder interface {
	IMTLSerializerCommandEncoder

	// Topic: Methods

	GetType() uint64
	SetLineWidth(width float32)
	SetTileVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetPointSize(size float32)
	SetObjectIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer)
	MemoryBarrierWithScopeAfterStagesBeforeStages(scope uint64, stages uint64, stages2 uint64)
	SetStencilStoreAction(action uint64)
	SetTileIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	SetVertexVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	IsMemorylessRender() bool
	SetDepthStoreAction(action uint64)
	UseResourcesCountUsageStages(resources []objectivec.IObject, count uint64, usage uint64, stages uint64)
	MemoryBarrierWithResourcesCountAfterStagesBeforeStages(resources []objectivec.IObject, count uint64, stages uint64, stages2 uint64)
	FlushWrites()
	SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetTileIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVertexAmplificationCountViewMappings(count uint64, mappings unsafe.Pointer)
	SetFragmentVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	UseHeapStages(heap objectivec.IObject, stages uint64)
	SetVertexIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	SetColorStoreActionOptionsAtIndex(options uint64, index uint64)
	SetFragmentIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	SetDepthStoreActionOptions(options uint64)
	SetColorStoreActionAtIndex(action uint64, index uint64)
	SetTileVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	WaitForFenceBeforeStages(fence objectivec.IObject, stages uint64)
	SetMeshIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	TextureBarrier()
	SetFragmentIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	UseHeapsCountStages(heaps []objectivec.IObject, count uint64, stages uint64)
	SetVertexIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetTileAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetStencilCleared()
	SetFragmentAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetDepthCleared()
	UpdateFenceAfterStages(fence objectivec.IObject, stages uint64)
	SetDepthClipModeSPI(spi uint64)
	SetVertexVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	SetStencilStoreActionOptions(options uint64)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	UseResourceUsageStages(resource objectivec.IObject, usage uint64, stages uint64)
	SetVertexAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetViewport(viewport unsafe.Pointer)
	SetFragmentVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetScissorRect(rect unsafe.Pointer)
	SetVertexBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetTileSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer)
	SetVisibilityResultModeOffset(mode uint64, offset uint64)
	AddSplitHandler(handler unsafe.Pointer)
	DispatchThreadsPerTile(tile unsafe.Pointer)
	DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, buffer3 objectivec.IObject, offset3 uint64)
	DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64)
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64)
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64)
	DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64)
	DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset(primitives uint64, type_ uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64)
	DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64)
	DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64)
	DrawPrimitivesIndirectBufferIndirectBufferOffset(primitives uint64, buffer objectivec.IObject, offset uint64)
	DrawPrimitivesVertexStartVertexCount(primitives uint64, start uint64, count uint64)
	DrawPrimitivesVertexStartVertexCountInstanceCount(primitives uint64, start uint64, count uint64, count2 uint64)
	DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64)
	SetAlphaTestReferenceValue(value float32)
	SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32)
	SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64)
	SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64)
	SetCullMode(mode uint64)
	SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32)
	SetDepthClipMode(mode uint64)
	SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)
	SetDepthStencilState(state objectivec.IObject)
	SetFragmentBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetFragmentBufferOffsetAtIndex(offset uint64, index uint64)
	SetFragmentBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer)
	SetFragmentBytesLengthAtIndex(bytes []byte, index uint64)
	SetFragmentSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)
	SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer)
	SetFragmentSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer)
	SetFragmentTextureAtIndex(texture objectivec.IObject, index uint64)
	SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64)
	SetFragmentTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer)
	SetFrontFacingWinding(winding uint64)
	SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetMeshVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetObjectVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer)
	SetPrimitiveRestartEnabled(enabled bool)
	SetPrimitiveRestartEnabledIndex(enabled bool, index uint64)
	SetProvokingVertexMode(mode uint64)
	SetRenderPipelineState(state objectivec.IObject)
	SetScissorRectsCount(rects unsafe.Pointer, count uint64)
	SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32)
	SetStencilReferenceValue(value uint32)
	SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)
	SetTessellationFactorBufferOffsetInstanceStride(buffer objectivec.IObject, offset uint64, stride uint64)
	SetTessellationFactorScale(scale float32)
	SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64)
	SetTileBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetTileBufferOffsetAtIndex(offset uint64, index uint64)
	SetTileBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer)
	SetTileBytesLengthAtIndex(bytes []byte, index uint64)
	SetTileSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetTileSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer)
	SetTileTextureAtIndex(texture objectivec.IObject, index uint64)
	SetTileTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer)
	SetTransformFeedbackState(state uint64)
	SetTriangleFillMode(mode uint64)
	SetTriangleFrontFillModeBackFillMode(mode uint64, mode2 uint64)
	SetVertexAmplificationModeValue(mode uint64, value uint64)
	SetVertexBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)
	SetVertexBufferOffsetAtIndex(offset uint64, index uint64)
	SetVertexBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64)
	SetVertexBuffersOffsetsAttributeStridesWithRange(buffers []objectivec.IObject, offsets *uint64, strides *uint64, range_ unsafe.Pointer)
	SetVertexBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer)
	SetVertexBytesLengthAtIndex(bytes []byte, index uint64)
	SetVertexBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64)
	SetVertexSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetVertexSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)
	SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer)
	SetVertexSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer)
	SetVertexTextureAtIndex(texture objectivec.IObject, index uint64)
	SetVertexTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer)
	SetViewportTransformEnabled(enabled bool)
	SetViewportsCount(viewports unsafe.Pointer, count uint64)
	Split()
	AddRenderTargetReferences() bool
	WriteDescriptor() bool
	FixStoreActions(actions objectivec.IObject)
	ForceLoadActions()
	ForceStoreActionsForPosition(position uint64)
	HandleSplits() bool
	SetEncoderPosition(position uint64)
	InitWithCommandBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerRenderCommandEncoder
	InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerRenderCommandEncoder
	NeedsWrites() bool
	SetNeedsWrites(value bool)
	TileWidth() uint64
	TileHeight() uint64
}

// Init initializes the instance.
func (m MTLSerializerRenderCommandEncoder) Init() MTLSerializerRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerRenderCommandEncoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLSerializerRenderCommandEncoder) Autorelease() MTLSerializerRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerRenderCommandEncoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLSerializerRenderCommandEncoder creates a new MTLSerializerRenderCommandEncoder instance.
func NewMTLSerializerRenderCommandEncoder() MTLSerializerRenderCommandEncoder {
	class := getMTLSerializerRenderCommandEncoderClass()
	rv := objc.SendIfResponds[MTLSerializerRenderCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSerializerRenderCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func NewSerializerRenderCommandEncoderWithCommandBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:"), buffer, descriptor)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func NewSerializerRenderCommandEncoderWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func NewSerializerRenderCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func (m MTLSerializerRenderCommandEncoder) GetType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("getType"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) SetLineWidth(width float32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setLineWidth:"), width)
}
func (m MTLSerializerRenderCommandEncoder) SetTileVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetPointSize(size float32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setPointSize:"), size)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setObjectIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerRenderCommandEncoder) MemoryBarrierWithScopeAfterStagesBeforeStages(scope uint64, stages uint64, stages2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("memoryBarrierWithScope:afterStages:beforeStages:"), scope, stages, stages2)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilStoreAction(action uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilStoreAction:"), action)
}
func (m MTLSerializerRenderCommandEncoder) SetTileIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setObjectIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) IsMemorylessRender() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isMemorylessRender"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) SetDepthStoreAction(action uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthStoreAction:"), action)
}
func (m MTLSerializerRenderCommandEncoder) UseResourcesCountUsageStages(resources []objectivec.IObject, count uint64, usage uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useResources:count:usage:stages:"), objc.CArray(resources), count, usage, stages)
}
func (m MTLSerializerRenderCommandEncoder) MemoryBarrierWithResourcesCountAfterStagesBeforeStages(resources []objectivec.IObject, count uint64, stages uint64, stages2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("memoryBarrierWithResources:count:afterStages:beforeStages:"), objc.CArray(resources), count, stages, stages2)
}
func (m MTLSerializerRenderCommandEncoder) FlushWrites() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("flushWrites"))
}
func (m MTLSerializerRenderCommandEncoder) SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setMeshAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexAmplificationCountViewMappings(count uint64, mappings unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexAmplificationCount:viewMappings:"), count, mappings)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setMeshIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) UseHeapStages(heap objectivec.IObject, stages uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useHeap:stages:"), heap, stages)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetColorStoreActionOptionsAtIndex(options uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setColorStoreActionOptions:atIndex:"), options, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:indirectBufferOffset:"), buffer, buffer2, offset)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthStoreActionOptions(options uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthStoreActionOptions:"), options)
}
func (m MTLSerializerRenderCommandEncoder) SetColorStoreActionAtIndex(action uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setColorStoreAction:atIndex:"), action, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) WaitForFenceBeforeStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("waitForFence:beforeStages:"), fence, stages)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setMeshIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) TextureBarrier() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("textureBarrier"))
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) UseHeapsCountStages(heaps []objectivec.IObject, count uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useHeaps:count:stages:"), objc.CArray(heaps), count, stages)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilCleared() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilCleared"))
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthCleared() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthCleared"))
}
func (m MTLSerializerRenderCommandEncoder) UpdateFenceAfterStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updateFence:afterStages:"), fence, stages)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthClipModeSPI(spi uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthClipModeSPI:"), spi)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilStoreActionOptions(options uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilStoreActionOptions:"), options)
}
func (m MTLSerializerRenderCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (m MTLSerializerRenderCommandEncoder) UseResourceUsageStages(resource objectivec.IObject, usage uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useResource:usage:stages:"), resource, usage, stages)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetViewport(viewport unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setViewport:"), viewport)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setObjectAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetScissorRect(rect unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setScissorRect:"), rect)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVisibilityResultModeOffset(mode uint64, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVisibilityResultMode:offset:"), mode, offset)
}
func (m MTLSerializerRenderCommandEncoder) AddSplitHandler(handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("addSplitHandler:"), handler)
}
func (m MTLSerializerRenderCommandEncoder) DispatchThreadsPerTile(tile unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dispatchThreadsPerTile:"), tile)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, buffer3 objectivec.IObject, offset3 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawIndexedPatches:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:indirectBuffer:indirectBufferOffset:"), patches, buffer, offset, buffer2, offset2, buffer3, offset3)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawIndexedPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:instanceCount:baseInstance:"), patches, start, count, buffer, offset, buffer2, offset2, count2, instance)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:"), primitives, count, type_, buffer, offset)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:"), primitives, count, type_, buffer, offset, count2)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:baseVertex:baseInstance:"), primitives, count, type_, buffer, offset, count2, vertex, instance)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset(primitives uint64, type_ uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawIndexedPrimitives:indexType:indexBuffer:indexBufferOffset:indirectBuffer:indirectBufferOffset:"), primitives, type_, buffer, offset, buffer2, offset2)
}
func (m MTLSerializerRenderCommandEncoder) DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawPatches:patchIndexBuffer:patchIndexBufferOffset:indirectBuffer:indirectBufferOffset:"), patches, buffer, offset, buffer2, offset2)
}
func (m MTLSerializerRenderCommandEncoder) DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:instanceCount:baseInstance:"), patches, start, count, buffer, offset, count2, instance)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesIndirectBufferIndirectBufferOffset(primitives uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawPrimitives:indirectBuffer:indirectBufferOffset:"), primitives, buffer, offset)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesVertexStartVertexCount(primitives uint64, start uint64, count uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:"), primitives, start, count)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCount(primitives uint64, start uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:"), primitives, start, count, count2)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:baseInstance:"), primitives, start, count, count2, instance)
}
func (m MTLSerializerRenderCommandEncoder) SetAlphaTestReferenceValue(value float32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setAlphaTestReferenceValue:"), value)
}
func (m MTLSerializerRenderCommandEncoder) SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBlendColorRed:green:blue:alpha:"), red, green, blue, alpha)
}
func (m MTLSerializerRenderCommandEncoder) SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setClipPlane:p2:p3:p4:atIndex:"), plane, p2, p3, p4, index)
}
func (m MTLSerializerRenderCommandEncoder) SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setColorResolveTexture:slice:depthPlane:level:yInvert:atIndex:"), texture, slice, plane, level, invert, index)
}
func (m MTLSerializerRenderCommandEncoder) SetCullMode(mode uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setCullMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthBias:slopeScale:clamp:"), bias, scale, clamp)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthClipMode(mode uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthClipMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthStencilState(state objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setDepthStencilState:"), state)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentTexture:atIndex:"), texture, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentTexture:atTextureIndex:samplerState:atSamplerIndex:"), texture, index, state, index2)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFragmentTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFrontFacingWinding(winding uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setFrontFacingWinding:"), winding)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setMeshVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setMeshVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setObjectVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setObjectVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetPrimitiveRestartEnabled(enabled bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setPrimitiveRestartEnabled:"), enabled)
}
func (m MTLSerializerRenderCommandEncoder) SetPrimitiveRestartEnabledIndex(enabled bool, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setPrimitiveRestartEnabled:index:"), enabled, index)
}
func (m MTLSerializerRenderCommandEncoder) SetProvokingVertexMode(mode uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setProvokingVertexMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetRenderPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setRenderPipelineState:"), state)
}
func (m MTLSerializerRenderCommandEncoder) SetScissorRectsCount(rects unsafe.Pointer, count uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setScissorRects:count:"), objc.CArray(rects), count)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilFrontReferenceValue:backReferenceValue:"), value, value2)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilReferenceValue(value uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilReferenceValue:"), value)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setStencilResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (m MTLSerializerRenderCommandEncoder) SetTessellationFactorBufferOffsetInstanceStride(buffer objectivec.IObject, offset uint64, stride uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTessellationFactorBuffer:offset:instanceStride:"), buffer, offset, stride)
}
func (m MTLSerializerRenderCommandEncoder) SetTessellationFactorScale(scale float32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTessellationFactorScale:"), scale)
}
func (m MTLSerializerRenderCommandEncoder) SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setThreadgroupMemoryLength:offset:atIndex:"), length, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTileTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileTexture:atIndex:"), texture, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTileTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTransformFeedbackState(state uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTransformFeedbackState:"), state)
}
func (m MTLSerializerRenderCommandEncoder) SetTriangleFillMode(mode uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTriangleFillMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetTriangleFrontFillModeBackFillMode(mode uint64, mode2 uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTriangleFrontFillMode:backFillMode:"), mode, mode2)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexAmplificationModeValue(mode uint64, value uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexAmplificationMode:value:"), mode, value)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBufferOffset:attributeStride:atIndex:"), offset, stride, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBuffersOffsetsAttributeStridesWithRange(buffers []objectivec.IObject, offsets *uint64, strides *uint64, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBuffers:offsets:attributeStrides:withRange:"), objectivec.IObjectSliceToNSArray(buffers), unsafe.Pointer(offsets), unsafe.Pointer(strides), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexBytes:length:attributeStride:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), stride, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStatesWithRange(states []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexTexture:atIndex:"), texture, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexTexturesWithRange(textures []objectivec.IObject, range_ unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setVertexTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetViewportTransformEnabled(enabled bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setViewportTransformEnabled:"), enabled)
}
func (m MTLSerializerRenderCommandEncoder) SetViewportsCount(viewports unsafe.Pointer, count uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setViewports:count:"), objc.CArray(viewports), count)
}
func (m MTLSerializerRenderCommandEncoder) Split() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("split"))
}
func (m MTLSerializerRenderCommandEncoder) AddRenderTargetReferences() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("addRenderTargetReferences"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) WriteDescriptor() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("writeDescriptor"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) FixStoreActions(actions objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fixStoreActions:"), actions)
}
func (m MTLSerializerRenderCommandEncoder) ForceLoadActions() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("forceLoadActions"))
}
func (m MTLSerializerRenderCommandEncoder) ForceStoreActionsForPosition(position uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("forceStoreActionsForPosition:"), position)
}
func (m MTLSerializerRenderCommandEncoder) HandleSplits() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("handleSplits"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) SetEncoderPosition(position uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setEncoderPosition:"), position)
}
func (m MTLSerializerRenderCommandEncoder) InitWithCommandBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerRenderCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:descriptor:"), buffer, descriptor)
	return rv
}
func (m MTLSerializerRenderCommandEncoder) InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerRenderCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerRenderCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return rv
}

func (m MTLSerializerRenderCommandEncoder) NeedsWrites() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("needsWrites"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) SetNeedsWrites(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNeedsWrites:"), value)
}
func (m MTLSerializerRenderCommandEncoder) TileWidth() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("tileWidth"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) TileHeight() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("tileHeight"))
	return rv
}

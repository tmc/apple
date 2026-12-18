// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [MTLSerializerRenderCommandEncoder.AddRenderTargetReferences]
//   - [MTLSerializerRenderCommandEncoder.AddSplitHandler]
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
//   - [MTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [MTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [MTLSerializerRenderCommandEncoder.FixStoreActions]
//   - [MTLSerializerRenderCommandEncoder.FlushWrites]
//   - [MTLSerializerRenderCommandEncoder.ForceLoadActions]
//   - [MTLSerializerRenderCommandEncoder.ForceStoreActionsForPosition]
//   - [MTLSerializerRenderCommandEncoder.GetType]
//   - [MTLSerializerRenderCommandEncoder.HandleSplits]
//   - [MTLSerializerRenderCommandEncoder.IsMemorylessRender]
//   - [MTLSerializerRenderCommandEncoder.MemoryBarrierWithResourcesCountAfterStagesBeforeStages]
//   - [MTLSerializerRenderCommandEncoder.MemoryBarrierWithScopeAfterStagesBeforeStages]
//   - [MTLSerializerRenderCommandEncoder.NeedsWrites]
//   - [MTLSerializerRenderCommandEncoder.SetNeedsWrites]
//   - [MTLSerializerRenderCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [MTLSerializerRenderCommandEncoder.SetAlphaTestReferenceValue]
//   - [MTLSerializerRenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [MTLSerializerRenderCommandEncoder.SetClipPlaneP2P3P4AtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetCullMode]
//   - [MTLSerializerRenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [MTLSerializerRenderCommandEncoder.SetDepthCleared]
//   - [MTLSerializerRenderCommandEncoder.SetDepthClipMode]
//   - [MTLSerializerRenderCommandEncoder.SetDepthClipModeSPI]
//   - [MTLSerializerRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevelYInvert]
//   - [MTLSerializerRenderCommandEncoder.SetDepthStencilState]
//   - [MTLSerializerRenderCommandEncoder.SetDepthStoreAction]
//   - [MTLSerializerRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [MTLSerializerRenderCommandEncoder.SetEncoderPosition]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBufferWithOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBufferOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBuffersOffsetsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentBytesLengthAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStateAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentTextureAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentTexturesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetFrontFacingWinding]
//   - [MTLSerializerRenderCommandEncoder.SetLineWidth]
//   - [MTLSerializerRenderCommandEncoder.SetMeshAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetObjectAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetPointSize]
//   - [MTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabled]
//   - [MTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabledIndex]
//   - [MTLSerializerRenderCommandEncoder.SetProvokingVertexMode]
//   - [MTLSerializerRenderCommandEncoder.SetRenderPipelineState]
//   - [MTLSerializerRenderCommandEncoder.SetScissorRectsCount]
//   - [MTLSerializerRenderCommandEncoder.SetStencilCleared]
//   - [MTLSerializerRenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [MTLSerializerRenderCommandEncoder.SetStencilReferenceValue]
//   - [MTLSerializerRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevelYInvert]
//   - [MTLSerializerRenderCommandEncoder.SetStencilStoreAction]
//   - [MTLSerializerRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [MTLSerializerRenderCommandEncoder.SetTessellationFactorBufferOffsetInstanceStride]
//   - [MTLSerializerRenderCommandEncoder.SetTessellationFactorScale]
//   - [MTLSerializerRenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileBufferWithOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileBufferOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileBuffersOffsetsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetTileBytesLengthAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStateAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetTileSamplerStatesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetTileTextureAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileTexturesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetTransformFeedbackState]
//   - [MTLSerializerRenderCommandEncoder.SetTriangleFillMode]
//   - [MTLSerializerRenderCommandEncoder.SetTriangleFrontFillModeBackFillMode]
//   - [MTLSerializerRenderCommandEncoder.SetVertexAccelerationStructureAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [MTLSerializerRenderCommandEncoder.SetVertexAmplificationModeValue]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAttributeStrideAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsAttributeStridesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBytesLengthAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexBytesLengthAttributeStrideAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStateAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexSamplerStatesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexTextureAtIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexTexturesWithRange]
//   - [MTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTableAtBufferIndex]
//   - [MTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTablesWithBufferRange]
//   - [MTLSerializerRenderCommandEncoder.SetViewportTransformEnabled]
//   - [MTLSerializerRenderCommandEncoder.SetViewportsCount]
//   - [MTLSerializerRenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [MTLSerializerRenderCommandEncoder.Split]
//   - [MTLSerializerRenderCommandEncoder.TextureBarrier]
//   - [MTLSerializerRenderCommandEncoder.TileHeight]
//   - [MTLSerializerRenderCommandEncoder.TileWidth]
//   - [MTLSerializerRenderCommandEncoder.UpdateFenceAfterStages]
//   - [MTLSerializerRenderCommandEncoder.UseHeapStages]
//   - [MTLSerializerRenderCommandEncoder.UseHeapsCountStages]
//   - [MTLSerializerRenderCommandEncoder.UseResourceUsageStages]
//   - [MTLSerializerRenderCommandEncoder.UseResourcesCountUsageStages]
//   - [MTLSerializerRenderCommandEncoder.WaitForFenceBeforeStages]
//   - [MTLSerializerRenderCommandEncoder.WriteDescriptor]
//   - [MTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptor]
//   - [MTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptorSerializer]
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
//   - [IMTLSerializerRenderCommandEncoder.AddRenderTargetReferences]
//   - [IMTLSerializerRenderCommandEncoder.AddSplitHandler]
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
//   - [IMTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [IMTLSerializerRenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [IMTLSerializerRenderCommandEncoder.FixStoreActions]
//   - [IMTLSerializerRenderCommandEncoder.FlushWrites]
//   - [IMTLSerializerRenderCommandEncoder.ForceLoadActions]
//   - [IMTLSerializerRenderCommandEncoder.ForceStoreActionsForPosition]
//   - [IMTLSerializerRenderCommandEncoder.GetType]
//   - [IMTLSerializerRenderCommandEncoder.HandleSplits]
//   - [IMTLSerializerRenderCommandEncoder.IsMemorylessRender]
//   - [IMTLSerializerRenderCommandEncoder.MemoryBarrierWithResourcesCountAfterStagesBeforeStages]
//   - [IMTLSerializerRenderCommandEncoder.MemoryBarrierWithScopeAfterStagesBeforeStages]
//   - [IMTLSerializerRenderCommandEncoder.NeedsWrites]
//   - [IMTLSerializerRenderCommandEncoder.SetNeedsWrites]
//   - [IMTLSerializerRenderCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [IMTLSerializerRenderCommandEncoder.SetAlphaTestReferenceValue]
//   - [IMTLSerializerRenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [IMTLSerializerRenderCommandEncoder.SetClipPlaneP2P3P4AtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetCullMode]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthCleared]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthClipMode]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthClipModeSPI]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevelYInvert]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthStencilState]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthStoreAction]
//   - [IMTLSerializerRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [IMTLSerializerRenderCommandEncoder.SetEncoderPosition]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBufferWithOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBufferOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBuffersOffsetsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentBytesLengthAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStateAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentSamplerStatesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentTextureAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentTexturesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetFragmentVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetFrontFacingWinding]
//   - [IMTLSerializerRenderCommandEncoder.SetLineWidth]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetMeshVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetObjectVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetPointSize]
//   - [IMTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabled]
//   - [IMTLSerializerRenderCommandEncoder.SetPrimitiveRestartEnabledIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetProvokingVertexMode]
//   - [IMTLSerializerRenderCommandEncoder.SetRenderPipelineState]
//   - [IMTLSerializerRenderCommandEncoder.SetScissorRectsCount]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilCleared]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilReferenceValue]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevelYInvert]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilStoreAction]
//   - [IMTLSerializerRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [IMTLSerializerRenderCommandEncoder.SetTessellationFactorBufferOffsetInstanceStride]
//   - [IMTLSerializerRenderCommandEncoder.SetTessellationFactorScale]
//   - [IMTLSerializerRenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBufferWithOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBufferOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBuffersOffsetsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTileBytesLengthAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStateAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTileSamplerStatesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTileTextureAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileTexturesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetTileVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetTransformFeedbackState]
//   - [IMTLSerializerRenderCommandEncoder.SetTriangleFillMode]
//   - [IMTLSerializerRenderCommandEncoder.SetTriangleFrontFillModeBackFillMode]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexAccelerationStructureAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexAmplificationModeValue]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferWithOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsAttributeStridesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBuffersOffsetsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBytesLengthAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexBytesLengthAttributeStrideAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexIntersectionFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStateAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexSamplerStatesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexTextureAtIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexTexturesWithRange]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTableAtBufferIndex]
//   - [IMTLSerializerRenderCommandEncoder.SetVertexVisibleFunctionTablesWithBufferRange]
//   - [IMTLSerializerRenderCommandEncoder.SetViewportTransformEnabled]
//   - [IMTLSerializerRenderCommandEncoder.SetViewportsCount]
//   - [IMTLSerializerRenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [IMTLSerializerRenderCommandEncoder.Split]
//   - [IMTLSerializerRenderCommandEncoder.TextureBarrier]
//   - [IMTLSerializerRenderCommandEncoder.TileHeight]
//   - [IMTLSerializerRenderCommandEncoder.TileWidth]
//   - [IMTLSerializerRenderCommandEncoder.UpdateFenceAfterStages]
//   - [IMTLSerializerRenderCommandEncoder.UseHeapStages]
//   - [IMTLSerializerRenderCommandEncoder.UseHeapsCountStages]
//   - [IMTLSerializerRenderCommandEncoder.UseResourceUsageStages]
//   - [IMTLSerializerRenderCommandEncoder.UseResourcesCountUsageStages]
//   - [IMTLSerializerRenderCommandEncoder.WaitForFenceBeforeStages]
//   - [IMTLSerializerRenderCommandEncoder.WriteDescriptor]
//   - [IMTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptor]
//   - [IMTLSerializerRenderCommandEncoder.InitWithCommandBufferDescriptorSerializer]
type IMTLSerializerRenderCommandEncoder interface {
	IMTLSerializerCommandEncoder

	// Topic: Methods

	AddRenderTargetReferences() bool
	AddSplitHandler(handler VoidHandler)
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
	ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	FixStoreActions(actions objectivec.IObject)
	FlushWrites()
	ForceLoadActions()
	ForceStoreActionsForPosition(position uint64)
	GetType() uint64
	HandleSplits() bool
	IsMemorylessRender() bool
	MemoryBarrierWithResourcesCountAfterStagesBeforeStages(resources []objectivec.IObject, count uint64, stages uint64, stages2 uint64)
	MemoryBarrierWithScopeAfterStagesBeforeStages(scope uint64, stages uint64, stages2 uint64)
	NeedsWrites() bool
	SetNeedsWrites(value bool)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	SetAlphaTestReferenceValue(value float32)
	SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32)
	SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64)
	SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64)
	SetColorStoreActionAtIndex(action uint64, index uint64)
	SetColorStoreActionOptionsAtIndex(options uint64, index uint64)
	SetCullMode(mode uint64)
	SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32)
	SetDepthCleared()
	SetDepthClipMode(mode uint64)
	SetDepthClipModeSPI(spi uint64)
	SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)
	SetDepthStencilState(state objectivec.IObject)
	SetDepthStoreAction(action uint64)
	SetDepthStoreActionOptions(options uint64)
	SetEncoderPosition(position uint64)
	SetFragmentAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetFragmentBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetFragmentBufferOffsetAtIndex(offset uint64, index uint64)
	SetFragmentBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange)
	SetFragmentBytesLengthAtIndex(bytes []byte, index uint64)
	SetFragmentIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetFragmentIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetFragmentSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)
	SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetFragmentSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange)
	SetFragmentTextureAtIndex(texture objectivec.IObject, index uint64)
	SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64)
	SetFragmentTexturesWithRange(textures *objc.ID, range_ foundation.NSRange)
	SetFragmentVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetFragmentVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetFrontFacingWinding(winding uint64)
	SetLineWidth(width float32)
	SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetMeshIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetMeshVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetObjectIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetObjectVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetPointSize(size float32)
	SetPrimitiveRestartEnabled(enabled bool)
	SetPrimitiveRestartEnabledIndex(enabled bool, index uint64)
	SetProvokingVertexMode(mode uint64)
	SetRenderPipelineState(state objectivec.IObject)
	SetScissorRectsCount(rects unsafe.Pointer, count uint64)
	SetStencilCleared()
	SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32)
	SetStencilReferenceValue(value uint32)
	SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)
	SetStencilStoreAction(action uint64)
	SetStencilStoreActionOptions(options uint64)
	SetTessellationFactorBufferOffsetInstanceStride(buffer objectivec.IObject, offset uint64, stride uint64)
	SetTessellationFactorScale(scale float32)
	SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64)
	SetTileAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetTileBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetTileBufferOffsetAtIndex(offset uint64, index uint64)
	SetTileBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange)
	SetTileBytesLengthAtIndex(bytes []byte, index uint64)
	SetTileIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetTileIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetTileSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetTileSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetTileSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange)
	SetTileTextureAtIndex(texture objectivec.IObject, index uint64)
	SetTileTexturesWithRange(textures *objc.ID, range_ foundation.NSRange)
	SetTileVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetTileVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetTransformFeedbackState(state uint64)
	SetTriangleFillMode(mode uint64)
	SetTriangleFrontFillModeBackFillMode(mode uint64, mode2 uint64)
	SetVertexAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetVertexAmplificationCountViewMappings(count uint64, mappings unsafe.Pointer)
	SetVertexAmplificationModeValue(mode uint64, value uint64)
	SetVertexBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetVertexBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)
	SetVertexBufferOffsetAtIndex(offset uint64, index uint64)
	SetVertexBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64)
	SetVertexBuffersOffsetsAttributeStridesWithRange(buffers *objc.ID, offsets *uint64, strides *uint64, range_ foundation.NSRange)
	SetVertexBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange)
	SetVertexBytesLengthAtIndex(bytes []byte, index uint64)
	SetVertexBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64)
	SetVertexIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVertexIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetVertexSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetVertexSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)
	SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetVertexSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange)
	SetVertexTextureAtIndex(texture objectivec.IObject, index uint64)
	SetVertexTexturesWithRange(textures *objc.ID, range_ foundation.NSRange)
	SetVertexVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVertexVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange)
	SetViewportTransformEnabled(enabled bool)
	SetViewportsCount(viewports unsafe.Pointer, count uint64)
	SetVisibilityResultModeOffset(mode uint64, offset uint64)
	Split()
	TextureBarrier()
	TileHeight() uint64
	TileWidth() uint64
	UpdateFenceAfterStages(fence objectivec.IObject, stages uint64)
	UseHeapStages(heap objectivec.IObject, stages uint64)
	UseHeapsCountStages(heaps []objectivec.IObject, count uint64, stages uint64)
	UseResourceUsageStages(resource objectivec.IObject, usage uint64, stages uint64)
	UseResourcesCountUsageStages(resources []objectivec.IObject, count uint64, usage uint64, stages uint64)
	WaitForFenceBeforeStages(fence objectivec.IObject, stages uint64)
	WriteDescriptor() bool
	InitWithCommandBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerRenderCommandEncoder
	InitWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerRenderCommandEncoder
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

func NewMTLSerializerRenderCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerRenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func NewMTLSerializerRenderCommandEncoderWithCommandBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerRenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:"), buffer, descriptor)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func NewMTLSerializerRenderCommandEncoderWithCommandBufferDescriptorSerializer(buffer objectivec.IObject, descriptor objectivec.IObject, serializer objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerRenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:descriptor:serializer:"), buffer, descriptor, serializer)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func NewMTLSerializerRenderCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerRenderCommandEncoder {
	instance := getMTLSerializerRenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerRenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerRenderCommandEncoderFromID(rv)
}

func (m MTLSerializerRenderCommandEncoder) AddRenderTargetReferences() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("addRenderTargetReferences"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) AddSplitHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("addSplitHandler:"), _block0)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, buffer3 objectivec.IObject, offset3 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawIndexedPatches:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:indirectBuffer:indirectBufferOffset:"), patches, buffer, offset, buffer2, offset2, buffer3, offset3)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawIndexedPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:instanceCount:baseInstance:"), patches, start, count, buffer, offset, buffer2, offset2, count2, instance)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:"), primitives, count, type_, buffer, offset)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:"), primitives, count, type_, buffer, offset, count2)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:baseVertex:baseInstance:"), primitives, count, type_, buffer, offset, count2, vertex, instance)
}
func (m MTLSerializerRenderCommandEncoder) DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset(primitives uint64, type_ uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawIndexedPrimitives:indexType:indexBuffer:indexBufferOffset:indirectBuffer:indirectBufferOffset:"), primitives, type_, buffer, offset, buffer2, offset2)
}
func (m MTLSerializerRenderCommandEncoder) DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawPatches:patchIndexBuffer:patchIndexBufferOffset:indirectBuffer:indirectBufferOffset:"), patches, buffer, offset, buffer2, offset2)
}
func (m MTLSerializerRenderCommandEncoder) DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:instanceCount:baseInstance:"), patches, start, count, buffer, offset, count2, instance)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesIndirectBufferIndirectBufferOffset(primitives uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawPrimitives:indirectBuffer:indirectBufferOffset:"), primitives, buffer, offset)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesVertexStartVertexCount(primitives uint64, start uint64, count uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:"), primitives, start, count)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCount(primitives uint64, start uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:"), primitives, start, count, count2)
}
func (m MTLSerializerRenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:baseInstance:"), primitives, start, count, count2, instance)
}
func (m MTLSerializerRenderCommandEncoder) ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:indirectBufferOffset:"), buffer, buffer2, offset)
}
func (m MTLSerializerRenderCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (m MTLSerializerRenderCommandEncoder) FixStoreActions(actions objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("fixStoreActions:"), actions)
}
func (m MTLSerializerRenderCommandEncoder) FlushWrites() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("flushWrites"))
}
func (m MTLSerializerRenderCommandEncoder) ForceLoadActions() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("forceLoadActions"))
}
func (m MTLSerializerRenderCommandEncoder) ForceStoreActionsForPosition(position uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("forceStoreActionsForPosition:"), position)
}
func (m MTLSerializerRenderCommandEncoder) GetType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("getType"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) HandleSplits() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("handleSplits"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) IsMemorylessRender() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isMemorylessRender"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) MemoryBarrierWithResourcesCountAfterStagesBeforeStages(resources []objectivec.IObject, count uint64, stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("memoryBarrierWithResources:count:afterStages:beforeStages:"), objc.CArray(resources), count, stages, stages2)
}
func (m MTLSerializerRenderCommandEncoder) MemoryBarrierWithScopeAfterStagesBeforeStages(scope uint64, stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("memoryBarrierWithScope:afterStages:beforeStages:"), scope, stages, stages2)
}
func (m MTLSerializerRenderCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (m MTLSerializerRenderCommandEncoder) SetAlphaTestReferenceValue(value float32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAlphaTestReferenceValue:"), value)
}
func (m MTLSerializerRenderCommandEncoder) SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBlendColorRed:green:blue:alpha:"), red, green, blue, alpha)
}
func (m MTLSerializerRenderCommandEncoder) SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setClipPlane:p2:p3:p4:atIndex:"), plane, p2, p3, p4, index)
}
func (m MTLSerializerRenderCommandEncoder) SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setColorResolveTexture:slice:depthPlane:level:yInvert:atIndex:"), texture, slice, plane, level, invert, index)
}
func (m MTLSerializerRenderCommandEncoder) SetColorStoreActionAtIndex(action uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setColorStoreAction:atIndex:"), action, index)
}
func (m MTLSerializerRenderCommandEncoder) SetColorStoreActionOptionsAtIndex(options uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setColorStoreActionOptions:atIndex:"), options, index)
}
func (m MTLSerializerRenderCommandEncoder) SetCullMode(mode uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCullMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthBias:slopeScale:clamp:"), bias, scale, clamp)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthCleared() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthCleared"))
}
func (m MTLSerializerRenderCommandEncoder) SetDepthClipMode(mode uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthClipMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthClipModeSPI(spi uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthClipModeSPI:"), spi)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthStencilState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthStencilState:"), state)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthStoreAction:"), action)
}
func (m MTLSerializerRenderCommandEncoder) SetDepthStoreActionOptions(options uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDepthStoreActionOptions:"), options)
}
func (m MTLSerializerRenderCommandEncoder) SetEncoderPosition(position uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEncoderPosition:"), position)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentBuffers:offsets:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentIntersectionFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), unsafe.Pointer(states), clamps, clamps2, range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentSamplerStates:withRange:"), unsafe.Pointer(states), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentTexture:atIndex:"), texture, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentTexture:atTextureIndex:samplerState:atSamplerIndex:"), texture, index, state, index2)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentTexturesWithRange(textures *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentTextures:withRange:"), unsafe.Pointer(textures), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetFragmentVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFragmentVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetFrontFacingWinding(winding uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFrontFacingWinding:"), winding)
}
func (m MTLSerializerRenderCommandEncoder) SetLineWidth(width float32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLineWidth:"), width)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMeshAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMeshIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMeshIntersectionFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMeshVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetMeshVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMeshVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObjectAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObjectIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObjectIntersectionFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObjectVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetObjectVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObjectVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetPointSize(size float32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPointSize:"), size)
}
func (m MTLSerializerRenderCommandEncoder) SetPrimitiveRestartEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPrimitiveRestartEnabled:"), enabled)
}
func (m MTLSerializerRenderCommandEncoder) SetPrimitiveRestartEnabledIndex(enabled bool, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPrimitiveRestartEnabled:index:"), enabled, index)
}
func (m MTLSerializerRenderCommandEncoder) SetProvokingVertexMode(mode uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setProvokingVertexMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetRenderPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRenderPipelineState:"), state)
}
func (m MTLSerializerRenderCommandEncoder) SetScissorRectsCount(rects unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setScissorRects:count:"), objc.CArray(rects), count)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilCleared() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setStencilCleared"))
}
func (m MTLSerializerRenderCommandEncoder) SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setStencilFrontReferenceValue:backReferenceValue:"), value, value2)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilReferenceValue(value uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setStencilReferenceValue:"), value)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setStencilResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setStencilStoreAction:"), action)
}
func (m MTLSerializerRenderCommandEncoder) SetStencilStoreActionOptions(options uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setStencilStoreActionOptions:"), options)
}
func (m MTLSerializerRenderCommandEncoder) SetTessellationFactorBufferOffsetInstanceStride(buffer objectivec.IObject, offset uint64, stride uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTessellationFactorBuffer:offset:instanceStride:"), buffer, offset, stride)
}
func (m MTLSerializerRenderCommandEncoder) SetTessellationFactorScale(scale float32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTessellationFactorScale:"), scale)
}
func (m MTLSerializerRenderCommandEncoder) SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setThreadgroupMemoryLength:offset:atIndex:"), length, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileBuffers:offsets:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTileBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileIntersectionFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), unsafe.Pointer(states), clamps, clamps2, range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTileSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileSamplerStates:withRange:"), unsafe.Pointer(states), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTileTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileTexture:atIndex:"), texture, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileTexturesWithRange(textures *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileTextures:withRange:"), unsafe.Pointer(textures), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTileVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetTileVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTileVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetTransformFeedbackState(state uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTransformFeedbackState:"), state)
}
func (m MTLSerializerRenderCommandEncoder) SetTriangleFillMode(mode uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTriangleFillMode:"), mode)
}
func (m MTLSerializerRenderCommandEncoder) SetTriangleFrontFillModeBackFillMode(mode uint64, mode2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTriangleFrontFillMode:backFillMode:"), mode, mode2)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexAccelerationStructure:atBufferIndex:"), structure, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexAmplificationCountViewMappings(count uint64, mappings unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexAmplificationCount:viewMappings:"), count, mappings)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexAmplificationModeValue(mode uint64, value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexAmplificationMode:value:"), mode, value)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBuffer:offset:atIndex:"), buffer, offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBufferOffset:atIndex:"), offset, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBufferOffset:attributeStride:atIndex:"), offset, stride, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBuffersOffsetsAttributeStridesWithRange(buffers *objc.ID, offsets *uint64, strides *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBuffers:offsets:attributeStrides:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), unsafe.Pointer(strides), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBuffersOffsetsWithRange(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBuffers:offsets:withRange:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexBytes:length:attributeStride:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), stride, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexIntersectionFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexIntersectionFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexSamplerState:atIndex:"), state, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), unsafe.Pointer(states), clamps, clamps2, range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexSamplerStatesWithRange(states *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexSamplerStates:withRange:"), unsafe.Pointer(states), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexTexture:atIndex:"), texture, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexTexturesWithRange(textures *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexTextures:withRange:"), unsafe.Pointer(textures), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (m MTLSerializerRenderCommandEncoder) SetVertexVisibleFunctionTablesWithBufferRange(tables *objc.ID, range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVertexVisibleFunctionTables:withBufferRange:"), unsafe.Pointer(tables), range_)
}
func (m MTLSerializerRenderCommandEncoder) SetViewportTransformEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setViewportTransformEnabled:"), enabled)
}
func (m MTLSerializerRenderCommandEncoder) SetViewportsCount(viewports unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setViewports:count:"), objc.CArray(viewports), count)
}
func (m MTLSerializerRenderCommandEncoder) SetVisibilityResultModeOffset(mode uint64, offset uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVisibilityResultMode:offset:"), mode, offset)
}
func (m MTLSerializerRenderCommandEncoder) Split() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("split"))
}
func (m MTLSerializerRenderCommandEncoder) TextureBarrier() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("textureBarrier"))
}
func (m MTLSerializerRenderCommandEncoder) UpdateFenceAfterStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateFence:afterStages:"), fence, stages)
}
func (m MTLSerializerRenderCommandEncoder) UseHeapStages(heap objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useHeap:stages:"), heap, stages)
}
func (m MTLSerializerRenderCommandEncoder) UseHeapsCountStages(heaps []objectivec.IObject, count uint64, stages uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useHeaps:count:stages:"), objc.CArray(heaps), count, stages)
}
func (m MTLSerializerRenderCommandEncoder) UseResourceUsageStages(resource objectivec.IObject, usage uint64, stages uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useResource:usage:stages:"), resource, usage, stages)
}
func (m MTLSerializerRenderCommandEncoder) UseResourcesCountUsageStages(resources []objectivec.IObject, count uint64, usage uint64, stages uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useResources:count:usage:stages:"), objc.CArray(resources), count, usage, stages)
}
func (m MTLSerializerRenderCommandEncoder) WaitForFenceBeforeStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("waitForFence:beforeStages:"), fence, stages)
}
func (m MTLSerializerRenderCommandEncoder) WriteDescriptor() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("writeDescriptor"))
	return rv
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
func (m MTLSerializerRenderCommandEncoder) TileHeight() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("tileHeight"))
	return rv
}
func (m MTLSerializerRenderCommandEncoder) TileWidth() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("tileWidth"))
	return rv
}

// AddSplitHandlerSync is a synchronous wrapper around [MTLSerializerRenderCommandEncoder.AddSplitHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MTLSerializerRenderCommandEncoder) AddSplitHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.AddSplitHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

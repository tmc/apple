// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLRenderCommandEncoder] class.
var (
	_CaptureMTLRenderCommandEncoderClass     CaptureMTLRenderCommandEncoderClass
	_CaptureMTLRenderCommandEncoderClassOnce sync.Once
)

func getCaptureMTLRenderCommandEncoderClass() CaptureMTLRenderCommandEncoderClass {
	_CaptureMTLRenderCommandEncoderClassOnce.Do(func() {
		_CaptureMTLRenderCommandEncoderClass = CaptureMTLRenderCommandEncoderClass{class: objc.GetClass("CaptureMTLRenderCommandEncoder")}
	})
	return _CaptureMTLRenderCommandEncoderClass
}

// GetCaptureMTLRenderCommandEncoderClass returns the class object for CaptureMTLRenderCommandEncoder.
func GetCaptureMTLRenderCommandEncoderClass() CaptureMTLRenderCommandEncoderClass {
	return getCaptureMTLRenderCommandEncoderClass()
}

type CaptureMTLRenderCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLRenderCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLRenderCommandEncoderClass) Alloc() CaptureMTLRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLRenderCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLRenderCommandEncoder.AddSplitHandler]
//   - [CaptureMTLRenderCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [CaptureMTLRenderCommandEncoder.GetBaseObject]
//   - [CaptureMTLRenderCommandEncoder.Device]
//   - [CaptureMTLRenderCommandEncoder.DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLRenderCommandEncoder.DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance]
//   - [CaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset]
//   - [CaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount]
//   - [CaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance]
//   - [CaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLRenderCommandEncoder.DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLRenderCommandEncoder.DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance]
//   - [CaptureMTLRenderCommandEncoder.DrawPrimitivesIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLRenderCommandEncoder.DrawPrimitivesVertexStartVertexCount]
//   - [CaptureMTLRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCount]
//   - [CaptureMTLRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [CaptureMTLRenderCommandEncoder.EndEncoding]
//   - [CaptureMTLRenderCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLRenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [CaptureMTLRenderCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTLRenderCommandEncoder.InsertSplit]
//   - [CaptureMTLRenderCommandEncoder.IsMemorylessRender]
//   - [CaptureMTLRenderCommandEncoder.Label]
//   - [CaptureMTLRenderCommandEncoder.SetLabel]
//   - [CaptureMTLRenderCommandEncoder.MemoryBarrierWithResourcesCountAfterStagesBeforeStages]
//   - [CaptureMTLRenderCommandEncoder.MemoryBarrierWithScopeAfterStagesBeforeStages]
//   - [CaptureMTLRenderCommandEncoder.OriginalObject]
//   - [CaptureMTLRenderCommandEncoder.PopDebugGroup]
//   - [CaptureMTLRenderCommandEncoder.PushDebugGroup]
//   - [CaptureMTLRenderCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [CaptureMTLRenderCommandEncoder.SetAlphaTestReferenceValue]
//   - [CaptureMTLRenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [CaptureMTLRenderCommandEncoder.SetClipPlaneP2P3P4AtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetColorAttachmentMap]
//   - [CaptureMTLRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetCommandDataCorruptModeSPI]
//   - [CaptureMTLRenderCommandEncoder.SetCullMode]
//   - [CaptureMTLRenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [CaptureMTLRenderCommandEncoder.SetDepthCleared]
//   - [CaptureMTLRenderCommandEncoder.SetDepthClipMode]
//   - [CaptureMTLRenderCommandEncoder.SetDepthClipModeSPI]
//   - [CaptureMTLRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevel]
//   - [CaptureMTLRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevelYInvert]
//   - [CaptureMTLRenderCommandEncoder.SetDepthStencilState]
//   - [CaptureMTLRenderCommandEncoder.SetDepthStoreAction]
//   - [CaptureMTLRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [CaptureMTLRenderCommandEncoder.SetDepthTestMinBoundMaxBound]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentAccelerationStructureAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentBufferWithOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentBufferOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentBuffersOffsetsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentBytesLengthAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentIntersectionFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentIntersectionFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentSamplerStateAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentSamplerStatesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentTextureAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentTexturesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetFragmentVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetFrontFacingWinding]
//   - [CaptureMTLRenderCommandEncoder.SetLineWidth]
//   - [CaptureMTLRenderCommandEncoder.SetMeshAccelerationStructureAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshBufferWithOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshBufferOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshBuffersOffsetsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetMeshBytesLengthAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshIntersectionFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshIntersectionFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetMeshSamplerStateAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetMeshSamplerStatesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetMeshTextureAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshTexturesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetMeshVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetMeshVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetObjectAccelerationStructureAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectBufferWithOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectBufferOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectBuffersOffsetsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetObjectBytesLengthAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectIntersectionFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectIntersectionFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetObjectSamplerStateAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetObjectSamplerStatesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetObjectTextureAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectTexturesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetObjectThreadgroupMemoryLengthAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetObjectVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetPointSize]
//   - [CaptureMTLRenderCommandEncoder.SetPrimitiveRestartEnabled]
//   - [CaptureMTLRenderCommandEncoder.SetPrimitiveRestartEnabledIndex]
//   - [CaptureMTLRenderCommandEncoder.SetProvokingVertexMode]
//   - [CaptureMTLRenderCommandEncoder.SetRenderPipelineState]
//   - [CaptureMTLRenderCommandEncoder.SetScissorRectsCount]
//   - [CaptureMTLRenderCommandEncoder.SetStencilCleared]
//   - [CaptureMTLRenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [CaptureMTLRenderCommandEncoder.SetStencilReferenceValue]
//   - [CaptureMTLRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevel]
//   - [CaptureMTLRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevelYInvert]
//   - [CaptureMTLRenderCommandEncoder.SetStencilStoreAction]
//   - [CaptureMTLRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [CaptureMTLRenderCommandEncoder.SetTessellationFactorBufferOffsetInstanceStride]
//   - [CaptureMTLRenderCommandEncoder.SetTessellationFactorScale]
//   - [CaptureMTLRenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileAccelerationStructureAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileBufferWithOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileBufferOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileBuffersOffsetsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetTileBytesLengthAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileIntersectionFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileIntersectionFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetTileSamplerStateAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetTileSamplerStatesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetTileTextureAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileTexturesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetTileVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetTileVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetToolsDispatchBufferSPIAtIndexStages]
//   - [CaptureMTLRenderCommandEncoder.SetTransformFeedbackState]
//   - [CaptureMTLRenderCommandEncoder.SetTriangleFillMode]
//   - [CaptureMTLRenderCommandEncoder.SetTriangleFrontFillModeBackFillMode]
//   - [CaptureMTLRenderCommandEncoder.SetVertexAccelerationStructureAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [CaptureMTLRenderCommandEncoder.SetVertexAmplificationModeValue]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBufferWithOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBufferWithOffsetAttributeStrideAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBufferOffsetAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBuffersOffsetsAttributeStridesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBuffersOffsetsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBytesLengthAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexBytesLengthAttributeStrideAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexIntersectionFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexIntersectionFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetVertexSamplerStateAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetVertexSamplerStatesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetVertexTextureAtIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexTexturesWithRange]
//   - [CaptureMTLRenderCommandEncoder.SetVertexVisibleFunctionTableAtBufferIndex]
//   - [CaptureMTLRenderCommandEncoder.SetVertexVisibleFunctionTablesWithBufferRange]
//   - [CaptureMTLRenderCommandEncoder.SetViewportTransformEnabled]
//   - [CaptureMTLRenderCommandEncoder.SetViewportsCount]
//   - [CaptureMTLRenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [CaptureMTLRenderCommandEncoder.StreamReference]
//   - [CaptureMTLRenderCommandEncoder.TextureBarrier]
//   - [CaptureMTLRenderCommandEncoder.TileHeight]
//   - [CaptureMTLRenderCommandEncoder.TileWidth]
//   - [CaptureMTLRenderCommandEncoder.Touch]
//   - [CaptureMTLRenderCommandEncoder.TraceContext]
//   - [CaptureMTLRenderCommandEncoder.TraceStream]
//   - [CaptureMTLRenderCommandEncoder.UpdateFenceAfterStages]
//   - [CaptureMTLRenderCommandEncoder.UseHeap]
//   - [CaptureMTLRenderCommandEncoder.UseHeapStages]
//   - [CaptureMTLRenderCommandEncoder.UseHeapsCount]
//   - [CaptureMTLRenderCommandEncoder.UseHeapsCountStages]
//   - [CaptureMTLRenderCommandEncoder.UseResidencySet]
//   - [CaptureMTLRenderCommandEncoder.UseResidencySetsCount]
//   - [CaptureMTLRenderCommandEncoder.UseResourceUsage]
//   - [CaptureMTLRenderCommandEncoder.UseResourceUsageStages]
//   - [CaptureMTLRenderCommandEncoder.UseResourceGroupUsageStages]
//   - [CaptureMTLRenderCommandEncoder.UseResourcesCountUsage]
//   - [CaptureMTLRenderCommandEncoder.UseResourcesCountUsageStages]
//   - [CaptureMTLRenderCommandEncoder.WaitForFenceBeforeStages]
//   - [CaptureMTLRenderCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTLRenderCommandEncoder.InitWithBaseObjectCaptureParallelRenderCommandEncoder]
//   - [CaptureMTLRenderCommandEncoder.DebugDescription]
//   - [CaptureMTLRenderCommandEncoder.Description]
//   - [CaptureMTLRenderCommandEncoder.Hash]
//   - [CaptureMTLRenderCommandEncoder.Superclass]
type CaptureMTLRenderCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLRenderCommandEncoderFromID constructs a [CaptureMTLRenderCommandEncoder] from an objc.ID.
func CaptureMTLRenderCommandEncoderFromID(id objc.ID) CaptureMTLRenderCommandEncoder {
	return CaptureMTLRenderCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLRenderCommandEncoder implements ICaptureMTLRenderCommandEncoder.
var _ ICaptureMTLRenderCommandEncoder = CaptureMTLRenderCommandEncoder{}

// An interface definition for the [CaptureMTLRenderCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLRenderCommandEncoder.AddSplitHandler]
//   - [ICaptureMTLRenderCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [ICaptureMTLRenderCommandEncoder.GetBaseObject]
//   - [ICaptureMTLRenderCommandEncoder.Device]
//   - [ICaptureMTLRenderCommandEncoder.DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLRenderCommandEncoder.DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance]
//   - [ICaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset]
//   - [ICaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount]
//   - [ICaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance]
//   - [ICaptureMTLRenderCommandEncoder.DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLRenderCommandEncoder.DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLRenderCommandEncoder.DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance]
//   - [ICaptureMTLRenderCommandEncoder.DrawPrimitivesIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLRenderCommandEncoder.DrawPrimitivesVertexStartVertexCount]
//   - [ICaptureMTLRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCount]
//   - [ICaptureMTLRenderCommandEncoder.DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance]
//   - [ICaptureMTLRenderCommandEncoder.EndEncoding]
//   - [ICaptureMTLRenderCommandEncoder.ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLRenderCommandEncoder.ExecuteCommandsInBufferWithRange]
//   - [ICaptureMTLRenderCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTLRenderCommandEncoder.InsertSplit]
//   - [ICaptureMTLRenderCommandEncoder.IsMemorylessRender]
//   - [ICaptureMTLRenderCommandEncoder.Label]
//   - [ICaptureMTLRenderCommandEncoder.SetLabel]
//   - [ICaptureMTLRenderCommandEncoder.MemoryBarrierWithResourcesCountAfterStagesBeforeStages]
//   - [ICaptureMTLRenderCommandEncoder.MemoryBarrierWithScopeAfterStagesBeforeStages]
//   - [ICaptureMTLRenderCommandEncoder.OriginalObject]
//   - [ICaptureMTLRenderCommandEncoder.PopDebugGroup]
//   - [ICaptureMTLRenderCommandEncoder.PushDebugGroup]
//   - [ICaptureMTLRenderCommandEncoder.SampleCountersInBufferAtSampleIndexWithBarrier]
//   - [ICaptureMTLRenderCommandEncoder.SetAlphaTestReferenceValue]
//   - [ICaptureMTLRenderCommandEncoder.SetBlendColorRedGreenBlueAlpha]
//   - [ICaptureMTLRenderCommandEncoder.SetClipPlaneP2P3P4AtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetColorAttachmentMap]
//   - [ICaptureMTLRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetCommandDataCorruptModeSPI]
//   - [ICaptureMTLRenderCommandEncoder.SetCullMode]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthBiasSlopeScaleClamp]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthCleared]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthClipMode]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthClipModeSPI]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevel]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthResolveTextureSliceDepthPlaneLevelYInvert]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthStencilState]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthStoreAction]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [ICaptureMTLRenderCommandEncoder.SetDepthTestMinBoundMaxBound]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentAccelerationStructureAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentBufferWithOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentBufferOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentBuffersOffsetsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentBytesLengthAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentIntersectionFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentIntersectionFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentSamplerStateAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentSamplerStatesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentTextureAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentTexturesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetFragmentVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetFrontFacingWinding]
//   - [ICaptureMTLRenderCommandEncoder.SetLineWidth]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshAccelerationStructureAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshBufferWithOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshBufferOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshBuffersOffsetsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshBytesLengthAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshIntersectionFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshIntersectionFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshSamplerStateAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshSamplerStatesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshTextureAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshTexturesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetMeshVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectAccelerationStructureAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectBufferWithOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectBufferOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectBuffersOffsetsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectBytesLengthAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectIntersectionFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectIntersectionFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectSamplerStateAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectSamplerStatesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectTextureAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectTexturesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectThreadgroupMemoryLengthAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetObjectVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetPointSize]
//   - [ICaptureMTLRenderCommandEncoder.SetPrimitiveRestartEnabled]
//   - [ICaptureMTLRenderCommandEncoder.SetPrimitiveRestartEnabledIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetProvokingVertexMode]
//   - [ICaptureMTLRenderCommandEncoder.SetRenderPipelineState]
//   - [ICaptureMTLRenderCommandEncoder.SetScissorRectsCount]
//   - [ICaptureMTLRenderCommandEncoder.SetStencilCleared]
//   - [ICaptureMTLRenderCommandEncoder.SetStencilFrontReferenceValueBackReferenceValue]
//   - [ICaptureMTLRenderCommandEncoder.SetStencilReferenceValue]
//   - [ICaptureMTLRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevel]
//   - [ICaptureMTLRenderCommandEncoder.SetStencilResolveTextureSliceDepthPlaneLevelYInvert]
//   - [ICaptureMTLRenderCommandEncoder.SetStencilStoreAction]
//   - [ICaptureMTLRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [ICaptureMTLRenderCommandEncoder.SetTessellationFactorBufferOffsetInstanceStride]
//   - [ICaptureMTLRenderCommandEncoder.SetTessellationFactorScale]
//   - [ICaptureMTLRenderCommandEncoder.SetThreadgroupMemoryLengthOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileAccelerationStructureAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileBufferWithOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileBufferOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileBuffersOffsetsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetTileBytesLengthAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileIntersectionFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileIntersectionFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetTileSamplerStateAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetTileSamplerStatesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetTileTextureAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileTexturesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetTileVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetTileVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetToolsDispatchBufferSPIAtIndexStages]
//   - [ICaptureMTLRenderCommandEncoder.SetTransformFeedbackState]
//   - [ICaptureMTLRenderCommandEncoder.SetTriangleFillMode]
//   - [ICaptureMTLRenderCommandEncoder.SetTriangleFrontFillModeBackFillMode]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexAccelerationStructureAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexAmplificationCountViewMappings]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexAmplificationModeValue]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBufferWithOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBufferWithOffsetAttributeStrideAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBufferOffsetAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBufferOffsetAttributeStrideAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBuffersOffsetsAttributeStridesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBuffersOffsetsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBytesLengthAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexBytesLengthAttributeStrideAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexIntersectionFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexIntersectionFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexSamplerStateAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexSamplerStatesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexTextureAtIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexTexturesWithRange]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexVisibleFunctionTableAtBufferIndex]
//   - [ICaptureMTLRenderCommandEncoder.SetVertexVisibleFunctionTablesWithBufferRange]
//   - [ICaptureMTLRenderCommandEncoder.SetViewportTransformEnabled]
//   - [ICaptureMTLRenderCommandEncoder.SetViewportsCount]
//   - [ICaptureMTLRenderCommandEncoder.SetVisibilityResultModeOffset]
//   - [ICaptureMTLRenderCommandEncoder.StreamReference]
//   - [ICaptureMTLRenderCommandEncoder.TextureBarrier]
//   - [ICaptureMTLRenderCommandEncoder.TileHeight]
//   - [ICaptureMTLRenderCommandEncoder.TileWidth]
//   - [ICaptureMTLRenderCommandEncoder.Touch]
//   - [ICaptureMTLRenderCommandEncoder.TraceContext]
//   - [ICaptureMTLRenderCommandEncoder.TraceStream]
//   - [ICaptureMTLRenderCommandEncoder.UpdateFenceAfterStages]
//   - [ICaptureMTLRenderCommandEncoder.UseHeap]
//   - [ICaptureMTLRenderCommandEncoder.UseHeapStages]
//   - [ICaptureMTLRenderCommandEncoder.UseHeapsCount]
//   - [ICaptureMTLRenderCommandEncoder.UseHeapsCountStages]
//   - [ICaptureMTLRenderCommandEncoder.UseResidencySet]
//   - [ICaptureMTLRenderCommandEncoder.UseResidencySetsCount]
//   - [ICaptureMTLRenderCommandEncoder.UseResourceUsage]
//   - [ICaptureMTLRenderCommandEncoder.UseResourceUsageStages]
//   - [ICaptureMTLRenderCommandEncoder.UseResourceGroupUsageStages]
//   - [ICaptureMTLRenderCommandEncoder.UseResourcesCountUsage]
//   - [ICaptureMTLRenderCommandEncoder.UseResourcesCountUsageStages]
//   - [ICaptureMTLRenderCommandEncoder.WaitForFenceBeforeStages]
//   - [ICaptureMTLRenderCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTLRenderCommandEncoder.InitWithBaseObjectCaptureParallelRenderCommandEncoder]
//   - [ICaptureMTLRenderCommandEncoder.DebugDescription]
//   - [ICaptureMTLRenderCommandEncoder.Description]
//   - [ICaptureMTLRenderCommandEncoder.Hash]
//   - [ICaptureMTLRenderCommandEncoder.Superclass]
type ICaptureMTLRenderCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	AddSplitHandler(handler VoidHandler)
	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)
	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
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
	EndEncoding()
	ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64)
	ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange)
	InsertDebugSignpost(signpost objectivec.IObject)
	InsertSplit()
	IsMemorylessRender() bool
	Label() string
	SetLabel(value string)
	MemoryBarrierWithResourcesCountAfterStagesBeforeStages(resources []objectivec.IObject, count uint64, stages uint64, stages2 uint64)
	MemoryBarrierWithScopeAfterStagesBeforeStages(scope uint64, stages uint64, stages2 uint64)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)
	SetAlphaTestReferenceValue(value float32)
	SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32)
	SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64)
	SetColorAttachmentMap(map_ objectivec.IObject)
	SetColorResolveTextureSliceDepthPlaneLevelAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, index uint64)
	SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64)
	SetColorStoreActionAtIndex(action uint64, index uint64)
	SetColorStoreActionOptionsAtIndex(options uint64, index uint64)
	SetCommandDataCorruptModeSPI(spi uint64)
	SetCullMode(mode uint64)
	SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32)
	SetDepthCleared()
	SetDepthClipMode(mode uint64)
	SetDepthClipModeSPI(spi uint64)
	SetDepthResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64)
	SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)
	SetDepthStencilState(state objectivec.IObject)
	SetDepthStoreAction(action uint64)
	SetDepthStoreActionOptions(options uint64)
	SetDepthTestMinBoundMaxBound(bound float32, bound2 float32)
	SetFragmentAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetFragmentBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetFragmentBufferOffsetAtIndex(offset uint64, index uint64)
	SetFragmentBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)
	SetFragmentBytesLengthAtIndex(bytes []byte, index uint64)
	SetFragmentIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetFragmentIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetFragmentSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)
	SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetFragmentSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetFragmentTextureAtIndex(texture objectivec.IObject, index uint64)
	SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64)
	SetFragmentTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)
	SetFragmentVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetFragmentVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetFrontFacingWinding(winding uint64)
	SetLineWidth(width float32)
	SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetMeshBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetMeshBufferOffsetAtIndex(offset uint64, index uint64)
	SetMeshBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)
	SetMeshBytesLengthAtIndex(bytes []byte, index uint64)
	SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetMeshIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetMeshSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetMeshSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetMeshSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetMeshSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetMeshTextureAtIndex(texture objectivec.IObject, index uint64)
	SetMeshTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)
	SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetMeshVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetObjectBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetObjectBufferOffsetAtIndex(offset uint64, index uint64)
	SetObjectBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)
	SetObjectBytesLengthAtIndex(bytes []byte, index uint64)
	SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetObjectIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetObjectSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetObjectSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetObjectSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetObjectSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetObjectTextureAtIndex(texture objectivec.IObject, index uint64)
	SetObjectTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)
	SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
	SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetObjectVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetPointSize(size float32)
	SetPrimitiveRestartEnabled(enabled bool)
	SetPrimitiveRestartEnabledIndex(enabled bool, index uint64)
	SetProvokingVertexMode(mode uint64)
	SetRenderPipelineState(state objectivec.IObject)
	SetScissorRectsCount(rects unsafe.Pointer, count uint64)
	SetStencilCleared()
	SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32)
	SetStencilReferenceValue(value uint32)
	SetStencilResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64)
	SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool)
	SetStencilStoreAction(action uint64)
	SetStencilStoreActionOptions(options uint64)
	SetTessellationFactorBufferOffsetInstanceStride(buffer objectivec.IObject, offset uint64, stride uint64)
	SetTessellationFactorScale(scale float32)
	SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64)
	SetTileAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64)
	SetTileBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetTileBufferOffsetAtIndex(offset uint64, index uint64)
	SetTileBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)
	SetTileBytesLengthAtIndex(bytes []byte, index uint64)
	SetTileIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetTileIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetTileSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetTileSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetTileSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetTileTextureAtIndex(texture objectivec.IObject, index uint64)
	SetTileTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)
	SetTileVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetTileVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64)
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
	SetVertexBuffersOffsetsAttributeStridesWithRange(buffers []objectivec.IObject, offsets *uint64, strides *uint64, range_ foundation.NSRange)
	SetVertexBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)
	SetVertexBytesLengthAtIndex(bytes []byte, index uint64)
	SetVertexBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64)
	SetVertexIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVertexIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetVertexSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetVertexSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64)
	SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64)
	SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange)
	SetVertexSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetVertexTextureAtIndex(texture objectivec.IObject, index uint64)
	SetVertexTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)
	SetVertexVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64)
	SetVertexVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetViewportTransformEnabled(enabled bool)
	SetViewportsCount(viewports unsafe.Pointer, count uint64)
	SetVisibilityResultModeOffset(mode uint64, offset uint64)
	StreamReference() uint64
	TextureBarrier()
	TileHeight() uint64
	TileWidth() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFenceAfterStages(fence objectivec.IObject, stages uint64)
	UseHeap(heap objectivec.IObject)
	UseHeapStages(heap objectivec.IObject, stages uint64)
	UseHeapsCount(heaps []objectivec.IObject, count uint64)
	UseHeapsCountStages(heaps []objectivec.IObject, count uint64, stages uint64)
	UseResidencySet(set objectivec.IObject)
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)
	UseResourceUsage(resource objectivec.IObject, usage uint64)
	UseResourceUsageStages(resource objectivec.IObject, usage uint64, stages uint64)
	UseResourceGroupUsageStages(group objectivec.IObject, usage uint64, stages uint64)
	UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64)
	UseResourcesCountUsageStages(resources []objectivec.IObject, count uint64, usage uint64, stages uint64)
	WaitForFenceBeforeStages(fence objectivec.IObject, stages uint64)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLRenderCommandEncoder
	InitWithBaseObjectCaptureParallelRenderCommandEncoder(object objectivec.IObject, encoder objectivec.IObject) CaptureMTLRenderCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLRenderCommandEncoder) Init() CaptureMTLRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLRenderCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLRenderCommandEncoder) Autorelease() CaptureMTLRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLRenderCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLRenderCommandEncoder creates a new CaptureMTLRenderCommandEncoder instance.
func NewCaptureMTLRenderCommandEncoder() CaptureMTLRenderCommandEncoder {
	class := getCaptureMTLRenderCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLRenderCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLRenderCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLRenderCommandEncoder {
	instance := getCaptureMTLRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTLRenderCommandEncoderFromID(rv)
}

func NewCaptureMTLRenderCommandEncoderWithBaseObjectCaptureParallelRenderCommandEncoder(object objectivec.IObject, encoder objectivec.IObject) CaptureMTLRenderCommandEncoder {
	instance := getCaptureMTLRenderCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureParallelRenderCommandEncoder:"), object, encoder)
	return CaptureMTLRenderCommandEncoderFromID(rv)
}

func (c CaptureMTLRenderCommandEncoder) AddSplitHandler(handler VoidHandler) {
	_block0, _ := NewVoidBlock(handler)
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("addSplitHandler:"), _block0)
}
func (c CaptureMTLRenderCommandEncoder) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (c CaptureMTLRenderCommandEncoder) DrawIndexedPatchesPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, buffer3 objectivec.IObject, offset3 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedPatches:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:indirectBuffer:indirectBufferOffset:"), patches, buffer, offset, buffer2, offset2, buffer3, offset3)
}
func (c CaptureMTLRenderCommandEncoder) DrawIndexedPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetControlPointIndexBufferControlPointIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:controlPointIndexBuffer:controlPointIndexBufferOffset:instanceCount:baseInstance:"), patches, start, count, buffer, offset, buffer2, offset2, count2, instance)
}
func (c CaptureMTLRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffset(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:"), primitives, count, type_, buffer, offset)
}
func (c CaptureMTLRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCount(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:"), primitives, count, type_, buffer, offset, count2)
}
func (c CaptureMTLRenderCommandEncoder) DrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferOffsetInstanceCountBaseVertexBaseInstance(primitives uint64, count uint64, type_ uint64, buffer objectivec.IObject, offset uint64, count2 uint64, vertex int64, instance uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferOffset:instanceCount:baseVertex:baseInstance:"), primitives, count, type_, buffer, offset, count2, vertex, instance)
}
func (c CaptureMTLRenderCommandEncoder) DrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferOffsetIndirectBufferIndirectBufferOffset(primitives uint64, type_ uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawIndexedPrimitives:indexType:indexBuffer:indexBufferOffset:indirectBuffer:indirectBufferOffset:"), primitives, type_, buffer, offset, buffer2, offset2)
}
func (c CaptureMTLRenderCommandEncoder) DrawPatchesPatchIndexBufferPatchIndexBufferOffsetIndirectBufferIndirectBufferOffset(patches uint64, buffer objectivec.IObject, offset uint64, buffer2 objectivec.IObject, offset2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawPatches:patchIndexBuffer:patchIndexBufferOffset:indirectBuffer:indirectBufferOffset:"), patches, buffer, offset, buffer2, offset2)
}
func (c CaptureMTLRenderCommandEncoder) DrawPatchesPatchStartPatchCountPatchIndexBufferPatchIndexBufferOffsetInstanceCountBaseInstance(patches uint64, start uint64, count uint64, buffer objectivec.IObject, offset uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawPatches:patchStart:patchCount:patchIndexBuffer:patchIndexBufferOffset:instanceCount:baseInstance:"), patches, start, count, buffer, offset, count2, instance)
}
func (c CaptureMTLRenderCommandEncoder) DrawPrimitivesIndirectBufferIndirectBufferOffset(primitives uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawPrimitives:indirectBuffer:indirectBufferOffset:"), primitives, buffer, offset)
}
func (c CaptureMTLRenderCommandEncoder) DrawPrimitivesVertexStartVertexCount(primitives uint64, start uint64, count uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:"), primitives, start, count)
}
func (c CaptureMTLRenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCount(primitives uint64, start uint64, count uint64, count2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:"), primitives, start, count, count2)
}
func (c CaptureMTLRenderCommandEncoder) DrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance(primitives uint64, start uint64, count uint64, count2 uint64, instance uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("drawPrimitives:vertexStart:vertexCount:instanceCount:baseInstance:"), primitives, start, count, count2, instance)
}
func (c CaptureMTLRenderCommandEncoder) EndEncoding() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTLRenderCommandEncoder) ExecuteCommandsInBufferIndirectBufferIndirectBufferOffset(buffer objectivec.IObject, buffer2 objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("executeCommandsInBuffer:indirectBuffer:indirectBufferOffset:"), buffer, buffer2, offset)
}
func (c CaptureMTLRenderCommandEncoder) ExecuteCommandsInBufferWithRange(buffer objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("executeCommandsInBuffer:withRange:"), buffer, range_)
}
func (c CaptureMTLRenderCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTLRenderCommandEncoder) InsertSplit() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("insertSplit"))
}
func (c CaptureMTLRenderCommandEncoder) IsMemorylessRender() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isMemorylessRender"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) MemoryBarrierWithResourcesCountAfterStagesBeforeStages(resources []objectivec.IObject, count uint64, stages uint64, stages2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("memoryBarrierWithResources:count:afterStages:beforeStages:"), objc.CArray(resources), count, stages, stages2)
}
func (c CaptureMTLRenderCommandEncoder) MemoryBarrierWithScopeAfterStagesBeforeStages(scope uint64, stages uint64, stages2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("memoryBarrierWithScope:afterStages:beforeStages:"), scope, stages, stages2)
}
func (c CaptureMTLRenderCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLRenderCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLRenderCommandEncoder) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (c CaptureMTLRenderCommandEncoder) SetAlphaTestReferenceValue(value float32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setAlphaTestReferenceValue:"), value)
}
func (c CaptureMTLRenderCommandEncoder) SetBlendColorRedGreenBlueAlpha(red float32, green float32, blue float32, alpha float32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setBlendColorRed:green:blue:alpha:"), red, green, blue, alpha)
}
func (c CaptureMTLRenderCommandEncoder) SetClipPlaneP2P3P4AtIndex(plane float32, p2 float32, p3 float32, p4 float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setClipPlane:p2:p3:p4:atIndex:"), plane, p2, p3, p4, index)
}
func (c CaptureMTLRenderCommandEncoder) SetColorAttachmentMap(map_ objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setColorAttachmentMap:"), map_)
}
func (c CaptureMTLRenderCommandEncoder) SetColorResolveTextureSliceDepthPlaneLevelAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setColorResolveTexture:slice:depthPlane:level:atIndex:"), texture, slice, plane, level, index)
}
func (c CaptureMTLRenderCommandEncoder) SetColorResolveTextureSliceDepthPlaneLevelYInvertAtIndex(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setColorResolveTexture:slice:depthPlane:level:yInvert:atIndex:"), texture, slice, plane, level, invert, index)
}
func (c CaptureMTLRenderCommandEncoder) SetColorStoreActionAtIndex(action uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setColorStoreAction:atIndex:"), action, index)
}
func (c CaptureMTLRenderCommandEncoder) SetColorStoreActionOptionsAtIndex(options uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setColorStoreActionOptions:atIndex:"), options, index)
}
func (c CaptureMTLRenderCommandEncoder) SetCommandDataCorruptModeSPI(spi uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setCommandDataCorruptModeSPI:"), spi)
}
func (c CaptureMTLRenderCommandEncoder) SetCullMode(mode uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setCullMode:"), mode)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthBiasSlopeScaleClamp(bias float32, scale float32, clamp float32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthBias:slopeScale:clamp:"), bias, scale, clamp)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthCleared() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthCleared"))
}
func (c CaptureMTLRenderCommandEncoder) SetDepthClipMode(mode uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthClipMode:"), mode)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthClipModeSPI(spi uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthClipModeSPI:"), spi)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthResolveTexture:slice:depthPlane:level:"), texture, slice, plane, level)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthStencilState(state objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthStencilState:"), state)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthStoreAction(action uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthStoreAction:"), action)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthStoreActionOptions(options uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthStoreActionOptions:"), options)
}
func (c CaptureMTLRenderCommandEncoder) SetDepthTestMinBoundMaxBound(bound float32, bound2 float32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthTestMinBound:maxBound:"), bound, bound2)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentAccelerationStructure:atBufferIndex:"), structure, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentBufferOffset:atIndex:"), offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentSamplerState:atIndex:"), state, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentTexture:atIndex:"), texture, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentTextureAtTextureIndexSamplerStateAtSamplerIndex(texture objectivec.IObject, index uint64, state objectivec.IObject, index2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentTexture:atTextureIndex:samplerState:atSamplerIndex:"), texture, index, state, index2)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetFragmentVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFragmentVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetFrontFacingWinding(winding uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setFrontFacingWinding:"), winding)
}
func (c CaptureMTLRenderCommandEncoder) SetLineWidth(width float32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setLineWidth:"), width)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshAccelerationStructure:atBufferIndex:"), structure, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshBufferOffset:atIndex:"), offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshSamplerState:atIndex:"), state, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshTexture:atIndex:"), texture, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetMeshVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setMeshVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectAccelerationStructure:atBufferIndex:"), structure, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectBufferOffset:atIndex:"), offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectSamplerState:atIndex:"), state, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectTexture:atIndex:"), texture, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectThreadgroupMemoryLength:atIndex:"), length, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetObjectVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setObjectVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetPointSize(size float32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setPointSize:"), size)
}
func (c CaptureMTLRenderCommandEncoder) SetPrimitiveRestartEnabled(enabled bool) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setPrimitiveRestartEnabled:"), enabled)
}
func (c CaptureMTLRenderCommandEncoder) SetPrimitiveRestartEnabledIndex(enabled bool, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setPrimitiveRestartEnabled:index:"), enabled, index)
}
func (c CaptureMTLRenderCommandEncoder) SetProvokingVertexMode(mode uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setProvokingVertexMode:"), mode)
}
func (c CaptureMTLRenderCommandEncoder) SetRenderPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setRenderPipelineState:"), state)
}
func (c CaptureMTLRenderCommandEncoder) SetScissorRectsCount(rects unsafe.Pointer, count uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setScissorRects:count:"), objc.CArray(rects), count)
}
func (c CaptureMTLRenderCommandEncoder) SetStencilCleared() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setStencilCleared"))
}
func (c CaptureMTLRenderCommandEncoder) SetStencilFrontReferenceValueBackReferenceValue(value uint32, value2 uint32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setStencilFrontReferenceValue:backReferenceValue:"), value, value2)
}
func (c CaptureMTLRenderCommandEncoder) SetStencilReferenceValue(value uint32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setStencilReferenceValue:"), value)
}
func (c CaptureMTLRenderCommandEncoder) SetStencilResolveTextureSliceDepthPlaneLevel(texture objectivec.IObject, slice uint64, plane uint64, level uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setStencilResolveTexture:slice:depthPlane:level:"), texture, slice, plane, level)
}
func (c CaptureMTLRenderCommandEncoder) SetStencilResolveTextureSliceDepthPlaneLevelYInvert(texture objectivec.IObject, slice uint64, plane uint64, level uint64, invert bool) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setStencilResolveTexture:slice:depthPlane:level:yInvert:"), texture, slice, plane, level, invert)
}
func (c CaptureMTLRenderCommandEncoder) SetStencilStoreAction(action uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setStencilStoreAction:"), action)
}
func (c CaptureMTLRenderCommandEncoder) SetStencilStoreActionOptions(options uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setStencilStoreActionOptions:"), options)
}
func (c CaptureMTLRenderCommandEncoder) SetTessellationFactorBufferOffsetInstanceStride(buffer objectivec.IObject, offset uint64, stride uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTessellationFactorBuffer:offset:instanceStride:"), buffer, offset, stride)
}
func (c CaptureMTLRenderCommandEncoder) SetTessellationFactorScale(scale float32) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTessellationFactorScale:"), scale)
}
func (c CaptureMTLRenderCommandEncoder) SetThreadgroupMemoryLengthOffsetAtIndex(length uint64, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setThreadgroupMemoryLength:offset:atIndex:"), length, offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileAccelerationStructure:atBufferIndex:"), structure, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileBufferOffset:atIndex:"), offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetTileBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetTileSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileSamplerState:atIndex:"), state, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetTileSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetTileTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileTexture:atIndex:"), texture, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetTileVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetTileVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTileVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetToolsDispatchBufferSPIAtIndexStages(spi uint64, index uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setToolsDispatchBufferSPI:atIndex:stages:"), spi, index, stages)
}
func (c CaptureMTLRenderCommandEncoder) SetTransformFeedbackState(state uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTransformFeedbackState:"), state)
}
func (c CaptureMTLRenderCommandEncoder) SetTriangleFillMode(mode uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTriangleFillMode:"), mode)
}
func (c CaptureMTLRenderCommandEncoder) SetTriangleFrontFillModeBackFillMode(mode uint64, mode2 uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTriangleFrontFillMode:backFillMode:"), mode, mode2)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexAccelerationStructureAtBufferIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexAccelerationStructure:atBufferIndex:"), structure, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexAmplificationCountViewMappings(count uint64, mappings unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexAmplificationCount:viewMappings:"), count, mappings)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexAmplificationModeValue(mode uint64, value uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexAmplificationMode:value:"), mode, value)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBufferWithOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBufferWithOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBufferOffsetAtIndex(offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBufferOffset:atIndex:"), offset, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBufferOffsetAttributeStrideAtIndex(offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBufferOffset:attributeStride:atIndex:"), offset, stride, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBuffersOffsetsAttributeStridesWithRange(buffers []objectivec.IObject, offsets *uint64, strides *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBuffers:offsets:attributeStrides:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, strides, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBytesLengthAtIndex(bytes []byte, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBytes:length:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexBytesLengthAttributeStrideAtIndex(bytes []byte, stride uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexBytes:length:attributeStride:atIndex:"), objc.BytesPointer(bytes), uint(len(bytes)), stride, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexIntersectionFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexIntersectionFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexIntersectionFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexIntersectionFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexSamplerState:atIndex:"), state, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexSamplerStateLodMinClampLodMaxClampAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexSamplerState:lodMinClamp:lodMaxClamp:atIndex:"), state, clamp, clamp2, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexSamplerStateLodMinClampLodMaxClampLodBiasAtIndex(state objectivec.IObject, clamp float32, clamp2 float32, bias float32, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexSamplerState:lodMinClamp:lodMaxClamp:lodBias:atIndex:"), state, clamp, clamp2, bias, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexSamplerStatesLodMinClampsLodMaxClampsWithRange(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexSamplerStates:lodMinClamps:lodMaxClamps:withRange:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexTexture:atIndex:"), texture, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexVisibleFunctionTableAtBufferIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexVisibleFunctionTable:atBufferIndex:"), table, index)
}
func (c CaptureMTLRenderCommandEncoder) SetVertexVisibleFunctionTablesWithBufferRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVertexVisibleFunctionTables:withBufferRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLRenderCommandEncoder) SetViewportTransformEnabled(enabled bool) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setViewportTransformEnabled:"), enabled)
}
func (c CaptureMTLRenderCommandEncoder) SetViewportsCount(viewports unsafe.Pointer, count uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setViewports:count:"), objc.CArray(viewports), count)
}
func (c CaptureMTLRenderCommandEncoder) SetVisibilityResultModeOffset(mode uint64, offset uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVisibilityResultMode:offset:"), mode, offset)
}
func (c CaptureMTLRenderCommandEncoder) TextureBarrier() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("textureBarrier"))
}
func (c CaptureMTLRenderCommandEncoder) Touch() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLRenderCommandEncoder) UpdateFenceAfterStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("updateFence:afterStages:"), fence, stages)
}
func (c CaptureMTLRenderCommandEncoder) UseHeap(heap objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useHeap:"), heap)
}
func (c CaptureMTLRenderCommandEncoder) UseHeapStages(heap objectivec.IObject, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useHeap:stages:"), heap, stages)
}
func (c CaptureMTLRenderCommandEncoder) UseHeapsCount(heaps []objectivec.IObject, count uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useHeaps:count:"), objc.CArray(heaps), count)
}
func (c CaptureMTLRenderCommandEncoder) UseHeapsCountStages(heaps []objectivec.IObject, count uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useHeaps:count:stages:"), objc.CArray(heaps), count, stages)
}
func (c CaptureMTLRenderCommandEncoder) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useResidencySet:"), set)
}
func (c CaptureMTLRenderCommandEncoder) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTLRenderCommandEncoder) UseResourceUsage(resource objectivec.IObject, usage uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useResource:usage:"), resource, usage)
}
func (c CaptureMTLRenderCommandEncoder) UseResourceUsageStages(resource objectivec.IObject, usage uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useResource:usage:stages:"), resource, usage, stages)
}
func (c CaptureMTLRenderCommandEncoder) UseResourceGroupUsageStages(group objectivec.IObject, usage uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useResourceGroup:usage:stages:"), group, usage, stages)
}
func (c CaptureMTLRenderCommandEncoder) UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useResources:count:usage:"), objc.CArray(resources), count, usage)
}
func (c CaptureMTLRenderCommandEncoder) UseResourcesCountUsageStages(resources []objectivec.IObject, count uint64, usage uint64, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("useResources:count:usage:stages:"), objc.CArray(resources), count, usage, stages)
}
func (c CaptureMTLRenderCommandEncoder) WaitForFenceBeforeStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("waitForFence:beforeStages:"), fence, stages)
}
func (c CaptureMTLRenderCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLRenderCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}
func (c CaptureMTLRenderCommandEncoder) InitWithBaseObjectCaptureParallelRenderCommandEncoder(object objectivec.IObject, encoder objectivec.IObject) CaptureMTLRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLRenderCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureParallelRenderCommandEncoder:"), object, encoder)
	return rv
}

func (c CaptureMTLRenderCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRenderCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRenderCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRenderCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLRenderCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) TileHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tileHeight"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) TileWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tileWidth"))
	return rv
}
func (c CaptureMTLRenderCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLRenderCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// AddSplitHandlerSync is a synchronous wrapper around [CaptureMTLRenderCommandEncoder.AddSplitHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLRenderCommandEncoder) AddSplitHandlerSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.AddSplitHandler(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

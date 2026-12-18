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

// The class instance for the [CaptureMTLRenderPipelineState] class.
var (
	_CaptureMTLRenderPipelineStateClass     CaptureMTLRenderPipelineStateClass
	_CaptureMTLRenderPipelineStateClassOnce sync.Once
)

func getCaptureMTLRenderPipelineStateClass() CaptureMTLRenderPipelineStateClass {
	_CaptureMTLRenderPipelineStateClassOnce.Do(func() {
		_CaptureMTLRenderPipelineStateClass = CaptureMTLRenderPipelineStateClass{class: objc.GetClass("CaptureMTLRenderPipelineState")}
	})
	return _CaptureMTLRenderPipelineStateClass
}

// GetCaptureMTLRenderPipelineStateClass returns the class object for CaptureMTLRenderPipelineState.
func GetCaptureMTLRenderPipelineStateClass() CaptureMTLRenderPipelineStateClass {
	return getCaptureMTLRenderPipelineStateClass()
}

type CaptureMTLRenderPipelineStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLRenderPipelineStateClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLRenderPipelineStateClass) Alloc() CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLRenderPipelineState.AllocatedSize]
//   - [CaptureMTLRenderPipelineState.GetBaseObject]
//   - [CaptureMTLRenderPipelineState.CaptureReflection]
//   - [CaptureMTLRenderPipelineState.SetCaptureReflection]
//   - [CaptureMTLRenderPipelineState.CommonInitCaptureDevice]
//   - [CaptureMTLRenderPipelineState.Descriptor]
//   - [CaptureMTLRenderPipelineState.SetDescriptor]
//   - [CaptureMTLRenderPipelineState.Device]
//   - [CaptureMTLRenderPipelineState.EmulationMeshMaxPrimitiveCount]
//   - [CaptureMTLRenderPipelineState.SetEmulationMeshMaxPrimitiveCount]
//   - [CaptureMTLRenderPipelineState.EmulationMeshMaxVertexCount]
//   - [CaptureMTLRenderPipelineState.SetEmulationMeshMaxVertexCount]
//   - [CaptureMTLRenderPipelineState.EmulationMeshPrefixSum1PSO]
//   - [CaptureMTLRenderPipelineState.EmulationMeshPrefixSum2PSO]
//   - [CaptureMTLRenderPipelineState.EmulationMeshPrefixSum3PSO]
//   - [CaptureMTLRenderPipelineState.EmulationMeshShaderIntermediateBufferSlot]
//   - [CaptureMTLRenderPipelineState.SetEmulationMeshShaderIntermediateBufferSlot]
//   - [CaptureMTLRenderPipelineState.EmulationMeshShaderPSO]
//   - [CaptureMTLRenderPipelineState.SetEmulationMeshShaderPSO]
//   - [CaptureMTLRenderPipelineState.EmulationMeshSize]
//   - [CaptureMTLRenderPipelineState.SetEmulationMeshSize]
//   - [CaptureMTLRenderPipelineState.EmulationNoObjectPrefixSumPSO]
//   - [CaptureMTLRenderPipelineState.EmulationObjectPrefixSumPSO]
//   - [CaptureMTLRenderPipelineState.EmulationObjectShaderIntermediateBufferSlot]
//   - [CaptureMTLRenderPipelineState.SetEmulationObjectShaderIntermediateBufferSlot]
//   - [CaptureMTLRenderPipelineState.EmulationObjectShaderPSO]
//   - [CaptureMTLRenderPipelineState.SetEmulationObjectShaderPSO]
//   - [CaptureMTLRenderPipelineState.EmulationPayloadMemoryLength]
//   - [CaptureMTLRenderPipelineState.SetEmulationPayloadMemoryLength]
//   - [CaptureMTLRenderPipelineState.EmulationPrimitiveTopology]
//   - [CaptureMTLRenderPipelineState.SetEmulationPrimitiveTopology]
//   - [CaptureMTLRenderPipelineState.EmulationVertexShaderIntermediateBufferSlot]
//   - [CaptureMTLRenderPipelineState.SetEmulationVertexShaderIntermediateBufferSlot]
//   - [CaptureMTLRenderPipelineState.ExplicitVisibilityGroupID]
//   - [CaptureMTLRenderPipelineState.FragmentFunctionHandleWithFunction]
//   - [CaptureMTLRenderPipelineState.FragmentGlobalConstantsBase]
//   - [CaptureMTLRenderPipelineState.FragmentGlobalConstantsSize]
//   - [CaptureMTLRenderPipelineState.FunctionHandleMap]
//   - [CaptureMTLRenderPipelineState.FunctionHandleWithBinaryFunctionStage]
//   - [CaptureMTLRenderPipelineState.FunctionHandleWithFunctionStage]
//   - [CaptureMTLRenderPipelineState.FunctionHandleWithNameStage]
//   - [CaptureMTLRenderPipelineState.FunctionReflectionWithFunctionDescriptorStage]
//   - [CaptureMTLRenderPipelineState.GetFragmentShaderTelemetryID]
//   - [CaptureMTLRenderPipelineState.GetVertexShaderTelemetryID]
//   - [CaptureMTLRenderPipelineState.GpuAddress]
//   - [CaptureMTLRenderPipelineState.GpuHandle]
//   - [CaptureMTLRenderPipelineState.GpuResourceID]
//   - [CaptureMTLRenderPipelineState.ImageblockSampleLength]
//   - [CaptureMTLRenderPipelineState.Label]
//   - [CaptureMTLRenderPipelineState.MaxTotalThreadgroupsPerMeshGrid]
//   - [CaptureMTLRenderPipelineState.MaxTotalThreadsPerMeshThreadgroup]
//   - [CaptureMTLRenderPipelineState.MaxTotalThreadsPerObjectThreadgroup]
//   - [CaptureMTLRenderPipelineState.MaxTotalThreadsPerThreadgroup]
//   - [CaptureMTLRenderPipelineState.MeshDescriptor]
//   - [CaptureMTLRenderPipelineState.SetMeshDescriptor]
//   - [CaptureMTLRenderPipelineState.MeshFunctionHandleWithFunction]
//   - [CaptureMTLRenderPipelineState.MeshGlobalConstantsBase]
//   - [CaptureMTLRenderPipelineState.MeshGlobalConstantsSize]
//   - [CaptureMTLRenderPipelineState.MeshThreadExecutionWidth]
//   - [CaptureMTLRenderPipelineState.NewFragmentIntersectionFunctionTableWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewFragmentShaderDebugInfo]
//   - [CaptureMTLRenderPipelineState.NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction]
//   - [CaptureMTLRenderPipelineState.NewIntersectionFunctionTableWithDescriptorStage]
//   - [CaptureMTLRenderPipelineState.NewMeshIntersectionFunctionTableWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewObjectIntersectionFunctionTableWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewRenderPipelineDescriptorForSpecialization]
//   - [CaptureMTLRenderPipelineState.NewRenderPipelineStateWithAdditionalBinaryFunctionsError]
//   - [CaptureMTLRenderPipelineState.NewRenderPipelineStateWithAdditionalBinaryFunctionsFragmentAdditionalBinaryFunctionsError]
//   - [CaptureMTLRenderPipelineState.NewRenderPipelineStateWithBinaryFunctionsError]
//   - [CaptureMTLRenderPipelineState.NewTileIntersectionFunctionTableWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewTileRenderPipelineStateWithAdditionalBinaryFunctionsError]
//   - [CaptureMTLRenderPipelineState.NewVertexIntersectionFunctionTableWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewVertexShaderDebugInfo]
//   - [CaptureMTLRenderPipelineState.NewVisibleFunctionTableFromFragmentStageWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewVisibleFunctionTableFromMeshStageWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewVisibleFunctionTableFromObjectStageWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewVisibleFunctionTableFromTileStageWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewVisibleFunctionTableFromVertexStageWithDescriptor]
//   - [CaptureMTLRenderPipelineState.NewVisibleFunctionTableWithDescriptorStage]
//   - [CaptureMTLRenderPipelineState.ObjectFunctionHandleWithFunction]
//   - [CaptureMTLRenderPipelineState.ObjectGlobalConstantsBase]
//   - [CaptureMTLRenderPipelineState.ObjectGlobalConstantsSize]
//   - [CaptureMTLRenderPipelineState.ObjectThreadExecutionWidth]
//   - [CaptureMTLRenderPipelineState.OriginalObject]
//   - [CaptureMTLRenderPipelineState.Reflection]
//   - [CaptureMTLRenderPipelineState.ReflectionForFunctionDescriptor]
//   - [CaptureMTLRenderPipelineState.ResourceIndex]
//   - [CaptureMTLRenderPipelineState.ShaderValidation]
//   - [CaptureMTLRenderPipelineState.ShaderValidationState]
//   - [CaptureMTLRenderPipelineState.StreamReference]
//   - [CaptureMTLRenderPipelineState.SupportIndirectCommandBuffers]
//   - [CaptureMTLRenderPipelineState.SwapObject]
//   - [CaptureMTLRenderPipelineState.TextureWriteRoundingMode]
//   - [CaptureMTLRenderPipelineState.ThreadgroupSizeMatchesTileSize]
//   - [CaptureMTLRenderPipelineState.TileDescriptor]
//   - [CaptureMTLRenderPipelineState.SetTileDescriptor]
//   - [CaptureMTLRenderPipelineState.TileFunctionHandleWithFunction]
//   - [CaptureMTLRenderPipelineState.TileGlobalConstantsBase]
//   - [CaptureMTLRenderPipelineState.TileGlobalConstantsSize]
//   - [CaptureMTLRenderPipelineState.Touch]
//   - [CaptureMTLRenderPipelineState.TraceContext]
//   - [CaptureMTLRenderPipelineState.TraceStream]
//   - [CaptureMTLRenderPipelineState.UniqueIdentifier]
//   - [CaptureMTLRenderPipelineState.UsesMeshShaderEmulation]
//   - [CaptureMTLRenderPipelineState.SetUsesMeshShaderEmulation]
//   - [CaptureMTLRenderPipelineState.VertexFunctionHandleWithFunction]
//   - [CaptureMTLRenderPipelineState.VertexGlobalConstantsBase]
//   - [CaptureMTLRenderPipelineState.VertexGlobalConstantsSize]
//   - [CaptureMTLRenderPipelineState.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLRenderPipelineState.InitWithBaseObjectCapturePipelineLibrary]
//   - [CaptureMTLRenderPipelineState.InitWithBaseObjectCaptureRenderPipelineStateAdditionalBinaryFunctions]
//   - [CaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorCaptureArchive]
//   - [CaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorCaptureCompiler]
//   - [CaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive]
//   - [CaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler]
//   - [CaptureMTLRenderPipelineState.DebugDescription]
//   - [CaptureMTLRenderPipelineState.Description]
//   - [CaptureMTLRenderPipelineState.Hash]
//   - [CaptureMTLRenderPipelineState.Superclass]
type CaptureMTLRenderPipelineState struct {
	objectivec.Object
}

// CaptureMTLRenderPipelineStateFromID constructs a [CaptureMTLRenderPipelineState] from an objc.ID.
func CaptureMTLRenderPipelineStateFromID(id objc.ID) CaptureMTLRenderPipelineState {
	return CaptureMTLRenderPipelineState{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLRenderPipelineState implements ICaptureMTLRenderPipelineState.
var _ ICaptureMTLRenderPipelineState = CaptureMTLRenderPipelineState{}

// An interface definition for the [CaptureMTLRenderPipelineState] class.
//
// # Methods
//
//   - [ICaptureMTLRenderPipelineState.AllocatedSize]
//   - [ICaptureMTLRenderPipelineState.GetBaseObject]
//   - [ICaptureMTLRenderPipelineState.CaptureReflection]
//   - [ICaptureMTLRenderPipelineState.SetCaptureReflection]
//   - [ICaptureMTLRenderPipelineState.CommonInitCaptureDevice]
//   - [ICaptureMTLRenderPipelineState.Descriptor]
//   - [ICaptureMTLRenderPipelineState.SetDescriptor]
//   - [ICaptureMTLRenderPipelineState.Device]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshMaxPrimitiveCount]
//   - [ICaptureMTLRenderPipelineState.SetEmulationMeshMaxPrimitiveCount]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshMaxVertexCount]
//   - [ICaptureMTLRenderPipelineState.SetEmulationMeshMaxVertexCount]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshPrefixSum1PSO]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshPrefixSum2PSO]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshPrefixSum3PSO]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshShaderIntermediateBufferSlot]
//   - [ICaptureMTLRenderPipelineState.SetEmulationMeshShaderIntermediateBufferSlot]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshShaderPSO]
//   - [ICaptureMTLRenderPipelineState.SetEmulationMeshShaderPSO]
//   - [ICaptureMTLRenderPipelineState.EmulationMeshSize]
//   - [ICaptureMTLRenderPipelineState.SetEmulationMeshSize]
//   - [ICaptureMTLRenderPipelineState.EmulationNoObjectPrefixSumPSO]
//   - [ICaptureMTLRenderPipelineState.EmulationObjectPrefixSumPSO]
//   - [ICaptureMTLRenderPipelineState.EmulationObjectShaderIntermediateBufferSlot]
//   - [ICaptureMTLRenderPipelineState.SetEmulationObjectShaderIntermediateBufferSlot]
//   - [ICaptureMTLRenderPipelineState.EmulationObjectShaderPSO]
//   - [ICaptureMTLRenderPipelineState.SetEmulationObjectShaderPSO]
//   - [ICaptureMTLRenderPipelineState.EmulationPayloadMemoryLength]
//   - [ICaptureMTLRenderPipelineState.SetEmulationPayloadMemoryLength]
//   - [ICaptureMTLRenderPipelineState.EmulationPrimitiveTopology]
//   - [ICaptureMTLRenderPipelineState.SetEmulationPrimitiveTopology]
//   - [ICaptureMTLRenderPipelineState.EmulationVertexShaderIntermediateBufferSlot]
//   - [ICaptureMTLRenderPipelineState.SetEmulationVertexShaderIntermediateBufferSlot]
//   - [ICaptureMTLRenderPipelineState.ExplicitVisibilityGroupID]
//   - [ICaptureMTLRenderPipelineState.FragmentFunctionHandleWithFunction]
//   - [ICaptureMTLRenderPipelineState.FragmentGlobalConstantsBase]
//   - [ICaptureMTLRenderPipelineState.FragmentGlobalConstantsSize]
//   - [ICaptureMTLRenderPipelineState.FunctionHandleMap]
//   - [ICaptureMTLRenderPipelineState.FunctionHandleWithBinaryFunctionStage]
//   - [ICaptureMTLRenderPipelineState.FunctionHandleWithFunctionStage]
//   - [ICaptureMTLRenderPipelineState.FunctionHandleWithNameStage]
//   - [ICaptureMTLRenderPipelineState.FunctionReflectionWithFunctionDescriptorStage]
//   - [ICaptureMTLRenderPipelineState.GetFragmentShaderTelemetryID]
//   - [ICaptureMTLRenderPipelineState.GetVertexShaderTelemetryID]
//   - [ICaptureMTLRenderPipelineState.GpuAddress]
//   - [ICaptureMTLRenderPipelineState.GpuHandle]
//   - [ICaptureMTLRenderPipelineState.GpuResourceID]
//   - [ICaptureMTLRenderPipelineState.ImageblockSampleLength]
//   - [ICaptureMTLRenderPipelineState.Label]
//   - [ICaptureMTLRenderPipelineState.MaxTotalThreadgroupsPerMeshGrid]
//   - [ICaptureMTLRenderPipelineState.MaxTotalThreadsPerMeshThreadgroup]
//   - [ICaptureMTLRenderPipelineState.MaxTotalThreadsPerObjectThreadgroup]
//   - [ICaptureMTLRenderPipelineState.MaxTotalThreadsPerThreadgroup]
//   - [ICaptureMTLRenderPipelineState.MeshDescriptor]
//   - [ICaptureMTLRenderPipelineState.SetMeshDescriptor]
//   - [ICaptureMTLRenderPipelineState.MeshFunctionHandleWithFunction]
//   - [ICaptureMTLRenderPipelineState.MeshGlobalConstantsBase]
//   - [ICaptureMTLRenderPipelineState.MeshGlobalConstantsSize]
//   - [ICaptureMTLRenderPipelineState.MeshThreadExecutionWidth]
//   - [ICaptureMTLRenderPipelineState.NewFragmentIntersectionFunctionTableWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewFragmentShaderDebugInfo]
//   - [ICaptureMTLRenderPipelineState.NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction]
//   - [ICaptureMTLRenderPipelineState.NewIntersectionFunctionTableWithDescriptorStage]
//   - [ICaptureMTLRenderPipelineState.NewMeshIntersectionFunctionTableWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewObjectIntersectionFunctionTableWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewRenderPipelineDescriptorForSpecialization]
//   - [ICaptureMTLRenderPipelineState.NewRenderPipelineStateWithAdditionalBinaryFunctionsError]
//   - [ICaptureMTLRenderPipelineState.NewRenderPipelineStateWithAdditionalBinaryFunctionsFragmentAdditionalBinaryFunctionsError]
//   - [ICaptureMTLRenderPipelineState.NewRenderPipelineStateWithBinaryFunctionsError]
//   - [ICaptureMTLRenderPipelineState.NewTileIntersectionFunctionTableWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewTileRenderPipelineStateWithAdditionalBinaryFunctionsError]
//   - [ICaptureMTLRenderPipelineState.NewVertexIntersectionFunctionTableWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewVertexShaderDebugInfo]
//   - [ICaptureMTLRenderPipelineState.NewVisibleFunctionTableFromFragmentStageWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewVisibleFunctionTableFromMeshStageWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewVisibleFunctionTableFromObjectStageWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewVisibleFunctionTableFromTileStageWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewVisibleFunctionTableFromVertexStageWithDescriptor]
//   - [ICaptureMTLRenderPipelineState.NewVisibleFunctionTableWithDescriptorStage]
//   - [ICaptureMTLRenderPipelineState.ObjectFunctionHandleWithFunction]
//   - [ICaptureMTLRenderPipelineState.ObjectGlobalConstantsBase]
//   - [ICaptureMTLRenderPipelineState.ObjectGlobalConstantsSize]
//   - [ICaptureMTLRenderPipelineState.ObjectThreadExecutionWidth]
//   - [ICaptureMTLRenderPipelineState.OriginalObject]
//   - [ICaptureMTLRenderPipelineState.Reflection]
//   - [ICaptureMTLRenderPipelineState.ReflectionForFunctionDescriptor]
//   - [ICaptureMTLRenderPipelineState.ResourceIndex]
//   - [ICaptureMTLRenderPipelineState.ShaderValidation]
//   - [ICaptureMTLRenderPipelineState.ShaderValidationState]
//   - [ICaptureMTLRenderPipelineState.StreamReference]
//   - [ICaptureMTLRenderPipelineState.SupportIndirectCommandBuffers]
//   - [ICaptureMTLRenderPipelineState.SwapObject]
//   - [ICaptureMTLRenderPipelineState.TextureWriteRoundingMode]
//   - [ICaptureMTLRenderPipelineState.ThreadgroupSizeMatchesTileSize]
//   - [ICaptureMTLRenderPipelineState.TileDescriptor]
//   - [ICaptureMTLRenderPipelineState.SetTileDescriptor]
//   - [ICaptureMTLRenderPipelineState.TileFunctionHandleWithFunction]
//   - [ICaptureMTLRenderPipelineState.TileGlobalConstantsBase]
//   - [ICaptureMTLRenderPipelineState.TileGlobalConstantsSize]
//   - [ICaptureMTLRenderPipelineState.Touch]
//   - [ICaptureMTLRenderPipelineState.TraceContext]
//   - [ICaptureMTLRenderPipelineState.TraceStream]
//   - [ICaptureMTLRenderPipelineState.UniqueIdentifier]
//   - [ICaptureMTLRenderPipelineState.UsesMeshShaderEmulation]
//   - [ICaptureMTLRenderPipelineState.SetUsesMeshShaderEmulation]
//   - [ICaptureMTLRenderPipelineState.VertexFunctionHandleWithFunction]
//   - [ICaptureMTLRenderPipelineState.VertexGlobalConstantsBase]
//   - [ICaptureMTLRenderPipelineState.VertexGlobalConstantsSize]
//   - [ICaptureMTLRenderPipelineState.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLRenderPipelineState.InitWithBaseObjectCapturePipelineLibrary]
//   - [ICaptureMTLRenderPipelineState.InitWithBaseObjectCaptureRenderPipelineStateAdditionalBinaryFunctions]
//   - [ICaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorCaptureArchive]
//   - [ICaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorCaptureCompiler]
//   - [ICaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive]
//   - [ICaptureMTLRenderPipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler]
//   - [ICaptureMTLRenderPipelineState.DebugDescription]
//   - [ICaptureMTLRenderPipelineState.Description]
//   - [ICaptureMTLRenderPipelineState.Hash]
//   - [ICaptureMTLRenderPipelineState.Superclass]
type ICaptureMTLRenderPipelineState interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedSize() uint64
	GetBaseObject() unsafe.Pointer
	CaptureReflection() metal.MTLRenderPipelineReflection
	SetCaptureReflection(value metal.MTLRenderPipelineReflection)
	CommonInitCaptureDevice(init_ objectivec.IObject, device objectivec.IObject)
	Descriptor() metal.MTLRenderPipelineDescriptor
	SetDescriptor(value metal.MTLRenderPipelineDescriptor)
	Device() unsafe.Pointer
	EmulationMeshMaxPrimitiveCount() uint64
	SetEmulationMeshMaxPrimitiveCount(value uint64)
	EmulationMeshMaxVertexCount() uint64
	SetEmulationMeshMaxVertexCount(value uint64)
	EmulationMeshPrefixSum1PSO() unsafe.Pointer
	EmulationMeshPrefixSum2PSO() unsafe.Pointer
	EmulationMeshPrefixSum3PSO() unsafe.Pointer
	EmulationMeshShaderIntermediateBufferSlot() uint64
	SetEmulationMeshShaderIntermediateBufferSlot(value uint64)
	EmulationMeshShaderPSO() unsafe.Pointer
	SetEmulationMeshShaderPSO(value unsafe.Pointer)
	EmulationMeshSize() uint64
	SetEmulationMeshSize(value uint64)
	EmulationNoObjectPrefixSumPSO() unsafe.Pointer
	EmulationObjectPrefixSumPSO() unsafe.Pointer
	EmulationObjectShaderIntermediateBufferSlot() uint64
	SetEmulationObjectShaderIntermediateBufferSlot(value uint64)
	EmulationObjectShaderPSO() unsafe.Pointer
	SetEmulationObjectShaderPSO(value unsafe.Pointer)
	EmulationPayloadMemoryLength() uint64
	SetEmulationPayloadMemoryLength(value uint64)
	EmulationPrimitiveTopology() uint64
	SetEmulationPrimitiveTopology(value uint64)
	EmulationVertexShaderIntermediateBufferSlot() uint64
	SetEmulationVertexShaderIntermediateBufferSlot(value uint64)
	ExplicitVisibilityGroupID() uint32
	FragmentFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject
	FragmentGlobalConstantsBase() uint64
	FragmentGlobalConstantsSize() uint64
	FunctionHandleMap() objectivec.IObject
	FunctionHandleWithBinaryFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject
	FunctionHandleWithFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject
	FunctionHandleWithNameStage(name objectivec.IObject, stage uint64) objectivec.IObject
	FunctionReflectionWithFunctionDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject
	GetFragmentShaderTelemetryID() uint32
	GetVertexShaderTelemetryID() uint32
	GpuAddress() uint64
	GpuHandle() uint64
	GpuResourceID() metal.MTLResourceID
	ImageblockSampleLength() uint64
	Label() string
	MaxTotalThreadgroupsPerMeshGrid() uint64
	MaxTotalThreadsPerMeshThreadgroup() uint64
	MaxTotalThreadsPerObjectThreadgroup() uint64
	MaxTotalThreadsPerThreadgroup() uint64
	MeshDescriptor() metal.MTLMeshRenderPipelineDescriptor
	SetMeshDescriptor(value metal.MTLMeshRenderPipelineDescriptor)
	MeshFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject
	MeshGlobalConstantsBase() uint64
	MeshGlobalConstantsSize() uint64
	MeshThreadExecutionWidth() uint64
	NewFragmentIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewFragmentShaderDebugInfo() objectivec.IObject
	NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction(handle *objc.ID, handle2 objectivec.IObject, function objectivec.IObject) bool
	NewIntersectionFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject
	NewMeshIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewObjectIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewRenderPipelineDescriptorForSpecialization() objectivec.IObject
	NewRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithAdditionalBinaryFunctionsFragmentAdditionalBinaryFunctionsError(functions objectivec.IObject, functions2 objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)
	NewTileIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewTileRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)
	NewVertexIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewVertexShaderDebugInfo() objectivec.IObject
	NewVisibleFunctionTableFromFragmentStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewVisibleFunctionTableFromMeshStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewVisibleFunctionTableFromObjectStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewVisibleFunctionTableFromTileStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewVisibleFunctionTableFromVertexStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewVisibleFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject
	ObjectFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject
	ObjectGlobalConstantsBase() uint64
	ObjectGlobalConstantsSize() uint64
	ObjectThreadExecutionWidth() uint64
	OriginalObject() objectivec.IObject
	Reflection() metal.MTLRenderPipelineReflection
	ReflectionForFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject
	ResourceIndex() uint64
	ShaderValidation() int64
	ShaderValidationState() int64
	StreamReference() uint64
	SupportIndirectCommandBuffers() bool
	SwapObject(object objectivec.IObject)
	TextureWriteRoundingMode() int64
	ThreadgroupSizeMatchesTileSize() bool
	TileDescriptor() metal.MTLTileRenderPipelineDescriptor
	SetTileDescriptor(value metal.MTLTileRenderPipelineDescriptor)
	TileFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject
	TileGlobalConstantsBase() uint64
	TileGlobalConstantsSize() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	UniqueIdentifier() uint64
	UsesMeshShaderEmulation() bool
	SetUsesMeshShaderEmulation(value bool)
	VertexFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject
	VertexGlobalConstantsBase() uint64
	VertexGlobalConstantsSize() uint64
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLRenderPipelineState
	InitWithBaseObjectCapturePipelineLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLRenderPipelineState
	InitWithBaseObjectCaptureRenderPipelineStateAdditionalBinaryFunctions(object objectivec.IObject, state objectivec.IObject, functions objectivec.IObject) CaptureMTLRenderPipelineState
	InitWithBaseObjectDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) CaptureMTLRenderPipelineState
	InitWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTLRenderPipelineState
	InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, archive objectivec.IObject) CaptureMTLRenderPipelineState
	InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, compiler objectivec.IObject) CaptureMTLRenderPipelineState
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLRenderPipelineState) Init() CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLRenderPipelineState) Autorelease() CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLRenderPipelineState creates a new CaptureMTLRenderPipelineState instance.
func NewCaptureMTLRenderPipelineState() CaptureMTLRenderPipelineState {
	class := getCaptureMTLRenderPipelineStateClass()
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLRenderPipelineStateWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLRenderPipelineState {
	instance := getCaptureMTLRenderPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRenderPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLRenderPipelineStateFromID(rv)
}

func NewCaptureMTLRenderPipelineStateWithBaseObjectCapturePipelineLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLRenderPipelineState {
	instance := getCaptureMTLRenderPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:capturePipelineLibrary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRenderPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:capturePipelineLibrary:"), object, library)
	return CaptureMTLRenderPipelineStateFromID(rv)
}

func NewCaptureMTLRenderPipelineStateWithBaseObjectCaptureRenderPipelineStateAdditionalBinaryFunctions(object objectivec.IObject, state objectivec.IObject, functions objectivec.IObject) CaptureMTLRenderPipelineState {
	instance := getCaptureMTLRenderPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:additionalBinaryFunctions:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRenderPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:additionalBinaryFunctions:"), object, state, functions)
	return CaptureMTLRenderPipelineStateFromID(rv)
}

func NewCaptureMTLRenderPipelineStateWithBaseObjectDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) CaptureMTLRenderPipelineState {
	instance := getCaptureMTLRenderPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:captureArchive:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRenderPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:captureArchive:"), object, descriptor, archive)
	return CaptureMTLRenderPipelineStateFromID(rv)
}

func NewCaptureMTLRenderPipelineStateWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTLRenderPipelineState {
	instance := getCaptureMTLRenderPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRenderPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:"), object, descriptor, compiler)
	return CaptureMTLRenderPipelineStateFromID(rv)
}

func NewCaptureMTLRenderPipelineStateWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, archive objectivec.IObject) CaptureMTLRenderPipelineState {
	instance := getCaptureMTLRenderPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureArchive:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRenderPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureArchive:"), object, descriptor, descriptor2, archive)
	return CaptureMTLRenderPipelineStateFromID(rv)
}

func NewCaptureMTLRenderPipelineStateWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, compiler objectivec.IObject) CaptureMTLRenderPipelineState {
	instance := getCaptureMTLRenderPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLRenderPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureCompiler:"), object, descriptor, descriptor2, compiler)
	return CaptureMTLRenderPipelineStateFromID(rv)
}

func (c CaptureMTLRenderPipelineState) CommonInitCaptureDevice(init_ objectivec.IObject, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commonInit:captureDevice:"), init_, device)
}
func (c CaptureMTLRenderPipelineState) FragmentFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("fragmentFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) FunctionHandleMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleMap"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) FunctionHandleWithBinaryFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithBinaryFunction:stage:"), function, stage)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) FunctionHandleWithFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithFunction:stage:"), function, stage)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) FunctionHandleWithNameStage(name objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithName:stage:"), name, stage)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) FunctionReflectionWithFunctionDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionReflectionWithFunctionDescriptor:stage:"), descriptor, stage)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) GetFragmentShaderTelemetryID() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("getFragmentShaderTelemetryID"))
	return rv
}
func (c CaptureMTLRenderPipelineState) GetVertexShaderTelemetryID() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("getVertexShaderTelemetryID"))
	return rv
}
func (c CaptureMTLRenderPipelineState) MeshFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("meshFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewFragmentIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFragmentIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewFragmentShaderDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFragmentShaderDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction(handle *objc.ID, handle2 objectivec.IObject, function objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("newFunctionHandle:associatedWithBaseFunctionHandle:captureFunction:"), unsafe.Pointer(handle), handle2, function)
	return rv
}
func (c CaptureMTLRenderPipelineState) NewIntersectionFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIntersectionFunctionTableWithDescriptor:stage:"), descriptor, stage)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewMeshIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMeshIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewObjectIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newObjectIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewRenderPipelineDescriptorForSpecialization() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineDescriptorForSpecialization"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithAdditionalBinaryFunctions:error:"), functions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLRenderPipelineState) NewRenderPipelineStateWithAdditionalBinaryFunctionsFragmentAdditionalBinaryFunctionsError(functions objectivec.IObject, functions2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithAdditionalBinaryFunctions:fragmentAdditionalBinaryFunctions:error:"), functions, functions2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLRenderPipelineState) NewRenderPipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithBinaryFunctions:error:"), functions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLRenderPipelineState) NewTileIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTileIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewTileRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTileRenderPipelineStateWithAdditionalBinaryFunctions:error:"), functions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLRenderPipelineState) NewVertexIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVertexIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewVertexShaderDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVertexShaderDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewVisibleFunctionTableFromFragmentStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableFromFragmentStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewVisibleFunctionTableFromMeshStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableFromMeshStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewVisibleFunctionTableFromObjectStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableFromObjectStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewVisibleFunctionTableFromTileStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableFromTileStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewVisibleFunctionTableFromVertexStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableFromVertexStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) NewVisibleFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableWithDescriptor:stage:"), descriptor, stage)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) ObjectFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("objectFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) ReflectionForFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflectionForFunctionDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) SwapObject(object objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("swapObject:"), object)
}
func (c CaptureMTLRenderPipelineState) TileFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("tileFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLRenderPipelineState) VertexFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("vertexFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLRenderPipelineState) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLRenderPipelineState) InitWithBaseObjectCapturePipelineLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("initWithBaseObject:capturePipelineLibrary:"), object, library)
	return rv
}
func (c CaptureMTLRenderPipelineState) InitWithBaseObjectCaptureRenderPipelineStateAdditionalBinaryFunctions(object objectivec.IObject, state objectivec.IObject, functions objectivec.IObject) CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:additionalBinaryFunctions:"), object, state, functions)
	return rv
}
func (c CaptureMTLRenderPipelineState) InitWithBaseObjectDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:captureArchive:"), object, descriptor, archive)
	return rv
}
func (c CaptureMTLRenderPipelineState) InitWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:"), object, descriptor, compiler)
	return rv
}
func (c CaptureMTLRenderPipelineState) InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, archive objectivec.IObject) CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureArchive:"), object, descriptor, descriptor2, archive)
	return rv
}
func (c CaptureMTLRenderPipelineState) InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, compiler objectivec.IObject) CaptureMTLRenderPipelineState {
	rv := objc.SendIfResponds[CaptureMTLRenderPipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureCompiler:"), object, descriptor, descriptor2, compiler)
	return rv
}

func (c CaptureMTLRenderPipelineState) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLRenderPipelineState) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLRenderPipelineState) CaptureReflection() metal.MTLRenderPipelineReflection {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureReflection"))
	return metal.MTLRenderPipelineReflectionFromID(objc.ID(rv))
}
func (c CaptureMTLRenderPipelineState) SetCaptureReflection(value metal.MTLRenderPipelineReflection) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCaptureReflection:"), value)
}
func (c CaptureMTLRenderPipelineState) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRenderPipelineState) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRenderPipelineState) Descriptor() metal.MTLRenderPipelineDescriptor {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("descriptor"))
	return metal.MTLRenderPipelineDescriptorFromID(objc.ID(rv))
}
func (c CaptureMTLRenderPipelineState) SetDescriptor(value metal.MTLRenderPipelineDescriptor) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDescriptor:"), value)
}
func (c CaptureMTLRenderPipelineState) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLRenderPipelineState) EmulationMeshMaxPrimitiveCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationMeshMaxPrimitiveCount"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationMeshMaxPrimitiveCount(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationMeshMaxPrimitiveCount:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationMeshMaxVertexCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationMeshMaxVertexCount"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationMeshMaxVertexCount(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationMeshMaxVertexCount:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationMeshPrefixSum1PSO() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("emulationMeshPrefixSum1PSO"))
	return rv
}
func (c CaptureMTLRenderPipelineState) EmulationMeshPrefixSum2PSO() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("emulationMeshPrefixSum2PSO"))
	return rv
}
func (c CaptureMTLRenderPipelineState) EmulationMeshPrefixSum3PSO() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("emulationMeshPrefixSum3PSO"))
	return rv
}
func (c CaptureMTLRenderPipelineState) EmulationMeshShaderIntermediateBufferSlot() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationMeshShaderIntermediateBufferSlot"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationMeshShaderIntermediateBufferSlot(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationMeshShaderIntermediateBufferSlot:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationMeshShaderPSO() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("emulationMeshShaderPSO"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationMeshShaderPSO(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationMeshShaderPSO:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationMeshSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationMeshSize"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationMeshSize(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationMeshSize:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationNoObjectPrefixSumPSO() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("emulationNoObjectPrefixSumPSO"))
	return rv
}
func (c CaptureMTLRenderPipelineState) EmulationObjectPrefixSumPSO() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("emulationObjectPrefixSumPSO"))
	return rv
}
func (c CaptureMTLRenderPipelineState) EmulationObjectShaderIntermediateBufferSlot() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationObjectShaderIntermediateBufferSlot"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationObjectShaderIntermediateBufferSlot(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationObjectShaderIntermediateBufferSlot:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationObjectShaderPSO() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("emulationObjectShaderPSO"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationObjectShaderPSO(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationObjectShaderPSO:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationPayloadMemoryLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationPayloadMemoryLength"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationPayloadMemoryLength(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationPayloadMemoryLength:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationPrimitiveTopology() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationPrimitiveTopology"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationPrimitiveTopology(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationPrimitiveTopology:"), value)
}
func (c CaptureMTLRenderPipelineState) EmulationVertexShaderIntermediateBufferSlot() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("emulationVertexShaderIntermediateBufferSlot"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetEmulationVertexShaderIntermediateBufferSlot(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEmulationVertexShaderIntermediateBufferSlot:"), value)
}
func (c CaptureMTLRenderPipelineState) ExplicitVisibilityGroupID() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("explicitVisibilityGroupID"))
	return rv
}
func (c CaptureMTLRenderPipelineState) FragmentGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("fragmentGlobalConstantsBase"))
	return rv
}
func (c CaptureMTLRenderPipelineState) FragmentGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("fragmentGlobalConstantsSize"))
	return rv
}
func (c CaptureMTLRenderPipelineState) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLRenderPipelineState) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLRenderPipelineState) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLRenderPipelineState) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLRenderPipelineState) ImageblockSampleLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("imageblockSampleLength"))
	return rv
}
func (c CaptureMTLRenderPipelineState) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLRenderPipelineState) MaxTotalThreadgroupsPerMeshGrid() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTotalThreadgroupsPerMeshGrid"))
	return rv
}
func (c CaptureMTLRenderPipelineState) MaxTotalThreadsPerMeshThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTotalThreadsPerMeshThreadgroup"))
	return rv
}
func (c CaptureMTLRenderPipelineState) MaxTotalThreadsPerObjectThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTotalThreadsPerObjectThreadgroup"))
	return rv
}
func (c CaptureMTLRenderPipelineState) MaxTotalThreadsPerThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTotalThreadsPerThreadgroup"))
	return rv
}
func (c CaptureMTLRenderPipelineState) MeshDescriptor() metal.MTLMeshRenderPipelineDescriptor {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("meshDescriptor"))
	return metal.MTLMeshRenderPipelineDescriptorFromID(objc.ID(rv))
}
func (c CaptureMTLRenderPipelineState) SetMeshDescriptor(value metal.MTLMeshRenderPipelineDescriptor) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMeshDescriptor:"), value)
}
func (c CaptureMTLRenderPipelineState) MeshGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("meshGlobalConstantsBase"))
	return rv
}
func (c CaptureMTLRenderPipelineState) MeshGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("meshGlobalConstantsSize"))
	return rv
}
func (c CaptureMTLRenderPipelineState) MeshThreadExecutionWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("meshThreadExecutionWidth"))
	return rv
}
func (c CaptureMTLRenderPipelineState) ObjectGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("objectGlobalConstantsBase"))
	return rv
}
func (c CaptureMTLRenderPipelineState) ObjectGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("objectGlobalConstantsSize"))
	return rv
}
func (c CaptureMTLRenderPipelineState) ObjectThreadExecutionWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("objectThreadExecutionWidth"))
	return rv
}
func (c CaptureMTLRenderPipelineState) Reflection() metal.MTLRenderPipelineReflection {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflection"))
	return metal.MTLRenderPipelineReflectionFromID(objc.ID(rv))
}
func (c CaptureMTLRenderPipelineState) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLRenderPipelineState) ShaderValidation() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("shaderValidation"))
	return rv
}
func (c CaptureMTLRenderPipelineState) ShaderValidationState() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("shaderValidationState"))
	return rv
}
func (c CaptureMTLRenderPipelineState) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLRenderPipelineState) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SupportIndirectCommandBuffers() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportIndirectCommandBuffers"))
	return rv
}
func (c CaptureMTLRenderPipelineState) TextureWriteRoundingMode() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("textureWriteRoundingMode"))
	return rv
}
func (c CaptureMTLRenderPipelineState) ThreadgroupSizeMatchesTileSize() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("threadgroupSizeMatchesTileSize"))
	return rv
}
func (c CaptureMTLRenderPipelineState) TileDescriptor() metal.MTLTileRenderPipelineDescriptor {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("tileDescriptor"))
	return metal.MTLTileRenderPipelineDescriptorFromID(objc.ID(rv))
}
func (c CaptureMTLRenderPipelineState) SetTileDescriptor(value metal.MTLTileRenderPipelineDescriptor) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setTileDescriptor:"), value)
}
func (c CaptureMTLRenderPipelineState) TileGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tileGlobalConstantsBase"))
	return rv
}
func (c CaptureMTLRenderPipelineState) TileGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("tileGlobalConstantsSize"))
	return rv
}
func (c CaptureMTLRenderPipelineState) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLRenderPipelineState) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}
func (c CaptureMTLRenderPipelineState) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
func (c CaptureMTLRenderPipelineState) UsesMeshShaderEmulation() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("usesMeshShaderEmulation"))
	return rv
}
func (c CaptureMTLRenderPipelineState) SetUsesMeshShaderEmulation(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setUsesMeshShaderEmulation:"), value)
}
func (c CaptureMTLRenderPipelineState) VertexGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("vertexGlobalConstantsBase"))
	return rv
}
func (c CaptureMTLRenderPipelineState) VertexGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("vertexGlobalConstantsSize"))
	return rv
}

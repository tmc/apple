// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLRenderPipelineStateSPI protocol.
type MTLRenderPipelineStateSPI interface {
	objectivec.IObject

	// AllocatedSize protocol.
	AllocatedSize() uint64

	// EmulationMeshMaxPrimitiveCount protocol.
	EmulationMeshMaxPrimitiveCount() uint64

	// EmulationMeshMaxVertexCount protocol.
	EmulationMeshMaxVertexCount() uint64

	// EmulationMeshPrefixSum1PSO protocol.
	EmulationMeshPrefixSum1PSO() objectivec.IObject

	// EmulationMeshPrefixSum2PSO protocol.
	EmulationMeshPrefixSum2PSO() objectivec.IObject

	// EmulationMeshPrefixSum3PSO protocol.
	EmulationMeshPrefixSum3PSO() objectivec.IObject

	// EmulationMeshShaderIntermediateBufferSlot protocol.
	EmulationMeshShaderIntermediateBufferSlot() uint64

	// EmulationMeshShaderPSO protocol.
	EmulationMeshShaderPSO() objectivec.IObject

	// EmulationMeshSize protocol.
	EmulationMeshSize() uint64

	// EmulationNoObjectPrefixSumPSO protocol.
	EmulationNoObjectPrefixSumPSO() objectivec.IObject

	// EmulationObjectPrefixSumPSO protocol.
	EmulationObjectPrefixSumPSO() objectivec.IObject

	// EmulationObjectShaderIntermediateBufferSlot protocol.
	EmulationObjectShaderIntermediateBufferSlot() uint64

	// EmulationObjectShaderPSO protocol.
	EmulationObjectShaderPSO() objectivec.IObject

	// EmulationPayloadMemoryLength protocol.
	EmulationPayloadMemoryLength() uint64

	// EmulationPrimitiveTopology protocol.
	EmulationPrimitiveTopology() uint64

	// EmulationVertexShaderIntermediateBufferSlot protocol.
	EmulationVertexShaderIntermediateBufferSlot() uint64

	// ExplicitVisibilityGroupID protocol.
	ExplicitVisibilityGroupID() uint32

	// FragmentDebugInstrumentationData protocol.
	FragmentDebugInstrumentationData() objectivec.IObject

	// FragmentFunctionHandleWithFunction protocol.
	FragmentFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject

	// FragmentGlobalConstantsBase protocol.
	FragmentGlobalConstantsBase() uint64

	// FragmentGlobalConstantsSize protocol.
	FragmentGlobalConstantsSize() uint64

	// FunctionReflectionWithFunctionDescriptorStage protocol.
	FunctionReflectionWithFunctionDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject

	// GetFragmentShaderTelemetryID protocol.
	GetFragmentShaderTelemetryID() uint32

	// GetVertexShaderTelemetryID protocol.
	GetVertexShaderTelemetryID() uint32

	// GpuAddress protocol.
	GpuAddress() uint64

	// GpuHandle protocol.
	GpuHandle() uint64

	// MaxTotalThreadsPerMeshThreadgroup protocol.
	MaxTotalThreadsPerMeshThreadgroup() uint64

	// MaxTotalThreadsPerObjectThreadgroup protocol.
	MaxTotalThreadsPerObjectThreadgroup() uint64

	// MeshDebugInstrumentationData protocol.
	MeshDebugInstrumentationData() objectivec.IObject

	// MeshFunctionHandleWithFunction protocol.
	MeshFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject

	// MeshGlobalConstantsBase protocol.
	MeshGlobalConstantsBase() uint64

	// MeshGlobalConstantsSize protocol.
	MeshGlobalConstantsSize() uint64

	// MeshThreadExecutionWidth protocol.
	MeshThreadExecutionWidth() uint64

	// NewFragmentIntersectionFunctionTableWithDescriptor protocol.
	NewFragmentIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewFragmentShaderDebugInfo protocol.
	NewFragmentShaderDebugInfo() objectivec.IObject

	// NewMeshIntersectionFunctionTableWithDescriptor protocol.
	NewMeshIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewObjectIntersectionFunctionTableWithDescriptor protocol.
	NewObjectIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewRenderPipelineStateWithAdditionalBinaryFunctionsFragmentAdditionalBinaryFunctionsError protocol.
	NewRenderPipelineStateWithAdditionalBinaryFunctionsFragmentAdditionalBinaryFunctionsError(functions objectivec.IObject, functions2 objectivec.IObject) (objectivec.IObject, error)

	// NewTileIntersectionFunctionTableWithDescriptor protocol.
	NewTileIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewTileRenderPipelineStateWithAdditionalBinaryFunctionsError protocol.
	NewTileRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)

	// NewVertexIntersectionFunctionTableWithDescriptor protocol.
	NewVertexIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewVertexShaderDebugInfo protocol.
	NewVertexShaderDebugInfo() objectivec.IObject

	// NewVisibleFunctionTableFromFragmentStageWithDescriptor protocol.
	NewVisibleFunctionTableFromFragmentStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewVisibleFunctionTableFromMeshStageWithDescriptor protocol.
	NewVisibleFunctionTableFromMeshStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewVisibleFunctionTableFromObjectStageWithDescriptor protocol.
	NewVisibleFunctionTableFromObjectStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewVisibleFunctionTableFromTileStageWithDescriptor protocol.
	NewVisibleFunctionTableFromTileStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewVisibleFunctionTableFromVertexStageWithDescriptor protocol.
	NewVisibleFunctionTableFromVertexStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// ObjectDebugInstrumentationData protocol.
	ObjectDebugInstrumentationData() objectivec.IObject

	// ObjectFunctionHandleWithFunction protocol.
	ObjectFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject

	// ObjectGlobalConstantsBase protocol.
	ObjectGlobalConstantsBase() uint64

	// ObjectGlobalConstantsSize protocol.
	ObjectGlobalConstantsSize() uint64

	// ObjectThreadExecutionWidth protocol.
	ObjectThreadExecutionWidth() uint64

	// Reflection protocol.
	Reflection() objectivec.IObject

	// ReflectionForFunctionDescriptor protocol.
	ReflectionForFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// ResourceIndex protocol.
	ResourceIndex() uint64

	// SetEmulationMeshMaxPrimitiveCount protocol.
	SetEmulationMeshMaxPrimitiveCount(count uint64)

	// SetEmulationMeshMaxVertexCount protocol.
	SetEmulationMeshMaxVertexCount(count uint64)

	// SetEmulationMeshShaderIntermediateBufferSlot protocol.
	SetEmulationMeshShaderIntermediateBufferSlot(slot uint64)

	// SetEmulationMeshShaderPSO protocol.
	SetEmulationMeshShaderPSO(pso objectivec.IObject)

	// SetEmulationMeshSize protocol.
	SetEmulationMeshSize(size uint64)

	// SetEmulationObjectShaderIntermediateBufferSlot protocol.
	SetEmulationObjectShaderIntermediateBufferSlot(slot uint64)

	// SetEmulationObjectShaderPSO protocol.
	SetEmulationObjectShaderPSO(pso objectivec.IObject)

	// SetEmulationPayloadMemoryLength protocol.
	SetEmulationPayloadMemoryLength(length uint64)

	// SetEmulationPrimitiveTopology protocol.
	SetEmulationPrimitiveTopology(topology uint64)

	// SetEmulationVertexShaderIntermediateBufferSlot protocol.
	SetEmulationVertexShaderIntermediateBufferSlot(slot uint64)

	// SetFragmentGlobalConstantsBase protocol.
	SetFragmentGlobalConstantsBase(base uint64)

	// SetFragmentGlobalConstantsSize protocol.
	SetFragmentGlobalConstantsSize(size uint64)

	// SetMeshGlobalConstantsBase protocol.
	SetMeshGlobalConstantsBase(base uint64)

	// SetMeshGlobalConstantsSize protocol.
	SetMeshGlobalConstantsSize(size uint64)

	// SetObjectGlobalConstantsBase protocol.
	SetObjectGlobalConstantsBase(base uint64)

	// SetObjectGlobalConstantsSize protocol.
	SetObjectGlobalConstantsSize(size uint64)

	// SetTileGlobalConstantsBase protocol.
	SetTileGlobalConstantsBase(base uint64)

	// SetTileGlobalConstantsSize protocol.
	SetTileGlobalConstantsSize(size uint64)

	// SetUsesMeshShaderEmulation protocol.
	SetUsesMeshShaderEmulation(emulation bool)

	// SetVertexGlobalConstantsBase protocol.
	SetVertexGlobalConstantsBase(base uint64)

	// SetVertexGlobalConstantsSize protocol.
	SetVertexGlobalConstantsSize(size uint64)

	// ShaderValidationState protocol.
	ShaderValidationState() int64

	// TextureWriteRoundingMode protocol.
	TextureWriteRoundingMode() int64

	// TileDebugInstrumentationData protocol.
	TileDebugInstrumentationData() objectivec.IObject

	// TileFunctionHandleWithFunction protocol.
	TileFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject

	// TileGlobalConstantsBase protocol.
	TileGlobalConstantsBase() uint64

	// TileGlobalConstantsSize protocol.
	TileGlobalConstantsSize() uint64

	// UniqueIdentifier protocol.
	UniqueIdentifier() uint64

	// UsesMeshShaderEmulation protocol.
	UsesMeshShaderEmulation() bool

	// VertexDebugInstrumentationData protocol.
	VertexDebugInstrumentationData() objectivec.IObject

	// VertexFunctionHandleWithFunction protocol.
	VertexFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject

	// VertexGlobalConstantsBase protocol.
	VertexGlobalConstantsBase() uint64

	// VertexGlobalConstantsSize protocol.
	VertexGlobalConstantsSize() uint64
}

// MTLRenderPipelineStateSPIObject wraps an existing Objective-C object that conforms to the MTLRenderPipelineStateSPI protocol.
type MTLRenderPipelineStateSPIObject struct {
	objectivec.Object
}

func (o MTLRenderPipelineStateSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLRenderPipelineStateSPIObjectFromID constructs a [MTLRenderPipelineStateSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLRenderPipelineStateSPIObjectFromID(id objc.ID) MTLRenderPipelineStateSPIObject {
	return MTLRenderPipelineStateSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLRenderPipelineStateSPIObject) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("allocatedSize"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshMaxPrimitiveCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationMeshMaxPrimitiveCount"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshMaxVertexCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationMeshMaxVertexCount"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshPrefixSum1PSO() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("emulationMeshPrefixSum1PSO"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshPrefixSum2PSO() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("emulationMeshPrefixSum2PSO"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshPrefixSum3PSO() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("emulationMeshPrefixSum3PSO"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshShaderIntermediateBufferSlot() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationMeshShaderIntermediateBufferSlot"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshShaderPSO() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("emulationMeshShaderPSO"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) EmulationMeshSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationMeshSize"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationNoObjectPrefixSumPSO() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("emulationNoObjectPrefixSumPSO"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) EmulationObjectPrefixSumPSO() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("emulationObjectPrefixSumPSO"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) EmulationObjectShaderIntermediateBufferSlot() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationObjectShaderIntermediateBufferSlot"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationObjectShaderPSO() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("emulationObjectShaderPSO"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) EmulationPayloadMemoryLength() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationPayloadMemoryLength"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationPrimitiveTopology() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationPrimitiveTopology"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) EmulationVertexShaderIntermediateBufferSlot() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("emulationVertexShaderIntermediateBufferSlot"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) ExplicitVisibilityGroupID() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("explicitVisibilityGroupID"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) FragmentDebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fragmentDebugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) FragmentFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fragmentFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) FragmentGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("fragmentGlobalConstantsBase"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) FragmentGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("fragmentGlobalConstantsSize"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) FunctionReflectionWithFunctionDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionReflectionWithFunctionDescriptor:stage:"), descriptor, stage)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) GetFragmentShaderTelemetryID() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("getFragmentShaderTelemetryID"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) GetVertexShaderTelemetryID() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("getVertexShaderTelemetryID"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("gpuAddress"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("gpuHandle"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) MaxTotalThreadsPerMeshThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTotalThreadsPerMeshThreadgroup"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) MaxTotalThreadsPerObjectThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTotalThreadsPerObjectThreadgroup"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) MeshDebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("meshDebugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) MeshFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("meshFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) MeshGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("meshGlobalConstantsBase"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) MeshGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("meshGlobalConstantsSize"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) MeshThreadExecutionWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("meshThreadExecutionWidth"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) NewFragmentIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFragmentIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewFragmentShaderDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFragmentShaderDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewMeshIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newMeshIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewObjectIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newObjectIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewRenderPipelineStateWithAdditionalBinaryFunctionsFragmentAdditionalBinaryFunctionsError(functions objectivec.IObject, functions2 objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithAdditionalBinaryFunctions:fragmentAdditionalBinaryFunctions:error:"), functions, functions2)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLRenderPipelineStateSPIObject) NewTileIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTileIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewTileRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newTileRenderPipelineStateWithAdditionalBinaryFunctions:error:"), functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLRenderPipelineStateSPIObject) NewVertexIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVertexIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewVertexShaderDebugInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVertexShaderDebugInfo"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewVisibleFunctionTableFromFragmentStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableFromFragmentStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewVisibleFunctionTableFromMeshStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableFromMeshStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewVisibleFunctionTableFromObjectStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableFromObjectStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewVisibleFunctionTableFromTileStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableFromTileStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) NewVisibleFunctionTableFromVertexStageWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableFromVertexStageWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) ObjectDebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("objectDebugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) ObjectFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("objectFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) ObjectGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("objectGlobalConstantsBase"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) ObjectGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("objectGlobalConstantsSize"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) ObjectThreadExecutionWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("objectThreadExecutionWidth"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) Reflection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflection"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) ReflectionForFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflectionForFunctionDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceIndex"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationMeshMaxPrimitiveCount(count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationMeshMaxPrimitiveCount:"), count)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationMeshMaxVertexCount(count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationMeshMaxVertexCount:"), count)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationMeshShaderIntermediateBufferSlot(slot uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationMeshShaderIntermediateBufferSlot:"), slot)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationMeshShaderPSO(pso objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationMeshShaderPSO:"), pso)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationMeshSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationMeshSize:"), size)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationObjectShaderIntermediateBufferSlot(slot uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationObjectShaderIntermediateBufferSlot:"), slot)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationObjectShaderPSO(pso objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationObjectShaderPSO:"), pso)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationPayloadMemoryLength(length uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationPayloadMemoryLength:"), length)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationPrimitiveTopology(topology uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationPrimitiveTopology:"), topology)
}
func (o MTLRenderPipelineStateSPIObject) SetEmulationVertexShaderIntermediateBufferSlot(slot uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setEmulationVertexShaderIntermediateBufferSlot:"), slot)
}
func (o MTLRenderPipelineStateSPIObject) SetFragmentGlobalConstantsBase(base uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFragmentGlobalConstantsBase:"), base)
}
func (o MTLRenderPipelineStateSPIObject) SetFragmentGlobalConstantsSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setFragmentGlobalConstantsSize:"), size)
}
func (o MTLRenderPipelineStateSPIObject) SetMeshGlobalConstantsBase(base uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshGlobalConstantsBase:"), base)
}
func (o MTLRenderPipelineStateSPIObject) SetMeshGlobalConstantsSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMeshGlobalConstantsSize:"), size)
}
func (o MTLRenderPipelineStateSPIObject) SetObjectGlobalConstantsBase(base uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectGlobalConstantsBase:"), base)
}
func (o MTLRenderPipelineStateSPIObject) SetObjectGlobalConstantsSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setObjectGlobalConstantsSize:"), size)
}
func (o MTLRenderPipelineStateSPIObject) SetTileGlobalConstantsBase(base uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTileGlobalConstantsBase:"), base)
}
func (o MTLRenderPipelineStateSPIObject) SetTileGlobalConstantsSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTileGlobalConstantsSize:"), size)
}
func (o MTLRenderPipelineStateSPIObject) SetUsesMeshShaderEmulation(emulation bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setUsesMeshShaderEmulation:"), emulation)
}
func (o MTLRenderPipelineStateSPIObject) SetVertexGlobalConstantsBase(base uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVertexGlobalConstantsBase:"), base)
}
func (o MTLRenderPipelineStateSPIObject) SetVertexGlobalConstantsSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setVertexGlobalConstantsSize:"), size)
}
func (o MTLRenderPipelineStateSPIObject) ShaderValidationState() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("shaderValidationState"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) TextureWriteRoundingMode() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("textureWriteRoundingMode"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) TileDebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tileDebugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) TileFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tileFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) TileGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("tileGlobalConstantsBase"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) TileGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("tileGlobalConstantsSize"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) UsesMeshShaderEmulation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("usesMeshShaderEmulation"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) VertexDebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("vertexDebugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) VertexFunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("vertexFunctionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateSPIObject) VertexGlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("vertexGlobalConstantsBase"))
	return rv
}
func (o MTLRenderPipelineStateSPIObject) VertexGlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("vertexGlobalConstantsSize"))
	return rv
}

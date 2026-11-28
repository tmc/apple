// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLComputePipelineStateSPI protocol.
type MTLComputePipelineStateSPI interface {
	objectivec.IObject

	// AllocatedSize protocol.
	AllocatedSize() uint64

	// DebugInstrumentationData protocol.
	DebugInstrumentationData() objectivec.IObject

	// FunctionHandleWithBinaryFunction protocol.
	FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject

	// FunctionHandleWithName protocol.
	FunctionHandleWithName(name objectivec.IObject) objectivec.IObject

	// FunctionReflectionWithFunctionDescriptor protocol.
	FunctionReflectionWithFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// GetComputeKernelTelemetryID protocol.
	GetComputeKernelTelemetryID() uint32

	// GlobalConstantsBase protocol.
	GlobalConstantsBase() uint64

	// GlobalConstantsSize protocol.
	GlobalConstantsSize() uint64

	// GpuAddress protocol.
	GpuAddress() uint64

	// GpuHandle protocol.
	GpuHandle() uint64

	// NewComputePipelineStateWithAdditionalBinaryFunctionsResourceIndicesError protocol.
	NewComputePipelineStateWithAdditionalBinaryFunctionsResourceIndicesError(functions objectivec.IObject, indices *uint64) (objectivec.IObject, error)

	// Reflection protocol.
	Reflection() objectivec.IObject

	// ResourceIndex protocol.
	ResourceIndex() uint64

	// SetGlobalConstantsBase protocol.
	SetGlobalConstantsBase(base uint64)

	// SetGlobalConstantsSize protocol.
	SetGlobalConstantsSize(size uint64)

	// ShaderValidationState protocol.
	ShaderValidationState() int64

	// StaticThreadgroupMemoryLength protocol.
	StaticThreadgroupMemoryLength() uint64

	// TextureWriteRoundingMode protocol.
	TextureWriteRoundingMode() int64

	// UniqueIdentifier protocol.
	UniqueIdentifier() uint64
}

// MTLComputePipelineStateSPIObject wraps an existing Objective-C object that conforms to the MTLComputePipelineStateSPI protocol.
type MTLComputePipelineStateSPIObject struct {
	objectivec.Object
}

func (o MTLComputePipelineStateSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLComputePipelineStateSPIObjectFromID constructs a [MTLComputePipelineStateSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLComputePipelineStateSPIObjectFromID(id objc.ID) MTLComputePipelineStateSPIObject {
	return MTLComputePipelineStateSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLComputePipelineStateSPIObject) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("allocatedSize"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) DebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateSPIObject) FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithBinaryFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateSPIObject) FunctionHandleWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateSPIObject) FunctionReflectionWithFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionReflectionWithFunctionDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateSPIObject) GetComputeKernelTelemetryID() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("getComputeKernelTelemetryID"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) GlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalConstantsBase"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) GlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalConstantsSize"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("gpuAddress"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("gpuHandle"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) NewComputePipelineStateWithAdditionalBinaryFunctionsResourceIndicesError(functions objectivec.IObject, indices *uint64) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithAdditionalBinaryFunctions:resourceIndices:error:"), functions, unsafe.Pointer(indices))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLComputePipelineStateSPIObject) Reflection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflection"))
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateSPIObject) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceIndex"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) SetGlobalConstantsBase(base uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setGlobalConstantsBase:"), base)
}
func (o MTLComputePipelineStateSPIObject) SetGlobalConstantsSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setGlobalConstantsSize:"), size)
}
func (o MTLComputePipelineStateSPIObject) ShaderValidationState() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("shaderValidationState"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) StaticThreadgroupMemoryLength() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("staticThreadgroupMemoryLength"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) TextureWriteRoundingMode() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("textureWriteRoundingMode"))
	return rv
}
func (o MTLComputePipelineStateSPIObject) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("uniqueIdentifier"))
	return rv
}

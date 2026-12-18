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

// The class instance for the [CaptureMTLComputePipelineState] class.
var (
	_CaptureMTLComputePipelineStateClass     CaptureMTLComputePipelineStateClass
	_CaptureMTLComputePipelineStateClassOnce sync.Once
)

func getCaptureMTLComputePipelineStateClass() CaptureMTLComputePipelineStateClass {
	_CaptureMTLComputePipelineStateClassOnce.Do(func() {
		_CaptureMTLComputePipelineStateClass = CaptureMTLComputePipelineStateClass{class: objc.GetClass("CaptureMTLComputePipelineState")}
	})
	return _CaptureMTLComputePipelineStateClass
}

// GetCaptureMTLComputePipelineStateClass returns the class object for CaptureMTLComputePipelineState.
func GetCaptureMTLComputePipelineStateClass() CaptureMTLComputePipelineStateClass {
	return getCaptureMTLComputePipelineStateClass()
}

type CaptureMTLComputePipelineStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLComputePipelineStateClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLComputePipelineStateClass) Alloc() CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLComputePipelineState.AllocatedSize]
//   - [CaptureMTLComputePipelineState.GetBaseObject]
//   - [CaptureMTLComputePipelineState.CaptureReflection]
//   - [CaptureMTLComputePipelineState.SetCaptureReflection]
//   - [CaptureMTLComputePipelineState.CommonInitCaptureDevice]
//   - [CaptureMTLComputePipelineState.Descriptor]
//   - [CaptureMTLComputePipelineState.SetDescriptor]
//   - [CaptureMTLComputePipelineState.Device]
//   - [CaptureMTLComputePipelineState.ForwardProgressUsage]
//   - [CaptureMTLComputePipelineState.Function]
//   - [CaptureMTLComputePipelineState.SetFunction]
//   - [CaptureMTLComputePipelineState.FunctionHandleMap]
//   - [CaptureMTLComputePipelineState.FunctionHandleWithBinaryFunction]
//   - [CaptureMTLComputePipelineState.FunctionHandleWithFunction]
//   - [CaptureMTLComputePipelineState.FunctionHandleWithName]
//   - [CaptureMTLComputePipelineState.FunctionReflectionWithFunctionDescriptor]
//   - [CaptureMTLComputePipelineState.GetComputeKernelTelemetryID]
//   - [CaptureMTLComputePipelineState.GlobalConstantsBase]
//   - [CaptureMTLComputePipelineState.GlobalConstantsSize]
//   - [CaptureMTLComputePipelineState.GpuAddress]
//   - [CaptureMTLComputePipelineState.GpuHandle]
//   - [CaptureMTLComputePipelineState.GpuResourceID]
//   - [CaptureMTLComputePipelineState.Label]
//   - [CaptureMTLComputePipelineState.MaxTotalThreadsPerThreadgroup]
//   - [CaptureMTLComputePipelineState.NewComputePipelineStateWithAdditionalBinaryFunctionsError]
//   - [CaptureMTLComputePipelineState.NewComputePipelineStateWithAdditionalBinaryFunctionsResourceIndicesError]
//   - [CaptureMTLComputePipelineState.NewComputePipelineStateWithBinaryFunctionsError]
//   - [CaptureMTLComputePipelineState.NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction]
//   - [CaptureMTLComputePipelineState.NewIntersectionFunctionTableWithDescriptor]
//   - [CaptureMTLComputePipelineState.NewVisibleFunctionTableWithDescriptor]
//   - [CaptureMTLComputePipelineState.OriginalObject]
//   - [CaptureMTLComputePipelineState.Reflection]
//   - [CaptureMTLComputePipelineState.ResourceIndex]
//   - [CaptureMTLComputePipelineState.ShaderValidation]
//   - [CaptureMTLComputePipelineState.ShaderValidationState]
//   - [CaptureMTLComputePipelineState.StaticThreadgroupMemoryLength]
//   - [CaptureMTLComputePipelineState.StreamReference]
//   - [CaptureMTLComputePipelineState.SupportIndirectCommandBuffers]
//   - [CaptureMTLComputePipelineState.TextureWriteRoundingMode]
//   - [CaptureMTLComputePipelineState.ThreadExecutionWidth]
//   - [CaptureMTLComputePipelineState.Touch]
//   - [CaptureMTLComputePipelineState.TraceContext]
//   - [CaptureMTLComputePipelineState.TraceStream]
//   - [CaptureMTLComputePipelineState.UniqueIdentifier]
//   - [CaptureMTLComputePipelineState.InitWithBaseObjectCaptureComputePipelineStateAdditionalBinaryFunctions]
//   - [CaptureMTLComputePipelineState.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLComputePipelineState.InitWithBaseObjectCapturePipelineLibrary]
//   - [CaptureMTLComputePipelineState.InitWithBaseObjectDescriptorCaptureArchive]
//   - [CaptureMTLComputePipelineState.InitWithBaseObjectDescriptorCaptureCompiler]
//   - [CaptureMTLComputePipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive]
//   - [CaptureMTLComputePipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler]
//   - [CaptureMTLComputePipelineState.DebugDescription]
//   - [CaptureMTLComputePipelineState.Description]
//   - [CaptureMTLComputePipelineState.Hash]
//   - [CaptureMTLComputePipelineState.Superclass]
type CaptureMTLComputePipelineState struct {
	objectivec.Object
}

// CaptureMTLComputePipelineStateFromID constructs a [CaptureMTLComputePipelineState] from an objc.ID.
func CaptureMTLComputePipelineStateFromID(id objc.ID) CaptureMTLComputePipelineState {
	return CaptureMTLComputePipelineState{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLComputePipelineState implements ICaptureMTLComputePipelineState.
var _ ICaptureMTLComputePipelineState = CaptureMTLComputePipelineState{}

// An interface definition for the [CaptureMTLComputePipelineState] class.
//
// # Methods
//
//   - [ICaptureMTLComputePipelineState.AllocatedSize]
//   - [ICaptureMTLComputePipelineState.GetBaseObject]
//   - [ICaptureMTLComputePipelineState.CaptureReflection]
//   - [ICaptureMTLComputePipelineState.SetCaptureReflection]
//   - [ICaptureMTLComputePipelineState.CommonInitCaptureDevice]
//   - [ICaptureMTLComputePipelineState.Descriptor]
//   - [ICaptureMTLComputePipelineState.SetDescriptor]
//   - [ICaptureMTLComputePipelineState.Device]
//   - [ICaptureMTLComputePipelineState.ForwardProgressUsage]
//   - [ICaptureMTLComputePipelineState.Function]
//   - [ICaptureMTLComputePipelineState.SetFunction]
//   - [ICaptureMTLComputePipelineState.FunctionHandleMap]
//   - [ICaptureMTLComputePipelineState.FunctionHandleWithBinaryFunction]
//   - [ICaptureMTLComputePipelineState.FunctionHandleWithFunction]
//   - [ICaptureMTLComputePipelineState.FunctionHandleWithName]
//   - [ICaptureMTLComputePipelineState.FunctionReflectionWithFunctionDescriptor]
//   - [ICaptureMTLComputePipelineState.GetComputeKernelTelemetryID]
//   - [ICaptureMTLComputePipelineState.GlobalConstantsBase]
//   - [ICaptureMTLComputePipelineState.GlobalConstantsSize]
//   - [ICaptureMTLComputePipelineState.GpuAddress]
//   - [ICaptureMTLComputePipelineState.GpuHandle]
//   - [ICaptureMTLComputePipelineState.GpuResourceID]
//   - [ICaptureMTLComputePipelineState.Label]
//   - [ICaptureMTLComputePipelineState.MaxTotalThreadsPerThreadgroup]
//   - [ICaptureMTLComputePipelineState.NewComputePipelineStateWithAdditionalBinaryFunctionsError]
//   - [ICaptureMTLComputePipelineState.NewComputePipelineStateWithAdditionalBinaryFunctionsResourceIndicesError]
//   - [ICaptureMTLComputePipelineState.NewComputePipelineStateWithBinaryFunctionsError]
//   - [ICaptureMTLComputePipelineState.NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction]
//   - [ICaptureMTLComputePipelineState.NewIntersectionFunctionTableWithDescriptor]
//   - [ICaptureMTLComputePipelineState.NewVisibleFunctionTableWithDescriptor]
//   - [ICaptureMTLComputePipelineState.OriginalObject]
//   - [ICaptureMTLComputePipelineState.Reflection]
//   - [ICaptureMTLComputePipelineState.ResourceIndex]
//   - [ICaptureMTLComputePipelineState.ShaderValidation]
//   - [ICaptureMTLComputePipelineState.ShaderValidationState]
//   - [ICaptureMTLComputePipelineState.StaticThreadgroupMemoryLength]
//   - [ICaptureMTLComputePipelineState.StreamReference]
//   - [ICaptureMTLComputePipelineState.SupportIndirectCommandBuffers]
//   - [ICaptureMTLComputePipelineState.TextureWriteRoundingMode]
//   - [ICaptureMTLComputePipelineState.ThreadExecutionWidth]
//   - [ICaptureMTLComputePipelineState.Touch]
//   - [ICaptureMTLComputePipelineState.TraceContext]
//   - [ICaptureMTLComputePipelineState.TraceStream]
//   - [ICaptureMTLComputePipelineState.UniqueIdentifier]
//   - [ICaptureMTLComputePipelineState.InitWithBaseObjectCaptureComputePipelineStateAdditionalBinaryFunctions]
//   - [ICaptureMTLComputePipelineState.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLComputePipelineState.InitWithBaseObjectCapturePipelineLibrary]
//   - [ICaptureMTLComputePipelineState.InitWithBaseObjectDescriptorCaptureArchive]
//   - [ICaptureMTLComputePipelineState.InitWithBaseObjectDescriptorCaptureCompiler]
//   - [ICaptureMTLComputePipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive]
//   - [ICaptureMTLComputePipelineState.InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler]
//   - [ICaptureMTLComputePipelineState.DebugDescription]
//   - [ICaptureMTLComputePipelineState.Description]
//   - [ICaptureMTLComputePipelineState.Hash]
//   - [ICaptureMTLComputePipelineState.Superclass]
type ICaptureMTLComputePipelineState interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedSize() uint64
	GetBaseObject() unsafe.Pointer
	CaptureReflection() metal.MTLComputePipelineReflection
	SetCaptureReflection(value metal.MTLComputePipelineReflection)
	CommonInitCaptureDevice(init_ objectivec.IObject, device objectivec.IObject)
	Descriptor() metal.MTLComputePipelineDescriptor
	SetDescriptor(value metal.MTLComputePipelineDescriptor)
	Device() unsafe.Pointer
	ForwardProgressUsage() int64
	Function() unsafe.Pointer
	SetFunction(value unsafe.Pointer)
	FunctionHandleMap() objectivec.IObject
	FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject
	FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject
	FunctionHandleWithName(name objectivec.IObject) objectivec.IObject
	FunctionReflectionWithFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject
	GetComputeKernelTelemetryID() uint32
	GlobalConstantsBase() uint64
	GlobalConstantsSize() uint64
	GpuAddress() uint64
	GpuHandle() uint64
	GpuResourceID() metal.MTLResourceID
	Label() string
	MaxTotalThreadsPerThreadgroup() uint64
	NewComputePipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithAdditionalBinaryFunctionsResourceIndicesError(functions objectivec.IObject, indices *uint64) (objectivec.IObject, error)
	NewComputePipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)
	NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction(handle *objc.ID, handle2 objectivec.IObject, function objectivec.IObject) bool
	NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	OriginalObject() objectivec.IObject
	Reflection() metal.MTLComputePipelineReflection
	ResourceIndex() uint64
	ShaderValidation() int64
	ShaderValidationState() int64
	StaticThreadgroupMemoryLength() uint64
	StreamReference() uint64
	SupportIndirectCommandBuffers() bool
	TextureWriteRoundingMode() int64
	ThreadExecutionWidth() uint64
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	UniqueIdentifier() uint64
	InitWithBaseObjectCaptureComputePipelineStateAdditionalBinaryFunctions(object objectivec.IObject, state objectivec.IObject, functions objectivec.IObject) CaptureMTLComputePipelineState
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLComputePipelineState
	InitWithBaseObjectCapturePipelineLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLComputePipelineState
	InitWithBaseObjectDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) CaptureMTLComputePipelineState
	InitWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTLComputePipelineState
	InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, archive objectivec.IObject) CaptureMTLComputePipelineState
	InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, compiler objectivec.IObject) CaptureMTLComputePipelineState
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLComputePipelineState) Init() CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLComputePipelineState) Autorelease() CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLComputePipelineState creates a new CaptureMTLComputePipelineState instance.
func NewCaptureMTLComputePipelineState() CaptureMTLComputePipelineState {
	class := getCaptureMTLComputePipelineStateClass()
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLComputePipelineStateWithBaseObjectCaptureComputePipelineStateAdditionalBinaryFunctions(object objectivec.IObject, state objectivec.IObject, functions objectivec.IObject) CaptureMTLComputePipelineState {
	instance := getCaptureMTLComputePipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:additionalBinaryFunctions:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputePipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:additionalBinaryFunctions:"), object, state, functions)
	return CaptureMTLComputePipelineStateFromID(rv)
}

func NewCaptureMTLComputePipelineStateWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLComputePipelineState {
	instance := getCaptureMTLComputePipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputePipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLComputePipelineStateFromID(rv)
}

func NewCaptureMTLComputePipelineStateWithBaseObjectCapturePipelineLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLComputePipelineState {
	instance := getCaptureMTLComputePipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:capturePipelineLibrary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputePipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:capturePipelineLibrary:"), object, library)
	return CaptureMTLComputePipelineStateFromID(rv)
}

func NewCaptureMTLComputePipelineStateWithBaseObjectDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) CaptureMTLComputePipelineState {
	instance := getCaptureMTLComputePipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:captureArchive:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputePipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:captureArchive:"), object, descriptor, archive)
	return CaptureMTLComputePipelineStateFromID(rv)
}

func NewCaptureMTLComputePipelineStateWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTLComputePipelineState {
	instance := getCaptureMTLComputePipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputePipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:"), object, descriptor, compiler)
	return CaptureMTLComputePipelineStateFromID(rv)
}

func NewCaptureMTLComputePipelineStateWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, archive objectivec.IObject) CaptureMTLComputePipelineState {
	instance := getCaptureMTLComputePipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureArchive:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputePipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureArchive:"), object, descriptor, descriptor2, archive)
	return CaptureMTLComputePipelineStateFromID(rv)
}

func NewCaptureMTLComputePipelineStateWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, compiler objectivec.IObject) CaptureMTLComputePipelineState {
	instance := getCaptureMTLComputePipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLComputePipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureCompiler:"), object, descriptor, descriptor2, compiler)
	return CaptureMTLComputePipelineStateFromID(rv)
}

func (c CaptureMTLComputePipelineState) CommonInitCaptureDevice(init_ objectivec.IObject, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("commonInit:captureDevice:"), init_, device)
}
func (c CaptureMTLComputePipelineState) FunctionHandleMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleMap"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithBinaryFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) FunctionHandleWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) FunctionReflectionWithFunctionDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionReflectionWithFunctionDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) GetComputeKernelTelemetryID() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("getComputeKernelTelemetryID"))
	return rv
}
func (c CaptureMTLComputePipelineState) NewComputePipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithAdditionalBinaryFunctions:error:"), functions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLComputePipelineState) NewComputePipelineStateWithAdditionalBinaryFunctionsResourceIndicesError(functions objectivec.IObject, indices *uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithAdditionalBinaryFunctions:resourceIndices:error:"), functions, unsafe.Pointer(indices), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLComputePipelineState) NewComputePipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithBinaryFunctions:error:"), functions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLComputePipelineState) NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction(handle *objc.ID, handle2 objectivec.IObject, function objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("newFunctionHandle:associatedWithBaseFunctionHandle:captureFunction:"), unsafe.Pointer(handle), handle2, function)
	return rv
}
func (c CaptureMTLComputePipelineState) NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLComputePipelineState) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLComputePipelineState) InitWithBaseObjectCaptureComputePipelineStateAdditionalBinaryFunctions(object objectivec.IObject, state objectivec.IObject, functions objectivec.IObject) CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:additionalBinaryFunctions:"), object, state, functions)
	return rv
}
func (c CaptureMTLComputePipelineState) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}
func (c CaptureMTLComputePipelineState) InitWithBaseObjectCapturePipelineLibrary(object objectivec.IObject, library objectivec.IObject) CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("initWithBaseObject:capturePipelineLibrary:"), object, library)
	return rv
}
func (c CaptureMTLComputePipelineState) InitWithBaseObjectDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:captureArchive:"), object, descriptor, archive)
	return rv
}
func (c CaptureMTLComputePipelineState) InitWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:"), object, descriptor, compiler)
	return rv
}
func (c CaptureMTLComputePipelineState) InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureArchive(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, archive objectivec.IObject) CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureArchive:"), object, descriptor, descriptor2, archive)
	return rv
}
func (c CaptureMTLComputePipelineState) InitWithBaseObjectDescriptorDynamicLinkingDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, descriptor2 objectivec.IObject, compiler objectivec.IObject) CaptureMTLComputePipelineState {
	rv := objc.SendIfResponds[CaptureMTLComputePipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:dynamicLinkingDescriptor:captureCompiler:"), object, descriptor, descriptor2, compiler)
	return rv
}

func (c CaptureMTLComputePipelineState) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTLComputePipelineState) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLComputePipelineState) CaptureReflection() metal.MTLComputePipelineReflection {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureReflection"))
	return metal.MTLComputePipelineReflectionFromID(objc.ID(rv))
}
func (c CaptureMTLComputePipelineState) SetCaptureReflection(value metal.MTLComputePipelineReflection) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCaptureReflection:"), value)
}
func (c CaptureMTLComputePipelineState) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLComputePipelineState) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLComputePipelineState) Descriptor() metal.MTLComputePipelineDescriptor {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("descriptor"))
	return metal.MTLComputePipelineDescriptorFromID(objc.ID(rv))
}
func (c CaptureMTLComputePipelineState) SetDescriptor(value metal.MTLComputePipelineDescriptor) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDescriptor:"), value)
}
func (c CaptureMTLComputePipelineState) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLComputePipelineState) ForwardProgressUsage() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("forwardProgressUsage"))
	return rv
}
func (c CaptureMTLComputePipelineState) Function() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("function"))
	return rv
}
func (c CaptureMTLComputePipelineState) SetFunction(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFunction:"), value)
}
func (c CaptureMTLComputePipelineState) GlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalConstantsBase"))
	return rv
}
func (c CaptureMTLComputePipelineState) GlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalConstantsSize"))
	return rv
}
func (c CaptureMTLComputePipelineState) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLComputePipelineState) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLComputePipelineState) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLComputePipelineState) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLComputePipelineState) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLComputePipelineState) MaxTotalThreadsPerThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTotalThreadsPerThreadgroup"))
	return rv
}
func (c CaptureMTLComputePipelineState) Reflection() metal.MTLComputePipelineReflection {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflection"))
	return metal.MTLComputePipelineReflectionFromID(objc.ID(rv))
}
func (c CaptureMTLComputePipelineState) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLComputePipelineState) ShaderValidation() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("shaderValidation"))
	return rv
}
func (c CaptureMTLComputePipelineState) ShaderValidationState() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("shaderValidationState"))
	return rv
}
func (c CaptureMTLComputePipelineState) StaticThreadgroupMemoryLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("staticThreadgroupMemoryLength"))
	return rv
}
func (c CaptureMTLComputePipelineState) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLComputePipelineState) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLComputePipelineState) SupportIndirectCommandBuffers() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportIndirectCommandBuffers"))
	return rv
}
func (c CaptureMTLComputePipelineState) TextureWriteRoundingMode() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("textureWriteRoundingMode"))
	return rv
}
func (c CaptureMTLComputePipelineState) ThreadExecutionWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("threadExecutionWidth"))
	return rv
}
func (c CaptureMTLComputePipelineState) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLComputePipelineState) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}
func (c CaptureMTLComputePipelineState) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}

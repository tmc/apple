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

// The class instance for the [CaptureMTLFunctionHandle] class.
var (
	_CaptureMTLFunctionHandleClass     CaptureMTLFunctionHandleClass
	_CaptureMTLFunctionHandleClassOnce sync.Once
)

func getCaptureMTLFunctionHandleClass() CaptureMTLFunctionHandleClass {
	_CaptureMTLFunctionHandleClassOnce.Do(func() {
		_CaptureMTLFunctionHandleClass = CaptureMTLFunctionHandleClass{class: objc.GetClass("CaptureMTLFunctionHandle")}
	})
	return _CaptureMTLFunctionHandleClass
}

// GetCaptureMTLFunctionHandleClass returns the class object for CaptureMTLFunctionHandle.
func GetCaptureMTLFunctionHandleClass() CaptureMTLFunctionHandleClass {
	return getCaptureMTLFunctionHandleClass()
}

type CaptureMTLFunctionHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFunctionHandleClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFunctionHandleClass) Alloc() CaptureMTLFunctionHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionHandle](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFunctionHandle.GetBaseObject]
//   - [CaptureMTLFunctionHandle.Device]
//   - [CaptureMTLFunctionHandle.FunctionType]
//   - [CaptureMTLFunctionHandle.GpuResourceID]
//   - [CaptureMTLFunctionHandle.Name]
//   - [CaptureMTLFunctionHandle.OriginalObject]
//   - [CaptureMTLFunctionHandle.ResourceIndex]
//   - [CaptureMTLFunctionHandle.StreamReference]
//   - [CaptureMTLFunctionHandle.Touch]
//   - [CaptureMTLFunctionHandle.TraceContext]
//   - [CaptureMTLFunctionHandle.TraceStream]
//   - [CaptureMTLFunctionHandle.InitWithBaseObjectCaptureComputePipelineStateCaptureFunction]
//   - [CaptureMTLFunctionHandle.InitWithBaseObjectCaptureDeviceCaptureFunction]
//   - [CaptureMTLFunctionHandle.InitWithBaseObjectCaptureRenderPipelineStateCaptureFunction]
//   - [CaptureMTLFunctionHandle.DebugDescription]
//   - [CaptureMTLFunctionHandle.Description]
//   - [CaptureMTLFunctionHandle.Hash]
//   - [CaptureMTLFunctionHandle.Superclass]
type CaptureMTLFunctionHandle struct {
	objectivec.Object
}

// CaptureMTLFunctionHandleFromID constructs a [CaptureMTLFunctionHandle] from an objc.ID.
func CaptureMTLFunctionHandleFromID(id objc.ID) CaptureMTLFunctionHandle {
	return CaptureMTLFunctionHandle{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFunctionHandle implements ICaptureMTLFunctionHandle.
var _ ICaptureMTLFunctionHandle = CaptureMTLFunctionHandle{}

// An interface definition for the [CaptureMTLFunctionHandle] class.
//
// # Methods
//
//   - [ICaptureMTLFunctionHandle.GetBaseObject]
//   - [ICaptureMTLFunctionHandle.Device]
//   - [ICaptureMTLFunctionHandle.FunctionType]
//   - [ICaptureMTLFunctionHandle.GpuResourceID]
//   - [ICaptureMTLFunctionHandle.Name]
//   - [ICaptureMTLFunctionHandle.OriginalObject]
//   - [ICaptureMTLFunctionHandle.ResourceIndex]
//   - [ICaptureMTLFunctionHandle.StreamReference]
//   - [ICaptureMTLFunctionHandle.Touch]
//   - [ICaptureMTLFunctionHandle.TraceContext]
//   - [ICaptureMTLFunctionHandle.TraceStream]
//   - [ICaptureMTLFunctionHandle.InitWithBaseObjectCaptureComputePipelineStateCaptureFunction]
//   - [ICaptureMTLFunctionHandle.InitWithBaseObjectCaptureDeviceCaptureFunction]
//   - [ICaptureMTLFunctionHandle.InitWithBaseObjectCaptureRenderPipelineStateCaptureFunction]
//   - [ICaptureMTLFunctionHandle.DebugDescription]
//   - [ICaptureMTLFunctionHandle.Description]
//   - [ICaptureMTLFunctionHandle.Hash]
//   - [ICaptureMTLFunctionHandle.Superclass]
type ICaptureMTLFunctionHandle interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	FunctionType() uint64
	GpuResourceID() metal.MTLResourceID
	Name() string
	OriginalObject() objectivec.IObject
	ResourceIndex() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureComputePipelineStateCaptureFunction(object objectivec.IObject, state objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle
	InitWithBaseObjectCaptureDeviceCaptureFunction(object objectivec.IObject, device objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle
	InitWithBaseObjectCaptureRenderPipelineStateCaptureFunction(object objectivec.IObject, state objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLFunctionHandle) Init() CaptureMTLFunctionHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionHandle](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFunctionHandle) Autorelease() CaptureMTLFunctionHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionHandle](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFunctionHandle creates a new CaptureMTLFunctionHandle instance.
func NewCaptureMTLFunctionHandle() CaptureMTLFunctionHandle {
	class := getCaptureMTLFunctionHandleClass()
	rv := objc.SendIfResponds[CaptureMTLFunctionHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFunctionHandleWithBaseObjectCaptureComputePipelineStateCaptureFunction(object objectivec.IObject, state objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle {
	instance := getCaptureMTLFunctionHandleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:captureFunction:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFunctionHandle{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:captureFunction:"), object, state, function)
	return CaptureMTLFunctionHandleFromID(rv)
}

func NewCaptureMTLFunctionHandleWithBaseObjectCaptureDeviceCaptureFunction(object objectivec.IObject, device objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle {
	instance := getCaptureMTLFunctionHandleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureFunction:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFunctionHandle{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:captureFunction:"), object, device, function)
	return CaptureMTLFunctionHandleFromID(rv)
}

func NewCaptureMTLFunctionHandleWithBaseObjectCaptureRenderPipelineStateCaptureFunction(object objectivec.IObject, state objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle {
	instance := getCaptureMTLFunctionHandleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:captureFunction:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFunctionHandle{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:captureFunction:"), object, state, function)
	return CaptureMTLFunctionHandleFromID(rv)
}

func (c CaptureMTLFunctionHandle) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunctionHandle) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLFunctionHandle) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFunctionHandle) InitWithBaseObjectCaptureComputePipelineStateCaptureFunction(object objectivec.IObject, state objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionHandle](c.ID, objc.Sel("initWithBaseObject:captureComputePipelineState:captureFunction:"), object, state, function)
	return rv
}
func (c CaptureMTLFunctionHandle) InitWithBaseObjectCaptureDeviceCaptureFunction(object objectivec.IObject, device objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionHandle](c.ID, objc.Sel("initWithBaseObject:captureDevice:captureFunction:"), object, device, function)
	return rv
}
func (c CaptureMTLFunctionHandle) InitWithBaseObjectCaptureRenderPipelineStateCaptureFunction(object objectivec.IObject, state objectivec.IObject, function objectivec.IObject) CaptureMTLFunctionHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionHandle](c.ID, objc.Sel("initWithBaseObject:captureRenderPipelineState:captureFunction:"), object, state, function)
	return rv
}

func (c CaptureMTLFunctionHandle) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFunctionHandle) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunctionHandle) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunctionHandle) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLFunctionHandle) FunctionType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("functionType"))
	return rv
}
func (c CaptureMTLFunctionHandle) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLFunctionHandle) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFunctionHandle) Name() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunctionHandle) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFunctionHandle) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFunctionHandle) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFunctionHandle) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

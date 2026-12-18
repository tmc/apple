// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLFunctionPointerHandle] class.
var (
	_CaptureMTLFunctionPointerHandleClass     CaptureMTLFunctionPointerHandleClass
	_CaptureMTLFunctionPointerHandleClassOnce sync.Once
)

func getCaptureMTLFunctionPointerHandleClass() CaptureMTLFunctionPointerHandleClass {
	_CaptureMTLFunctionPointerHandleClassOnce.Do(func() {
		_CaptureMTLFunctionPointerHandleClass = CaptureMTLFunctionPointerHandleClass{class: objc.GetClass("CaptureMTLFunctionPointerHandle")}
	})
	return _CaptureMTLFunctionPointerHandleClass
}

// GetCaptureMTLFunctionPointerHandleClass returns the class object for CaptureMTLFunctionPointerHandle.
func GetCaptureMTLFunctionPointerHandleClass() CaptureMTLFunctionPointerHandleClass {
	return getCaptureMTLFunctionPointerHandleClass()
}

type CaptureMTLFunctionPointerHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFunctionPointerHandleClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFunctionPointerHandleClass) Alloc() CaptureMTLFunctionPointerHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionPointerHandle](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFunctionPointerHandle.GetBaseObject]
//   - [CaptureMTLFunctionPointerHandle.GpuAddress]
//   - [CaptureMTLFunctionPointerHandle.OriginalObject]
//   - [CaptureMTLFunctionPointerHandle.ResourceIndex]
//   - [CaptureMTLFunctionPointerHandle.StreamReference]
//   - [CaptureMTLFunctionPointerHandle.Touch]
//   - [CaptureMTLFunctionPointerHandle.TraceContext]
//   - [CaptureMTLFunctionPointerHandle.TraceStream]
//   - [CaptureMTLFunctionPointerHandle.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLFunctionPointerHandle.DebugDescription]
//   - [CaptureMTLFunctionPointerHandle.Description]
//   - [CaptureMTLFunctionPointerHandle.Hash]
//   - [CaptureMTLFunctionPointerHandle.Superclass]
type CaptureMTLFunctionPointerHandle struct {
	objectivec.Object
}

// CaptureMTLFunctionPointerHandleFromID constructs a [CaptureMTLFunctionPointerHandle] from an objc.ID.
func CaptureMTLFunctionPointerHandleFromID(id objc.ID) CaptureMTLFunctionPointerHandle {
	return CaptureMTLFunctionPointerHandle{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFunctionPointerHandle implements ICaptureMTLFunctionPointerHandle.
var _ ICaptureMTLFunctionPointerHandle = CaptureMTLFunctionPointerHandle{}

// An interface definition for the [CaptureMTLFunctionPointerHandle] class.
//
// # Methods
//
//   - [ICaptureMTLFunctionPointerHandle.GetBaseObject]
//   - [ICaptureMTLFunctionPointerHandle.GpuAddress]
//   - [ICaptureMTLFunctionPointerHandle.OriginalObject]
//   - [ICaptureMTLFunctionPointerHandle.ResourceIndex]
//   - [ICaptureMTLFunctionPointerHandle.StreamReference]
//   - [ICaptureMTLFunctionPointerHandle.Touch]
//   - [ICaptureMTLFunctionPointerHandle.TraceContext]
//   - [ICaptureMTLFunctionPointerHandle.TraceStream]
//   - [ICaptureMTLFunctionPointerHandle.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLFunctionPointerHandle.DebugDescription]
//   - [ICaptureMTLFunctionPointerHandle.Description]
//   - [ICaptureMTLFunctionPointerHandle.Hash]
//   - [ICaptureMTLFunctionPointerHandle.Superclass]
type ICaptureMTLFunctionPointerHandle interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	GpuAddress() uint64
	OriginalObject() objectivec.IObject
	ResourceIndex() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLFunctionPointerHandle
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLFunctionPointerHandle) Init() CaptureMTLFunctionPointerHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionPointerHandle](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFunctionPointerHandle) Autorelease() CaptureMTLFunctionPointerHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionPointerHandle](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFunctionPointerHandle creates a new CaptureMTLFunctionPointerHandle instance.
func NewCaptureMTLFunctionPointerHandle() CaptureMTLFunctionPointerHandle {
	class := getCaptureMTLFunctionPointerHandleClass()
	rv := objc.SendIfResponds[CaptureMTLFunctionPointerHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFunctionPointerHandleWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLFunctionPointerHandle {
	instance := getCaptureMTLFunctionPointerHandleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFunctionPointerHandle{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLFunctionPointerHandleFromID(rv)
}

func (c CaptureMTLFunctionPointerHandle) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFunctionPointerHandle) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFunctionPointerHandle) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLFunctionPointerHandle {
	rv := objc.SendIfResponds[CaptureMTLFunctionPointerHandle](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLFunctionPointerHandle) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFunctionPointerHandle) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunctionPointerHandle) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFunctionPointerHandle) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLFunctionPointerHandle) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFunctionPointerHandle) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLFunctionPointerHandle) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFunctionPointerHandle) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFunctionPointerHandle) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFunctionPointerHandle) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

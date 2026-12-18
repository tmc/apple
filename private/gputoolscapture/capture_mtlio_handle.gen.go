// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIOHandle] class.
var (
	_CaptureMTLIOHandleClass     CaptureMTLIOHandleClass
	_CaptureMTLIOHandleClassOnce sync.Once
)

func getCaptureMTLIOHandleClass() CaptureMTLIOHandleClass {
	_CaptureMTLIOHandleClassOnce.Do(func() {
		_CaptureMTLIOHandleClass = CaptureMTLIOHandleClass{class: objc.GetClass("CaptureMTLIOHandle")}
	})
	return _CaptureMTLIOHandleClass
}

// GetCaptureMTLIOHandleClass returns the class object for CaptureMTLIOHandle.
func GetCaptureMTLIOHandleClass() CaptureMTLIOHandleClass {
	return getCaptureMTLIOHandleClass()
}

type CaptureMTLIOHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIOHandleClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIOHandleClass) Alloc() CaptureMTLIOHandle {
	rv := objc.SendIfResponds[CaptureMTLIOHandle](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIOHandle.GetBaseObject]
//   - [CaptureMTLIOHandle.GlobalTraceObjectID]
//   - [CaptureMTLIOHandle.Label]
//   - [CaptureMTLIOHandle.SetLabel]
//   - [CaptureMTLIOHandle.OriginalObject]
//   - [CaptureMTLIOHandle.StreamReference]
//   - [CaptureMTLIOHandle.Touch]
//   - [CaptureMTLIOHandle.TraceContext]
//   - [CaptureMTLIOHandle.TraceStream]
//   - [CaptureMTLIOHandle.VnioID]
//   - [CaptureMTLIOHandle.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLIOHandle.DebugDescription]
//   - [CaptureMTLIOHandle.Description]
//   - [CaptureMTLIOHandle.Hash]
//   - [CaptureMTLIOHandle.Superclass]
type CaptureMTLIOHandle struct {
	objectivec.Object
}

// CaptureMTLIOHandleFromID constructs a [CaptureMTLIOHandle] from an objc.ID.
func CaptureMTLIOHandleFromID(id objc.ID) CaptureMTLIOHandle {
	return CaptureMTLIOHandle{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIOHandle implements ICaptureMTLIOHandle.
var _ ICaptureMTLIOHandle = CaptureMTLIOHandle{}

// An interface definition for the [CaptureMTLIOHandle] class.
//
// # Methods
//
//   - [ICaptureMTLIOHandle.GetBaseObject]
//   - [ICaptureMTLIOHandle.GlobalTraceObjectID]
//   - [ICaptureMTLIOHandle.Label]
//   - [ICaptureMTLIOHandle.SetLabel]
//   - [ICaptureMTLIOHandle.OriginalObject]
//   - [ICaptureMTLIOHandle.StreamReference]
//   - [ICaptureMTLIOHandle.Touch]
//   - [ICaptureMTLIOHandle.TraceContext]
//   - [ICaptureMTLIOHandle.TraceStream]
//   - [ICaptureMTLIOHandle.VnioID]
//   - [ICaptureMTLIOHandle.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLIOHandle.DebugDescription]
//   - [ICaptureMTLIOHandle.Description]
//   - [ICaptureMTLIOHandle.Hash]
//   - [ICaptureMTLIOHandle.Superclass]
type ICaptureMTLIOHandle interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	GlobalTraceObjectID() uint64
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	VnioID() uint32
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOHandle
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIOHandle) Init() CaptureMTLIOHandle {
	rv := objc.SendIfResponds[CaptureMTLIOHandle](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIOHandle) Autorelease() CaptureMTLIOHandle {
	rv := objc.SendIfResponds[CaptureMTLIOHandle](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIOHandle creates a new CaptureMTLIOHandle instance.
func NewCaptureMTLIOHandle() CaptureMTLIOHandle {
	class := getCaptureMTLIOHandleClass()
	rv := objc.SendIfResponds[CaptureMTLIOHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIOHandleWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOHandle {
	instance := getCaptureMTLIOHandleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIOHandle{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLIOHandleFromID(rv)
}

func (c CaptureMTLIOHandle) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOHandle) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIOHandle) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOHandle {
	rv := objc.SendIfResponds[CaptureMTLIOHandle](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLIOHandle) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIOHandle) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOHandle) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOHandle) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalTraceObjectID"))
	return rv
}
func (c CaptureMTLIOHandle) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIOHandle) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOHandle) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLIOHandle) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIOHandle) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIOHandle) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIOHandle) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLIOHandle) VnioID() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("vnioID"))
	return rv
}

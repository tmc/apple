// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIOFileHandle] class.
var (
	_CaptureMTLIOFileHandleClass     CaptureMTLIOFileHandleClass
	_CaptureMTLIOFileHandleClassOnce sync.Once
)

func getCaptureMTLIOFileHandleClass() CaptureMTLIOFileHandleClass {
	_CaptureMTLIOFileHandleClassOnce.Do(func() {
		_CaptureMTLIOFileHandleClass = CaptureMTLIOFileHandleClass{class: objc.GetClass("CaptureMTLIOFileHandle")}
	})
	return _CaptureMTLIOFileHandleClass
}

// GetCaptureMTLIOFileHandleClass returns the class object for CaptureMTLIOFileHandle.
func GetCaptureMTLIOFileHandleClass() CaptureMTLIOFileHandleClass {
	return getCaptureMTLIOFileHandleClass()
}

type CaptureMTLIOFileHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIOFileHandleClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIOFileHandleClass) Alloc() CaptureMTLIOFileHandle {
	rv := objc.SendIfResponds[CaptureMTLIOFileHandle](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIOFileHandle.GetBaseObject]
//   - [CaptureMTLIOFileHandle.Label]
//   - [CaptureMTLIOFileHandle.SetLabel]
//   - [CaptureMTLIOFileHandle.OriginalObject]
//   - [CaptureMTLIOFileHandle.StreamReference]
//   - [CaptureMTLIOFileHandle.Touch]
//   - [CaptureMTLIOFileHandle.TraceContext]
//   - [CaptureMTLIOFileHandle.TraceStream]
//   - [CaptureMTLIOFileHandle.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLIOFileHandle.DebugDescription]
//   - [CaptureMTLIOFileHandle.Description]
//   - [CaptureMTLIOFileHandle.Hash]
//   - [CaptureMTLIOFileHandle.Superclass]
type CaptureMTLIOFileHandle struct {
	objectivec.Object
}

// CaptureMTLIOFileHandleFromID constructs a [CaptureMTLIOFileHandle] from an objc.ID.
func CaptureMTLIOFileHandleFromID(id objc.ID) CaptureMTLIOFileHandle {
	return CaptureMTLIOFileHandle{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIOFileHandle implements ICaptureMTLIOFileHandle.
var _ ICaptureMTLIOFileHandle = CaptureMTLIOFileHandle{}

// An interface definition for the [CaptureMTLIOFileHandle] class.
//
// # Methods
//
//   - [ICaptureMTLIOFileHandle.GetBaseObject]
//   - [ICaptureMTLIOFileHandle.Label]
//   - [ICaptureMTLIOFileHandle.SetLabel]
//   - [ICaptureMTLIOFileHandle.OriginalObject]
//   - [ICaptureMTLIOFileHandle.StreamReference]
//   - [ICaptureMTLIOFileHandle.Touch]
//   - [ICaptureMTLIOFileHandle.TraceContext]
//   - [ICaptureMTLIOFileHandle.TraceStream]
//   - [ICaptureMTLIOFileHandle.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLIOFileHandle.DebugDescription]
//   - [ICaptureMTLIOFileHandle.Description]
//   - [ICaptureMTLIOFileHandle.Hash]
//   - [ICaptureMTLIOFileHandle.Superclass]
type ICaptureMTLIOFileHandle interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOFileHandle
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIOFileHandle) Init() CaptureMTLIOFileHandle {
	rv := objc.SendIfResponds[CaptureMTLIOFileHandle](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIOFileHandle) Autorelease() CaptureMTLIOFileHandle {
	rv := objc.SendIfResponds[CaptureMTLIOFileHandle](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIOFileHandle creates a new CaptureMTLIOFileHandle instance.
func NewCaptureMTLIOFileHandle() CaptureMTLIOFileHandle {
	class := getCaptureMTLIOFileHandleClass()
	rv := objc.SendIfResponds[CaptureMTLIOFileHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIOFileHandleWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOFileHandle {
	instance := getCaptureMTLIOFileHandleClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIOFileHandle{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLIOFileHandleFromID(rv)
}

func (c CaptureMTLIOFileHandle) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOFileHandle) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIOFileHandle) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOFileHandle {
	rv := objc.SendIfResponds[CaptureMTLIOFileHandle](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLIOFileHandle) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIOFileHandle) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOFileHandle) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOFileHandle) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIOFileHandle) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOFileHandle) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLIOFileHandle) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIOFileHandle) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIOFileHandle) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIOFileHandle) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

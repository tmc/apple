// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLTextureLayout] class.
var (
	_CaptureMTLTextureLayoutClass     CaptureMTLTextureLayoutClass
	_CaptureMTLTextureLayoutClassOnce sync.Once
)

func getCaptureMTLTextureLayoutClass() CaptureMTLTextureLayoutClass {
	_CaptureMTLTextureLayoutClassOnce.Do(func() {
		_CaptureMTLTextureLayoutClass = CaptureMTLTextureLayoutClass{class: objc.GetClass("CaptureMTLTextureLayout")}
	})
	return _CaptureMTLTextureLayoutClass
}

// GetCaptureMTLTextureLayoutClass returns the class object for CaptureMTLTextureLayout.
func GetCaptureMTLTextureLayoutClass() CaptureMTLTextureLayoutClass {
	return getCaptureMTLTextureLayoutClass()
}

type CaptureMTLTextureLayoutClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLTextureLayoutClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLTextureLayoutClass) Alloc() CaptureMTLTextureLayout {
	rv := objc.SendIfResponds[CaptureMTLTextureLayout](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLTextureLayout.Alignment]
//   - [CaptureMTLTextureLayout.GetBaseObject]
//   - [CaptureMTLTextureLayout.FinalizeTextureMemory]
//   - [CaptureMTLTextureLayout.InitializeTextureMemory]
//   - [CaptureMTLTextureLayout.OriginalObject]
//   - [CaptureMTLTextureLayout.Size]
//   - [CaptureMTLTextureLayout.StreamReference]
//   - [CaptureMTLTextureLayout.Touch]
//   - [CaptureMTLTextureLayout.TraceContext]
//   - [CaptureMTLTextureLayout.TraceStream]
//   - [CaptureMTLTextureLayout.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLTextureLayout.DebugDescription]
//   - [CaptureMTLTextureLayout.Description]
//   - [CaptureMTLTextureLayout.Hash]
//   - [CaptureMTLTextureLayout.Superclass]
type CaptureMTLTextureLayout struct {
	objectivec.Object
}

// CaptureMTLTextureLayoutFromID constructs a [CaptureMTLTextureLayout] from an objc.ID.
func CaptureMTLTextureLayoutFromID(id objc.ID) CaptureMTLTextureLayout {
	return CaptureMTLTextureLayout{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLTextureLayout implements ICaptureMTLTextureLayout.
var _ ICaptureMTLTextureLayout = CaptureMTLTextureLayout{}

// An interface definition for the [CaptureMTLTextureLayout] class.
//
// # Methods
//
//   - [ICaptureMTLTextureLayout.Alignment]
//   - [ICaptureMTLTextureLayout.GetBaseObject]
//   - [ICaptureMTLTextureLayout.FinalizeTextureMemory]
//   - [ICaptureMTLTextureLayout.InitializeTextureMemory]
//   - [ICaptureMTLTextureLayout.OriginalObject]
//   - [ICaptureMTLTextureLayout.Size]
//   - [ICaptureMTLTextureLayout.StreamReference]
//   - [ICaptureMTLTextureLayout.Touch]
//   - [ICaptureMTLTextureLayout.TraceContext]
//   - [ICaptureMTLTextureLayout.TraceStream]
//   - [ICaptureMTLTextureLayout.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLTextureLayout.DebugDescription]
//   - [ICaptureMTLTextureLayout.Description]
//   - [ICaptureMTLTextureLayout.Hash]
//   - [ICaptureMTLTextureLayout.Superclass]
type ICaptureMTLTextureLayout interface {
	objectivec.IObject

	// Topic: Methods

	Alignment() uint64
	GetBaseObject() unsafe.Pointer
	FinalizeTextureMemory(memory unsafe.Pointer)
	InitializeTextureMemory(memory unsafe.Pointer)
	OriginalObject() objectivec.IObject
	Size() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLTextureLayout
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLTextureLayout) Init() CaptureMTLTextureLayout {
	rv := objc.SendIfResponds[CaptureMTLTextureLayout](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLTextureLayout) Autorelease() CaptureMTLTextureLayout {
	rv := objc.SendIfResponds[CaptureMTLTextureLayout](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLTextureLayout creates a new CaptureMTLTextureLayout instance.
func NewCaptureMTLTextureLayout() CaptureMTLTextureLayout {
	class := getCaptureMTLTextureLayoutClass()
	rv := objc.SendIfResponds[CaptureMTLTextureLayout](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLTextureLayoutWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLTextureLayout {
	instance := getCaptureMTLTextureLayoutClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTextureLayout{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLTextureLayoutFromID(rv)
}

func (c CaptureMTLTextureLayout) FinalizeTextureMemory(memory unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("finalizeTextureMemory:"), memory)
}
func (c CaptureMTLTextureLayout) InitializeTextureMemory(memory unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("initializeTextureMemory:"), memory)
}
func (c CaptureMTLTextureLayout) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTextureLayout) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLTextureLayout) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLTextureLayout {
	rv := objc.SendIfResponds[CaptureMTLTextureLayout](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLTextureLayout) Alignment() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("alignment"))
	return rv
}
func (c CaptureMTLTextureLayout) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLTextureLayout) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTextureLayout) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTextureLayout) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLTextureLayout) Size() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("size"))
	return rv
}
func (c CaptureMTLTextureLayout) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLTextureLayout) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLTextureLayout) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLTextureLayout) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

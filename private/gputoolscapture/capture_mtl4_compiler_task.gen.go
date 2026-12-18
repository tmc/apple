// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4CompilerTask] class.
var (
	_CaptureMTL4CompilerTaskClass     CaptureMTL4CompilerTaskClass
	_CaptureMTL4CompilerTaskClassOnce sync.Once
)

func getCaptureMTL4CompilerTaskClass() CaptureMTL4CompilerTaskClass {
	_CaptureMTL4CompilerTaskClassOnce.Do(func() {
		_CaptureMTL4CompilerTaskClass = CaptureMTL4CompilerTaskClass{class: objc.GetClass("CaptureMTL4CompilerTask")}
	})
	return _CaptureMTL4CompilerTaskClass
}

// GetCaptureMTL4CompilerTaskClass returns the class object for CaptureMTL4CompilerTask.
func GetCaptureMTL4CompilerTaskClass() CaptureMTL4CompilerTaskClass {
	return getCaptureMTL4CompilerTaskClass()
}

type CaptureMTL4CompilerTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4CompilerTaskClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4CompilerTaskClass) Alloc() CaptureMTL4CompilerTask {
	rv := objc.SendIfResponds[CaptureMTL4CompilerTask](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4CompilerTask.GetBaseObject]
//   - [CaptureMTL4CompilerTask.Compiler]
//   - [CaptureMTL4CompilerTask.OriginalObject]
//   - [CaptureMTL4CompilerTask.Status]
//   - [CaptureMTL4CompilerTask.StreamReference]
//   - [CaptureMTL4CompilerTask.Touch]
//   - [CaptureMTL4CompilerTask.TraceContext]
//   - [CaptureMTL4CompilerTask.TraceStream]
//   - [CaptureMTL4CompilerTask.WaitUntilCompleted]
//   - [CaptureMTL4CompilerTask.InitWithBaseObjectCaptureContextCaptureCompiler]
//   - [CaptureMTL4CompilerTask.DebugDescription]
//   - [CaptureMTL4CompilerTask.Description]
//   - [CaptureMTL4CompilerTask.Hash]
//   - [CaptureMTL4CompilerTask.Superclass]
type CaptureMTL4CompilerTask struct {
	objectivec.Object
}

// CaptureMTL4CompilerTaskFromID constructs a [CaptureMTL4CompilerTask] from an objc.ID.
func CaptureMTL4CompilerTaskFromID(id objc.ID) CaptureMTL4CompilerTask {
	return CaptureMTL4CompilerTask{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4CompilerTask implements ICaptureMTL4CompilerTask.
var _ ICaptureMTL4CompilerTask = CaptureMTL4CompilerTask{}

// An interface definition for the [CaptureMTL4CompilerTask] class.
//
// # Methods
//
//   - [ICaptureMTL4CompilerTask.GetBaseObject]
//   - [ICaptureMTL4CompilerTask.Compiler]
//   - [ICaptureMTL4CompilerTask.OriginalObject]
//   - [ICaptureMTL4CompilerTask.Status]
//   - [ICaptureMTL4CompilerTask.StreamReference]
//   - [ICaptureMTL4CompilerTask.Touch]
//   - [ICaptureMTL4CompilerTask.TraceContext]
//   - [ICaptureMTL4CompilerTask.TraceStream]
//   - [ICaptureMTL4CompilerTask.WaitUntilCompleted]
//   - [ICaptureMTL4CompilerTask.InitWithBaseObjectCaptureContextCaptureCompiler]
//   - [ICaptureMTL4CompilerTask.DebugDescription]
//   - [ICaptureMTL4CompilerTask.Description]
//   - [ICaptureMTL4CompilerTask.Hash]
//   - [ICaptureMTL4CompilerTask.Superclass]
type ICaptureMTL4CompilerTask interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Compiler() unsafe.Pointer
	OriginalObject() objectivec.IObject
	Status() int64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	WaitUntilCompleted()
	InitWithBaseObjectCaptureContextCaptureCompiler(object objectivec.IObject, context GTTraceContextRef, compiler objectivec.IObject) CaptureMTL4CompilerTask
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4CompilerTask) Init() CaptureMTL4CompilerTask {
	rv := objc.SendIfResponds[CaptureMTL4CompilerTask](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4CompilerTask) Autorelease() CaptureMTL4CompilerTask {
	rv := objc.SendIfResponds[CaptureMTL4CompilerTask](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4CompilerTask creates a new CaptureMTL4CompilerTask instance.
func NewCaptureMTL4CompilerTask() CaptureMTL4CompilerTask {
	class := getCaptureMTL4CompilerTaskClass()
	rv := objc.SendIfResponds[CaptureMTL4CompilerTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4CompilerTaskWithBaseObjectCaptureContextCaptureCompiler(object objectivec.IObject, context GTTraceContextRef, compiler objectivec.IObject) CaptureMTL4CompilerTask {
	instance := getCaptureMTL4CompilerTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4CompilerTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:captureCompiler:"), object, context, compiler)
	return CaptureMTL4CompilerTaskFromID(rv)
}

func (c CaptureMTL4CompilerTask) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CompilerTask) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4CompilerTask) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitUntilCompleted"))
}
func (c CaptureMTL4CompilerTask) InitWithBaseObjectCaptureContextCaptureCompiler(object objectivec.IObject, context GTTraceContextRef, compiler objectivec.IObject) CaptureMTL4CompilerTask {
	rv := objc.SendIfResponds[CaptureMTL4CompilerTask](c.ID, objc.Sel("initWithBaseObject:captureContext:captureCompiler:"), object, context, compiler)
	return rv
}

func (c CaptureMTL4CompilerTask) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4CompilerTask) Compiler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("compiler"))
	return rv
}
func (c CaptureMTL4CompilerTask) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CompilerTask) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CompilerTask) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4CompilerTask) Status() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("status"))
	return rv
}
func (c CaptureMTL4CompilerTask) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4CompilerTask) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4CompilerTask) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4CompilerTask) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4BinaryFunction] class.
var (
	_CaptureMTL4BinaryFunctionClass     CaptureMTL4BinaryFunctionClass
	_CaptureMTL4BinaryFunctionClassOnce sync.Once
)

func getCaptureMTL4BinaryFunctionClass() CaptureMTL4BinaryFunctionClass {
	_CaptureMTL4BinaryFunctionClassOnce.Do(func() {
		_CaptureMTL4BinaryFunctionClass = CaptureMTL4BinaryFunctionClass{class: objc.GetClass("CaptureMTL4BinaryFunction")}
	})
	return _CaptureMTL4BinaryFunctionClass
}

// GetCaptureMTL4BinaryFunctionClass returns the class object for CaptureMTL4BinaryFunction.
func GetCaptureMTL4BinaryFunctionClass() CaptureMTL4BinaryFunctionClass {
	return getCaptureMTL4BinaryFunctionClass()
}

type CaptureMTL4BinaryFunctionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4BinaryFunctionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4BinaryFunctionClass) Alloc() CaptureMTL4BinaryFunction {
	rv := objc.SendIfResponds[CaptureMTL4BinaryFunction](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4BinaryFunction.GetBaseObject]
//   - [CaptureMTL4BinaryFunction.DebugInstrumentationData]
//   - [CaptureMTL4BinaryFunction.FunctionType]
//   - [CaptureMTL4BinaryFunction.Name]
//   - [CaptureMTL4BinaryFunction.OriginalObject]
//   - [CaptureMTL4BinaryFunction.Reflection]
//   - [CaptureMTL4BinaryFunction.Relocations]
//   - [CaptureMTL4BinaryFunction.SetRelocations]
//   - [CaptureMTL4BinaryFunction.StreamReference]
//   - [CaptureMTL4BinaryFunction.Touch]
//   - [CaptureMTL4BinaryFunction.TraceContext]
//   - [CaptureMTL4BinaryFunction.TraceStream]
//   - [CaptureMTL4BinaryFunction.InitWithBaseObjectCaptureArchive]
//   - [CaptureMTL4BinaryFunction.DebugDescription]
//   - [CaptureMTL4BinaryFunction.Description]
//   - [CaptureMTL4BinaryFunction.Hash]
//   - [CaptureMTL4BinaryFunction.Superclass]
type CaptureMTL4BinaryFunction struct {
	objectivec.Object
}

// CaptureMTL4BinaryFunctionFromID constructs a [CaptureMTL4BinaryFunction] from an objc.ID.
func CaptureMTL4BinaryFunctionFromID(id objc.ID) CaptureMTL4BinaryFunction {
	return CaptureMTL4BinaryFunction{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4BinaryFunction implements ICaptureMTL4BinaryFunction.
var _ ICaptureMTL4BinaryFunction = CaptureMTL4BinaryFunction{}

// An interface definition for the [CaptureMTL4BinaryFunction] class.
//
// # Methods
//
//   - [ICaptureMTL4BinaryFunction.GetBaseObject]
//   - [ICaptureMTL4BinaryFunction.DebugInstrumentationData]
//   - [ICaptureMTL4BinaryFunction.FunctionType]
//   - [ICaptureMTL4BinaryFunction.Name]
//   - [ICaptureMTL4BinaryFunction.OriginalObject]
//   - [ICaptureMTL4BinaryFunction.Reflection]
//   - [ICaptureMTL4BinaryFunction.Relocations]
//   - [ICaptureMTL4BinaryFunction.SetRelocations]
//   - [ICaptureMTL4BinaryFunction.StreamReference]
//   - [ICaptureMTL4BinaryFunction.Touch]
//   - [ICaptureMTL4BinaryFunction.TraceContext]
//   - [ICaptureMTL4BinaryFunction.TraceStream]
//   - [ICaptureMTL4BinaryFunction.InitWithBaseObjectCaptureArchive]
//   - [ICaptureMTL4BinaryFunction.DebugDescription]
//   - [ICaptureMTL4BinaryFunction.Description]
//   - [ICaptureMTL4BinaryFunction.Hash]
//   - [ICaptureMTL4BinaryFunction.Superclass]
type ICaptureMTL4BinaryFunction interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	DebugInstrumentationData() unsafe.Pointer
	FunctionType() uint64
	Name() string
	OriginalObject() objectivec.IObject
	Reflection() unsafe.Pointer
	Relocations() foundation.INSArray
	SetRelocations(value foundation.INSArray)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureArchive(object objectivec.IObject, archive objectivec.IObject) CaptureMTL4BinaryFunction
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4BinaryFunction) Init() CaptureMTL4BinaryFunction {
	rv := objc.SendIfResponds[CaptureMTL4BinaryFunction](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4BinaryFunction) Autorelease() CaptureMTL4BinaryFunction {
	rv := objc.SendIfResponds[CaptureMTL4BinaryFunction](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4BinaryFunction creates a new CaptureMTL4BinaryFunction instance.
func NewCaptureMTL4BinaryFunction() CaptureMTL4BinaryFunction {
	class := getCaptureMTL4BinaryFunctionClass()
	rv := objc.SendIfResponds[CaptureMTL4BinaryFunction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4BinaryFunctionWithBaseObjectCaptureArchive(object objectivec.IObject, archive objectivec.IObject) CaptureMTL4BinaryFunction {
	instance := getCaptureMTL4BinaryFunctionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureArchive:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4BinaryFunction{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureArchive:"), object, archive)
	return CaptureMTL4BinaryFunctionFromID(rv)
}

func (c CaptureMTL4BinaryFunction) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4BinaryFunction) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4BinaryFunction) InitWithBaseObjectCaptureArchive(object objectivec.IObject, archive objectivec.IObject) CaptureMTL4BinaryFunction {
	rv := objc.SendIfResponds[CaptureMTL4BinaryFunction](c.ID, objc.Sel("initWithBaseObject:captureArchive:"), object, archive)
	return rv
}

func (c CaptureMTL4BinaryFunction) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4BinaryFunction) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4BinaryFunction) DebugInstrumentationData() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("debugInstrumentationData"))
	return rv
}
func (c CaptureMTL4BinaryFunction) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4BinaryFunction) FunctionType() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("functionType"))
	return rv
}
func (c CaptureMTL4BinaryFunction) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4BinaryFunction) Name() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4BinaryFunction) Reflection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("reflection"))
	return rv
}
func (c CaptureMTL4BinaryFunction) Relocations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("relocations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTL4BinaryFunction) SetRelocations(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRelocations:"), value)
}
func (c CaptureMTL4BinaryFunction) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4BinaryFunction) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4BinaryFunction) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4BinaryFunction) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

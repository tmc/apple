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

// The class instance for the [CaptureMTL4MachineLearningPipelineState] class.
var (
	_CaptureMTL4MachineLearningPipelineStateClass     CaptureMTL4MachineLearningPipelineStateClass
	_CaptureMTL4MachineLearningPipelineStateClassOnce sync.Once
)

func getCaptureMTL4MachineLearningPipelineStateClass() CaptureMTL4MachineLearningPipelineStateClass {
	_CaptureMTL4MachineLearningPipelineStateClassOnce.Do(func() {
		_CaptureMTL4MachineLearningPipelineStateClass = CaptureMTL4MachineLearningPipelineStateClass{class: objc.GetClass("CaptureMTL4MachineLearningPipelineState")}
	})
	return _CaptureMTL4MachineLearningPipelineStateClass
}

// GetCaptureMTL4MachineLearningPipelineStateClass returns the class object for CaptureMTL4MachineLearningPipelineState.
func GetCaptureMTL4MachineLearningPipelineStateClass() CaptureMTL4MachineLearningPipelineStateClass {
	return getCaptureMTL4MachineLearningPipelineStateClass()
}

type CaptureMTL4MachineLearningPipelineStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4MachineLearningPipelineStateClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4MachineLearningPipelineStateClass) Alloc() CaptureMTL4MachineLearningPipelineState {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningPipelineState](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4MachineLearningPipelineState.AllocatedSize]
//   - [CaptureMTL4MachineLearningPipelineState.GetBaseObject]
//   - [CaptureMTL4MachineLearningPipelineState.Device]
//   - [CaptureMTL4MachineLearningPipelineState.IntermediatesHeapSize]
//   - [CaptureMTL4MachineLearningPipelineState.Label]
//   - [CaptureMTL4MachineLearningPipelineState.OriginalObject]
//   - [CaptureMTL4MachineLearningPipelineState.Reflection]
//   - [CaptureMTL4MachineLearningPipelineState.StreamReference]
//   - [CaptureMTL4MachineLearningPipelineState.Touch]
//   - [CaptureMTL4MachineLearningPipelineState.TraceContext]
//   - [CaptureMTL4MachineLearningPipelineState.TraceStream]
//   - [CaptureMTL4MachineLearningPipelineState.InitWithBaseObjectDescriptorCaptureCompiler]
//   - [CaptureMTL4MachineLearningPipelineState.DebugDescription]
//   - [CaptureMTL4MachineLearningPipelineState.Description]
//   - [CaptureMTL4MachineLearningPipelineState.Hash]
//   - [CaptureMTL4MachineLearningPipelineState.Superclass]
type CaptureMTL4MachineLearningPipelineState struct {
	objectivec.Object
}

// CaptureMTL4MachineLearningPipelineStateFromID constructs a [CaptureMTL4MachineLearningPipelineState] from an objc.ID.
func CaptureMTL4MachineLearningPipelineStateFromID(id objc.ID) CaptureMTL4MachineLearningPipelineState {
	return CaptureMTL4MachineLearningPipelineState{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4MachineLearningPipelineState implements ICaptureMTL4MachineLearningPipelineState.
var _ ICaptureMTL4MachineLearningPipelineState = CaptureMTL4MachineLearningPipelineState{}

// An interface definition for the [CaptureMTL4MachineLearningPipelineState] class.
//
// # Methods
//
//   - [ICaptureMTL4MachineLearningPipelineState.AllocatedSize]
//   - [ICaptureMTL4MachineLearningPipelineState.GetBaseObject]
//   - [ICaptureMTL4MachineLearningPipelineState.Device]
//   - [ICaptureMTL4MachineLearningPipelineState.IntermediatesHeapSize]
//   - [ICaptureMTL4MachineLearningPipelineState.Label]
//   - [ICaptureMTL4MachineLearningPipelineState.OriginalObject]
//   - [ICaptureMTL4MachineLearningPipelineState.Reflection]
//   - [ICaptureMTL4MachineLearningPipelineState.StreamReference]
//   - [ICaptureMTL4MachineLearningPipelineState.Touch]
//   - [ICaptureMTL4MachineLearningPipelineState.TraceContext]
//   - [ICaptureMTL4MachineLearningPipelineState.TraceStream]
//   - [ICaptureMTL4MachineLearningPipelineState.InitWithBaseObjectDescriptorCaptureCompiler]
//   - [ICaptureMTL4MachineLearningPipelineState.DebugDescription]
//   - [ICaptureMTL4MachineLearningPipelineState.Description]
//   - [ICaptureMTL4MachineLearningPipelineState.Hash]
//   - [ICaptureMTL4MachineLearningPipelineState.Superclass]
type ICaptureMTL4MachineLearningPipelineState interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedSize() uint64
	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	IntermediatesHeapSize() uint64
	Label() string
	OriginalObject() objectivec.IObject
	Reflection() metal.MTL4MachineLearningPipelineReflection
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTL4MachineLearningPipelineState
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4MachineLearningPipelineState) Init() CaptureMTL4MachineLearningPipelineState {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningPipelineState](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4MachineLearningPipelineState) Autorelease() CaptureMTL4MachineLearningPipelineState {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningPipelineState](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4MachineLearningPipelineState creates a new CaptureMTL4MachineLearningPipelineState instance.
func NewCaptureMTL4MachineLearningPipelineState() CaptureMTL4MachineLearningPipelineState {
	class := getCaptureMTL4MachineLearningPipelineStateClass()
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningPipelineState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4MachineLearningPipelineStateWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTL4MachineLearningPipelineState {
	instance := getCaptureMTL4MachineLearningPipelineStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4MachineLearningPipelineState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:"), object, descriptor, compiler)
	return CaptureMTL4MachineLearningPipelineStateFromID(rv)
}

func (c CaptureMTL4MachineLearningPipelineState) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4MachineLearningPipelineState) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4MachineLearningPipelineState) InitWithBaseObjectDescriptorCaptureCompiler(object objectivec.IObject, descriptor objectivec.IObject, compiler objectivec.IObject) CaptureMTL4MachineLearningPipelineState {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningPipelineState](c.ID, objc.Sel("initWithBaseObject:descriptor:captureCompiler:"), object, descriptor, compiler)
	return rv
}

func (c CaptureMTL4MachineLearningPipelineState) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTL4MachineLearningPipelineState) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4MachineLearningPipelineState) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4MachineLearningPipelineState) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4MachineLearningPipelineState) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTL4MachineLearningPipelineState) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4MachineLearningPipelineState) IntermediatesHeapSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("intermediatesHeapSize"))
	return rv
}
func (c CaptureMTL4MachineLearningPipelineState) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4MachineLearningPipelineState) Reflection() metal.MTL4MachineLearningPipelineReflection {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("reflection"))
	return metal.MTL4MachineLearningPipelineReflectionFromID(objc.ID(rv))
}
func (c CaptureMTL4MachineLearningPipelineState) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4MachineLearningPipelineState) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4MachineLearningPipelineState) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4MachineLearningPipelineState) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

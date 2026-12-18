// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLMotionEstimationPipeline] class.
var (
	_CaptureMTLMotionEstimationPipelineClass     CaptureMTLMotionEstimationPipelineClass
	_CaptureMTLMotionEstimationPipelineClassOnce sync.Once
)

func getCaptureMTLMotionEstimationPipelineClass() CaptureMTLMotionEstimationPipelineClass {
	_CaptureMTLMotionEstimationPipelineClassOnce.Do(func() {
		_CaptureMTLMotionEstimationPipelineClass = CaptureMTLMotionEstimationPipelineClass{class: objc.GetClass("CaptureMTLMotionEstimationPipeline")}
	})
	return _CaptureMTLMotionEstimationPipelineClass
}

// GetCaptureMTLMotionEstimationPipelineClass returns the class object for CaptureMTLMotionEstimationPipeline.
func GetCaptureMTLMotionEstimationPipelineClass() CaptureMTLMotionEstimationPipelineClass {
	return getCaptureMTLMotionEstimationPipelineClass()
}

type CaptureMTLMotionEstimationPipelineClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLMotionEstimationPipelineClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLMotionEstimationPipelineClass) Alloc() CaptureMTLMotionEstimationPipeline {
	rv := objc.SendIfResponds[CaptureMTLMotionEstimationPipeline](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLMotionEstimationPipeline.GetBaseObject]
//   - [CaptureMTLMotionEstimationPipeline.OriginalObject]
//   - [CaptureMTLMotionEstimationPipeline.StreamReference]
//   - [CaptureMTLMotionEstimationPipeline.TextureHeight]
//   - [CaptureMTLMotionEstimationPipeline.TextureWidth]
//   - [CaptureMTLMotionEstimationPipeline.Touch]
//   - [CaptureMTLMotionEstimationPipeline.TraceContext]
//   - [CaptureMTLMotionEstimationPipeline.TraceStream]
//   - [CaptureMTLMotionEstimationPipeline.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLMotionEstimationPipeline.DebugDescription]
//   - [CaptureMTLMotionEstimationPipeline.Description]
//   - [CaptureMTLMotionEstimationPipeline.Hash]
//   - [CaptureMTLMotionEstimationPipeline.Superclass]
type CaptureMTLMotionEstimationPipeline struct {
	objectivec.Object
}

// CaptureMTLMotionEstimationPipelineFromID constructs a [CaptureMTLMotionEstimationPipeline] from an objc.ID.
func CaptureMTLMotionEstimationPipelineFromID(id objc.ID) CaptureMTLMotionEstimationPipeline {
	return CaptureMTLMotionEstimationPipeline{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLMotionEstimationPipeline implements ICaptureMTLMotionEstimationPipeline.
var _ ICaptureMTLMotionEstimationPipeline = CaptureMTLMotionEstimationPipeline{}

// An interface definition for the [CaptureMTLMotionEstimationPipeline] class.
//
// # Methods
//
//   - [ICaptureMTLMotionEstimationPipeline.GetBaseObject]
//   - [ICaptureMTLMotionEstimationPipeline.OriginalObject]
//   - [ICaptureMTLMotionEstimationPipeline.StreamReference]
//   - [ICaptureMTLMotionEstimationPipeline.TextureHeight]
//   - [ICaptureMTLMotionEstimationPipeline.TextureWidth]
//   - [ICaptureMTLMotionEstimationPipeline.Touch]
//   - [ICaptureMTLMotionEstimationPipeline.TraceContext]
//   - [ICaptureMTLMotionEstimationPipeline.TraceStream]
//   - [ICaptureMTLMotionEstimationPipeline.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLMotionEstimationPipeline.DebugDescription]
//   - [ICaptureMTLMotionEstimationPipeline.Description]
//   - [ICaptureMTLMotionEstimationPipeline.Hash]
//   - [ICaptureMTLMotionEstimationPipeline.Superclass]
type ICaptureMTLMotionEstimationPipeline interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	TextureHeight() uint64
	TextureWidth() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLMotionEstimationPipeline
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLMotionEstimationPipeline) Init() CaptureMTLMotionEstimationPipeline {
	rv := objc.SendIfResponds[CaptureMTLMotionEstimationPipeline](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLMotionEstimationPipeline) Autorelease() CaptureMTLMotionEstimationPipeline {
	rv := objc.SendIfResponds[CaptureMTLMotionEstimationPipeline](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLMotionEstimationPipeline creates a new CaptureMTLMotionEstimationPipeline instance.
func NewCaptureMTLMotionEstimationPipeline() CaptureMTLMotionEstimationPipeline {
	class := getCaptureMTLMotionEstimationPipelineClass()
	rv := objc.SendIfResponds[CaptureMTLMotionEstimationPipeline](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLMotionEstimationPipelineWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLMotionEstimationPipeline {
	instance := getCaptureMTLMotionEstimationPipelineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLMotionEstimationPipeline{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLMotionEstimationPipelineFromID(rv)
}

func (c CaptureMTLMotionEstimationPipeline) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLMotionEstimationPipeline) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLMotionEstimationPipeline) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLMotionEstimationPipeline {
	rv := objc.SendIfResponds[CaptureMTLMotionEstimationPipeline](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLMotionEstimationPipeline) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLMotionEstimationPipeline) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLMotionEstimationPipeline) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLMotionEstimationPipeline) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLMotionEstimationPipeline) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLMotionEstimationPipeline) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLMotionEstimationPipeline) TextureHeight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("textureHeight"))
	return rv
}
func (c CaptureMTLMotionEstimationPipeline) TextureWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("textureWidth"))
	return rv
}
func (c CaptureMTLMotionEstimationPipeline) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLMotionEstimationPipeline) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

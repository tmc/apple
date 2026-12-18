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

// The class instance for the [CaptureMTLTensorAuxiliaryPlane] class.
var (
	_CaptureMTLTensorAuxiliaryPlaneClass     CaptureMTLTensorAuxiliaryPlaneClass
	_CaptureMTLTensorAuxiliaryPlaneClassOnce sync.Once
)

func getCaptureMTLTensorAuxiliaryPlaneClass() CaptureMTLTensorAuxiliaryPlaneClass {
	_CaptureMTLTensorAuxiliaryPlaneClassOnce.Do(func() {
		_CaptureMTLTensorAuxiliaryPlaneClass = CaptureMTLTensorAuxiliaryPlaneClass{class: objc.GetClass("CaptureMTLTensorAuxiliaryPlane")}
	})
	return _CaptureMTLTensorAuxiliaryPlaneClass
}

// GetCaptureMTLTensorAuxiliaryPlaneClass returns the class object for CaptureMTLTensorAuxiliaryPlane.
func GetCaptureMTLTensorAuxiliaryPlaneClass() CaptureMTLTensorAuxiliaryPlaneClass {
	return getCaptureMTLTensorAuxiliaryPlaneClass()
}

type CaptureMTLTensorAuxiliaryPlaneClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLTensorAuxiliaryPlaneClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLTensorAuxiliaryPlaneClass) Alloc() CaptureMTLTensorAuxiliaryPlane {
	rv := objc.SendIfResponds[CaptureMTLTensorAuxiliaryPlane](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLTensorAuxiliaryPlane.GetBaseObject]
//   - [CaptureMTLTensorAuxiliaryPlane.BlockFactors]
//   - [CaptureMTLTensorAuxiliaryPlane.Buffer]
//   - [CaptureMTLTensorAuxiliaryPlane.BufferOffset]
//   - [CaptureMTLTensorAuxiliaryPlane.DataType]
//   - [CaptureMTLTensorAuxiliaryPlane.OriginalObject]
//   - [CaptureMTLTensorAuxiliaryPlane.PlaneType]
//   - [CaptureMTLTensorAuxiliaryPlane.StreamReference]
//   - [CaptureMTLTensorAuxiliaryPlane.Touch]
//   - [CaptureMTLTensorAuxiliaryPlane.TraceContext]
//   - [CaptureMTLTensorAuxiliaryPlane.TraceStream]
//   - [CaptureMTLTensorAuxiliaryPlane.InitWithBaseObjectCaptureContextCaptureMTLBuffer]
//   - [CaptureMTLTensorAuxiliaryPlane.DebugDescription]
//   - [CaptureMTLTensorAuxiliaryPlane.Description]
//   - [CaptureMTLTensorAuxiliaryPlane.Hash]
//   - [CaptureMTLTensorAuxiliaryPlane.Superclass]
type CaptureMTLTensorAuxiliaryPlane struct {
	objectivec.Object
}

// CaptureMTLTensorAuxiliaryPlaneFromID constructs a [CaptureMTLTensorAuxiliaryPlane] from an objc.ID.
func CaptureMTLTensorAuxiliaryPlaneFromID(id objc.ID) CaptureMTLTensorAuxiliaryPlane {
	return CaptureMTLTensorAuxiliaryPlane{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLTensorAuxiliaryPlane implements ICaptureMTLTensorAuxiliaryPlane.
var _ ICaptureMTLTensorAuxiliaryPlane = CaptureMTLTensorAuxiliaryPlane{}

// An interface definition for the [CaptureMTLTensorAuxiliaryPlane] class.
//
// # Methods
//
//   - [ICaptureMTLTensorAuxiliaryPlane.GetBaseObject]
//   - [ICaptureMTLTensorAuxiliaryPlane.BlockFactors]
//   - [ICaptureMTLTensorAuxiliaryPlane.Buffer]
//   - [ICaptureMTLTensorAuxiliaryPlane.BufferOffset]
//   - [ICaptureMTLTensorAuxiliaryPlane.DataType]
//   - [ICaptureMTLTensorAuxiliaryPlane.OriginalObject]
//   - [ICaptureMTLTensorAuxiliaryPlane.PlaneType]
//   - [ICaptureMTLTensorAuxiliaryPlane.StreamReference]
//   - [ICaptureMTLTensorAuxiliaryPlane.Touch]
//   - [ICaptureMTLTensorAuxiliaryPlane.TraceContext]
//   - [ICaptureMTLTensorAuxiliaryPlane.TraceStream]
//   - [ICaptureMTLTensorAuxiliaryPlane.InitWithBaseObjectCaptureContextCaptureMTLBuffer]
//   - [ICaptureMTLTensorAuxiliaryPlane.DebugDescription]
//   - [ICaptureMTLTensorAuxiliaryPlane.Description]
//   - [ICaptureMTLTensorAuxiliaryPlane.Hash]
//   - [ICaptureMTLTensorAuxiliaryPlane.Superclass]
type ICaptureMTLTensorAuxiliaryPlane interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	BlockFactors() metal.MTLTensorExtents
	Buffer() unsafe.Pointer
	BufferOffset() uint64
	DataType() int64
	OriginalObject() objectivec.IObject
	PlaneType() int64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContextCaptureMTLBuffer(object objectivec.IObject, context GTTraceContextRef, mTLBuffer objectivec.IObject) CaptureMTLTensorAuxiliaryPlane
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLTensorAuxiliaryPlane) Init() CaptureMTLTensorAuxiliaryPlane {
	rv := objc.SendIfResponds[CaptureMTLTensorAuxiliaryPlane](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLTensorAuxiliaryPlane) Autorelease() CaptureMTLTensorAuxiliaryPlane {
	rv := objc.SendIfResponds[CaptureMTLTensorAuxiliaryPlane](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLTensorAuxiliaryPlane creates a new CaptureMTLTensorAuxiliaryPlane instance.
func NewCaptureMTLTensorAuxiliaryPlane() CaptureMTLTensorAuxiliaryPlane {
	class := getCaptureMTLTensorAuxiliaryPlaneClass()
	rv := objc.SendIfResponds[CaptureMTLTensorAuxiliaryPlane](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLTensorAuxiliaryPlaneWithBaseObjectCaptureContextCaptureMTLBuffer(object objectivec.IObject, context GTTraceContextRef, mTLBuffer objectivec.IObject) CaptureMTLTensorAuxiliaryPlane {
	instance := getCaptureMTLTensorAuxiliaryPlaneClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:captureMTLBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLTensorAuxiliaryPlane{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:captureMTLBuffer:"), object, context, mTLBuffer)
	return CaptureMTLTensorAuxiliaryPlaneFromID(rv)
}

func (c CaptureMTLTensorAuxiliaryPlane) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLTensorAuxiliaryPlane) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLTensorAuxiliaryPlane) InitWithBaseObjectCaptureContextCaptureMTLBuffer(object objectivec.IObject, context GTTraceContextRef, mTLBuffer objectivec.IObject) CaptureMTLTensorAuxiliaryPlane {
	rv := objc.SendIfResponds[CaptureMTLTensorAuxiliaryPlane](c.ID, objc.Sel("initWithBaseObject:captureContext:captureMTLBuffer:"), object, context, mTLBuffer)
	return rv
}

func (c CaptureMTLTensorAuxiliaryPlane) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) BlockFactors() metal.MTLTensorExtents {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("blockFactors"))
	return metal.MTLTensorExtentsFromID(objc.ID(rv))
}
func (c CaptureMTLTensorAuxiliaryPlane) Buffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("buffer"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) BufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferOffset"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) DataType() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("dataType"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTensorAuxiliaryPlane) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLTensorAuxiliaryPlane) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) PlaneType() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("planeType"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLTensorAuxiliaryPlane) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLTensorAuxiliaryPlane) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

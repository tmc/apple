// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLCounterSampleBuffer] class.
var (
	_CaptureMTLCounterSampleBufferClass     CaptureMTLCounterSampleBufferClass
	_CaptureMTLCounterSampleBufferClassOnce sync.Once
)

func getCaptureMTLCounterSampleBufferClass() CaptureMTLCounterSampleBufferClass {
	_CaptureMTLCounterSampleBufferClassOnce.Do(func() {
		_CaptureMTLCounterSampleBufferClass = CaptureMTLCounterSampleBufferClass{class: objc.GetClass("CaptureMTLCounterSampleBuffer")}
	})
	return _CaptureMTLCounterSampleBufferClass
}

// GetCaptureMTLCounterSampleBufferClass returns the class object for CaptureMTLCounterSampleBuffer.
func GetCaptureMTLCounterSampleBufferClass() CaptureMTLCounterSampleBufferClass {
	return getCaptureMTLCounterSampleBufferClass()
}

type CaptureMTLCounterSampleBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLCounterSampleBufferClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLCounterSampleBufferClass) Alloc() CaptureMTLCounterSampleBuffer {
	rv := objc.SendIfResponds[CaptureMTLCounterSampleBuffer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLCounterSampleBuffer.GetBaseObject]
//   - [CaptureMTLCounterSampleBuffer.Device]
//   - [CaptureMTLCounterSampleBuffer.Label]
//   - [CaptureMTLCounterSampleBuffer.OriginalObject]
//   - [CaptureMTLCounterSampleBuffer.ResolveCounterRange]
//   - [CaptureMTLCounterSampleBuffer.SampleCount]
//   - [CaptureMTLCounterSampleBuffer.StreamReference]
//   - [CaptureMTLCounterSampleBuffer.Touch]
//   - [CaptureMTLCounterSampleBuffer.TraceContext]
//   - [CaptureMTLCounterSampleBuffer.TraceStream]
//   - [CaptureMTLCounterSampleBuffer.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLCounterSampleBuffer.DebugDescription]
//   - [CaptureMTLCounterSampleBuffer.Description]
//   - [CaptureMTLCounterSampleBuffer.Hash]
//   - [CaptureMTLCounterSampleBuffer.Superclass]
type CaptureMTLCounterSampleBuffer struct {
	objectivec.Object
}

// CaptureMTLCounterSampleBufferFromID constructs a [CaptureMTLCounterSampleBuffer] from an objc.ID.
func CaptureMTLCounterSampleBufferFromID(id objc.ID) CaptureMTLCounterSampleBuffer {
	return CaptureMTLCounterSampleBuffer{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLCounterSampleBuffer implements ICaptureMTLCounterSampleBuffer.
var _ ICaptureMTLCounterSampleBuffer = CaptureMTLCounterSampleBuffer{}

// An interface definition for the [CaptureMTLCounterSampleBuffer] class.
//
// # Methods
//
//   - [ICaptureMTLCounterSampleBuffer.GetBaseObject]
//   - [ICaptureMTLCounterSampleBuffer.Device]
//   - [ICaptureMTLCounterSampleBuffer.Label]
//   - [ICaptureMTLCounterSampleBuffer.OriginalObject]
//   - [ICaptureMTLCounterSampleBuffer.ResolveCounterRange]
//   - [ICaptureMTLCounterSampleBuffer.SampleCount]
//   - [ICaptureMTLCounterSampleBuffer.StreamReference]
//   - [ICaptureMTLCounterSampleBuffer.Touch]
//   - [ICaptureMTLCounterSampleBuffer.TraceContext]
//   - [ICaptureMTLCounterSampleBuffer.TraceStream]
//   - [ICaptureMTLCounterSampleBuffer.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLCounterSampleBuffer.DebugDescription]
//   - [ICaptureMTLCounterSampleBuffer.Description]
//   - [ICaptureMTLCounterSampleBuffer.Hash]
//   - [ICaptureMTLCounterSampleBuffer.Superclass]
type ICaptureMTLCounterSampleBuffer interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	Label() string
	OriginalObject() objectivec.IObject
	ResolveCounterRange(range_ foundation.NSRange) objectivec.IObject
	SampleCount() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCounterSampleBuffer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLCounterSampleBuffer) Init() CaptureMTLCounterSampleBuffer {
	rv := objc.SendIfResponds[CaptureMTLCounterSampleBuffer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLCounterSampleBuffer) Autorelease() CaptureMTLCounterSampleBuffer {
	rv := objc.SendIfResponds[CaptureMTLCounterSampleBuffer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLCounterSampleBuffer creates a new CaptureMTLCounterSampleBuffer instance.
func NewCaptureMTLCounterSampleBuffer() CaptureMTLCounterSampleBuffer {
	class := getCaptureMTLCounterSampleBufferClass()
	rv := objc.SendIfResponds[CaptureMTLCounterSampleBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLCounterSampleBufferWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCounterSampleBuffer {
	instance := getCaptureMTLCounterSampleBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLCounterSampleBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLCounterSampleBufferFromID(rv)
}

func (c CaptureMTLCounterSampleBuffer) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCounterSampleBuffer) ResolveCounterRange(range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("resolveCounterRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCounterSampleBuffer) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLCounterSampleBuffer) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCounterSampleBuffer {
	rv := objc.SendIfResponds[CaptureMTLCounterSampleBuffer](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLCounterSampleBuffer) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLCounterSampleBuffer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCounterSampleBuffer) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCounterSampleBuffer) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLCounterSampleBuffer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLCounterSampleBuffer) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLCounterSampleBuffer) SampleCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sampleCount"))
	return rv
}
func (c CaptureMTLCounterSampleBuffer) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLCounterSampleBuffer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLCounterSampleBuffer) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLCounterSampleBuffer) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

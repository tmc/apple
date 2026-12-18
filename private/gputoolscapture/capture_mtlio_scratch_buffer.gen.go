// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIOScratchBuffer] class.
var (
	_CaptureMTLIOScratchBufferClass     CaptureMTLIOScratchBufferClass
	_CaptureMTLIOScratchBufferClassOnce sync.Once
)

func getCaptureMTLIOScratchBufferClass() CaptureMTLIOScratchBufferClass {
	_CaptureMTLIOScratchBufferClassOnce.Do(func() {
		_CaptureMTLIOScratchBufferClass = CaptureMTLIOScratchBufferClass{class: objc.GetClass("CaptureMTLIOScratchBuffer")}
	})
	return _CaptureMTLIOScratchBufferClass
}

// GetCaptureMTLIOScratchBufferClass returns the class object for CaptureMTLIOScratchBuffer.
func GetCaptureMTLIOScratchBufferClass() CaptureMTLIOScratchBufferClass {
	return getCaptureMTLIOScratchBufferClass()
}

type CaptureMTLIOScratchBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIOScratchBufferClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIOScratchBufferClass) Alloc() CaptureMTLIOScratchBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBuffer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIOScratchBuffer.GetBaseObject]
//   - [CaptureMTLIOScratchBuffer.Buffer]
//   - [CaptureMTLIOScratchBuffer.OriginalObject]
//   - [CaptureMTLIOScratchBuffer.StreamReference]
//   - [CaptureMTLIOScratchBuffer.Touch]
//   - [CaptureMTLIOScratchBuffer.TraceContext]
//   - [CaptureMTLIOScratchBuffer.TraceStream]
//   - [CaptureMTLIOScratchBuffer.InitWithBaseObjectCaptureContextCaptureBuffer]
//   - [CaptureMTLIOScratchBuffer.DebugDescription]
//   - [CaptureMTLIOScratchBuffer.Description]
//   - [CaptureMTLIOScratchBuffer.Hash]
//   - [CaptureMTLIOScratchBuffer.Superclass]
type CaptureMTLIOScratchBuffer struct {
	objectivec.Object
}

// CaptureMTLIOScratchBufferFromID constructs a [CaptureMTLIOScratchBuffer] from an objc.ID.
func CaptureMTLIOScratchBufferFromID(id objc.ID) CaptureMTLIOScratchBuffer {
	return CaptureMTLIOScratchBuffer{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIOScratchBuffer implements ICaptureMTLIOScratchBuffer.
var _ ICaptureMTLIOScratchBuffer = CaptureMTLIOScratchBuffer{}

// An interface definition for the [CaptureMTLIOScratchBuffer] class.
//
// # Methods
//
//   - [ICaptureMTLIOScratchBuffer.GetBaseObject]
//   - [ICaptureMTLIOScratchBuffer.Buffer]
//   - [ICaptureMTLIOScratchBuffer.OriginalObject]
//   - [ICaptureMTLIOScratchBuffer.StreamReference]
//   - [ICaptureMTLIOScratchBuffer.Touch]
//   - [ICaptureMTLIOScratchBuffer.TraceContext]
//   - [ICaptureMTLIOScratchBuffer.TraceStream]
//   - [ICaptureMTLIOScratchBuffer.InitWithBaseObjectCaptureContextCaptureBuffer]
//   - [ICaptureMTLIOScratchBuffer.DebugDescription]
//   - [ICaptureMTLIOScratchBuffer.Description]
//   - [ICaptureMTLIOScratchBuffer.Hash]
//   - [ICaptureMTLIOScratchBuffer.Superclass]
type ICaptureMTLIOScratchBuffer interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Buffer() unsafe.Pointer
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContextCaptureBuffer(object objectivec.IObject, context GTTraceContextRef, buffer objectivec.IObject) CaptureMTLIOScratchBuffer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIOScratchBuffer) Init() CaptureMTLIOScratchBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBuffer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIOScratchBuffer) Autorelease() CaptureMTLIOScratchBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBuffer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIOScratchBuffer creates a new CaptureMTLIOScratchBuffer instance.
func NewCaptureMTLIOScratchBuffer() CaptureMTLIOScratchBuffer {
	class := getCaptureMTLIOScratchBufferClass()
	rv := objc.SendIfResponds[CaptureMTLIOScratchBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIOScratchBufferWithBaseObjectCaptureContextCaptureBuffer(object objectivec.IObject, context GTTraceContextRef, buffer objectivec.IObject) CaptureMTLIOScratchBuffer {
	instance := getCaptureMTLIOScratchBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:captureBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIOScratchBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:captureBuffer:"), object, context, buffer)
	return CaptureMTLIOScratchBufferFromID(rv)
}

func (c CaptureMTLIOScratchBuffer) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOScratchBuffer) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIOScratchBuffer) InitWithBaseObjectCaptureContextCaptureBuffer(object objectivec.IObject, context GTTraceContextRef, buffer objectivec.IObject) CaptureMTLIOScratchBuffer {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBuffer](c.ID, objc.Sel("initWithBaseObject:captureContext:captureBuffer:"), object, context, buffer)
	return rv
}

func (c CaptureMTLIOScratchBuffer) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIOScratchBuffer) Buffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("buffer"))
	return rv
}
func (c CaptureMTLIOScratchBuffer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOScratchBuffer) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOScratchBuffer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIOScratchBuffer) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIOScratchBuffer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIOScratchBuffer) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIOScratchBuffer) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

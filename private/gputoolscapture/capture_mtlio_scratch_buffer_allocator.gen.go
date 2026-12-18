// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIOScratchBufferAllocator] class.
var (
	_CaptureMTLIOScratchBufferAllocatorClass     CaptureMTLIOScratchBufferAllocatorClass
	_CaptureMTLIOScratchBufferAllocatorClassOnce sync.Once
)

func getCaptureMTLIOScratchBufferAllocatorClass() CaptureMTLIOScratchBufferAllocatorClass {
	_CaptureMTLIOScratchBufferAllocatorClassOnce.Do(func() {
		_CaptureMTLIOScratchBufferAllocatorClass = CaptureMTLIOScratchBufferAllocatorClass{class: objc.GetClass("CaptureMTLIOScratchBufferAllocator")}
	})
	return _CaptureMTLIOScratchBufferAllocatorClass
}

// GetCaptureMTLIOScratchBufferAllocatorClass returns the class object for CaptureMTLIOScratchBufferAllocator.
func GetCaptureMTLIOScratchBufferAllocatorClass() CaptureMTLIOScratchBufferAllocatorClass {
	return getCaptureMTLIOScratchBufferAllocatorClass()
}

type CaptureMTLIOScratchBufferAllocatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIOScratchBufferAllocatorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIOScratchBufferAllocatorClass) Alloc() CaptureMTLIOScratchBufferAllocator {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBufferAllocator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIOScratchBufferAllocator.GetBaseObject]
//   - [CaptureMTLIOScratchBufferAllocator.NewScratchBufferWithMinimumSize]
//   - [CaptureMTLIOScratchBufferAllocator.OriginalObject]
//   - [CaptureMTLIOScratchBufferAllocator.StreamReference]
//   - [CaptureMTLIOScratchBufferAllocator.Touch]
//   - [CaptureMTLIOScratchBufferAllocator.TraceContext]
//   - [CaptureMTLIOScratchBufferAllocator.TraceStream]
//   - [CaptureMTLIOScratchBufferAllocator.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLIOScratchBufferAllocator.DebugDescription]
//   - [CaptureMTLIOScratchBufferAllocator.Description]
//   - [CaptureMTLIOScratchBufferAllocator.Hash]
//   - [CaptureMTLIOScratchBufferAllocator.Superclass]
type CaptureMTLIOScratchBufferAllocator struct {
	objectivec.Object
}

// CaptureMTLIOScratchBufferAllocatorFromID constructs a [CaptureMTLIOScratchBufferAllocator] from an objc.ID.
func CaptureMTLIOScratchBufferAllocatorFromID(id objc.ID) CaptureMTLIOScratchBufferAllocator {
	return CaptureMTLIOScratchBufferAllocator{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIOScratchBufferAllocator implements ICaptureMTLIOScratchBufferAllocator.
var _ ICaptureMTLIOScratchBufferAllocator = CaptureMTLIOScratchBufferAllocator{}

// An interface definition for the [CaptureMTLIOScratchBufferAllocator] class.
//
// # Methods
//
//   - [ICaptureMTLIOScratchBufferAllocator.GetBaseObject]
//   - [ICaptureMTLIOScratchBufferAllocator.NewScratchBufferWithMinimumSize]
//   - [ICaptureMTLIOScratchBufferAllocator.OriginalObject]
//   - [ICaptureMTLIOScratchBufferAllocator.StreamReference]
//   - [ICaptureMTLIOScratchBufferAllocator.Touch]
//   - [ICaptureMTLIOScratchBufferAllocator.TraceContext]
//   - [ICaptureMTLIOScratchBufferAllocator.TraceStream]
//   - [ICaptureMTLIOScratchBufferAllocator.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLIOScratchBufferAllocator.DebugDescription]
//   - [ICaptureMTLIOScratchBufferAllocator.Description]
//   - [ICaptureMTLIOScratchBufferAllocator.Hash]
//   - [ICaptureMTLIOScratchBufferAllocator.Superclass]
type ICaptureMTLIOScratchBufferAllocator interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	NewScratchBufferWithMinimumSize(size uint64) objectivec.IObject
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOScratchBufferAllocator
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIOScratchBufferAllocator) Init() CaptureMTLIOScratchBufferAllocator {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBufferAllocator](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIOScratchBufferAllocator) Autorelease() CaptureMTLIOScratchBufferAllocator {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBufferAllocator](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIOScratchBufferAllocator creates a new CaptureMTLIOScratchBufferAllocator instance.
func NewCaptureMTLIOScratchBufferAllocator() CaptureMTLIOScratchBufferAllocator {
	class := getCaptureMTLIOScratchBufferAllocatorClass()
	rv := objc.SendIfResponds[CaptureMTLIOScratchBufferAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIOScratchBufferAllocatorWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOScratchBufferAllocator {
	instance := getCaptureMTLIOScratchBufferAllocatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIOScratchBufferAllocator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLIOScratchBufferAllocatorFromID(rv)
}

func (c CaptureMTLIOScratchBufferAllocator) NewScratchBufferWithMinimumSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newScratchBufferWithMinimumSize:"), size)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOScratchBufferAllocator) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOScratchBufferAllocator) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIOScratchBufferAllocator) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLIOScratchBufferAllocator {
	rv := objc.SendIfResponds[CaptureMTLIOScratchBufferAllocator](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLIOScratchBufferAllocator) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIOScratchBufferAllocator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOScratchBufferAllocator) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOScratchBufferAllocator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIOScratchBufferAllocator) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIOScratchBufferAllocator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIOScratchBufferAllocator) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIOScratchBufferAllocator) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

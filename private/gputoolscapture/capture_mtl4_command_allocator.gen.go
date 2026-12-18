// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4CommandAllocator] class.
var (
	_CaptureMTL4CommandAllocatorClass     CaptureMTL4CommandAllocatorClass
	_CaptureMTL4CommandAllocatorClassOnce sync.Once
)

func getCaptureMTL4CommandAllocatorClass() CaptureMTL4CommandAllocatorClass {
	_CaptureMTL4CommandAllocatorClassOnce.Do(func() {
		_CaptureMTL4CommandAllocatorClass = CaptureMTL4CommandAllocatorClass{class: objc.GetClass("CaptureMTL4CommandAllocator")}
	})
	return _CaptureMTL4CommandAllocatorClass
}

// GetCaptureMTL4CommandAllocatorClass returns the class object for CaptureMTL4CommandAllocator.
func GetCaptureMTL4CommandAllocatorClass() CaptureMTL4CommandAllocatorClass {
	return getCaptureMTL4CommandAllocatorClass()
}

type CaptureMTL4CommandAllocatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4CommandAllocatorClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4CommandAllocatorClass) Alloc() CaptureMTL4CommandAllocator {
	rv := objc.SendIfResponds[CaptureMTL4CommandAllocator](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4CommandAllocator.AllocatedSize]
//   - [CaptureMTL4CommandAllocator.GetBaseObject]
//   - [CaptureMTL4CommandAllocator.Device]
//   - [CaptureMTL4CommandAllocator.Label]
//   - [CaptureMTL4CommandAllocator.OriginalObject]
//   - [CaptureMTL4CommandAllocator.Reset]
//   - [CaptureMTL4CommandAllocator.StreamReference]
//   - [CaptureMTL4CommandAllocator.Touch]
//   - [CaptureMTL4CommandAllocator.TraceContext]
//   - [CaptureMTL4CommandAllocator.TraceStream]
//   - [CaptureMTL4CommandAllocator.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTL4CommandAllocator.DebugDescription]
//   - [CaptureMTL4CommandAllocator.Description]
//   - [CaptureMTL4CommandAllocator.Hash]
//   - [CaptureMTL4CommandAllocator.Superclass]
type CaptureMTL4CommandAllocator struct {
	objectivec.Object
}

// CaptureMTL4CommandAllocatorFromID constructs a [CaptureMTL4CommandAllocator] from an objc.ID.
func CaptureMTL4CommandAllocatorFromID(id objc.ID) CaptureMTL4CommandAllocator {
	return CaptureMTL4CommandAllocator{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4CommandAllocator implements ICaptureMTL4CommandAllocator.
var _ ICaptureMTL4CommandAllocator = CaptureMTL4CommandAllocator{}

// An interface definition for the [CaptureMTL4CommandAllocator] class.
//
// # Methods
//
//   - [ICaptureMTL4CommandAllocator.AllocatedSize]
//   - [ICaptureMTL4CommandAllocator.GetBaseObject]
//   - [ICaptureMTL4CommandAllocator.Device]
//   - [ICaptureMTL4CommandAllocator.Label]
//   - [ICaptureMTL4CommandAllocator.OriginalObject]
//   - [ICaptureMTL4CommandAllocator.Reset]
//   - [ICaptureMTL4CommandAllocator.StreamReference]
//   - [ICaptureMTL4CommandAllocator.Touch]
//   - [ICaptureMTL4CommandAllocator.TraceContext]
//   - [ICaptureMTL4CommandAllocator.TraceStream]
//   - [ICaptureMTL4CommandAllocator.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTL4CommandAllocator.DebugDescription]
//   - [ICaptureMTL4CommandAllocator.Description]
//   - [ICaptureMTL4CommandAllocator.Hash]
//   - [ICaptureMTL4CommandAllocator.Superclass]
type ICaptureMTL4CommandAllocator interface {
	objectivec.IObject

	// Topic: Methods

	AllocatedSize() uint64
	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	Label() string
	OriginalObject() objectivec.IObject
	Reset()
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4CommandAllocator
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4CommandAllocator) Init() CaptureMTL4CommandAllocator {
	rv := objc.SendIfResponds[CaptureMTL4CommandAllocator](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4CommandAllocator) Autorelease() CaptureMTL4CommandAllocator {
	rv := objc.SendIfResponds[CaptureMTL4CommandAllocator](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4CommandAllocator creates a new CaptureMTL4CommandAllocator instance.
func NewCaptureMTL4CommandAllocator() CaptureMTL4CommandAllocator {
	class := getCaptureMTL4CommandAllocatorClass()
	rv := objc.SendIfResponds[CaptureMTL4CommandAllocator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4CommandAllocatorWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4CommandAllocator {
	instance := getCaptureMTL4CommandAllocatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4CommandAllocator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTL4CommandAllocatorFromID(rv)
}

func (c CaptureMTL4CommandAllocator) AllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("allocatedSize"))
	return rv
}
func (c CaptureMTL4CommandAllocator) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandAllocator) Reset() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reset"))
}
func (c CaptureMTL4CommandAllocator) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4CommandAllocator) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTL4CommandAllocator {
	rv := objc.SendIfResponds[CaptureMTL4CommandAllocator](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTL4CommandAllocator) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4CommandAllocator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandAllocator) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandAllocator) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTL4CommandAllocator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4CommandAllocator) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandAllocator) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4CommandAllocator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4CommandAllocator) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4CommandAllocator) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

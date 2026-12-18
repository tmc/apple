// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLFence] class.
var (
	_CaptureMTLFenceClass     CaptureMTLFenceClass
	_CaptureMTLFenceClassOnce sync.Once
)

func getCaptureMTLFenceClass() CaptureMTLFenceClass {
	_CaptureMTLFenceClassOnce.Do(func() {
		_CaptureMTLFenceClass = CaptureMTLFenceClass{class: objc.GetClass("CaptureMTLFence")}
	})
	return _CaptureMTLFenceClass
}

// GetCaptureMTLFenceClass returns the class object for CaptureMTLFence.
func GetCaptureMTLFenceClass() CaptureMTLFenceClass {
	return getCaptureMTLFenceClass()
}

type CaptureMTLFenceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLFenceClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLFenceClass) Alloc() CaptureMTLFence {
	rv := objc.SendIfResponds[CaptureMTLFence](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLFence.GetBaseObject]
//   - [CaptureMTLFence.Device]
//   - [CaptureMTLFence.Label]
//   - [CaptureMTLFence.SetLabel]
//   - [CaptureMTLFence.OriginalObject]
//   - [CaptureMTLFence.StreamReference]
//   - [CaptureMTLFence.Touch]
//   - [CaptureMTLFence.TraceContext]
//   - [CaptureMTLFence.TraceStream]
//   - [CaptureMTLFence.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLFence.DebugDescription]
//   - [CaptureMTLFence.Description]
//   - [CaptureMTLFence.Hash]
//   - [CaptureMTLFence.Superclass]
type CaptureMTLFence struct {
	objectivec.Object
}

// CaptureMTLFenceFromID constructs a [CaptureMTLFence] from an objc.ID.
func CaptureMTLFenceFromID(id objc.ID) CaptureMTLFence {
	return CaptureMTLFence{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLFence implements ICaptureMTLFence.
var _ ICaptureMTLFence = CaptureMTLFence{}

// An interface definition for the [CaptureMTLFence] class.
//
// # Methods
//
//   - [ICaptureMTLFence.GetBaseObject]
//   - [ICaptureMTLFence.Device]
//   - [ICaptureMTLFence.Label]
//   - [ICaptureMTLFence.SetLabel]
//   - [ICaptureMTLFence.OriginalObject]
//   - [ICaptureMTLFence.StreamReference]
//   - [ICaptureMTLFence.Touch]
//   - [ICaptureMTLFence.TraceContext]
//   - [ICaptureMTLFence.TraceStream]
//   - [ICaptureMTLFence.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLFence.DebugDescription]
//   - [ICaptureMTLFence.Description]
//   - [ICaptureMTLFence.Hash]
//   - [ICaptureMTLFence.Superclass]
type ICaptureMTLFence interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFence
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLFence) Init() CaptureMTLFence {
	rv := objc.SendIfResponds[CaptureMTLFence](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLFence) Autorelease() CaptureMTLFence {
	rv := objc.SendIfResponds[CaptureMTLFence](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLFence creates a new CaptureMTLFence instance.
func NewCaptureMTLFence() CaptureMTLFence {
	class := getCaptureMTLFenceClass()
	rv := objc.SendIfResponds[CaptureMTLFence](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLFenceWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFence {
	instance := getCaptureMTLFenceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLFence{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLFenceFromID(rv)
}

func (c CaptureMTLFence) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLFence) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLFence) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLFence {
	rv := objc.SendIfResponds[CaptureMTLFence](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLFence) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLFence) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFence) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFence) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLFence) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLFence) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLFence) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLFence) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLFence) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLFence) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLFence) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

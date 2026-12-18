// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLEvent] class.
var (
	_CaptureMTLEventClass     CaptureMTLEventClass
	_CaptureMTLEventClassOnce sync.Once
)

func getCaptureMTLEventClass() CaptureMTLEventClass {
	_CaptureMTLEventClassOnce.Do(func() {
		_CaptureMTLEventClass = CaptureMTLEventClass{class: objc.GetClass("CaptureMTLEvent")}
	})
	return _CaptureMTLEventClass
}

// GetCaptureMTLEventClass returns the class object for CaptureMTLEvent.
func GetCaptureMTLEventClass() CaptureMTLEventClass {
	return getCaptureMTLEventClass()
}

type CaptureMTLEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLEventClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLEventClass) Alloc() CaptureMTLEvent {
	rv := objc.SendIfResponds[CaptureMTLEvent](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLEvent.GetBaseObject]
//   - [CaptureMTLEvent.Device]
//   - [CaptureMTLEvent.EnableBarrier]
//   - [CaptureMTLEvent.Label]
//   - [CaptureMTLEvent.SetLabel]
//   - [CaptureMTLEvent.OriginalObject]
//   - [CaptureMTLEvent.SetEnableBarrier]
//   - [CaptureMTLEvent.StreamReference]
//   - [CaptureMTLEvent.Touch]
//   - [CaptureMTLEvent.TraceContext]
//   - [CaptureMTLEvent.TraceStream]
//   - [CaptureMTLEvent.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLEvent.DebugDescription]
//   - [CaptureMTLEvent.Description]
//   - [CaptureMTLEvent.Hash]
//   - [CaptureMTLEvent.Superclass]
type CaptureMTLEvent struct {
	objectivec.Object
}

// CaptureMTLEventFromID constructs a [CaptureMTLEvent] from an objc.ID.
func CaptureMTLEventFromID(id objc.ID) CaptureMTLEvent {
	return CaptureMTLEvent{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLEvent implements ICaptureMTLEvent.
var _ ICaptureMTLEvent = CaptureMTLEvent{}

// An interface definition for the [CaptureMTLEvent] class.
//
// # Methods
//
//   - [ICaptureMTLEvent.GetBaseObject]
//   - [ICaptureMTLEvent.Device]
//   - [ICaptureMTLEvent.EnableBarrier]
//   - [ICaptureMTLEvent.Label]
//   - [ICaptureMTLEvent.SetLabel]
//   - [ICaptureMTLEvent.OriginalObject]
//   - [ICaptureMTLEvent.SetEnableBarrier]
//   - [ICaptureMTLEvent.StreamReference]
//   - [ICaptureMTLEvent.Touch]
//   - [ICaptureMTLEvent.TraceContext]
//   - [ICaptureMTLEvent.TraceStream]
//   - [ICaptureMTLEvent.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLEvent.DebugDescription]
//   - [ICaptureMTLEvent.Description]
//   - [ICaptureMTLEvent.Hash]
//   - [ICaptureMTLEvent.Superclass]
type ICaptureMTLEvent interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	EnableBarrier() bool
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	SetEnableBarrier(barrier bool)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLEvent
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLEvent) Init() CaptureMTLEvent {
	rv := objc.SendIfResponds[CaptureMTLEvent](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLEvent) Autorelease() CaptureMTLEvent {
	rv := objc.SendIfResponds[CaptureMTLEvent](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLEvent creates a new CaptureMTLEvent instance.
func NewCaptureMTLEvent() CaptureMTLEvent {
	class := getCaptureMTLEventClass()
	rv := objc.SendIfResponds[CaptureMTLEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLEventWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLEvent {
	instance := getCaptureMTLEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLEventFromID(rv)
}

func (c CaptureMTLEvent) EnableBarrier() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("enableBarrier"))
	return rv
}
func (c CaptureMTLEvent) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLEvent) SetEnableBarrier(barrier bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setEnableBarrier:"), barrier)
}
func (c CaptureMTLEvent) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLEvent) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLEvent {
	rv := objc.SendIfResponds[CaptureMTLEvent](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLEvent) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLEvent) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLEvent) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLEvent) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLEvent) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLEvent) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLEvent) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLEvent) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLEvent) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLEvent) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLEvent) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

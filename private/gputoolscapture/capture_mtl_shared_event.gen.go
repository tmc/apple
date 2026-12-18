// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLSharedEvent] class.
var (
	_CaptureMTLSharedEventClass     CaptureMTLSharedEventClass
	_CaptureMTLSharedEventClassOnce sync.Once
)

func getCaptureMTLSharedEventClass() CaptureMTLSharedEventClass {
	_CaptureMTLSharedEventClassOnce.Do(func() {
		_CaptureMTLSharedEventClass = CaptureMTLSharedEventClass{class: objc.GetClass("CaptureMTLSharedEvent")}
	})
	return _CaptureMTLSharedEventClass
}

// GetCaptureMTLSharedEventClass returns the class object for CaptureMTLSharedEvent.
func GetCaptureMTLSharedEventClass() CaptureMTLSharedEventClass {
	return getCaptureMTLSharedEventClass()
}

type CaptureMTLSharedEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLSharedEventClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLSharedEventClass) Alloc() CaptureMTLSharedEvent {
	rv := objc.SendIfResponds[CaptureMTLSharedEvent](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLSharedEvent.IOSurfaceSharedEvent]
//   - [CaptureMTLSharedEvent.GetBaseObject]
//   - [CaptureMTLSharedEvent.Device]
//   - [CaptureMTLSharedEvent.Label]
//   - [CaptureMTLSharedEvent.SetLabel]
//   - [CaptureMTLSharedEvent.NewSharedEventHandle]
//   - [CaptureMTLSharedEvent.NotifyListenerAtValueBlock]
//   - [CaptureMTLSharedEvent.OriginalObject]
//   - [CaptureMTLSharedEvent.SignaledValue]
//   - [CaptureMTLSharedEvent.SetSignaledValue]
//   - [CaptureMTLSharedEvent.StreamReference]
//   - [CaptureMTLSharedEvent.Touch]
//   - [CaptureMTLSharedEvent.TraceContext]
//   - [CaptureMTLSharedEvent.TraceStream]
//   - [CaptureMTLSharedEvent.WaitUntilSignaledValueTimeoutMS]
//   - [CaptureMTLSharedEvent.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLSharedEvent.DebugDescription]
//   - [CaptureMTLSharedEvent.Description]
//   - [CaptureMTLSharedEvent.Hash]
//   - [CaptureMTLSharedEvent.Superclass]
type CaptureMTLSharedEvent struct {
	objectivec.Object
}

// CaptureMTLSharedEventFromID constructs a [CaptureMTLSharedEvent] from an objc.ID.
func CaptureMTLSharedEventFromID(id objc.ID) CaptureMTLSharedEvent {
	return CaptureMTLSharedEvent{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLSharedEvent implements ICaptureMTLSharedEvent.
var _ ICaptureMTLSharedEvent = CaptureMTLSharedEvent{}

// An interface definition for the [CaptureMTLSharedEvent] class.
//
// # Methods
//
//   - [ICaptureMTLSharedEvent.IOSurfaceSharedEvent]
//   - [ICaptureMTLSharedEvent.GetBaseObject]
//   - [ICaptureMTLSharedEvent.Device]
//   - [ICaptureMTLSharedEvent.Label]
//   - [ICaptureMTLSharedEvent.SetLabel]
//   - [ICaptureMTLSharedEvent.NewSharedEventHandle]
//   - [ICaptureMTLSharedEvent.NotifyListenerAtValueBlock]
//   - [ICaptureMTLSharedEvent.OriginalObject]
//   - [ICaptureMTLSharedEvent.SignaledValue]
//   - [ICaptureMTLSharedEvent.SetSignaledValue]
//   - [ICaptureMTLSharedEvent.StreamReference]
//   - [ICaptureMTLSharedEvent.Touch]
//   - [ICaptureMTLSharedEvent.TraceContext]
//   - [ICaptureMTLSharedEvent.TraceStream]
//   - [ICaptureMTLSharedEvent.WaitUntilSignaledValueTimeoutMS]
//   - [ICaptureMTLSharedEvent.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLSharedEvent.DebugDescription]
//   - [ICaptureMTLSharedEvent.Description]
//   - [ICaptureMTLSharedEvent.Hash]
//   - [ICaptureMTLSharedEvent.Superclass]
type ICaptureMTLSharedEvent interface {
	objectivec.IObject

	// Topic: Methods

	IOSurfaceSharedEvent() objectivec.IObject
	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	Label() string
	SetLabel(value string)
	NewSharedEventHandle() objectivec.IObject
	NotifyListenerAtValueBlock(listener objectivec.IObject, value uint64, block VoidHandler)
	OriginalObject() objectivec.IObject
	SignaledValue() uint64
	SetSignaledValue(value uint64)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	WaitUntilSignaledValueTimeoutMS(value uint64, ms uint64) bool
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLSharedEvent
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLSharedEvent) Init() CaptureMTLSharedEvent {
	rv := objc.SendIfResponds[CaptureMTLSharedEvent](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLSharedEvent) Autorelease() CaptureMTLSharedEvent {
	rv := objc.SendIfResponds[CaptureMTLSharedEvent](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLSharedEvent creates a new CaptureMTLSharedEvent instance.
func NewCaptureMTLSharedEvent() CaptureMTLSharedEvent {
	class := getCaptureMTLSharedEventClass()
	rv := objc.SendIfResponds[CaptureMTLSharedEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLSharedEventWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLSharedEvent {
	instance := getCaptureMTLSharedEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLSharedEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLSharedEventFromID(rv)
}

func (c CaptureMTLSharedEvent) IOSurfaceSharedEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("IOSurfaceSharedEvent"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLSharedEvent) NewSharedEventHandle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedEventHandle"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLSharedEvent) NotifyListenerAtValueBlock(listener objectivec.IObject, value uint64, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("notifyListener:atValue:block:"), listener, value, _block2)
}
func (c CaptureMTLSharedEvent) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLSharedEvent) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLSharedEvent) WaitUntilSignaledValueTimeoutMS(value uint64, ms uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("waitUntilSignaledValue:timeoutMS:"), value, ms)
	return rv
}
func (c CaptureMTLSharedEvent) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLSharedEvent {
	rv := objc.SendIfResponds[CaptureMTLSharedEvent](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLSharedEvent) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLSharedEvent) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLSharedEvent) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLSharedEvent) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLSharedEvent) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLSharedEvent) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLSharedEvent) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLSharedEvent) SignaledValue() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("signaledValue"))
	return rv
}
func (c CaptureMTLSharedEvent) SetSignaledValue(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSignaledValue:"), value)
}
func (c CaptureMTLSharedEvent) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLSharedEvent) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLSharedEvent) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLSharedEvent) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// NotifyListenerAtValueBlockSync is a synchronous wrapper around [CaptureMTLSharedEvent.NotifyListenerAtValueBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLSharedEvent) NotifyListenerAtValueBlockSync(ctx context.Context, listener objectivec.IObject, value uint64) error {
	done := objcresult.New(func(*struct{}) {})
	c.NotifyListenerAtValueBlock(listener, value, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

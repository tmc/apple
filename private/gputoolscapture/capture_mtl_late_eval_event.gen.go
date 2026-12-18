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

// The class instance for the [CaptureMTLLateEvalEvent] class.
var (
	_CaptureMTLLateEvalEventClass     CaptureMTLLateEvalEventClass
	_CaptureMTLLateEvalEventClassOnce sync.Once
)

func getCaptureMTLLateEvalEventClass() CaptureMTLLateEvalEventClass {
	_CaptureMTLLateEvalEventClassOnce.Do(func() {
		_CaptureMTLLateEvalEventClass = CaptureMTLLateEvalEventClass{class: objc.GetClass("CaptureMTLLateEvalEvent")}
	})
	return _CaptureMTLLateEvalEventClass
}

// GetCaptureMTLLateEvalEventClass returns the class object for CaptureMTLLateEvalEvent.
func GetCaptureMTLLateEvalEventClass() CaptureMTLLateEvalEventClass {
	return getCaptureMTLLateEvalEventClass()
}

type CaptureMTLLateEvalEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLLateEvalEventClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLLateEvalEventClass) Alloc() CaptureMTLLateEvalEvent {
	rv := objc.SendIfResponds[CaptureMTLLateEvalEvent](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLLateEvalEvent.IOSurfaceSharedEvent]
//   - [CaptureMTLLateEvalEvent.GetBaseObject]
//   - [CaptureMTLLateEvalEvent.Device]
//   - [CaptureMTLLateEvalEvent.Label]
//   - [CaptureMTLLateEvalEvent.SetLabel]
//   - [CaptureMTLLateEvalEvent.NewSharedEventHandle]
//   - [CaptureMTLLateEvalEvent.NotifyListenerAtValueBlock]
//   - [CaptureMTLLateEvalEvent.OriginalObject]
//   - [CaptureMTLLateEvalEvent.SignaledValue]
//   - [CaptureMTLLateEvalEvent.SetSignaledValue]
//   - [CaptureMTLLateEvalEvent.StreamReference]
//   - [CaptureMTLLateEvalEvent.Touch]
//   - [CaptureMTLLateEvalEvent.TraceContext]
//   - [CaptureMTLLateEvalEvent.TraceStream]
//   - [CaptureMTLLateEvalEvent.WaitUntilSignaledValueTimeoutMS]
//   - [CaptureMTLLateEvalEvent.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLLateEvalEvent.DebugDescription]
//   - [CaptureMTLLateEvalEvent.Description]
//   - [CaptureMTLLateEvalEvent.Hash]
//   - [CaptureMTLLateEvalEvent.Superclass]
type CaptureMTLLateEvalEvent struct {
	objectivec.Object
}

// CaptureMTLLateEvalEventFromID constructs a [CaptureMTLLateEvalEvent] from an objc.ID.
func CaptureMTLLateEvalEventFromID(id objc.ID) CaptureMTLLateEvalEvent {
	return CaptureMTLLateEvalEvent{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLLateEvalEvent implements ICaptureMTLLateEvalEvent.
var _ ICaptureMTLLateEvalEvent = CaptureMTLLateEvalEvent{}

// An interface definition for the [CaptureMTLLateEvalEvent] class.
//
// # Methods
//
//   - [ICaptureMTLLateEvalEvent.IOSurfaceSharedEvent]
//   - [ICaptureMTLLateEvalEvent.GetBaseObject]
//   - [ICaptureMTLLateEvalEvent.Device]
//   - [ICaptureMTLLateEvalEvent.Label]
//   - [ICaptureMTLLateEvalEvent.SetLabel]
//   - [ICaptureMTLLateEvalEvent.NewSharedEventHandle]
//   - [ICaptureMTLLateEvalEvent.NotifyListenerAtValueBlock]
//   - [ICaptureMTLLateEvalEvent.OriginalObject]
//   - [ICaptureMTLLateEvalEvent.SignaledValue]
//   - [ICaptureMTLLateEvalEvent.SetSignaledValue]
//   - [ICaptureMTLLateEvalEvent.StreamReference]
//   - [ICaptureMTLLateEvalEvent.Touch]
//   - [ICaptureMTLLateEvalEvent.TraceContext]
//   - [ICaptureMTLLateEvalEvent.TraceStream]
//   - [ICaptureMTLLateEvalEvent.WaitUntilSignaledValueTimeoutMS]
//   - [ICaptureMTLLateEvalEvent.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLLateEvalEvent.DebugDescription]
//   - [ICaptureMTLLateEvalEvent.Description]
//   - [ICaptureMTLLateEvalEvent.Hash]
//   - [ICaptureMTLLateEvalEvent.Superclass]
type ICaptureMTLLateEvalEvent interface {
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
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLLateEvalEvent
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLLateEvalEvent) Init() CaptureMTLLateEvalEvent {
	rv := objc.SendIfResponds[CaptureMTLLateEvalEvent](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLLateEvalEvent) Autorelease() CaptureMTLLateEvalEvent {
	rv := objc.SendIfResponds[CaptureMTLLateEvalEvent](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLLateEvalEvent creates a new CaptureMTLLateEvalEvent instance.
func NewCaptureMTLLateEvalEvent() CaptureMTLLateEvalEvent {
	class := getCaptureMTLLateEvalEventClass()
	rv := objc.SendIfResponds[CaptureMTLLateEvalEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLLateEvalEventWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLLateEvalEvent {
	instance := getCaptureMTLLateEvalEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLLateEvalEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLLateEvalEventFromID(rv)
}

func (c CaptureMTLLateEvalEvent) IOSurfaceSharedEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("IOSurfaceSharedEvent"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLateEvalEvent) NewSharedEventHandle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedEventHandle"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLateEvalEvent) NotifyListenerAtValueBlock(listener objectivec.IObject, value uint64, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("notifyListener:atValue:block:"), listener, value, _block2)
}
func (c CaptureMTLLateEvalEvent) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLateEvalEvent) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLLateEvalEvent) WaitUntilSignaledValueTimeoutMS(value uint64, ms uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("waitUntilSignaledValue:timeoutMS:"), value, ms)
	return rv
}
func (c CaptureMTLLateEvalEvent) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLLateEvalEvent {
	rv := objc.SendIfResponds[CaptureMTLLateEvalEvent](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLLateEvalEvent) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLLateEvalEvent) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLateEvalEvent) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLateEvalEvent) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLLateEvalEvent) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLLateEvalEvent) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLateEvalEvent) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLLateEvalEvent) SignaledValue() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("signaledValue"))
	return rv
}
func (c CaptureMTLLateEvalEvent) SetSignaledValue(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSignaledValue:"), value)
}
func (c CaptureMTLLateEvalEvent) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLLateEvalEvent) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLLateEvalEvent) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLLateEvalEvent) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// NotifyListenerAtValueBlockSync is a synchronous wrapper around [CaptureMTLLateEvalEvent.NotifyListenerAtValueBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLLateEvalEvent) NotifyListenerAtValueBlockSync(ctx context.Context, listener objectivec.IObject, value uint64) error {
	done := objcresult.New(func(*struct{}) {})
	c.NotifyListenerAtValueBlock(listener, value, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

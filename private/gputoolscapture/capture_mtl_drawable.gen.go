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

// The class instance for the [CaptureMTLDrawable] class.
var (
	_CaptureMTLDrawableClass     CaptureMTLDrawableClass
	_CaptureMTLDrawableClassOnce sync.Once
)

func getCaptureMTLDrawableClass() CaptureMTLDrawableClass {
	_CaptureMTLDrawableClassOnce.Do(func() {
		_CaptureMTLDrawableClass = CaptureMTLDrawableClass{class: objc.GetClass("CaptureMTLDrawable")}
	})
	return _CaptureMTLDrawableClass
}

// GetCaptureMTLDrawableClass returns the class object for CaptureMTLDrawable.
func GetCaptureMTLDrawableClass() CaptureMTLDrawableClass {
	return getCaptureMTLDrawableClass()
}

type CaptureMTLDrawableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLDrawableClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLDrawableClass) Alloc() CaptureMTLDrawable {
	rv := objc.SendIfResponds[CaptureMTLDrawable](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLDrawable.AddPresentScheduledHandler]
//   - [CaptureMTLDrawable.AddPresentedHandler]
//   - [CaptureMTLDrawable.GetBaseObject]
//   - [CaptureMTLDrawable.DeviceRef]
//   - [CaptureMTLDrawable.DrawableID]
//   - [CaptureMTLDrawable.Layer]
//   - [CaptureMTLDrawable.Present]
//   - [CaptureMTLDrawable.PresentAfterMinimumDuration]
//   - [CaptureMTLDrawable.PresentAtTime]
//   - [CaptureMTLDrawable.PresentedTime]
//   - [CaptureMTLDrawable.StreamReference]
//   - [CaptureMTLDrawable.Texture]
//   - [CaptureMTLDrawable.Touch]
//   - [CaptureMTLDrawable.TraceContext]
//   - [CaptureMTLDrawable.TraceStream]
//   - [CaptureMTLDrawable.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLDrawable.DebugDescription]
//   - [CaptureMTLDrawable.Description]
//   - [CaptureMTLDrawable.Hash]
//   - [CaptureMTLDrawable.Superclass]
type CaptureMTLDrawable struct {
	objectivec.Object
}

// CaptureMTLDrawableFromID constructs a [CaptureMTLDrawable] from an objc.ID.
func CaptureMTLDrawableFromID(id objc.ID) CaptureMTLDrawable {
	return CaptureMTLDrawable{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLDrawable implements ICaptureMTLDrawable.
var _ ICaptureMTLDrawable = CaptureMTLDrawable{}

// An interface definition for the [CaptureMTLDrawable] class.
//
// # Methods
//
//   - [ICaptureMTLDrawable.AddPresentScheduledHandler]
//   - [ICaptureMTLDrawable.AddPresentedHandler]
//   - [ICaptureMTLDrawable.GetBaseObject]
//   - [ICaptureMTLDrawable.DeviceRef]
//   - [ICaptureMTLDrawable.DrawableID]
//   - [ICaptureMTLDrawable.Layer]
//   - [ICaptureMTLDrawable.Present]
//   - [ICaptureMTLDrawable.PresentAfterMinimumDuration]
//   - [ICaptureMTLDrawable.PresentAtTime]
//   - [ICaptureMTLDrawable.PresentedTime]
//   - [ICaptureMTLDrawable.StreamReference]
//   - [ICaptureMTLDrawable.Texture]
//   - [ICaptureMTLDrawable.Touch]
//   - [ICaptureMTLDrawable.TraceContext]
//   - [ICaptureMTLDrawable.TraceStream]
//   - [ICaptureMTLDrawable.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLDrawable.DebugDescription]
//   - [ICaptureMTLDrawable.Description]
//   - [ICaptureMTLDrawable.Hash]
//   - [ICaptureMTLDrawable.Superclass]
type ICaptureMTLDrawable interface {
	objectivec.IObject

	// Topic: Methods

	AddPresentScheduledHandler(handler VoidHandler)
	AddPresentedHandler(handler VoidHandler)
	GetBaseObject() unsafe.Pointer
	DeviceRef() uint64
	DrawableID() uint64
	Layer() objectivec.IObject
	Present()
	PresentAfterMinimumDuration(duration float64)
	PresentAtTime(time float64)
	PresentedTime() float64
	StreamReference() uint64
	Texture() objectivec.IObject
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLDrawable
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLDrawable) Init() CaptureMTLDrawable {
	rv := objc.SendIfResponds[CaptureMTLDrawable](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLDrawable) Autorelease() CaptureMTLDrawable {
	rv := objc.SendIfResponds[CaptureMTLDrawable](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLDrawable creates a new CaptureMTLDrawable instance.
func NewCaptureMTLDrawable() CaptureMTLDrawable {
	class := getCaptureMTLDrawableClass()
	rv := objc.SendIfResponds[CaptureMTLDrawable](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLDrawableWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLDrawable {
	instance := getCaptureMTLDrawableClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDrawable{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLDrawableFromID(rv)
}

func (c CaptureMTLDrawable) AddPresentScheduledHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addPresentScheduledHandler:"), _block0)
}
func (c CaptureMTLDrawable) AddPresentedHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addPresentedHandler:"), _block0)
}
func (c CaptureMTLDrawable) DeviceRef() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("deviceRef"))
	return rv
}
func (c CaptureMTLDrawable) Layer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("layer"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDrawable) Present() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("present"))
}
func (c CaptureMTLDrawable) PresentAfterMinimumDuration(duration float64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("presentAfterMinimumDuration:"), duration)
}
func (c CaptureMTLDrawable) PresentAtTime(time float64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("presentAtTime:"), time)
}
func (c CaptureMTLDrawable) Texture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("texture"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDrawable) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLDrawable) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLDrawable {
	rv := objc.SendIfResponds[CaptureMTLDrawable](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLDrawable) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLDrawable) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDrawable) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDrawable) DrawableID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("drawableID"))
	return rv
}
func (c CaptureMTLDrawable) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLDrawable) PresentedTime() float64 {
	rv := objc.SendIfResponds[float64](c.ID, objc.Sel("presentedTime"))
	return rv
}
func (c CaptureMTLDrawable) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLDrawable) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLDrawable) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLDrawable) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// AddPresentScheduledHandlerSync is a synchronous wrapper around [CaptureMTLDrawable.AddPresentScheduledHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDrawable) AddPresentScheduledHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	c.AddPresentScheduledHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// AddPresentedHandlerSync is a synchronous wrapper around [CaptureMTLDrawable.AddPresentedHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDrawable) AddPresentedHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	c.AddPresentedHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

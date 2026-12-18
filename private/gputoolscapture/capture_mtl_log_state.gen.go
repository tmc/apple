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

// The class instance for the [CaptureMTLLogState] class.
var (
	_CaptureMTLLogStateClass     CaptureMTLLogStateClass
	_CaptureMTLLogStateClassOnce sync.Once
)

func getCaptureMTLLogStateClass() CaptureMTLLogStateClass {
	_CaptureMTLLogStateClassOnce.Do(func() {
		_CaptureMTLLogStateClass = CaptureMTLLogStateClass{class: objc.GetClass("CaptureMTLLogState")}
	})
	return _CaptureMTLLogStateClass
}

// GetCaptureMTLLogStateClass returns the class object for CaptureMTLLogState.
func GetCaptureMTLLogStateClass() CaptureMTLLogStateClass {
	return getCaptureMTLLogStateClass()
}

type CaptureMTLLogStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLLogStateClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLLogStateClass) Alloc() CaptureMTLLogState {
	rv := objc.SendIfResponds[CaptureMTLLogState](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLLogState.AddLogHandler]
//   - [CaptureMTLLogState.GetBaseObject]
//   - [CaptureMTLLogState.OriginalObject]
//   - [CaptureMTLLogState.StreamReference]
//   - [CaptureMTLLogState.Touch]
//   - [CaptureMTLLogState.TraceContext]
//   - [CaptureMTLLogState.TraceStream]
//   - [CaptureMTLLogState.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLLogState.DebugDescription]
//   - [CaptureMTLLogState.Description]
//   - [CaptureMTLLogState.Hash]
//   - [CaptureMTLLogState.Superclass]
type CaptureMTLLogState struct {
	objectivec.Object
}

// CaptureMTLLogStateFromID constructs a [CaptureMTLLogState] from an objc.ID.
func CaptureMTLLogStateFromID(id objc.ID) CaptureMTLLogState {
	return CaptureMTLLogState{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLLogState implements ICaptureMTLLogState.
var _ ICaptureMTLLogState = CaptureMTLLogState{}

// An interface definition for the [CaptureMTLLogState] class.
//
// # Methods
//
//   - [ICaptureMTLLogState.AddLogHandler]
//   - [ICaptureMTLLogState.GetBaseObject]
//   - [ICaptureMTLLogState.OriginalObject]
//   - [ICaptureMTLLogState.StreamReference]
//   - [ICaptureMTLLogState.Touch]
//   - [ICaptureMTLLogState.TraceContext]
//   - [ICaptureMTLLogState.TraceStream]
//   - [ICaptureMTLLogState.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLLogState.DebugDescription]
//   - [ICaptureMTLLogState.Description]
//   - [ICaptureMTLLogState.Hash]
//   - [ICaptureMTLLogState.Superclass]
type ICaptureMTLLogState interface {
	objectivec.IObject

	// Topic: Methods

	AddLogHandler(handler VoidHandler)
	GetBaseObject() unsafe.Pointer
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLLogState
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLLogState) Init() CaptureMTLLogState {
	rv := objc.SendIfResponds[CaptureMTLLogState](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLLogState) Autorelease() CaptureMTLLogState {
	rv := objc.SendIfResponds[CaptureMTLLogState](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLLogState creates a new CaptureMTLLogState instance.
func NewCaptureMTLLogState() CaptureMTLLogState {
	class := getCaptureMTLLogStateClass()
	rv := objc.SendIfResponds[CaptureMTLLogState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLLogStateWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLLogState {
	instance := getCaptureMTLLogStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLLogState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return CaptureMTLLogStateFromID(rv)
}

func (c CaptureMTLLogState) AddLogHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addLogHandler:"), _block0)
}
func (c CaptureMTLLogState) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLLogState) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLLogState) InitWithBaseObjectCaptureContext(object objectivec.IObject, context GTTraceContextRef) CaptureMTLLogState {
	rv := objc.SendIfResponds[CaptureMTLLogState](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, context)
	return rv
}

func (c CaptureMTLLogState) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLLogState) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLogState) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLLogState) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLLogState) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLLogState) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLLogState) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLLogState) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// AddLogHandlerSync is a synchronous wrapper around [CaptureMTLLogState.AddLogHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLLogState) AddLogHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	c.AddLogHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

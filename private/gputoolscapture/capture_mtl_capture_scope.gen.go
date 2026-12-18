// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLCaptureScope] class.
var (
	_CaptureMTLCaptureScopeClass     CaptureMTLCaptureScopeClass
	_CaptureMTLCaptureScopeClassOnce sync.Once
)

func getCaptureMTLCaptureScopeClass() CaptureMTLCaptureScopeClass {
	_CaptureMTLCaptureScopeClassOnce.Do(func() {
		_CaptureMTLCaptureScopeClass = CaptureMTLCaptureScopeClass{class: objc.GetClass("CaptureMTLCaptureScope")}
	})
	return _CaptureMTLCaptureScopeClass
}

// GetCaptureMTLCaptureScopeClass returns the class object for CaptureMTLCaptureScope.
func GetCaptureMTLCaptureScopeClass() CaptureMTLCaptureScopeClass {
	return getCaptureMTLCaptureScopeClass()
}

type CaptureMTLCaptureScopeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLCaptureScopeClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLCaptureScopeClass) Alloc() CaptureMTLCaptureScope {
	rv := objc.SendIfResponds[CaptureMTLCaptureScope](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLCaptureScope.StreamReference]
//   - [CaptureMTLCaptureScope.TraceContext]
//   - [CaptureMTLCaptureScope.TraceStream]
//   - [CaptureMTLCaptureScope.InitWithDeviceCommandQueueCaptureContext]
type CaptureMTLCaptureScope struct {
	metal.MTLCaptureScopeObject
}

// CaptureMTLCaptureScopeFromID constructs a [CaptureMTLCaptureScope] from an objc.ID.
func CaptureMTLCaptureScopeFromID(id objc.ID) CaptureMTLCaptureScope {
	return CaptureMTLCaptureScope{MTLCaptureScopeObject: metal.MTLCaptureScopeObjectFromID(id)}
}

// Ensure CaptureMTLCaptureScope implements ICaptureMTLCaptureScope.
var _ ICaptureMTLCaptureScope = CaptureMTLCaptureScope{}

// An interface definition for the [CaptureMTLCaptureScope] class.
//
// # Methods
//
//   - [ICaptureMTLCaptureScope.StreamReference]
//   - [ICaptureMTLCaptureScope.TraceContext]
//   - [ICaptureMTLCaptureScope.TraceStream]
//   - [ICaptureMTLCaptureScope.InitWithDeviceCommandQueueCaptureContext]
type ICaptureMTLCaptureScope interface {
	objectivec.IObject

	// Topic: Methods

	StreamReference() uint64
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithDeviceCommandQueueCaptureContext(device objectivec.IObject, queue objectivec.IObject, context GTTraceContextRef) CaptureMTLCaptureScope
}

// Init initializes the instance.
func (c CaptureMTLCaptureScope) Init() CaptureMTLCaptureScope {
	rv := objc.SendIfResponds[CaptureMTLCaptureScope](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLCaptureScope) Autorelease() CaptureMTLCaptureScope {
	rv := objc.SendIfResponds[CaptureMTLCaptureScope](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLCaptureScope creates a new CaptureMTLCaptureScope instance.
func NewCaptureMTLCaptureScope() CaptureMTLCaptureScope {
	class := getCaptureMTLCaptureScopeClass()
	rv := objc.SendIfResponds[CaptureMTLCaptureScope](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLCaptureScopeWithDeviceCommandQueueCaptureContext(device objectivec.IObject, queue objectivec.IObject, context GTTraceContextRef) CaptureMTLCaptureScope {
	instance := getCaptureMTLCaptureScopeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:commandQueue:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLCaptureScope{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:commandQueue:captureContext:"), device, queue, context)
	return CaptureMTLCaptureScopeFromID(rv)
}

func (c CaptureMTLCaptureScope) InitWithDeviceCommandQueueCaptureContext(device objectivec.IObject, queue objectivec.IObject, context GTTraceContextRef) CaptureMTLCaptureScope {
	rv := objc.SendIfResponds[CaptureMTLCaptureScope](c.ID, objc.Sel("initWithDevice:commandQueue:captureContext:"), device, queue, context)
	return rv
}

func (c CaptureMTLCaptureScope) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLCaptureScope) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLCaptureScope) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

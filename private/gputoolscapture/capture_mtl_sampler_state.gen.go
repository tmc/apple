// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLSamplerState] class.
var (
	_CaptureMTLSamplerStateClass     CaptureMTLSamplerStateClass
	_CaptureMTLSamplerStateClassOnce sync.Once
)

func getCaptureMTLSamplerStateClass() CaptureMTLSamplerStateClass {
	_CaptureMTLSamplerStateClassOnce.Do(func() {
		_CaptureMTLSamplerStateClass = CaptureMTLSamplerStateClass{class: objc.GetClass("CaptureMTLSamplerState")}
	})
	return _CaptureMTLSamplerStateClass
}

// GetCaptureMTLSamplerStateClass returns the class object for CaptureMTLSamplerState.
func GetCaptureMTLSamplerStateClass() CaptureMTLSamplerStateClass {
	return getCaptureMTLSamplerStateClass()
}

type CaptureMTLSamplerStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLSamplerStateClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLSamplerStateClass) Alloc() CaptureMTLSamplerState {
	rv := objc.SendIfResponds[CaptureMTLSamplerState](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLSamplerState._quicklookData]
//   - [CaptureMTLSamplerState.GetBaseObject]
//   - [CaptureMTLSamplerState.Device]
//   - [CaptureMTLSamplerState.GpuAddress]
//   - [CaptureMTLSamplerState.GpuHandle]
//   - [CaptureMTLSamplerState.GpuResourceID]
//   - [CaptureMTLSamplerState.Label]
//   - [CaptureMTLSamplerState.OriginalObject]
//   - [CaptureMTLSamplerState.PixelFormat]
//   - [CaptureMTLSamplerState.ResourceIndex]
//   - [CaptureMTLSamplerState.StreamReference]
//   - [CaptureMTLSamplerState.Touch]
//   - [CaptureMTLSamplerState.TraceContext]
//   - [CaptureMTLSamplerState.TraceStream]
//   - [CaptureMTLSamplerState.UniqueIdentifier]
//   - [CaptureMTLSamplerState.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLSamplerState.DebugDescription]
//   - [CaptureMTLSamplerState.Description]
//   - [CaptureMTLSamplerState.Hash]
//   - [CaptureMTLSamplerState.Superclass]
type CaptureMTLSamplerState struct {
	objectivec.Object
}

// CaptureMTLSamplerStateFromID constructs a [CaptureMTLSamplerState] from an objc.ID.
func CaptureMTLSamplerStateFromID(id objc.ID) CaptureMTLSamplerState {
	return CaptureMTLSamplerState{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLSamplerState implements ICaptureMTLSamplerState.
var _ ICaptureMTLSamplerState = CaptureMTLSamplerState{}

// An interface definition for the [CaptureMTLSamplerState] class.
//
// # Methods
//
//   - [ICaptureMTLSamplerState._quicklookData]
//   - [ICaptureMTLSamplerState.GetBaseObject]
//   - [ICaptureMTLSamplerState.Device]
//   - [ICaptureMTLSamplerState.GpuAddress]
//   - [ICaptureMTLSamplerState.GpuHandle]
//   - [ICaptureMTLSamplerState.GpuResourceID]
//   - [ICaptureMTLSamplerState.Label]
//   - [ICaptureMTLSamplerState.OriginalObject]
//   - [ICaptureMTLSamplerState.PixelFormat]
//   - [ICaptureMTLSamplerState.ResourceIndex]
//   - [ICaptureMTLSamplerState.StreamReference]
//   - [ICaptureMTLSamplerState.Touch]
//   - [ICaptureMTLSamplerState.TraceContext]
//   - [ICaptureMTLSamplerState.TraceStream]
//   - [ICaptureMTLSamplerState.UniqueIdentifier]
//   - [ICaptureMTLSamplerState.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLSamplerState.DebugDescription]
//   - [ICaptureMTLSamplerState.Description]
//   - [ICaptureMTLSamplerState.Hash]
//   - [ICaptureMTLSamplerState.Superclass]
type ICaptureMTLSamplerState interface {
	objectivec.IObject

	// Topic: Methods

	_quicklookData() objectivec.IObject
	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	GpuAddress() uint64
	GpuHandle() uint64
	GpuResourceID() metal.MTLResourceID
	Label() string
	OriginalObject() objectivec.IObject
	PixelFormat() uint64
	ResourceIndex() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UniqueIdentifier() uint64
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLSamplerState
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLSamplerState) Init() CaptureMTLSamplerState {
	rv := objc.SendIfResponds[CaptureMTLSamplerState](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLSamplerState) Autorelease() CaptureMTLSamplerState {
	rv := objc.SendIfResponds[CaptureMTLSamplerState](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLSamplerState creates a new CaptureMTLSamplerState instance.
func NewCaptureMTLSamplerState() CaptureMTLSamplerState {
	class := getCaptureMTLSamplerStateClass()
	rv := objc.SendIfResponds[CaptureMTLSamplerState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLSamplerStateWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLSamplerState {
	instance := getCaptureMTLSamplerStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLSamplerState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLSamplerStateFromID(rv)
}

func (c CaptureMTLSamplerState) _quicklookData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("_quicklookData"))
	return objectivec.Object{ID: rv}
}

// QuicklookData is an exported wrapper for the private method _quicklookData.
func (c CaptureMTLSamplerState) QuicklookData() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_quicklookData")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_quicklookData"}
		return nil, err
	}
	return c._quicklookData(), nil
}

// CanQuicklookData reports whether the receiver responds to the private selector _quicklookData.
func (c CaptureMTLSamplerState) CanQuicklookData() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_quicklookData"))
}
func (c CaptureMTLSamplerState) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLSamplerState) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLSamplerState) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLSamplerState {
	rv := objc.SendIfResponds[CaptureMTLSamplerState](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLSamplerState) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLSamplerState) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLSamplerState) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLSamplerState) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLSamplerState) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuAddress"))
	return rv
}
func (c CaptureMTLSamplerState) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("gpuHandle"))
	return rv
}
func (c CaptureMTLSamplerState) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLSamplerState) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLSamplerState) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLSamplerState) PixelFormat() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("pixelFormat"))
	return rv
}
func (c CaptureMTLSamplerState) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLSamplerState) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLSamplerState) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLSamplerState) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLSamplerState) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLSamplerState) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}

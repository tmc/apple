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

// The class instance for the [CaptureMTLDepthStencilState] class.
var (
	_CaptureMTLDepthStencilStateClass     CaptureMTLDepthStencilStateClass
	_CaptureMTLDepthStencilStateClassOnce sync.Once
)

func getCaptureMTLDepthStencilStateClass() CaptureMTLDepthStencilStateClass {
	_CaptureMTLDepthStencilStateClassOnce.Do(func() {
		_CaptureMTLDepthStencilStateClass = CaptureMTLDepthStencilStateClass{class: objc.GetClass("CaptureMTLDepthStencilState")}
	})
	return _CaptureMTLDepthStencilStateClass
}

// GetCaptureMTLDepthStencilStateClass returns the class object for CaptureMTLDepthStencilState.
func GetCaptureMTLDepthStencilStateClass() CaptureMTLDepthStencilStateClass {
	return getCaptureMTLDepthStencilStateClass()
}

type CaptureMTLDepthStencilStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLDepthStencilStateClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLDepthStencilStateClass) Alloc() CaptureMTLDepthStencilState {
	rv := objc.SendIfResponds[CaptureMTLDepthStencilState](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLDepthStencilState.GetBaseObject]
//   - [CaptureMTLDepthStencilState.Device]
//   - [CaptureMTLDepthStencilState.GpuResourceID]
//   - [CaptureMTLDepthStencilState.Label]
//   - [CaptureMTLDepthStencilState.OriginalObject]
//   - [CaptureMTLDepthStencilState.ReadsDepth]
//   - [CaptureMTLDepthStencilState.ReadsStencil]
//   - [CaptureMTLDepthStencilState.ResourceIndex]
//   - [CaptureMTLDepthStencilState.StreamReference]
//   - [CaptureMTLDepthStencilState.Touch]
//   - [CaptureMTLDepthStencilState.TraceContext]
//   - [CaptureMTLDepthStencilState.TraceStream]
//   - [CaptureMTLDepthStencilState.UniqueIdentifier]
//   - [CaptureMTLDepthStencilState.WritesDepth]
//   - [CaptureMTLDepthStencilState.WritesStencil]
//   - [CaptureMTLDepthStencilState.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLDepthStencilState.DebugDescription]
//   - [CaptureMTLDepthStencilState.Description]
//   - [CaptureMTLDepthStencilState.Hash]
//   - [CaptureMTLDepthStencilState.Superclass]
type CaptureMTLDepthStencilState struct {
	objectivec.Object
}

// CaptureMTLDepthStencilStateFromID constructs a [CaptureMTLDepthStencilState] from an objc.ID.
func CaptureMTLDepthStencilStateFromID(id objc.ID) CaptureMTLDepthStencilState {
	return CaptureMTLDepthStencilState{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLDepthStencilState implements ICaptureMTLDepthStencilState.
var _ ICaptureMTLDepthStencilState = CaptureMTLDepthStencilState{}

// An interface definition for the [CaptureMTLDepthStencilState] class.
//
// # Methods
//
//   - [ICaptureMTLDepthStencilState.GetBaseObject]
//   - [ICaptureMTLDepthStencilState.Device]
//   - [ICaptureMTLDepthStencilState.GpuResourceID]
//   - [ICaptureMTLDepthStencilState.Label]
//   - [ICaptureMTLDepthStencilState.OriginalObject]
//   - [ICaptureMTLDepthStencilState.ReadsDepth]
//   - [ICaptureMTLDepthStencilState.ReadsStencil]
//   - [ICaptureMTLDepthStencilState.ResourceIndex]
//   - [ICaptureMTLDepthStencilState.StreamReference]
//   - [ICaptureMTLDepthStencilState.Touch]
//   - [ICaptureMTLDepthStencilState.TraceContext]
//   - [ICaptureMTLDepthStencilState.TraceStream]
//   - [ICaptureMTLDepthStencilState.UniqueIdentifier]
//   - [ICaptureMTLDepthStencilState.WritesDepth]
//   - [ICaptureMTLDepthStencilState.WritesStencil]
//   - [ICaptureMTLDepthStencilState.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLDepthStencilState.DebugDescription]
//   - [ICaptureMTLDepthStencilState.Description]
//   - [ICaptureMTLDepthStencilState.Hash]
//   - [ICaptureMTLDepthStencilState.Superclass]
type ICaptureMTLDepthStencilState interface {
	objectivec.IObject

	// Topic: Methods

	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	GpuResourceID() metal.MTLResourceID
	Label() string
	OriginalObject() objectivec.IObject
	ReadsDepth() bool
	ReadsStencil() bool
	ResourceIndex() uint64
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UniqueIdentifier() uint64
	WritesDepth() bool
	WritesStencil() bool
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLDepthStencilState
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLDepthStencilState) Init() CaptureMTLDepthStencilState {
	rv := objc.SendIfResponds[CaptureMTLDepthStencilState](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLDepthStencilState) Autorelease() CaptureMTLDepthStencilState {
	rv := objc.SendIfResponds[CaptureMTLDepthStencilState](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLDepthStencilState creates a new CaptureMTLDepthStencilState instance.
func NewCaptureMTLDepthStencilState() CaptureMTLDepthStencilState {
	class := getCaptureMTLDepthStencilStateClass()
	rv := objc.SendIfResponds[CaptureMTLDepthStencilState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLDepthStencilStateWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLDepthStencilState {
	instance := getCaptureMTLDepthStencilStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDepthStencilState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLDepthStencilStateFromID(rv)
}

func (c CaptureMTLDepthStencilState) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDepthStencilState) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLDepthStencilState) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLDepthStencilState {
	rv := objc.SendIfResponds[CaptureMTLDepthStencilState](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLDepthStencilState) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLDepthStencilState) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDepthStencilState) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDepthStencilState) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLDepthStencilState) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](c.ID, objc.Sel("gpuResourceID"))
	return metal.MTLResourceID(rv)
}
func (c CaptureMTLDepthStencilState) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLDepthStencilState) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDepthStencilState) ReadsDepth() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("readsDepth"))
	return rv
}
func (c CaptureMTLDepthStencilState) ReadsStencil() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("readsStencil"))
	return rv
}
func (c CaptureMTLDepthStencilState) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourceIndex"))
	return rv
}
func (c CaptureMTLDepthStencilState) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLDepthStencilState) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLDepthStencilState) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLDepthStencilState) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTLDepthStencilState) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
func (c CaptureMTLDepthStencilState) WritesDepth() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("writesDepth"))
	return rv
}
func (c CaptureMTLDepthStencilState) WritesStencil() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("writesStencil"))
	return rv
}

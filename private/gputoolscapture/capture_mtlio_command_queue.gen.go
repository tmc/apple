// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLIOCommandQueue] class.
var (
	_CaptureMTLIOCommandQueueClass     CaptureMTLIOCommandQueueClass
	_CaptureMTLIOCommandQueueClassOnce sync.Once
)

func getCaptureMTLIOCommandQueueClass() CaptureMTLIOCommandQueueClass {
	_CaptureMTLIOCommandQueueClassOnce.Do(func() {
		_CaptureMTLIOCommandQueueClass = CaptureMTLIOCommandQueueClass{class: objc.GetClass("CaptureMTLIOCommandQueue")}
	})
	return _CaptureMTLIOCommandQueueClass
}

// GetCaptureMTLIOCommandQueueClass returns the class object for CaptureMTLIOCommandQueue.
func GetCaptureMTLIOCommandQueueClass() CaptureMTLIOCommandQueueClass {
	return getCaptureMTLIOCommandQueueClass()
}

type CaptureMTLIOCommandQueueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLIOCommandQueueClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLIOCommandQueueClass) Alloc() CaptureMTLIOCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLIOCommandQueue](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLIOCommandQueue.Barrier]
//   - [CaptureMTLIOCommandQueue.GetBaseObject]
//   - [CaptureMTLIOCommandQueue.CommandBuffer]
//   - [CaptureMTLIOCommandQueue.CommandBufferWithUnretainedReferences]
//   - [CaptureMTLIOCommandQueue.Device]
//   - [CaptureMTLIOCommandQueue.EnqueueBarrier]
//   - [CaptureMTLIOCommandQueue.GlobalTraceObjectID]
//   - [CaptureMTLIOCommandQueue.Label]
//   - [CaptureMTLIOCommandQueue.SetLabel]
//   - [CaptureMTLIOCommandQueue.OriginalObject]
//   - [CaptureMTLIOCommandQueue.StreamReference]
//   - [CaptureMTLIOCommandQueue.Touch]
//   - [CaptureMTLIOCommandQueue.TraceContext]
//   - [CaptureMTLIOCommandQueue.TraceStream]
//   - [CaptureMTLIOCommandQueue.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLIOCommandQueue.DebugDescription]
//   - [CaptureMTLIOCommandQueue.Description]
//   - [CaptureMTLIOCommandQueue.Hash]
//   - [CaptureMTLIOCommandQueue.Superclass]
type CaptureMTLIOCommandQueue struct {
	objectivec.Object
}

// CaptureMTLIOCommandQueueFromID constructs a [CaptureMTLIOCommandQueue] from an objc.ID.
func CaptureMTLIOCommandQueueFromID(id objc.ID) CaptureMTLIOCommandQueue {
	return CaptureMTLIOCommandQueue{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLIOCommandQueue implements ICaptureMTLIOCommandQueue.
var _ ICaptureMTLIOCommandQueue = CaptureMTLIOCommandQueue{}

// An interface definition for the [CaptureMTLIOCommandQueue] class.
//
// # Methods
//
//   - [ICaptureMTLIOCommandQueue.Barrier]
//   - [ICaptureMTLIOCommandQueue.GetBaseObject]
//   - [ICaptureMTLIOCommandQueue.CommandBuffer]
//   - [ICaptureMTLIOCommandQueue.CommandBufferWithUnretainedReferences]
//   - [ICaptureMTLIOCommandQueue.Device]
//   - [ICaptureMTLIOCommandQueue.EnqueueBarrier]
//   - [ICaptureMTLIOCommandQueue.GlobalTraceObjectID]
//   - [ICaptureMTLIOCommandQueue.Label]
//   - [ICaptureMTLIOCommandQueue.SetLabel]
//   - [ICaptureMTLIOCommandQueue.OriginalObject]
//   - [ICaptureMTLIOCommandQueue.StreamReference]
//   - [ICaptureMTLIOCommandQueue.Touch]
//   - [ICaptureMTLIOCommandQueue.TraceContext]
//   - [ICaptureMTLIOCommandQueue.TraceStream]
//   - [ICaptureMTLIOCommandQueue.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLIOCommandQueue.DebugDescription]
//   - [ICaptureMTLIOCommandQueue.Description]
//   - [ICaptureMTLIOCommandQueue.Hash]
//   - [ICaptureMTLIOCommandQueue.Superclass]
type ICaptureMTLIOCommandQueue interface {
	objectivec.IObject

	// Topic: Methods

	Barrier()
	GetBaseObject() unsafe.Pointer
	CommandBuffer() objectivec.IObject
	CommandBufferWithUnretainedReferences() objectivec.IObject
	Device() unsafe.Pointer
	EnqueueBarrier()
	GlobalTraceObjectID() uint64
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLIOCommandQueue
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLIOCommandQueue) Init() CaptureMTLIOCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLIOCommandQueue](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLIOCommandQueue) Autorelease() CaptureMTLIOCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLIOCommandQueue](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLIOCommandQueue creates a new CaptureMTLIOCommandQueue instance.
func NewCaptureMTLIOCommandQueue() CaptureMTLIOCommandQueue {
	class := getCaptureMTLIOCommandQueueClass()
	rv := objc.SendIfResponds[CaptureMTLIOCommandQueue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLIOCommandQueueWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLIOCommandQueue {
	instance := getCaptureMTLIOCommandQueueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLIOCommandQueue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLIOCommandQueueFromID(rv)
}

func (c CaptureMTLIOCommandQueue) Barrier() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrier"))
}
func (c CaptureMTLIOCommandQueue) CommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBuffer"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOCommandQueue) CommandBufferWithUnretainedReferences() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBufferWithUnretainedReferences"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOCommandQueue) EnqueueBarrier() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("enqueueBarrier"))
}
func (c CaptureMTLIOCommandQueue) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLIOCommandQueue) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLIOCommandQueue) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLIOCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLIOCommandQueue](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLIOCommandQueue) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLIOCommandQueue) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOCommandQueue) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOCommandQueue) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLIOCommandQueue) GlobalTraceObjectID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("globalTraceObjectID"))
	return rv
}
func (c CaptureMTLIOCommandQueue) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLIOCommandQueue) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLIOCommandQueue) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLIOCommandQueue) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLIOCommandQueue) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLIOCommandQueue) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLIOCommandQueue) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

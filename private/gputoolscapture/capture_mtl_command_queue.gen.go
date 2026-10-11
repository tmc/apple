// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLCommandQueue] class.
var (
	_CaptureMTLCommandQueueClass     CaptureMTLCommandQueueClass
	_CaptureMTLCommandQueueClassOnce sync.Once
)

func getCaptureMTLCommandQueueClass() CaptureMTLCommandQueueClass {
	_CaptureMTLCommandQueueClassOnce.Do(func() {
		_CaptureMTLCommandQueueClass = CaptureMTLCommandQueueClass{class: objc.GetClass("CaptureMTLCommandQueue")}
	})
	return _CaptureMTLCommandQueueClass
}

// GetCaptureMTLCommandQueueClass returns the class object for CaptureMTLCommandQueue.
func GetCaptureMTLCommandQueueClass() CaptureMTLCommandQueueClass {
	return getCaptureMTLCommandQueueClass()
}

type CaptureMTLCommandQueueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLCommandQueueClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLCommandQueueClass) Alloc() CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLCommandQueue.InsertDebugCaptureBoundary]
//   - [CaptureMTLCommandQueue.EnqueueCommandBuffer]
//   - [CaptureMTLCommandQueue.CommitCommandBufferWithIndex]
//   - [CaptureMTLCommandQueue.OriginalObject]
//   - [CaptureMTLCommandQueue.Touch]
//   - [CaptureMTLCommandQueue.CommandBuffer]
//   - [CaptureMTLCommandQueue.CommandBufferWithDescriptor]
//   - [CaptureMTLCommandQueue.CommandBufferWithUnretainedReferences]
//   - [CaptureMTLCommandQueue.Finish]
//   - [CaptureMTLCommandQueue.InitWithBaseObjectCaptureDevice]
type CaptureMTLCommandQueue struct {
	objectivec.Object
}

// CaptureMTLCommandQueueFromID constructs a [CaptureMTLCommandQueue] from an objc.ID.
func CaptureMTLCommandQueueFromID(id objc.ID) CaptureMTLCommandQueue {
	return CaptureMTLCommandQueue{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLCommandQueue implements ICaptureMTLCommandQueue.
var _ ICaptureMTLCommandQueue = CaptureMTLCommandQueue{}

// An interface definition for the [CaptureMTLCommandQueue] class.
//
// # Methods
//
//   - [ICaptureMTLCommandQueue.InsertDebugCaptureBoundary]
//   - [ICaptureMTLCommandQueue.EnqueueCommandBuffer]
//   - [ICaptureMTLCommandQueue.CommitCommandBufferWithIndex]
//   - [ICaptureMTLCommandQueue.OriginalObject]
//   - [ICaptureMTLCommandQueue.Touch]
//   - [ICaptureMTLCommandQueue.CommandBuffer]
//   - [ICaptureMTLCommandQueue.CommandBufferWithDescriptor]
//   - [ICaptureMTLCommandQueue.CommandBufferWithUnretainedReferences]
//   - [ICaptureMTLCommandQueue.Finish]
//   - [ICaptureMTLCommandQueue.InitWithBaseObjectCaptureDevice]
type ICaptureMTLCommandQueue interface {
	objectivec.IObject

	// Topic: Methods

	InsertDebugCaptureBoundary()
	EnqueueCommandBuffer(buffer objectivec.IObject)
	CommitCommandBufferWithIndex(buffer objectivec.IObject, index uint64)
	OriginalObject() objectivec.IObject
	Touch()
	CommandBuffer() objectivec.IObject
	CommandBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	CommandBufferWithUnretainedReferences() objectivec.IObject
	Finish()
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCommandQueue
}

// Init initializes the instance.
func (c CaptureMTLCommandQueue) Init() CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLCommandQueue) Autorelease() CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLCommandQueue creates a new CaptureMTLCommandQueue instance.
func NewCaptureMTLCommandQueue() CaptureMTLCommandQueue {
	class := getCaptureMTLCommandQueueClass()
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLCommandQueueWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCommandQueue {
	instance := getCaptureMTLCommandQueueClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLCommandQueueFromID(rv)
}

func (c CaptureMTLCommandQueue) InsertDebugCaptureBoundary() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("insertDebugCaptureBoundary"))
}
func (c CaptureMTLCommandQueue) EnqueueCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("enqueueCommandBuffer:"), buffer)
}
func (c CaptureMTLCommandQueue) CommitCommandBufferWithIndex(buffer objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commitCommandBuffer:withIndex:"), buffer, index)
}
func (c CaptureMTLCommandQueue) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) Touch() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLCommandQueue) CommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBuffer"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) CommandBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBufferWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) CommandBufferWithUnretainedReferences() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBufferWithUnretainedReferences"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLCommandQueue) Finish() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("finish"))
}
func (c CaptureMTLCommandQueue) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLCommandQueue {
	rv := objc.SendIfResponds[CaptureMTLCommandQueue](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

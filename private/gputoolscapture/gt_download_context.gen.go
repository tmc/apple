// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDownloadContext] class.
var (
	_GTDownloadContextClass     GTDownloadContextClass
	_GTDownloadContextClassOnce sync.Once
)

func getGTDownloadContextClass() GTDownloadContextClass {
	_GTDownloadContextClassOnce.Do(func() {
		_GTDownloadContextClass = GTDownloadContextClass{class: objc.GetClass("GTDownloadContext")}
	})
	return _GTDownloadContextClass
}

// GetGTDownloadContextClass returns the class object for GTDownloadContext.
func GetGTDownloadContextClass() GTDownloadContextClass {
	return getGTDownloadContextClass()
}

type GTDownloadContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDownloadContextClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDownloadContextClass) Alloc() GTDownloadContext {
	rv := objc.SendIfResponds[GTDownloadContext](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDownloadContext.RetainMTLResource]
//   - [GTDownloadContext.NewCommandBuffer]
//   - [GTDownloadContext.BlitCommandEncoder]
//   - [GTDownloadContext.ComputeCommandEncoder]
//   - [GTDownloadContext.AccelerationStructureCommandEncoder]
//   - [GTDownloadContext.FlushWithCallback]
//   - [GTDownloadContext.Flush]
//   - [GTDownloadContext.InitWithQueueForRequest]
//   - [GTDownloadContext.Requests]
//   - [GTDownloadContext.SetRequests]
//   - [GTDownloadContext.UsedGPUMemory]
//   - [GTDownloadContext.SetUsedGPUMemory]
//   - [GTDownloadContext.CaptureAccelerationStructures]
type GTDownloadContext struct {
	objectivec.Object
}

// GTDownloadContextFromID constructs a [GTDownloadContext] from an objc.ID.
func GTDownloadContextFromID(id objc.ID) GTDownloadContext {
	return GTDownloadContext{objectivec.Object{ID: id}}
}

// Ensure GTDownloadContext implements IGTDownloadContext.
var _ IGTDownloadContext = GTDownloadContext{}

// An interface definition for the [GTDownloadContext] class.
//
// # Methods
//
//   - [IGTDownloadContext.RetainMTLResource]
//   - [IGTDownloadContext.NewCommandBuffer]
//   - [IGTDownloadContext.BlitCommandEncoder]
//   - [IGTDownloadContext.ComputeCommandEncoder]
//   - [IGTDownloadContext.AccelerationStructureCommandEncoder]
//   - [IGTDownloadContext.FlushWithCallback]
//   - [IGTDownloadContext.Flush]
//   - [IGTDownloadContext.InitWithQueueForRequest]
//   - [IGTDownloadContext.Requests]
//   - [IGTDownloadContext.SetRequests]
//   - [IGTDownloadContext.UsedGPUMemory]
//   - [IGTDownloadContext.SetUsedGPUMemory]
//   - [IGTDownloadContext.CaptureAccelerationStructures]
type IGTDownloadContext interface {
	objectivec.IObject

	// Topic: Methods

	RetainMTLResource(resource objectivec.IObject)
	NewCommandBuffer() objectivec.IObject
	BlitCommandEncoder() objectivec.IObject
	ComputeCommandEncoder() objectivec.IObject
	AccelerationStructureCommandEncoder() objectivec.IObject
	FlushWithCallback(callback unsafe.Pointer)
	Flush()
	InitWithQueueForRequest(queue objectivec.IObject, request *AprArrayHeader) GTDownloadContext
	Requests() unsafe.Pointer
	SetRequests(value unsafe.Pointer)
	UsedGPUMemory() uint64
	SetUsedGPUMemory(value uint64)
	CaptureAccelerationStructures() foundation.INSArray
}

// Init initializes the instance.
func (g GTDownloadContext) Init() GTDownloadContext {
	rv := objc.SendIfResponds[GTDownloadContext](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDownloadContext) Autorelease() GTDownloadContext {
	rv := objc.SendIfResponds[GTDownloadContext](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDownloadContext creates a new GTDownloadContext instance.
func NewGTDownloadContext() GTDownloadContext {
	class := getGTDownloadContextClass()
	rv := objc.SendIfResponds[GTDownloadContext](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDownloadContextWithQueueForRequest(queue objectivec.IObject, request *AprArrayHeader) GTDownloadContext {
	instance := getGTDownloadContextClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQueue:forRequest:"), queue, request)
	return GTDownloadContextFromID(rv)
}

func (g GTDownloadContext) RetainMTLResource(resource objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("retainMTLResource:"), resource)
}
func (g GTDownloadContext) NewCommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newCommandBuffer"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadContext) BlitCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blitCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadContext) ComputeCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("computeCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadContext) AccelerationStructureCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("accelerationStructureCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadContext) FlushWithCallback(callback unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("flushWithCallback:"), callback)
}
func (g GTDownloadContext) Flush() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("flush"))
}
func (g GTDownloadContext) InitWithQueueForRequest(queue objectivec.IObject, request *AprArrayHeader) GTDownloadContext {
	rv := objc.SendIfResponds[GTDownloadContext](g.ID, objc.Sel("initWithQueue:forRequest:"), queue, request)
	return rv
}

func (g GTDownloadContext) Requests() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("requests"))
	return rv
}
func (g GTDownloadContext) SetRequests(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequests:"), value)
}
func (g GTDownloadContext) UsedGPUMemory() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("usedGPUMemory"))
	return rv
}
func (g GTDownloadContext) SetUsedGPUMemory(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUsedGPUMemory:"), value)
}
func (g GTDownloadContext) CaptureAccelerationStructures() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("captureAccelerationStructures"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

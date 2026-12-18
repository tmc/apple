// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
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
//   - [GTDownloadContext.AccelerationStructureCommandEncoder]
//   - [GTDownloadContext.BlitCommandEncoder]
//   - [GTDownloadContext.CaptureAccelerationStructures]
//   - [GTDownloadContext.ComputeCommandEncoder]
//   - [GTDownloadContext.FinalizeRequestWithData]
//   - [GTDownloadContext.FinalizeRequestWithDataSubIndex]
//   - [GTDownloadContext.FinalizeRequestWithICBDescriptor]
//   - [GTDownloadContext.FinalizeRequestWithStore]
//   - [GTDownloadContext.FinalizeRequestWithStoreSubIndex]
//   - [GTDownloadContext.Flush]
//   - [GTDownloadContext.FlushWithCallback]
//   - [GTDownloadContext.NewCommandBuffer]
//   - [GTDownloadContext.Requests]
//   - [GTDownloadContext.SetRequests]
//   - [GTDownloadContext.RetainMTLResource]
//   - [GTDownloadContext.UsedGPUMemory]
//   - [GTDownloadContext.SetUsedGPUMemory]
//   - [GTDownloadContext.InitWithQueueForRequest]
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
//   - [IGTDownloadContext.AccelerationStructureCommandEncoder]
//   - [IGTDownloadContext.BlitCommandEncoder]
//   - [IGTDownloadContext.CaptureAccelerationStructures]
//   - [IGTDownloadContext.ComputeCommandEncoder]
//   - [IGTDownloadContext.FinalizeRequestWithData]
//   - [IGTDownloadContext.FinalizeRequestWithDataSubIndex]
//   - [IGTDownloadContext.FinalizeRequestWithICBDescriptor]
//   - [IGTDownloadContext.FinalizeRequestWithStore]
//   - [IGTDownloadContext.FinalizeRequestWithStoreSubIndex]
//   - [IGTDownloadContext.Flush]
//   - [IGTDownloadContext.FlushWithCallback]
//   - [IGTDownloadContext.NewCommandBuffer]
//   - [IGTDownloadContext.Requests]
//   - [IGTDownloadContext.SetRequests]
//   - [IGTDownloadContext.RetainMTLResource]
//   - [IGTDownloadContext.UsedGPUMemory]
//   - [IGTDownloadContext.SetUsedGPUMemory]
//   - [IGTDownloadContext.InitWithQueueForRequest]
type IGTDownloadContext interface {
	objectivec.IObject

	// Topic: Methods

	AccelerationStructureCommandEncoder() objectivec.IObject
	BlitCommandEncoder() objectivec.IObject
	CaptureAccelerationStructures() foundation.INSArray
	ComputeCommandEncoder() objectivec.IObject
	FinalizeRequestWithData(request *GTResourceDownloaderRequest, data objectivec.IObject)
	FinalizeRequestWithDataSubIndex(request *GTResourceDownloaderRequest, data objectivec.IObject, index uint32)
	FinalizeRequestWithICBDescriptor(request *GTResourceDownloaderRequest, icb objectivec.IObject, descriptor objectivec.IObject)
	FinalizeRequestWithStore(request *GTResourceDownloaderRequest, store objectivec.IObject)
	FinalizeRequestWithStoreSubIndex(request *GTResourceDownloaderRequest, store objectivec.IObject, index uint32)
	Flush()
	FlushWithCallback(callback VoidHandler)
	NewCommandBuffer() objectivec.IObject
	Requests() *AprArrayHeader
	SetRequests(value *AprArrayHeader)
	RetainMTLResource(mTLResource objectivec.IObject)
	UsedGPUMemory() uint64
	SetUsedGPUMemory(value uint64)
	InitWithQueueForRequest(queue objectivec.IObject, request *AprArrayHeader) GTDownloadContext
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithQueue:forRequest:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDownloadContext{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQueue:forRequest:"), queue, unsafe.Pointer(request))
	return GTDownloadContextFromID(rv)
}

func (g GTDownloadContext) AccelerationStructureCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("accelerationStructureCommandEncoder"))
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
func (g GTDownloadContext) FinalizeRequestWithData(request *GTResourceDownloaderRequest, data objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("finalizeRequest:withData:"), unsafe.Pointer(request), data)
}
func (g GTDownloadContext) FinalizeRequestWithDataSubIndex(request *GTResourceDownloaderRequest, data objectivec.IObject, index uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("finalizeRequest:withData:subIndex:"), unsafe.Pointer(request), data, index)
}
func (g GTDownloadContext) FinalizeRequestWithICBDescriptor(request *GTResourceDownloaderRequest, icb objectivec.IObject, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("finalizeRequest:withICB:descriptor:"), unsafe.Pointer(request), icb, descriptor)
}
func (g GTDownloadContext) FinalizeRequestWithStore(request *GTResourceDownloaderRequest, store objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("finalizeRequest:withStore:"), unsafe.Pointer(request), store)
}
func (g GTDownloadContext) FinalizeRequestWithStoreSubIndex(request *GTResourceDownloaderRequest, store objectivec.IObject, index uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("finalizeRequest:withStore:subIndex:"), unsafe.Pointer(request), store, index)
}
func (g GTDownloadContext) Flush() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("flush"))
}
func (g GTDownloadContext) FlushWithCallback(callback VoidHandler) {
	_block0, _ := NewVoidBlock(callback)
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("flushWithCallback:"), _block0)
}
func (g GTDownloadContext) NewCommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newCommandBuffer"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadContext) RetainMTLResource(mTLResource objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("retainMTLResource:"), mTLResource)
}
func (g GTDownloadContext) InitWithQueueForRequest(queue objectivec.IObject, request *AprArrayHeader) GTDownloadContext {
	rv := objc.SendIfResponds[GTDownloadContext](g.ID, objc.Sel("initWithQueue:forRequest:"), queue, unsafe.Pointer(request))
	return rv
}

func (g GTDownloadContext) CaptureAccelerationStructures() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("captureAccelerationStructures"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDownloadContext) Requests() *AprArrayHeader {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("requests"))
	return (*AprArrayHeader)(rv)
}
func (g GTDownloadContext) SetRequests(value *AprArrayHeader) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequests:"), value)
}
func (g GTDownloadContext) UsedGPUMemory() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("usedGPUMemory"))
	return rv
}
func (g GTDownloadContext) SetUsedGPUMemory(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUsedGPUMemory:"), value)
}

// FlushWithCallbackSync is a synchronous wrapper around [GTDownloadContext.FlushWithCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTDownloadContext) FlushWithCallbackSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	g.FlushWithCallback(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

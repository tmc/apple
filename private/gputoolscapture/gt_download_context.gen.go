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
//   - [GTDownloadContext.SetDownloadCallback]
//   - [GTDownloadContext.UsedGPUMemory]
//   - [GTDownloadContext.SetUsedGPUMemory]
//   - [GTDownloadContext.InitWithQueueForRequestDownloadCallback]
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
//   - [IGTDownloadContext.SetDownloadCallback]
//   - [IGTDownloadContext.UsedGPUMemory]
//   - [IGTDownloadContext.SetUsedGPUMemory]
//   - [IGTDownloadContext.InitWithQueueForRequestDownloadCallback]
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
	SetDownloadCallback(callback VoidHandler)
	UsedGPUMemory() uint64
	SetUsedGPUMemory(value uint64)
	InitWithQueueForRequestDownloadCallback(queue objectivec.IObject, request *AprArrayHeader, callback VoidHandler) GTDownloadContext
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
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("flushWithCallback:"), _block0)
}
func (g GTDownloadContext) NewCommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newCommandBuffer"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadContext) RetainMTLResource(mTLResource objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("retainMTLResource:"), mTLResource)
}

var _gtdownloadcontext_setdownloadcallback_p0_key byte

func (g GTDownloadContext) SetDownloadCallback(callback VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDownloadCallback:"), _block0)
}
func (g GTDownloadContext) InitWithQueueForRequestDownloadCallback(queue objectivec.IObject, request *AprArrayHeader, callback VoidHandler) GTDownloadContext {
	_block2, _cleanup2 := NewVoidBlock(callback)
	defer _cleanup2()
	rv := objc.SendIfResponds[GTDownloadContext](g.ID, objc.Sel("initWithQueue:forRequest:downloadCallback:"), queue, request, _block2)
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
	done := objcresult.New(func(*struct{}) {})
	g.FlushWithCallback(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetDownloadCallbackSync is a synchronous wrapper around [GTDownloadContext.SetDownloadCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTDownloadContext) SetDownloadCallbackSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetDownloadCallback(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

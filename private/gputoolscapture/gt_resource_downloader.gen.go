// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTResourceDownloader] class.
var (
	_GTResourceDownloaderClass     GTResourceDownloaderClass
	_GTResourceDownloaderClassOnce sync.Once
)

func getGTResourceDownloaderClass() GTResourceDownloaderClass {
	_GTResourceDownloaderClassOnce.Do(func() {
		_GTResourceDownloaderClass = GTResourceDownloaderClass{class: objc.GetClass("GTResourceDownloader")}
	})
	return _GTResourceDownloaderClass
}

// GetGTResourceDownloaderClass returns the class object for GTResourceDownloader.
func GetGTResourceDownloaderClass() GTResourceDownloaderClass {
	return getGTResourceDownloaderClass()
}

type GTResourceDownloaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTResourceDownloaderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTResourceDownloaderClass) Alloc() GTResourceDownloader {
	rv := objc.SendIfResponds[GTResourceDownloader](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTResourceDownloader._downloadRequestAtPointDispatchGroupDownloadCallback]
//   - [GTResourceDownloader.CommanndBufferDescriptor]
//   - [GTResourceDownloader.DownloadQueue]
//   - [GTResourceDownloader.DownloadRequestAtPointDownloadCallback]
//   - [GTResourceDownloader.DownloadRequestDownloadCallback]
//   - [GTResourceDownloader.FillGPUBufferSizeContext]
//   - [GTResourceDownloader.GetFramebufferPipeline]
//   - [GTResourceDownloader.GetGPUBuffer]
//   - [GTResourceDownloader.GetGPUBufferContext]
//   - [GTResourceDownloader.GetGPUIndirectCommandBufferContextDescriptor]
//   - [GTResourceDownloader.GetGPUIndirectCommandBufferCount]
//   - [GTResourceDownloader.InitWithDevice]
type GTResourceDownloader struct {
	objectivec.Object
}

// GTResourceDownloaderFromID constructs a [GTResourceDownloader] from an objc.ID.
func GTResourceDownloaderFromID(id objc.ID) GTResourceDownloader {
	return GTResourceDownloader{objectivec.Object{ID: id}}
}

// Ensure GTResourceDownloader implements IGTResourceDownloader.
var _ IGTResourceDownloader = GTResourceDownloader{}

// An interface definition for the [GTResourceDownloader] class.
//
// # Methods
//
//   - [IGTResourceDownloader._downloadRequestAtPointDispatchGroupDownloadCallback]
//   - [IGTResourceDownloader.CommanndBufferDescriptor]
//   - [IGTResourceDownloader.DownloadQueue]
//   - [IGTResourceDownloader.DownloadRequestAtPointDownloadCallback]
//   - [IGTResourceDownloader.DownloadRequestDownloadCallback]
//   - [IGTResourceDownloader.FillGPUBufferSizeContext]
//   - [IGTResourceDownloader.GetFramebufferPipeline]
//   - [IGTResourceDownloader.GetGPUBuffer]
//   - [IGTResourceDownloader.GetGPUBufferContext]
//   - [IGTResourceDownloader.GetGPUIndirectCommandBufferContextDescriptor]
//   - [IGTResourceDownloader.GetGPUIndirectCommandBufferCount]
//   - [IGTResourceDownloader.InitWithDevice]
type IGTResourceDownloader interface {
	objectivec.IObject

	// Topic: Methods

	_downloadRequestAtPointDispatchGroupDownloadCallback(request *AprArrayHeader, point objectivec.IObject, group objectivec.IObject, callback VoidHandler)
	CommanndBufferDescriptor() objectivec.IObject
	DownloadQueue() objectivec.IObject
	DownloadRequestAtPointDownloadCallback(request *AprArrayHeader, point objectivec.IObject, callback VoidHandler)
	DownloadRequestDownloadCallback(request *AprArrayHeader, callback VoidHandler)
	FillGPUBufferSizeContext(gPUBuffer objectivec.IObject, size uint64, context objectivec.IObject)
	GetFramebufferPipeline(pipeline uint64) objectivec.IObject
	GetGPUBuffer(gPUBuffer uint64) objectivec.IObject
	GetGPUBufferContext(gPUBuffer uint64, context objectivec.IObject) objectivec.IObject
	GetGPUIndirectCommandBufferContextDescriptor(buffer uint64, context objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	GetGPUIndirectCommandBufferCount(buffer objectivec.IObject, count uint64) objectivec.IObject
	InitWithDevice(device objectivec.IObject) GTResourceDownloader
}

// Init initializes the instance.
func (g GTResourceDownloader) Init() GTResourceDownloader {
	rv := objc.SendIfResponds[GTResourceDownloader](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTResourceDownloader) Autorelease() GTResourceDownloader {
	rv := objc.SendIfResponds[GTResourceDownloader](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTResourceDownloader creates a new GTResourceDownloader instance.
func NewGTResourceDownloader() GTResourceDownloader {
	class := getGTResourceDownloaderClass()
	rv := objc.SendIfResponds[GTResourceDownloader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTResourceDownloaderWithDevice(device objectivec.IObject) GTResourceDownloader {
	instance := getGTResourceDownloaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTResourceDownloader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTResourceDownloaderFromID(rv)
}

func (g GTResourceDownloader) _downloadRequestAtPointDispatchGroupDownloadCallback(request *AprArrayHeader, point objectivec.IObject, group objectivec.IObject, callback VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(callback)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_downloadRequest:atPoint:dispatchGroup:downloadCallback:"), request, point, group, _block3)
}

// DownloadRequestAtPointDispatchGroupDownloadCallback is an exported wrapper for the private method _downloadRequestAtPointDispatchGroupDownloadCallback.
func (g GTResourceDownloader) DownloadRequestAtPointDispatchGroupDownloadCallback(request *AprArrayHeader, point objectivec.IObject, group objectivec.IObject, callback VoidHandler) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_downloadRequest:atPoint:dispatchGroup:downloadCallback:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_downloadRequest:atPoint:dispatchGroup:downloadCallback:"}
		return err
	}
	g._downloadRequestAtPointDispatchGroupDownloadCallback(request, point, group, callback)
	return nil
}

// CanDownloadRequestAtPointDispatchGroupDownloadCallback reports whether the receiver responds to the private selector _downloadRequest:atPoint:dispatchGroup:downloadCallback:.
func (g GTResourceDownloader) CanDownloadRequestAtPointDispatchGroupDownloadCallback() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_downloadRequest:atPoint:dispatchGroup:downloadCallback:"))
}
func (g GTResourceDownloader) CommanndBufferDescriptor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commanndBufferDescriptor"))
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) DownloadQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadQueue"))
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) DownloadRequestAtPointDownloadCallback(request *AprArrayHeader, point objectivec.IObject, callback VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(callback)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("downloadRequest:atPoint:downloadCallback:"), request, point, _block2)
}
func (g GTResourceDownloader) DownloadRequestDownloadCallback(request *AprArrayHeader, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("downloadRequest:downloadCallback:"), request, _block1)
}
func (g GTResourceDownloader) FillGPUBufferSizeContext(gPUBuffer objectivec.IObject, size uint64, context objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("fillGPUBuffer:size:context:"), gPUBuffer, size, context)
}
func (g GTResourceDownloader) GetFramebufferPipeline(pipeline uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getFramebufferPipeline:"), pipeline)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetGPUBuffer(gPUBuffer uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUBuffer:"), gPUBuffer)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetGPUBufferContext(gPUBuffer uint64, context objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUBuffer:context:"), gPUBuffer, context)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetGPUIndirectCommandBufferContextDescriptor(buffer uint64, context objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUIndirectCommandBuffer:context:descriptor:"), buffer, context, descriptor)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetGPUIndirectCommandBufferCount(buffer objectivec.IObject, count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUIndirectCommandBuffer:count:"), buffer, count)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) InitWithDevice(device objectivec.IObject) GTResourceDownloader {
	rv := objc.SendIfResponds[GTResourceDownloader](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

// _downloadRequestAtPointDispatchGroupDownloadCallbackSync is a synchronous wrapper around [GTResourceDownloader._downloadRequestAtPointDispatchGroupDownloadCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTResourceDownloader) _downloadRequestAtPointDispatchGroupDownloadCallbackSync(ctx context.Context, request *AprArrayHeader, point objectivec.IObject, group objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g._downloadRequestAtPointDispatchGroupDownloadCallback(request, point, group, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DownloadRequestAtPointDownloadCallbackSync is a synchronous wrapper around [GTResourceDownloader.DownloadRequestAtPointDownloadCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTResourceDownloader) DownloadRequestAtPointDownloadCallbackSync(ctx context.Context, request *AprArrayHeader, point objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.DownloadRequestAtPointDownloadCallback(request, point, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DownloadRequestDownloadCallbackSync is a synchronous wrapper around [GTResourceDownloader.DownloadRequestDownloadCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTResourceDownloader) DownloadRequestDownloadCallbackSync(ctx context.Context, request *AprArrayHeader) error {
	done := objcresult.New(func(*struct{}) {})
	g.DownloadRequestDownloadCallback(request, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

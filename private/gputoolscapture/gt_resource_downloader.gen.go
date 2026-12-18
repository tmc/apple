// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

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
//   - [GTResourceDownloader._downloadRequestAtPointDispatchGroup]
//   - [GTResourceDownloader._downloadRequestOldAtPointDispatchGroup]
//   - [GTResourceDownloader.CommanndBufferDescriptor]
//   - [GTResourceDownloader.DownloadQueue]
//   - [GTResourceDownloader.DownloadRequest]
//   - [GTResourceDownloader.DownloadRequestAtPoint]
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
//   - [IGTResourceDownloader._downloadRequestAtPointDispatchGroup]
//   - [IGTResourceDownloader._downloadRequestOldAtPointDispatchGroup]
//   - [IGTResourceDownloader.CommanndBufferDescriptor]
//   - [IGTResourceDownloader.DownloadQueue]
//   - [IGTResourceDownloader.DownloadRequest]
//   - [IGTResourceDownloader.DownloadRequestAtPoint]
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

	_downloadRequestAtPointDispatchGroup(request *AprArrayHeader, point objectivec.IObject, group objectivec.IObject)
	_downloadRequestOldAtPointDispatchGroup(old *AprArrayHeader, point objectivec.IObject, group objectivec.IObject)
	CommanndBufferDescriptor() objectivec.IObject
	DownloadQueue() objectivec.IObject
	DownloadRequest(request *AprArrayHeader)
	DownloadRequestAtPoint(request *AprArrayHeader, point objectivec.IObject)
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

func (g GTResourceDownloader) _downloadRequestAtPointDispatchGroup(request *AprArrayHeader, point objectivec.IObject, group objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_downloadRequest:atPoint:dispatchGroup:"), unsafe.Pointer(request), point, group)
}

// DownloadRequestAtPointDispatchGroup is an exported wrapper for the private method _downloadRequestAtPointDispatchGroup.
func (g GTResourceDownloader) DownloadRequestAtPointDispatchGroup(request *AprArrayHeader, point objectivec.IObject, group objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_downloadRequest:atPoint:dispatchGroup:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_downloadRequest:atPoint:dispatchGroup:"}
		return err
	}
	g._downloadRequestAtPointDispatchGroup(request, point, group)
	return nil
}

// CanDownloadRequestAtPointDispatchGroup reports whether the receiver responds to the private selector _downloadRequest:atPoint:dispatchGroup:.
func (g GTResourceDownloader) CanDownloadRequestAtPointDispatchGroup() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_downloadRequest:atPoint:dispatchGroup:"))
}
func (g GTResourceDownloader) _downloadRequestOldAtPointDispatchGroup(old *AprArrayHeader, point objectivec.IObject, group objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_downloadRequestOld:atPoint:dispatchGroup:"), unsafe.Pointer(old), point, group)
}

// DownloadRequestOldAtPointDispatchGroup is an exported wrapper for the private method _downloadRequestOldAtPointDispatchGroup.
func (g GTResourceDownloader) DownloadRequestOldAtPointDispatchGroup(old *AprArrayHeader, point objectivec.IObject, group objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_downloadRequestOld:atPoint:dispatchGroup:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_downloadRequestOld:atPoint:dispatchGroup:"}
		return err
	}
	g._downloadRequestOldAtPointDispatchGroup(old, point, group)
	return nil
}

// CanDownloadRequestOldAtPointDispatchGroup reports whether the receiver responds to the private selector _downloadRequestOld:atPoint:dispatchGroup:.
func (g GTResourceDownloader) CanDownloadRequestOldAtPointDispatchGroup() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_downloadRequestOld:atPoint:dispatchGroup:"))
}
func (g GTResourceDownloader) CommanndBufferDescriptor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commanndBufferDescriptor"))
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) DownloadQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadQueue"))
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) DownloadRequest(request *AprArrayHeader) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("downloadRequest:"), unsafe.Pointer(request))
}
func (g GTResourceDownloader) DownloadRequestAtPoint(request *AprArrayHeader, point objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("downloadRequest:atPoint:"), unsafe.Pointer(request), point)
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

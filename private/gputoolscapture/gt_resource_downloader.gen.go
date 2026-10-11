// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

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
//   - [GTResourceDownloader.FillGPUBufferSizeContext]
//   - [GTResourceDownloader.GetGPUBuffer]
//   - [GTResourceDownloader.GetGPUBufferContext]
//   - [GTResourceDownloader.GetGPUIndirectCommandBufferCount]
//   - [GTResourceDownloader.GetGPUIndirectCommandBufferContextDescriptor]
//   - [GTResourceDownloader.GetFramebufferPipeline]
//   - [GTResourceDownloader.DownloadQueue]
//   - [GTResourceDownloader.CommanndBufferDescriptor]
//   - [GTResourceDownloader.DownloadRequest]
//   - [GTResourceDownloader.DownloadRequestAtPoint]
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
//   - [IGTResourceDownloader.FillGPUBufferSizeContext]
//   - [IGTResourceDownloader.GetGPUBuffer]
//   - [IGTResourceDownloader.GetGPUBufferContext]
//   - [IGTResourceDownloader.GetGPUIndirectCommandBufferCount]
//   - [IGTResourceDownloader.GetGPUIndirectCommandBufferContextDescriptor]
//   - [IGTResourceDownloader.GetFramebufferPipeline]
//   - [IGTResourceDownloader.DownloadQueue]
//   - [IGTResourceDownloader.CommanndBufferDescriptor]
//   - [IGTResourceDownloader.DownloadRequest]
//   - [IGTResourceDownloader.DownloadRequestAtPoint]
//   - [IGTResourceDownloader.InitWithDevice]
type IGTResourceDownloader interface {
	objectivec.IObject

	// Topic: Methods

	FillGPUBufferSizeContext(gpubuffer objectivec.IObject, size uint64, context objectivec.IObject)
	GetGPUBuffer(gpubuffer uint64) objectivec.IObject
	GetGPUBufferContext(gpubuffer uint64, context objectivec.IObject) objectivec.IObject
	GetGPUIndirectCommandBufferCount(buffer objectivec.IObject, count uint64) objectivec.IObject
	GetGPUIndirectCommandBufferContextDescriptor(buffer uint64, context objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	GetFramebufferPipeline(pipeline uint64) objectivec.IObject
	DownloadQueue() objectivec.IObject
	CommanndBufferDescriptor() objectivec.IObject
	DownloadRequest(request *AprArrayHeader)
	DownloadRequestAtPoint(request *AprArrayHeader, point objectivec.IObject)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTResourceDownloaderFromID(rv)
}

func (g GTResourceDownloader) FillGPUBufferSizeContext(gpubuffer objectivec.IObject, size uint64, context objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fillGPUBuffer:size:context:"), gpubuffer, size, context)
}
func (g GTResourceDownloader) GetGPUBuffer(gpubuffer uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUBuffer:"), gpubuffer)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetGPUBufferContext(gpubuffer uint64, context objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUBuffer:context:"), gpubuffer, context)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetGPUIndirectCommandBufferCount(buffer objectivec.IObject, count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUIndirectCommandBuffer:count:"), buffer, count)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetGPUIndirectCommandBufferContextDescriptor(buffer uint64, context objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getGPUIndirectCommandBuffer:context:descriptor:"), buffer, context, descriptor)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) GetFramebufferPipeline(pipeline uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("getFramebufferPipeline:"), pipeline)
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) DownloadQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadQueue"))
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) CommanndBufferDescriptor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("commanndBufferDescriptor"))
	return objectivec.Object{ID: rv}
}
func (g GTResourceDownloader) DownloadRequest(request *AprArrayHeader) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadRequest:"), request)
}
func (g GTResourceDownloader) DownloadRequestAtPoint(request *AprArrayHeader, point objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadRequest:atPoint:"), request, point)
}
func (g GTResourceDownloader) InitWithDevice(device objectivec.IObject) GTResourceDownloader {
	rv := objc.SendIfResponds[GTResourceDownloader](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

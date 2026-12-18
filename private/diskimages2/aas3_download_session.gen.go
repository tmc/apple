// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AAS3DownloadSession] class.
var (
	_AAS3DownloadSessionClass     AAS3DownloadSessionClass
	_AAS3DownloadSessionClassOnce sync.Once
)

func getAAS3DownloadSessionClass() AAS3DownloadSessionClass {
	_AAS3DownloadSessionClassOnce.Do(func() {
		_AAS3DownloadSessionClass = AAS3DownloadSessionClass{class: objc.GetClass("AAS3DownloadSession")}
	})
	return _AAS3DownloadSessionClass
}

// GetAAS3DownloadSessionClass returns the class object for AAS3DownloadSession.
func GetAAS3DownloadSessionClass() AAS3DownloadSessionClass {
	return getAAS3DownloadSessionClass()
}

type AAS3DownloadSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AAS3DownloadSessionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AAS3DownloadSessionClass) Alloc() AAS3DownloadSession {
	rv := objc.SendIfResponds[AAS3DownloadSession](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [AAS3DownloadSession.AddBytesDownloaded]
//   - [AAS3DownloadSession.AddRequest]
//   - [AAS3DownloadSession.BytesDownloaded]
//   - [AAS3DownloadSession.SetBytesDownloaded]
//   - [AAS3DownloadSession.Cache]
//   - [AAS3DownloadSession.SetCache]
//   - [AAS3DownloadSession.CacheDocument]
//   - [AAS3DownloadSession.CacheLock]
//   - [AAS3DownloadSession.Cancelled]
//   - [AAS3DownloadSession.SetCancelled]
//   - [AAS3DownloadSession.EnqueueRequestWithSizeAtOffsetDestinationBufferDestinationStreamCompletionSemaphore]
//   - [AAS3DownloadSession.InvalidateAndCancel]
//   - [AAS3DownloadSession.IsCancelled]
//   - [AAS3DownloadSession.MaxAttempts]
//   - [AAS3DownloadSession.MaxRequests]
//   - [AAS3DownloadSession.PauseInterval]
//   - [AAS3DownloadSession.ReadToAsyncByteStreamSizeAtOffset]
//   - [AAS3DownloadSession.ReadToBufferSizeAtOffset]
//   - [AAS3DownloadSession.RemoveRequest]
//   - [AAS3DownloadSession.Requests]
//   - [AAS3DownloadSession.RequestsLock]
//   - [AAS3DownloadSession.RequestsSem]
//   - [AAS3DownloadSession.StreamBase]
//   - [AAS3DownloadSession.SyncRequests]
//   - [AAS3DownloadSession.Url]
//   - [AAS3DownloadSession.UrlSession]
//   - [AAS3DownloadSession.InitWithURLStreamBaseMaxAttemptsPauseIntervalMaxRequestsInFlight]
type AAS3DownloadSession struct {
	objectivec.Object
}

// AAS3DownloadSessionFromID constructs a [AAS3DownloadSession] from an objc.ID.
func AAS3DownloadSessionFromID(id objc.ID) AAS3DownloadSession {
	return AAS3DownloadSession{objectivec.Object{ID: id}}
}

// Ensure AAS3DownloadSession implements IAAS3DownloadSession.
var _ IAAS3DownloadSession = AAS3DownloadSession{}

// An interface definition for the [AAS3DownloadSession] class.
//
// # Methods
//
//   - [IAAS3DownloadSession.AddBytesDownloaded]
//   - [IAAS3DownloadSession.AddRequest]
//   - [IAAS3DownloadSession.BytesDownloaded]
//   - [IAAS3DownloadSession.SetBytesDownloaded]
//   - [IAAS3DownloadSession.Cache]
//   - [IAAS3DownloadSession.SetCache]
//   - [IAAS3DownloadSession.CacheDocument]
//   - [IAAS3DownloadSession.CacheLock]
//   - [IAAS3DownloadSession.Cancelled]
//   - [IAAS3DownloadSession.SetCancelled]
//   - [IAAS3DownloadSession.EnqueueRequestWithSizeAtOffsetDestinationBufferDestinationStreamCompletionSemaphore]
//   - [IAAS3DownloadSession.InvalidateAndCancel]
//   - [IAAS3DownloadSession.IsCancelled]
//   - [IAAS3DownloadSession.MaxAttempts]
//   - [IAAS3DownloadSession.MaxRequests]
//   - [IAAS3DownloadSession.PauseInterval]
//   - [IAAS3DownloadSession.ReadToAsyncByteStreamSizeAtOffset]
//   - [IAAS3DownloadSession.ReadToBufferSizeAtOffset]
//   - [IAAS3DownloadSession.RemoveRequest]
//   - [IAAS3DownloadSession.Requests]
//   - [IAAS3DownloadSession.RequestsLock]
//   - [IAAS3DownloadSession.RequestsSem]
//   - [IAAS3DownloadSession.StreamBase]
//   - [IAAS3DownloadSession.SyncRequests]
//   - [IAAS3DownloadSession.Url]
//   - [IAAS3DownloadSession.UrlSession]
//   - [IAAS3DownloadSession.InitWithURLStreamBaseMaxAttemptsPauseIntervalMaxRequestsInFlight]
type IAAS3DownloadSession interface {
	objectivec.IObject

	// Topic: Methods

	AddBytesDownloaded(downloaded uint64)
	AddRequest(request objectivec.IObject) int32
	BytesDownloaded() uint64
	SetBytesDownloaded(value uint64)
	Cache() foundation.NSData
	SetCache(value foundation.NSData)
	CacheDocument(document objectivec.IObject)
	CacheLock() foundation.NSLock
	Cancelled() int32
	SetCancelled(value int32)
	EnqueueRequestWithSizeAtOffsetDestinationBufferDestinationStreamCompletionSemaphore(size uint64, offset int64, buffer string, stream *AAAsyncByteStreamImpl, semaphore objectivec.IObject) objectivec.IObject
	InvalidateAndCancel()
	IsCancelled() int32
	MaxAttempts() uint32
	MaxRequests() uint32
	PauseInterval() float32
	ReadToAsyncByteStreamSizeAtOffset(stream *AAAsyncByteStreamImpl, size uint64, offset int64) int32
	ReadToBufferSizeAtOffset(buffer unsafe.Pointer, size uint64, offset int64) int64
	RemoveRequest(request objectivec.IObject)
	Requests() foundation.INSSet
	RequestsLock() foundation.NSLock
	RequestsSem() objectivec.Object
	StreamBase() unsafe.Pointer
	SyncRequests() int32
	Url() foundation.NSURL
	UrlSession() foundation.URLSession
	InitWithURLStreamBaseMaxAttemptsPauseIntervalMaxRequestsInFlight(url foundation.NSURL, base unsafe.Pointer, attempts uint32, interval float32, flight uint32) AAS3DownloadSession
}

// Init initializes the instance.
func (a AAS3DownloadSession) Init() AAS3DownloadSession {
	rv := objc.SendIfResponds[AAS3DownloadSession](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AAS3DownloadSession) Autorelease() AAS3DownloadSession {
	rv := objc.SendIfResponds[AAS3DownloadSession](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAAS3DownloadSession creates a new AAS3DownloadSession instance.
func NewAAS3DownloadSession() AAS3DownloadSession {
	class := getAAS3DownloadSessionClass()
	rv := objc.SendIfResponds[AAS3DownloadSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewAAS3DownloadSessionWithURLStreamBaseMaxAttemptsPauseIntervalMaxRequestsInFlight(url foundation.NSURL, base unsafe.Pointer, attempts uint32, interval float32, flight uint32) AAS3DownloadSession {
	instance := getAAS3DownloadSessionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:streamBase:maxAttempts:pauseInterval:maxRequestsInFlight:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AAS3DownloadSession{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:streamBase:maxAttempts:pauseInterval:maxRequestsInFlight:"), url, base, attempts, interval, flight)
	return AAS3DownloadSessionFromID(rv)
}

func (a AAS3DownloadSession) AddBytesDownloaded(downloaded uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("addBytesDownloaded:"), downloaded)
}
func (a AAS3DownloadSession) AddRequest(request objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("addRequest:"), request)
	return rv
}
func (a AAS3DownloadSession) CacheDocument(document objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("cacheDocument:"), document)
}
func (a AAS3DownloadSession) EnqueueRequestWithSizeAtOffsetDestinationBufferDestinationStreamCompletionSemaphore(size uint64, offset int64, buffer string, stream *AAAsyncByteStreamImpl, semaphore objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("enqueueRequestWithSize:atOffset:destinationBuffer:destinationStream:completionSemaphore:"), size, offset, unsafe.Pointer(unsafe.StringData(buffer+"\x00")), unsafe.Pointer(stream), semaphore)
	return objectivec.Object{ID: rv}
}
func (a AAS3DownloadSession) InvalidateAndCancel() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("invalidateAndCancel"))
}
func (a AAS3DownloadSession) IsCancelled() int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("isCancelled"))
	return rv
}
func (a AAS3DownloadSession) ReadToAsyncByteStreamSizeAtOffset(stream *AAAsyncByteStreamImpl, size uint64, offset int64) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("readToAsyncByteStream:size:atOffset:"), unsafe.Pointer(stream), size, offset)
	return rv
}
func (a AAS3DownloadSession) ReadToBufferSizeAtOffset(buffer unsafe.Pointer, size uint64, offset int64) int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("readToBuffer:size:atOffset:"), buffer, size, offset)
	return rv
}
func (a AAS3DownloadSession) RemoveRequest(request objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("removeRequest:"), request)
}
func (a AAS3DownloadSession) SyncRequests() int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("syncRequests"))
	return rv
}
func (a AAS3DownloadSession) InitWithURLStreamBaseMaxAttemptsPauseIntervalMaxRequestsInFlight(url foundation.NSURL, base unsafe.Pointer, attempts uint32, interval float32, flight uint32) AAS3DownloadSession {
	rv := objc.SendIfResponds[AAS3DownloadSession](a.ID, objc.Sel("initWithURL:streamBase:maxAttempts:pauseInterval:maxRequestsInFlight:"), url, base, attempts, interval, flight)
	return rv
}

func (_AAS3DownloadSessionClass AAS3DownloadSessionClass) CompleteRequestDataResponseError(request objectivec.IObject, data objectivec.IObject, response objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_AAS3DownloadSessionClass.class), objc.Sel("completeRequest:data:response:error:"), request, data, response, error_)
}

func (a AAS3DownloadSession) BytesDownloaded() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("bytesDownloaded"))
	return rv
}
func (a AAS3DownloadSession) SetBytesDownloaded(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setBytesDownloaded:"), value)
}
func (a AAS3DownloadSession) Cache() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("cache"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (a AAS3DownloadSession) SetCache(value foundation.NSData) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setCache:"), value)
}
func (a AAS3DownloadSession) CacheLock() foundation.NSLock {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("cacheLock"))
	return foundation.NSLockFromID(objc.ID(rv))
}
func (a AAS3DownloadSession) Cancelled() int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("cancelled"))
	return rv
}
func (a AAS3DownloadSession) SetCancelled(value int32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setCancelled:"), value)
}
func (a AAS3DownloadSession) MaxAttempts() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("maxAttempts"))
	return rv
}
func (a AAS3DownloadSession) MaxRequests() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("maxRequests"))
	return rv
}
func (a AAS3DownloadSession) PauseInterval() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("pauseInterval"))
	return rv
}
func (a AAS3DownloadSession) Requests() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("requests"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (a AAS3DownloadSession) RequestsLock() foundation.NSLock {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("requestsLock"))
	return foundation.NSLockFromID(objc.ID(rv))
}
func (a AAS3DownloadSession) RequestsSem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("requestsSem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (a AAS3DownloadSession) StreamBase() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("streamBase"))
	return rv
}
func (a AAS3DownloadSession) Url() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("url"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (a AAS3DownloadSession) UrlSession() foundation.URLSession {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("urlSession"))
	return foundation.URLSessionFromID(objc.ID(rv))
}

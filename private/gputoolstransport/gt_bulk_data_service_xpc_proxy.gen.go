// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBulkDataServiceXPCProxy] class.
var (
	_GTBulkDataServiceXPCProxyClass     GTBulkDataServiceXPCProxyClass
	_GTBulkDataServiceXPCProxyClassOnce sync.Once
)

func getGTBulkDataServiceXPCProxyClass() GTBulkDataServiceXPCProxyClass {
	_GTBulkDataServiceXPCProxyClassOnce.Do(func() {
		_GTBulkDataServiceXPCProxyClass = GTBulkDataServiceXPCProxyClass{class: objc.GetClass("GTBulkDataServiceXPCProxy")}
	})
	return _GTBulkDataServiceXPCProxyClass
}

// GetGTBulkDataServiceXPCProxyClass returns the class object for GTBulkDataServiceXPCProxy.
func GetGTBulkDataServiceXPCProxyClass() GTBulkDataServiceXPCProxyClass {
	return getGTBulkDataServiceXPCProxyClass()
}

type GTBulkDataServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBulkDataServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBulkDataServiceXPCProxyClass) Alloc() GTBulkDataServiceXPCProxy {
	rv := objc.SendIfResponds[GTBulkDataServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsChunkHandler]
//   - [GTBulkDataServiceXPCProxy.NewUploadWithDescriptorError]
//   - [GTBulkDataServiceXPCProxy.UploadChunkForHandleIsFinalChunkError]
//   - [GTBulkDataServiceXPCProxy.DownloadDataCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.TransferOptions]
//   - [GTBulkDataServiceXPCProxy.DownloadDataError]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsError]
//   - [GTBulkDataServiceXPCProxy.UploadDataCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.UploadDataError]
//   - [GTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsError]
//   - [GTBulkDataServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTBulkDataServiceXPCProxy struct {
	objectivec.Object
}

// GTBulkDataServiceXPCProxyFromID constructs a [GTBulkDataServiceXPCProxy] from an objc.ID.
func GTBulkDataServiceXPCProxyFromID(id objc.ID) GTBulkDataServiceXPCProxy {
	return GTBulkDataServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTBulkDataServiceXPCProxy implements IGTBulkDataServiceXPCProxy.
var _ IGTBulkDataServiceXPCProxy = GTBulkDataServiceXPCProxy{}

// An interface definition for the [GTBulkDataServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsChunkHandler]
//   - [IGTBulkDataServiceXPCProxy.NewUploadWithDescriptorError]
//   - [IGTBulkDataServiceXPCProxy.UploadChunkForHandleIsFinalChunkError]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.TransferOptions]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataError]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsError]
//   - [IGTBulkDataServiceXPCProxy.UploadDataCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.UploadDataError]
//   - [IGTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsError]
//   - [IGTBulkDataServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTBulkDataServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DownloadDataUsingTransferOptionsChunkHandler(data uint64, options objectivec.IObject, handler unsafe.Pointer)
	NewUploadWithDescriptorError(descriptor objectivec.IObject) (uint64, error)
	UploadChunkForHandleIsFinalChunkError(chunk objectivec.IObject, handle uint64, chunk2 bool) (bool, error)
	DownloadDataCompletionHandler(data uint64, handler unsafe.Pointer)
	TransferOptions() objectivec.IObject
	DownloadDataError(data uint64) (objectivec.IObject, error)
	DownloadDataUsingTransferOptionsCompletionHandler(data uint64, options objectivec.IObject, handler unsafe.Pointer)
	DownloadDataUsingTransferOptionsError(data uint64, options objectivec.IObject) (objectivec.IObject, error)
	UploadDataCompletionHandler(data objectivec.IObject, handler unsafe.Pointer)
	UploadDataError(data objectivec.IObject) (uint64, error)
	UploadDataUsingTransferOptionsCompletionHandler(data objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer)
	UploadDataUsingTransferOptionsError(data objectivec.IObject, options objectivec.IObject) (uint64, error)
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTBulkDataServiceXPCProxy
}

// Init initializes the instance.
func (g GTBulkDataServiceXPCProxy) Init() GTBulkDataServiceXPCProxy {
	rv := objc.SendIfResponds[GTBulkDataServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBulkDataServiceXPCProxy) Autorelease() GTBulkDataServiceXPCProxy {
	rv := objc.SendIfResponds[GTBulkDataServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBulkDataServiceXPCProxy creates a new GTBulkDataServiceXPCProxy instance.
func NewGTBulkDataServiceXPCProxy() GTBulkDataServiceXPCProxy {
	class := getGTBulkDataServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTBulkDataServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTBulkDataServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTBulkDataServiceXPCProxy {
	instance := getGTBulkDataServiceXPCProxyClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTBulkDataServiceXPCProxyFromID(rv)
}

func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptionsChunkHandler(data uint64, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadData:usingTransferOptions:chunkHandler:"), data, options, handler)
}
func (g GTBulkDataServiceXPCProxy) NewUploadWithDescriptorError(descriptor objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.Send[uint64](g.ID, objc.Sel("newUploadWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) UploadChunkForHandleIsFinalChunkError(chunk objectivec.IObject, handle uint64, chunk2 bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](g.ID, objc.Sel("uploadChunk:forHandle:isFinalChunk:error:"), chunk, handle, chunk2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("uploadChunk:forHandle:isFinalChunk:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) DownloadDataCompletionHandler(data uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadData:completionHandler:"), data, handler)
}
func (g GTBulkDataServiceXPCProxy) TransferOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("transferOptions"))
	return objectivec.Object{ID: rv}
}
func (g GTBulkDataServiceXPCProxy) DownloadDataError(data uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("downloadData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptionsCompletionHandler(data uint64, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadData:usingTransferOptions:completionHandler:"), data, options, handler)
}
func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptionsError(data uint64, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("downloadData:usingTransferOptions:error:"), data, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTBulkDataServiceXPCProxy) UploadDataCompletionHandler(data objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("uploadData:completionHandler:"), data, handler)
}
func (g GTBulkDataServiceXPCProxy) UploadDataError(data objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.Send[uint64](g.ID, objc.Sel("uploadData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) UploadDataUsingTransferOptionsCompletionHandler(data objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("uploadData:usingTransferOptions:completionHandler:"), data, options, handler)
}
func (g GTBulkDataServiceXPCProxy) UploadDataUsingTransferOptionsError(data objectivec.IObject, options objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.Send[uint64](g.ID, objc.Sel("uploadData:usingTransferOptions:error:"), data, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTBulkDataServiceXPCProxy {
	rv := objc.SendIfResponds[GTBulkDataServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

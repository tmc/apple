// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [GTBulkDataServiceXPCProxy.DownloadDataCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.DownloadDataError]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsChunkHandler]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsError]
//   - [GTBulkDataServiceXPCProxy.NewUploadWithDescriptorError]
//   - [GTBulkDataServiceXPCProxy.TransferOptions]
//   - [GTBulkDataServiceXPCProxy.UploadChunkForHandleIsFinalChunkError]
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
//   - [IGTBulkDataServiceXPCProxy.DownloadDataCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataError]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsChunkHandler]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsError]
//   - [IGTBulkDataServiceXPCProxy.NewUploadWithDescriptorError]
//   - [IGTBulkDataServiceXPCProxy.TransferOptions]
//   - [IGTBulkDataServiceXPCProxy.UploadChunkForHandleIsFinalChunkError]
//   - [IGTBulkDataServiceXPCProxy.UploadDataCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.UploadDataError]
//   - [IGTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsCompletionHandler]
//   - [IGTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsError]
//   - [IGTBulkDataServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTBulkDataServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DownloadDataCompletionHandler(data uint64, handler ErrorHandler)
	DownloadDataError(data uint64) (objectivec.IObject, error)
	DownloadDataUsingTransferOptionsChunkHandler(data uint64, options objectivec.IObject, handler VoidHandler)
	DownloadDataUsingTransferOptionsCompletionHandler(data uint64, options objectivec.IObject, handler ErrorHandler)
	DownloadDataUsingTransferOptionsError(data uint64, options objectivec.IObject) (objectivec.IObject, error)
	NewUploadWithDescriptorError(descriptor objectivec.IObject) (uint64, error)
	TransferOptions() objectivec.IObject
	UploadChunkForHandleIsFinalChunkError(chunk objectivec.IObject, handle uint64, chunk2 bool) (bool, error)
	UploadDataCompletionHandler(data objectivec.IObject, handler ErrorHandler)
	UploadDataError(data objectivec.IObject) (uint64, error)
	UploadDataUsingTransferOptionsCompletionHandler(data objectivec.IObject, options objectivec.IObject, handler ErrorHandler)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTBulkDataServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTBulkDataServiceXPCProxyFromID(rv)
}

func (g GTBulkDataServiceXPCProxy) DownloadDataCompletionHandler(data uint64, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("downloadData:completionHandler:"), data, _block1)
}
func (g GTBulkDataServiceXPCProxy) DownloadDataError(data uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptionsChunkHandler(data uint64, options objectivec.IObject, handler VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("downloadData:usingTransferOptions:chunkHandler:"), data, options, _block2)
}
func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptionsCompletionHandler(data uint64, options objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("downloadData:usingTransferOptions:completionHandler:"), data, options, _block2)
}
func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptionsError(data uint64, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadData:usingTransferOptions:error:"), data, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTBulkDataServiceXPCProxy) NewUploadWithDescriptorError(descriptor objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("newUploadWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) TransferOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("transferOptions"))
	return objectivec.Object{ID: rv}
}
func (g GTBulkDataServiceXPCProxy) UploadChunkForHandleIsFinalChunkError(chunk objectivec.IObject, handle uint64, chunk2 bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("uploadChunk:forHandle:isFinalChunk:error:"), chunk, handle, chunk2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("uploadChunk:forHandle:isFinalChunk:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) UploadDataCompletionHandler(data objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("uploadData:completionHandler:"), data, _block1)
}
func (g GTBulkDataServiceXPCProxy) UploadDataError(data objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("uploadData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) UploadDataUsingTransferOptionsCompletionHandler(data objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("uploadData:usingTransferOptions:completionHandler:"), data, options, _block2)
}
func (g GTBulkDataServiceXPCProxy) UploadDataUsingTransferOptionsError(data objectivec.IObject, options objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("uploadData:usingTransferOptions:error:"), data, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTBulkDataServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTBulkDataServiceXPCProxy {
	rv := objc.SendIfResponds[GTBulkDataServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// DownloadData is a synchronous wrapper around [GTBulkDataServiceXPCProxy.DownloadDataCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBulkDataServiceXPCProxy) DownloadData(ctx context.Context, data uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.DownloadDataCompletionHandler(data, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// DownloadDataUsingTransferOptionsChunkHandlerSync is a synchronous wrapper around [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsChunkHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptionsChunkHandlerSync(ctx context.Context, data uint64, options objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.DownloadDataUsingTransferOptionsChunkHandler(data, options, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// DownloadDataUsingTransferOptions is a synchronous wrapper around [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBulkDataServiceXPCProxy) DownloadDataUsingTransferOptions(ctx context.Context, data uint64, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.DownloadDataUsingTransferOptionsCompletionHandler(data, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// UploadData is a synchronous wrapper around [GTBulkDataServiceXPCProxy.UploadDataCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBulkDataServiceXPCProxy) UploadData(ctx context.Context, data objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.UploadDataCompletionHandler(data, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// UploadDataUsingTransferOptions is a synchronous wrapper around [GTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBulkDataServiceXPCProxy) UploadDataUsingTransferOptions(ctx context.Context, data objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.UploadDataUsingTransferOptionsCompletionHandler(data, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

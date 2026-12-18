// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFileWriterServiceXPCProxy] class.
var (
	_GTFileWriterServiceXPCProxyClass     GTFileWriterServiceXPCProxyClass
	_GTFileWriterServiceXPCProxyClassOnce sync.Once
)

func getGTFileWriterServiceXPCProxyClass() GTFileWriterServiceXPCProxyClass {
	_GTFileWriterServiceXPCProxyClassOnce.Do(func() {
		_GTFileWriterServiceXPCProxyClass = GTFileWriterServiceXPCProxyClass{class: objc.GetClass("GTFileWriterServiceXPCProxy")}
	})
	return _GTFileWriterServiceXPCProxyClass
}

// GetGTFileWriterServiceXPCProxyClass returns the class object for GTFileWriterServiceXPCProxy.
func GetGTFileWriterServiceXPCProxyClass() GTFileWriterServiceXPCProxyClass {
	return getGTFileWriterServiceXPCProxyClass()
}

type GTFileWriterServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFileWriterServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFileWriterServiceXPCProxyClass) Alloc() GTFileWriterServiceXPCProxy {
	rv := objc.SendIfResponds[GTFileWriterServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFileWriterServiceXPCProxy.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.WriteFileDataSessionIDCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTFileWriterServiceXPCProxy struct {
	objectivec.Object
}

// GTFileWriterServiceXPCProxyFromID constructs a [GTFileWriterServiceXPCProxy] from an objc.ID.
func GTFileWriterServiceXPCProxyFromID(id objc.ID) GTFileWriterServiceXPCProxy {
	return GTFileWriterServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTFileWriterServiceXPCProxy implements IGTFileWriterServiceXPCProxy.
var _ IGTFileWriterServiceXPCProxy = GTFileWriterServiceXPCProxy{}

// An interface definition for the [GTFileWriterServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTFileWriterServiceXPCProxy.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.WriteFileDataSessionIDCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTFileWriterServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler ErrorHandler)
	InitiateTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler ErrorHandler)
	StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler ErrorHandler)
	StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler ErrorHandler)
	WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler ErrorHandler)
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTFileWriterServiceXPCProxy
}

// Init initializes the instance.
func (g GTFileWriterServiceXPCProxy) Init() GTFileWriterServiceXPCProxy {
	rv := objc.SendIfResponds[GTFileWriterServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFileWriterServiceXPCProxy) Autorelease() GTFileWriterServiceXPCProxy {
	rv := objc.SendIfResponds[GTFileWriterServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFileWriterServiceXPCProxy creates a new GTFileWriterServiceXPCProxy instance.
func NewGTFileWriterServiceXPCProxy() GTFileWriterServiceXPCProxy {
	class := getGTFileWriterServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTFileWriterServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTFileWriterServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTFileWriterServiceXPCProxy {
	instance := getGTFileWriterServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFileWriterServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTFileWriterServiceXPCProxyFromID(rv)
}

func (g GTFileWriterServiceXPCProxy) BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler ErrorHandler) {
	_block5, _cleanup5 := NewErrorBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("beginTransferSessionWithFileEntries:basePath:toDevice:options:sessionID:completionHandler:"), entries, path, device, options, id, _block5)
}
func (g GTFileWriterServiceXPCProxy) InitiateTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block4, _cleanup4 := NewErrorBlock(handler)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("initiateTransfer:basePath:fromDevice:options:completionHandler:"), transfer, path, device, options, _block4)
}
func (g GTFileWriterServiceXPCProxy) StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block4, _cleanup4 := NewErrorBlock(handler)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("startTransfer:basePath:fromDevice:options:completionHandler:"), transfer, path, device, options, _block4)
}
func (g GTFileWriterServiceXPCProxy) StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block5, _cleanup5 := NewErrorBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("startTransfer:basePath:fromDevice:toDirectory:options:completionHandler:"), transfer, path, device, directory, options, _block5)
}
func (g GTFileWriterServiceXPCProxy) WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("writeFileData:sessionID:completionHandler:"), data, id, _block2)
}
func (g GTFileWriterServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTFileWriterServiceXPCProxy {
	rv := objc.SendIfResponds[GTFileWriterServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionID is a synchronous wrapper around [GTFileWriterServiceXPCProxy.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFileWriterServiceXPCProxy) BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionID(ctx context.Context, entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries, path, device, options, id, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// InitiateTransferBasePathFromDeviceOptions is a synchronous wrapper around [GTFileWriterServiceXPCProxy.InitiateTransferBasePathFromDeviceOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFileWriterServiceXPCProxy) InitiateTransferBasePathFromDeviceOptions(ctx context.Context, transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.InitiateTransferBasePathFromDeviceOptionsCompletionHandler(transfer, path, device, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// StartTransferBasePathFromDeviceOptions is a synchronous wrapper around [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFileWriterServiceXPCProxy) StartTransferBasePathFromDeviceOptions(ctx context.Context, transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer, path, device, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// StartTransferBasePathFromDeviceToDirectoryOptions is a synchronous wrapper around [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFileWriterServiceXPCProxy) StartTransferBasePathFromDeviceToDirectoryOptions(ctx context.Context, transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer, path, device, directory, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// WriteFileDataSessionID is a synchronous wrapper around [GTFileWriterServiceXPCProxy.WriteFileDataSessionIDCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTFileWriterServiceXPCProxy) WriteFileDataSessionID(ctx context.Context, data objectivec.IObject, id uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.WriteFileDataSessionIDCompletionHandler(data, id, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

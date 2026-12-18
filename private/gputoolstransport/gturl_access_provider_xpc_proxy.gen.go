// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTURLAccessProviderXPCProxy] class.
var (
	_GTURLAccessProviderXPCProxyClass     GTURLAccessProviderXPCProxyClass
	_GTURLAccessProviderXPCProxyClassOnce sync.Once
)

func getGTURLAccessProviderXPCProxyClass() GTURLAccessProviderXPCProxyClass {
	_GTURLAccessProviderXPCProxyClassOnce.Do(func() {
		_GTURLAccessProviderXPCProxyClass = GTURLAccessProviderXPCProxyClass{class: objc.GetClass("GTURLAccessProviderXPCProxy")}
	})
	return _GTURLAccessProviderXPCProxyClass
}

// GetGTURLAccessProviderXPCProxyClass returns the class object for GTURLAccessProviderXPCProxy.
func GetGTURLAccessProviderXPCProxyClass() GTURLAccessProviderXPCProxyClass {
	return getGTURLAccessProviderXPCProxyClass()
}

type GTURLAccessProviderXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTURLAccessProviderXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTURLAccessProviderXPCProxyClass) Alloc() GTURLAccessProviderXPCProxy {
	rv := objc.SendIfResponds[GTURLAccessProviderXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceDirectoryCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.MakeURL]
//   - [GTURLAccessProviderXPCProxy.SecurityScopedURLFromSandboxIDCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.TransferIdentifierToDeviceCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.UrlForPath]
//   - [GTURLAccessProviderXPCProxy.InitWithConnectionRemoteProperties]
type GTURLAccessProviderXPCProxy struct {
	objectivec.Object
}

// GTURLAccessProviderXPCProxyFromID constructs a [GTURLAccessProviderXPCProxy] from an objc.ID.
func GTURLAccessProviderXPCProxyFromID(id objc.ID) GTURLAccessProviderXPCProxy {
	return GTURLAccessProviderXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTURLAccessProviderXPCProxy implements IGTURLAccessProviderXPCProxy.
var _ IGTURLAccessProviderXPCProxy = GTURLAccessProviderXPCProxy{}

// An interface definition for the [GTURLAccessProviderXPCProxy] class.
//
// # Methods
//
//   - [IGTURLAccessProviderXPCProxy.CopyIdentifierToDeviceCompletionHandler]
//   - [IGTURLAccessProviderXPCProxy.CopyIdentifierToDeviceDirectoryCompletionHandler]
//   - [IGTURLAccessProviderXPCProxy.MakeURL]
//   - [IGTURLAccessProviderXPCProxy.SecurityScopedURLFromSandboxIDCompletionHandler]
//   - [IGTURLAccessProviderXPCProxy.TransferIdentifierToDeviceCompletionHandler]
//   - [IGTURLAccessProviderXPCProxy.UrlForPath]
//   - [IGTURLAccessProviderXPCProxy.InitWithConnectionRemoteProperties]
type IGTURLAccessProviderXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	CopyIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler ErrorHandler)
	CopyIdentifierToDeviceDirectoryCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, handler ErrorHandler)
	MakeURL(url foundation.NSURL) objectivec.IObject
	SecurityScopedURLFromSandboxIDCompletionHandler(id objectivec.IObject, handler ErrorHandler)
	TransferIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler ErrorHandler)
	UrlForPath(path objectivec.IObject) objectivec.IObject
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTURLAccessProviderXPCProxy
}

// Init initializes the instance.
func (g GTURLAccessProviderXPCProxy) Init() GTURLAccessProviderXPCProxy {
	rv := objc.SendIfResponds[GTURLAccessProviderXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTURLAccessProviderXPCProxy) Autorelease() GTURLAccessProviderXPCProxy {
	rv := objc.SendIfResponds[GTURLAccessProviderXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTURLAccessProviderXPCProxy creates a new GTURLAccessProviderXPCProxy instance.
func NewGTURLAccessProviderXPCProxy() GTURLAccessProviderXPCProxy {
	class := getGTURLAccessProviderXPCProxyClass()
	rv := objc.SendIfResponds[GTURLAccessProviderXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTURLAccessProviderXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTURLAccessProviderXPCProxy {
	instance := getGTURLAccessProviderXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTURLAccessProviderXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTURLAccessProviderXPCProxyFromID(rv)
}

func (g GTURLAccessProviderXPCProxy) CopyIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("copyIdentifier:toDevice:completionHandler:"), identifier, device, _block2)
}
func (g GTURLAccessProviderXPCProxy) CopyIdentifierToDeviceDirectoryCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("copyIdentifier:toDevice:directory:completionHandler:"), identifier, device, directory, _block3)
}
func (g GTURLAccessProviderXPCProxy) MakeURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("makeURL:"), url)
	return objectivec.Object{ID: rv}
}
func (g GTURLAccessProviderXPCProxy) SecurityScopedURLFromSandboxIDCompletionHandler(id objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("securityScopedURLFromSandboxID:completionHandler:"), id, _block1)
}
func (g GTURLAccessProviderXPCProxy) TransferIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("transferIdentifier:toDevice:completionHandler:"), identifier, device, _block2)
}
func (g GTURLAccessProviderXPCProxy) UrlForPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("urlForPath:"), path)
	return objectivec.Object{ID: rv}
}
func (g GTURLAccessProviderXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTURLAccessProviderXPCProxy {
	rv := objc.SendIfResponds[GTURLAccessProviderXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// CopyIdentifierToDevice is a synchronous wrapper around [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTURLAccessProviderXPCProxy) CopyIdentifierToDevice(ctx context.Context, identifier objectivec.IObject, device objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.CopyIdentifierToDeviceCompletionHandler(identifier, device, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// CopyIdentifierToDeviceDirectory is a synchronous wrapper around [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceDirectoryCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTURLAccessProviderXPCProxy) CopyIdentifierToDeviceDirectory(ctx context.Context, identifier objectivec.IObject, device objectivec.IObject, directory objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.CopyIdentifierToDeviceDirectoryCompletionHandler(identifier, device, directory, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SecurityScopedURLFromSandboxID is a synchronous wrapper around [GTURLAccessProviderXPCProxy.SecurityScopedURLFromSandboxIDCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTURLAccessProviderXPCProxy) SecurityScopedURLFromSandboxID(ctx context.Context, id objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.SecurityScopedURLFromSandboxIDCompletionHandler(id, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// TransferIdentifierToDevice is a synchronous wrapper around [GTURLAccessProviderXPCProxy.TransferIdentifierToDeviceCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTURLAccessProviderXPCProxy) TransferIdentifierToDevice(ctx context.Context, identifier objectivec.IObject, device objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.TransferIdentifierToDeviceCompletionHandler(identifier, device, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

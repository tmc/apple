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

// The class instance for the [GTServiceProviderXPCProxy] class.
var (
	_GTServiceProviderXPCProxyClass     GTServiceProviderXPCProxyClass
	_GTServiceProviderXPCProxyClassOnce sync.Once
)

func getGTServiceProviderXPCProxyClass() GTServiceProviderXPCProxyClass {
	_GTServiceProviderXPCProxyClassOnce.Do(func() {
		_GTServiceProviderXPCProxyClass = GTServiceProviderXPCProxyClass{class: objc.GetClass("GTServiceProviderXPCProxy")}
	})
	return _GTServiceProviderXPCProxyClass
}

// GetGTServiceProviderXPCProxyClass returns the class object for GTServiceProviderXPCProxy.
func GetGTServiceProviderXPCProxyClass() GTServiceProviderXPCProxyClass {
	return getGTServiceProviderXPCProxyClass()
}

type GTServiceProviderXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTServiceProviderXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTServiceProviderXPCProxyClass) Alloc() GTServiceProviderXPCProxy {
	rv := objc.SendIfResponds[GTServiceProviderXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTServiceProviderXPCProxy.AllServices]
//   - [GTServiceProviderXPCProxy.DeregisterObserver]
//   - [GTServiceProviderXPCProxy.DeregisterService]
//   - [GTServiceProviderXPCProxy.RegisterObserver]
//   - [GTServiceProviderXPCProxy.RegisterServiceForProcess]
//   - [GTServiceProviderXPCProxy.WaitForServiceCompletionHandler]
//   - [GTServiceProviderXPCProxy.WaitForServiceError]
//   - [GTServiceProviderXPCProxy.InitWithConnectionRemoteProperties]
type GTServiceProviderXPCProxy struct {
	objectivec.Object
}

// GTServiceProviderXPCProxyFromID constructs a [GTServiceProviderXPCProxy] from an objc.ID.
func GTServiceProviderXPCProxyFromID(id objc.ID) GTServiceProviderXPCProxy {
	return GTServiceProviderXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTServiceProviderXPCProxy implements IGTServiceProviderXPCProxy.
var _ IGTServiceProviderXPCProxy = GTServiceProviderXPCProxy{}

// An interface definition for the [GTServiceProviderXPCProxy] class.
//
// # Methods
//
//   - [IGTServiceProviderXPCProxy.AllServices]
//   - [IGTServiceProviderXPCProxy.DeregisterObserver]
//   - [IGTServiceProviderXPCProxy.DeregisterService]
//   - [IGTServiceProviderXPCProxy.RegisterObserver]
//   - [IGTServiceProviderXPCProxy.RegisterServiceForProcess]
//   - [IGTServiceProviderXPCProxy.WaitForServiceCompletionHandler]
//   - [IGTServiceProviderXPCProxy.WaitForServiceError]
//   - [IGTServiceProviderXPCProxy.InitWithConnectionRemoteProperties]
type IGTServiceProviderXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	AllServices() objectivec.IObject
	DeregisterObserver(observer uint64)
	DeregisterService(service uint64)
	RegisterObserver(observer objectivec.IObject) uint64
	RegisterServiceForProcess(service objectivec.IObject, process objectivec.IObject)
	WaitForServiceCompletionHandler(service objectivec.IObject, handler ErrorHandler)
	WaitForServiceError(service objectivec.IObject) (bool, error)
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTServiceProviderXPCProxy
}

// Init initializes the instance.
func (g GTServiceProviderXPCProxy) Init() GTServiceProviderXPCProxy {
	rv := objc.SendIfResponds[GTServiceProviderXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTServiceProviderXPCProxy) Autorelease() GTServiceProviderXPCProxy {
	rv := objc.SendIfResponds[GTServiceProviderXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTServiceProviderXPCProxy creates a new GTServiceProviderXPCProxy instance.
func NewGTServiceProviderXPCProxy() GTServiceProviderXPCProxy {
	class := getGTServiceProviderXPCProxyClass()
	rv := objc.SendIfResponds[GTServiceProviderXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTServiceProviderXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTServiceProviderXPCProxy {
	instance := getGTServiceProviderXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTServiceProviderXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTServiceProviderXPCProxyFromID(rv)
}

func (g GTServiceProviderXPCProxy) AllServices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allServices"))
	return objectivec.Object{ID: rv}
}
func (g GTServiceProviderXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTServiceProviderXPCProxy) DeregisterService(service uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterService:"), service)
}
func (g GTServiceProviderXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTServiceProviderXPCProxy) RegisterServiceForProcess(service objectivec.IObject, process objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerService:forProcess:"), service, process)
}
func (g GTServiceProviderXPCProxy) WaitForServiceCompletionHandler(service objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("waitForService:completionHandler:"), service, _block1)
}
func (g GTServiceProviderXPCProxy) WaitForServiceError(service objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("waitForService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("waitForService:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTServiceProviderXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTServiceProviderXPCProxy {
	rv := objc.SendIfResponds[GTServiceProviderXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// WaitForService is a synchronous wrapper around [GTServiceProviderXPCProxy.WaitForServiceCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTServiceProviderXPCProxy) WaitForService(ctx context.Context, service objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.WaitForServiceCompletionHandler(service, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

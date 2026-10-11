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
//   - [GTServiceProviderXPCProxy.RegisterObserver]
//   - [GTServiceProviderXPCProxy.DeregisterService]
//   - [GTServiceProviderXPCProxy.DeregisterObserver]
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
//   - [IGTServiceProviderXPCProxy.RegisterObserver]
//   - [IGTServiceProviderXPCProxy.DeregisterService]
//   - [IGTServiceProviderXPCProxy.DeregisterObserver]
//   - [IGTServiceProviderXPCProxy.RegisterServiceForProcess]
//   - [IGTServiceProviderXPCProxy.WaitForServiceCompletionHandler]
//   - [IGTServiceProviderXPCProxy.WaitForServiceError]
//   - [IGTServiceProviderXPCProxy.InitWithConnectionRemoteProperties]
type IGTServiceProviderXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	AllServices() objectivec.IObject
	RegisterObserver(observer objectivec.IObject) uint64
	DeregisterService(service uint64)
	DeregisterObserver(observer uint64)
	RegisterServiceForProcess(service objectivec.IObject, process objectivec.IObject)
	WaitForServiceCompletionHandler(service objectivec.IObject, handler unsafe.Pointer)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTServiceProviderXPCProxyFromID(rv)
}

func (g GTServiceProviderXPCProxy) AllServices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allServices"))
	return objectivec.Object{ID: rv}
}
func (g GTServiceProviderXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTServiceProviderXPCProxy) DeregisterService(service uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterService:"), service)
}
func (g GTServiceProviderXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTServiceProviderXPCProxy) RegisterServiceForProcess(service objectivec.IObject, process objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("registerService:forProcess:"), service, process)
}
func (g GTServiceProviderXPCProxy) WaitForServiceCompletionHandler(service objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("waitForService:completionHandler:"), service, handler)
}
func (g GTServiceProviderXPCProxy) WaitForServiceError(service objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](g.ID, objc.Sel("waitForService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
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

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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

	CopyIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler unsafe.Pointer)
	CopyIdentifierToDeviceDirectoryCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, handler unsafe.Pointer)
	MakeURL(url foundation.NSURL) objectivec.IObject
	SecurityScopedURLFromSandboxIDCompletionHandler(id objectivec.IObject, handler unsafe.Pointer)
	TransferIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler unsafe.Pointer)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTURLAccessProviderXPCProxyFromID(rv)
}

func (g GTURLAccessProviderXPCProxy) CopyIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("copyIdentifier:toDevice:completionHandler:"), identifier, device, handler)
}
func (g GTURLAccessProviderXPCProxy) CopyIdentifierToDeviceDirectoryCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("copyIdentifier:toDevice:directory:completionHandler:"), identifier, device, directory, handler)
}
func (g GTURLAccessProviderXPCProxy) MakeURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("makeURL:"), url)
	return objectivec.Object{ID: rv}
}
func (g GTURLAccessProviderXPCProxy) SecurityScopedURLFromSandboxIDCompletionHandler(id objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("securityScopedURLFromSandboxID:completionHandler:"), id, handler)
}
func (g GTURLAccessProviderXPCProxy) TransferIdentifierToDeviceCompletionHandler(identifier objectivec.IObject, device objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("transferIdentifier:toDevice:completionHandler:"), identifier, device, handler)
}
func (g GTURLAccessProviderXPCProxy) UrlForPath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("urlForPath:"), path)
	return objectivec.Object{ID: rv}
}
func (g GTURLAccessProviderXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTURLAccessProviderXPCProxy {
	rv := objc.SendIfResponds[GTURLAccessProviderXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

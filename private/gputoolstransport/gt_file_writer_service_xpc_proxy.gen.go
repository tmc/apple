// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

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
//   - [GTFileWriterServiceXPCProxy.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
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
//   - [IGTFileWriterServiceXPCProxy.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.WriteFileDataSessionIDCompletionHandler]
//   - [IGTFileWriterServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTFileWriterServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	InitiateTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) GTFileWriterServiceXPCProxy
	BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler unsafe.Pointer)
	StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer)
	StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer)
	WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler unsafe.Pointer)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTFileWriterServiceXPCProxyFromID(rv)
}

func (g GTFileWriterServiceXPCProxy) InitiateTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) GTFileWriterServiceXPCProxy {
	rv := objc.SendIfResponds[GTFileWriterServiceXPCProxy](g.ID, objc.Sel("initiateTransfer:basePath:fromDevice:options:completionHandler:"), transfer, path, device, options, handler)
	return rv
}
func (g GTFileWriterServiceXPCProxy) BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("beginTransferSessionWithFileEntries:basePath:toDevice:options:sessionID:completionHandler:"), entries, path, device, options, id, handler)
}
func (g GTFileWriterServiceXPCProxy) StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("startTransfer:basePath:fromDevice:options:completionHandler:"), transfer, path, device, options, handler)
}
func (g GTFileWriterServiceXPCProxy) StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("startTransfer:basePath:fromDevice:toDirectory:options:completionHandler:"), transfer, path, device, directory, options, handler)
}
func (g GTFileWriterServiceXPCProxy) WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("writeFileData:sessionID:completionHandler:"), data, id, handler)
}
func (g GTFileWriterServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTFileWriterServiceXPCProxy {
	rv := objc.SendIfResponds[GTFileWriterServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTLoopbackServiceXPCProxy] class.
var (
	_GTLoopbackServiceXPCProxyClass     GTLoopbackServiceXPCProxyClass
	_GTLoopbackServiceXPCProxyClassOnce sync.Once
)

func getGTLoopbackServiceXPCProxyClass() GTLoopbackServiceXPCProxyClass {
	_GTLoopbackServiceXPCProxyClassOnce.Do(func() {
		_GTLoopbackServiceXPCProxyClass = GTLoopbackServiceXPCProxyClass{class: objc.GetClass("GTLoopbackServiceXPCProxy")}
	})
	return _GTLoopbackServiceXPCProxyClass
}

// GetGTLoopbackServiceXPCProxyClass returns the class object for GTLoopbackServiceXPCProxy.
func GetGTLoopbackServiceXPCProxyClass() GTLoopbackServiceXPCProxyClass {
	return getGTLoopbackServiceXPCProxyClass()
}

type GTLoopbackServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTLoopbackServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTLoopbackServiceXPCProxyClass) Alloc() GTLoopbackServiceXPCProxy {
	rv := objc.SendIfResponds[GTLoopbackServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTLoopbackServiceXPCProxy.Echo]
//   - [GTLoopbackServiceXPCProxy.EchoCompletionHandler]
//   - [GTLoopbackServiceXPCProxy.EchoRepeatCallback]
//   - [GTLoopbackServiceXPCProxy.EchoRepeatCallbackComplete]
//   - [GTLoopbackServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTLoopbackServiceXPCProxy struct {
	objectivec.Object
}

// GTLoopbackServiceXPCProxyFromID constructs a [GTLoopbackServiceXPCProxy] from an objc.ID.
func GTLoopbackServiceXPCProxyFromID(id objc.ID) GTLoopbackServiceXPCProxy {
	return GTLoopbackServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTLoopbackServiceXPCProxy implements IGTLoopbackServiceXPCProxy.
var _ IGTLoopbackServiceXPCProxy = GTLoopbackServiceXPCProxy{}

// An interface definition for the [GTLoopbackServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTLoopbackServiceXPCProxy.Echo]
//   - [IGTLoopbackServiceXPCProxy.EchoCompletionHandler]
//   - [IGTLoopbackServiceXPCProxy.EchoRepeatCallback]
//   - [IGTLoopbackServiceXPCProxy.EchoRepeatCallbackComplete]
//   - [IGTLoopbackServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTLoopbackServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	Echo(echo objectivec.IObject) objectivec.IObject
	EchoCompletionHandler(echo objectivec.IObject, handler unsafe.Pointer)
	EchoRepeatCallback(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer)
	EchoRepeatCallbackComplete(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer, complete unsafe.Pointer)
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTLoopbackServiceXPCProxy
}

// Init initializes the instance.
func (g GTLoopbackServiceXPCProxy) Init() GTLoopbackServiceXPCProxy {
	rv := objc.SendIfResponds[GTLoopbackServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTLoopbackServiceXPCProxy) Autorelease() GTLoopbackServiceXPCProxy {
	rv := objc.SendIfResponds[GTLoopbackServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTLoopbackServiceXPCProxy creates a new GTLoopbackServiceXPCProxy instance.
func NewGTLoopbackServiceXPCProxy() GTLoopbackServiceXPCProxy {
	class := getGTLoopbackServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTLoopbackServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTLoopbackServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTLoopbackServiceXPCProxy {
	instance := getGTLoopbackServiceXPCProxyClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTLoopbackServiceXPCProxyFromID(rv)
}

func (g GTLoopbackServiceXPCProxy) Echo(echo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("echo:"), echo)
	return objectivec.Object{ID: rv}
}
func (g GTLoopbackServiceXPCProxy) EchoCompletionHandler(echo objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("echo:completionHandler:"), echo, handler)
}
func (g GTLoopbackServiceXPCProxy) EchoRepeatCallback(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("echo:repeat:callback:"), echo, repeat, callback)
}
func (g GTLoopbackServiceXPCProxy) EchoRepeatCallbackComplete(echo objectivec.IObject, repeat uint64, callback unsafe.Pointer, complete unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("echo:repeat:callback:complete:"), echo, repeat, callback, complete)
}
func (g GTLoopbackServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTLoopbackServiceXPCProxy {
	rv := objc.SendIfResponds[GTLoopbackServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

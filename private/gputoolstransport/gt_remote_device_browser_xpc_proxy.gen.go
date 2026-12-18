// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTRemoteDeviceBrowserXPCProxy] class.
var (
	_GTRemoteDeviceBrowserXPCProxyClass     GTRemoteDeviceBrowserXPCProxyClass
	_GTRemoteDeviceBrowserXPCProxyClassOnce sync.Once
)

func getGTRemoteDeviceBrowserXPCProxyClass() GTRemoteDeviceBrowserXPCProxyClass {
	_GTRemoteDeviceBrowserXPCProxyClassOnce.Do(func() {
		_GTRemoteDeviceBrowserXPCProxyClass = GTRemoteDeviceBrowserXPCProxyClass{class: objc.GetClass("GTRemoteDeviceBrowserXPCProxy")}
	})
	return _GTRemoteDeviceBrowserXPCProxyClass
}

// GetGTRemoteDeviceBrowserXPCProxyClass returns the class object for GTRemoteDeviceBrowserXPCProxy.
func GetGTRemoteDeviceBrowserXPCProxyClass() GTRemoteDeviceBrowserXPCProxyClass {
	return getGTRemoteDeviceBrowserXPCProxyClass()
}

type GTRemoteDeviceBrowserXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTRemoteDeviceBrowserXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTRemoteDeviceBrowserXPCProxyClass) Alloc() GTRemoteDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTRemoteDeviceBrowserXPCProxy.AllDevices]
//   - [GTRemoteDeviceBrowserXPCProxy.DeregisterObserver]
//   - [GTRemoteDeviceBrowserXPCProxy.RegisterObserver]
//   - [GTRemoteDeviceBrowserXPCProxy.InitWithConnectionRemoteProperties]
type GTRemoteDeviceBrowserXPCProxy struct {
	objectivec.Object
}

// GTRemoteDeviceBrowserXPCProxyFromID constructs a [GTRemoteDeviceBrowserXPCProxy] from an objc.ID.
func GTRemoteDeviceBrowserXPCProxyFromID(id objc.ID) GTRemoteDeviceBrowserXPCProxy {
	return GTRemoteDeviceBrowserXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTRemoteDeviceBrowserXPCProxy implements IGTRemoteDeviceBrowserXPCProxy.
var _ IGTRemoteDeviceBrowserXPCProxy = GTRemoteDeviceBrowserXPCProxy{}

// An interface definition for the [GTRemoteDeviceBrowserXPCProxy] class.
//
// # Methods
//
//   - [IGTRemoteDeviceBrowserXPCProxy.AllDevices]
//   - [IGTRemoteDeviceBrowserXPCProxy.DeregisterObserver]
//   - [IGTRemoteDeviceBrowserXPCProxy.RegisterObserver]
//   - [IGTRemoteDeviceBrowserXPCProxy.InitWithConnectionRemoteProperties]
type IGTRemoteDeviceBrowserXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	AllDevices() objectivec.IObject
	DeregisterObserver(observer uint64)
	RegisterObserver(observer objectivec.IObject) uint64
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTRemoteDeviceBrowserXPCProxy
}

// Init initializes the instance.
func (g GTRemoteDeviceBrowserXPCProxy) Init() GTRemoteDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTRemoteDeviceBrowserXPCProxy) Autorelease() GTRemoteDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTRemoteDeviceBrowserXPCProxy creates a new GTRemoteDeviceBrowserXPCProxy instance.
func NewGTRemoteDeviceBrowserXPCProxy() GTRemoteDeviceBrowserXPCProxy {
	class := getGTRemoteDeviceBrowserXPCProxyClass()
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTRemoteDeviceBrowserXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTRemoteDeviceBrowserXPCProxy {
	instance := getGTRemoteDeviceBrowserXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTRemoteDeviceBrowserXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTRemoteDeviceBrowserXPCProxyFromID(rv)
}

func (g GTRemoteDeviceBrowserXPCProxy) AllDevices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allDevices"))
	return objectivec.Object{ID: rv}
}
func (g GTRemoteDeviceBrowserXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTRemoteDeviceBrowserXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTRemoteDeviceBrowserXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTRemoteDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

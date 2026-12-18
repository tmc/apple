// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCoreAICaptureServiceXPCProxy] class.
var (
	_GTCoreAICaptureServiceXPCProxyClass     GTCoreAICaptureServiceXPCProxyClass
	_GTCoreAICaptureServiceXPCProxyClassOnce sync.Once
)

func getGTCoreAICaptureServiceXPCProxyClass() GTCoreAICaptureServiceXPCProxyClass {
	_GTCoreAICaptureServiceXPCProxyClassOnce.Do(func() {
		_GTCoreAICaptureServiceXPCProxyClass = GTCoreAICaptureServiceXPCProxyClass{class: objc.GetClass("GTCoreAICaptureServiceXPCProxy")}
	})
	return _GTCoreAICaptureServiceXPCProxyClass
}

// GetGTCoreAICaptureServiceXPCProxyClass returns the class object for GTCoreAICaptureServiceXPCProxy.
func GetGTCoreAICaptureServiceXPCProxyClass() GTCoreAICaptureServiceXPCProxyClass {
	return getGTCoreAICaptureServiceXPCProxyClass()
}

type GTCoreAICaptureServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCoreAICaptureServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCoreAICaptureServiceXPCProxyClass) Alloc() GTCoreAICaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTCoreAICaptureServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCoreAICaptureServiceXPCProxy.DeregisterObserver]
//   - [GTCoreAICaptureServiceXPCProxy.RegisterObserver]
//   - [GTCoreAICaptureServiceXPCProxy.StartCaptureWithDescriptorError]
//   - [GTCoreAICaptureServiceXPCProxy.StopCapture]
//   - [GTCoreAICaptureServiceXPCProxy.InitWithConnectionServiceInfo]
type GTCoreAICaptureServiceXPCProxy struct {
	objectivec.Object
}

// GTCoreAICaptureServiceXPCProxyFromID constructs a [GTCoreAICaptureServiceXPCProxy] from an objc.ID.
func GTCoreAICaptureServiceXPCProxyFromID(id objc.ID) GTCoreAICaptureServiceXPCProxy {
	return GTCoreAICaptureServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTCoreAICaptureServiceXPCProxy implements IGTCoreAICaptureServiceXPCProxy.
var _ IGTCoreAICaptureServiceXPCProxy = GTCoreAICaptureServiceXPCProxy{}

// An interface definition for the [GTCoreAICaptureServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTCoreAICaptureServiceXPCProxy.DeregisterObserver]
//   - [IGTCoreAICaptureServiceXPCProxy.RegisterObserver]
//   - [IGTCoreAICaptureServiceXPCProxy.StartCaptureWithDescriptorError]
//   - [IGTCoreAICaptureServiceXPCProxy.StopCapture]
//   - [IGTCoreAICaptureServiceXPCProxy.InitWithConnectionServiceInfo]
type IGTCoreAICaptureServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DeregisterObserver(observer uint64)
	RegisterObserver(observer objectivec.IObject) uint64
	StartCaptureWithDescriptorError(descriptor objectivec.IObject) (uint64, error)
	StopCapture()
	InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTCoreAICaptureServiceXPCProxy
}

// Init initializes the instance.
func (g GTCoreAICaptureServiceXPCProxy) Init() GTCoreAICaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTCoreAICaptureServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCoreAICaptureServiceXPCProxy) Autorelease() GTCoreAICaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTCoreAICaptureServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCoreAICaptureServiceXPCProxy creates a new GTCoreAICaptureServiceXPCProxy instance.
func NewGTCoreAICaptureServiceXPCProxy() GTCoreAICaptureServiceXPCProxy {
	class := getGTCoreAICaptureServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTCoreAICaptureServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCoreAICaptureServiceXPCProxyWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTCoreAICaptureServiceXPCProxy {
	instance := getGTCoreAICaptureServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:serviceInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCoreAICaptureServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return GTCoreAICaptureServiceXPCProxyFromID(rv)
}

func (g GTCoreAICaptureServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTCoreAICaptureServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTCoreAICaptureServiceXPCProxy) StartCaptureWithDescriptorError(descriptor objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("startCaptureWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTCoreAICaptureServiceXPCProxy) StopCapture() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stopCapture"))
}
func (g GTCoreAICaptureServiceXPCProxy) InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTCoreAICaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTCoreAICaptureServiceXPCProxy](g.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return rv
}

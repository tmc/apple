// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTODIECaptureServiceXPCProxy] class.
var (
	_GTODIECaptureServiceXPCProxyClass     GTODIECaptureServiceXPCProxyClass
	_GTODIECaptureServiceXPCProxyClassOnce sync.Once
)

func getGTODIECaptureServiceXPCProxyClass() GTODIECaptureServiceXPCProxyClass {
	_GTODIECaptureServiceXPCProxyClassOnce.Do(func() {
		_GTODIECaptureServiceXPCProxyClass = GTODIECaptureServiceXPCProxyClass{class: objc.GetClass("GTODIECaptureServiceXPCProxy")}
	})
	return _GTODIECaptureServiceXPCProxyClass
}

// GetGTODIECaptureServiceXPCProxyClass returns the class object for GTODIECaptureServiceXPCProxy.
func GetGTODIECaptureServiceXPCProxyClass() GTODIECaptureServiceXPCProxyClass {
	return getGTODIECaptureServiceXPCProxyClass()
}

type GTODIECaptureServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTODIECaptureServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTODIECaptureServiceXPCProxyClass) Alloc() GTODIECaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTODIECaptureServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTODIECaptureServiceXPCProxy.DeregisterObserver]
//   - [GTODIECaptureServiceXPCProxy.RegisterObserver]
//   - [GTODIECaptureServiceXPCProxy.StartCaptureWithDescriptorError]
//   - [GTODIECaptureServiceXPCProxy.StopCapture]
//   - [GTODIECaptureServiceXPCProxy.InitWithConnectionServiceInfo]
type GTODIECaptureServiceXPCProxy struct {
	objectivec.Object
}

// GTODIECaptureServiceXPCProxyFromID constructs a [GTODIECaptureServiceXPCProxy] from an objc.ID.
func GTODIECaptureServiceXPCProxyFromID(id objc.ID) GTODIECaptureServiceXPCProxy {
	return GTODIECaptureServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTODIECaptureServiceXPCProxy implements IGTODIECaptureServiceXPCProxy.
var _ IGTODIECaptureServiceXPCProxy = GTODIECaptureServiceXPCProxy{}

// An interface definition for the [GTODIECaptureServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTODIECaptureServiceXPCProxy.DeregisterObserver]
//   - [IGTODIECaptureServiceXPCProxy.RegisterObserver]
//   - [IGTODIECaptureServiceXPCProxy.StartCaptureWithDescriptorError]
//   - [IGTODIECaptureServiceXPCProxy.StopCapture]
//   - [IGTODIECaptureServiceXPCProxy.InitWithConnectionServiceInfo]
type IGTODIECaptureServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DeregisterObserver(observer uint64)
	RegisterObserver(observer objectivec.IObject) uint64
	StartCaptureWithDescriptorError(descriptor objectivec.IObject) (uint64, error)
	StopCapture()
	InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTODIECaptureServiceXPCProxy
}

// Init initializes the instance.
func (g GTODIECaptureServiceXPCProxy) Init() GTODIECaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTODIECaptureServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTODIECaptureServiceXPCProxy) Autorelease() GTODIECaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTODIECaptureServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTODIECaptureServiceXPCProxy creates a new GTODIECaptureServiceXPCProxy instance.
func NewGTODIECaptureServiceXPCProxy() GTODIECaptureServiceXPCProxy {
	class := getGTODIECaptureServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTODIECaptureServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTODIECaptureServiceXPCProxyWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTODIECaptureServiceXPCProxy {
	instance := getGTODIECaptureServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:serviceInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTODIECaptureServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return GTODIECaptureServiceXPCProxyFromID(rv)
}

func (g GTODIECaptureServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTODIECaptureServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTODIECaptureServiceXPCProxy) StartCaptureWithDescriptorError(descriptor objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("startCaptureWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (g GTODIECaptureServiceXPCProxy) StopCapture() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stopCapture"))
}
func (g GTODIECaptureServiceXPCProxy) InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTODIECaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTODIECaptureServiceXPCProxy](g.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return rv
}

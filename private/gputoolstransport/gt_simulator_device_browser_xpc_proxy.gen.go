// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTSimulatorDeviceBrowserXPCProxy] class.
var (
	_GTSimulatorDeviceBrowserXPCProxyClass     GTSimulatorDeviceBrowserXPCProxyClass
	_GTSimulatorDeviceBrowserXPCProxyClassOnce sync.Once
)

func getGTSimulatorDeviceBrowserXPCProxyClass() GTSimulatorDeviceBrowserXPCProxyClass {
	_GTSimulatorDeviceBrowserXPCProxyClassOnce.Do(func() {
		_GTSimulatorDeviceBrowserXPCProxyClass = GTSimulatorDeviceBrowserXPCProxyClass{class: objc.GetClass("GTSimulatorDeviceBrowserXPCProxy")}
	})
	return _GTSimulatorDeviceBrowserXPCProxyClass
}

// GetGTSimulatorDeviceBrowserXPCProxyClass returns the class object for GTSimulatorDeviceBrowserXPCProxy.
func GetGTSimulatorDeviceBrowserXPCProxyClass() GTSimulatorDeviceBrowserXPCProxyClass {
	return getGTSimulatorDeviceBrowserXPCProxyClass()
}

type GTSimulatorDeviceBrowserXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTSimulatorDeviceBrowserXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTSimulatorDeviceBrowserXPCProxyClass) Alloc() GTSimulatorDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTSimulatorDeviceBrowserXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTSimulatorDeviceBrowserXPCProxy.DevicePropertiesError]
//   - [GTSimulatorDeviceBrowserXPCProxy.IsSimulatorDevice]
//   - [GTSimulatorDeviceBrowserXPCProxy.InitWithConnectionRemoteProperties]
type GTSimulatorDeviceBrowserXPCProxy struct {
	objectivec.Object
}

// GTSimulatorDeviceBrowserXPCProxyFromID constructs a [GTSimulatorDeviceBrowserXPCProxy] from an objc.ID.
func GTSimulatorDeviceBrowserXPCProxyFromID(id objc.ID) GTSimulatorDeviceBrowserXPCProxy {
	return GTSimulatorDeviceBrowserXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTSimulatorDeviceBrowserXPCProxy implements IGTSimulatorDeviceBrowserXPCProxy.
var _ IGTSimulatorDeviceBrowserXPCProxy = GTSimulatorDeviceBrowserXPCProxy{}

// An interface definition for the [GTSimulatorDeviceBrowserXPCProxy] class.
//
// # Methods
//
//   - [IGTSimulatorDeviceBrowserXPCProxy.DevicePropertiesError]
//   - [IGTSimulatorDeviceBrowserXPCProxy.IsSimulatorDevice]
//   - [IGTSimulatorDeviceBrowserXPCProxy.InitWithConnectionRemoteProperties]
type IGTSimulatorDeviceBrowserXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DevicePropertiesError(properties objectivec.IObject) (objectivec.IObject, error)
	IsSimulatorDevice(device objectivec.IObject) bool
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTSimulatorDeviceBrowserXPCProxy
}

// Init initializes the instance.
func (g GTSimulatorDeviceBrowserXPCProxy) Init() GTSimulatorDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTSimulatorDeviceBrowserXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTSimulatorDeviceBrowserXPCProxy) Autorelease() GTSimulatorDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTSimulatorDeviceBrowserXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTSimulatorDeviceBrowserXPCProxy creates a new GTSimulatorDeviceBrowserXPCProxy instance.
func NewGTSimulatorDeviceBrowserXPCProxy() GTSimulatorDeviceBrowserXPCProxy {
	class := getGTSimulatorDeviceBrowserXPCProxyClass()
	rv := objc.SendIfResponds[GTSimulatorDeviceBrowserXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTSimulatorDeviceBrowserXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTSimulatorDeviceBrowserXPCProxy {
	instance := getGTSimulatorDeviceBrowserXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTSimulatorDeviceBrowserXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTSimulatorDeviceBrowserXPCProxyFromID(rv)
}

func (g GTSimulatorDeviceBrowserXPCProxy) DevicePropertiesError(properties objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceProperties:error:"), properties, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTSimulatorDeviceBrowserXPCProxy) IsSimulatorDevice(device objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isSimulatorDevice:"), device)
	return rv
}
func (g GTSimulatorDeviceBrowserXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTSimulatorDeviceBrowserXPCProxy {
	rv := objc.SendIfResponds[GTSimulatorDeviceBrowserXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

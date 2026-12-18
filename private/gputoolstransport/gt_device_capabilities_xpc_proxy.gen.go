// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDeviceCapabilitiesXPCProxy] class.
var (
	_GTDeviceCapabilitiesXPCProxyClass     GTDeviceCapabilitiesXPCProxyClass
	_GTDeviceCapabilitiesXPCProxyClassOnce sync.Once
)

func getGTDeviceCapabilitiesXPCProxyClass() GTDeviceCapabilitiesXPCProxyClass {
	_GTDeviceCapabilitiesXPCProxyClassOnce.Do(func() {
		_GTDeviceCapabilitiesXPCProxyClass = GTDeviceCapabilitiesXPCProxyClass{class: objc.GetClass("GTDeviceCapabilitiesXPCProxy")}
	})
	return _GTDeviceCapabilitiesXPCProxyClass
}

// GetGTDeviceCapabilitiesXPCProxyClass returns the class object for GTDeviceCapabilitiesXPCProxy.
func GetGTDeviceCapabilitiesXPCProxyClass() GTDeviceCapabilitiesXPCProxyClass {
	return getGTDeviceCapabilitiesXPCProxyClass()
}

type GTDeviceCapabilitiesXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDeviceCapabilitiesXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDeviceCapabilitiesXPCProxyClass) Alloc() GTDeviceCapabilitiesXPCProxy {
	rv := objc.SendIfResponds[GTDeviceCapabilitiesXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDeviceCapabilitiesXPCProxy.DaemonDeviceCapabilities]
//   - [GTDeviceCapabilitiesXPCProxy.DeviceCompatibilityCapabilitiesWithHeapDescriptors]
//   - [GTDeviceCapabilitiesXPCProxy.GpuToolsVersionQuery]
//   - [GTDeviceCapabilitiesXPCProxy.InferiorEnvironment]
//   - [GTDeviceCapabilitiesXPCProxy.InitWithConnectionRemoteProperties]
type GTDeviceCapabilitiesXPCProxy struct {
	objectivec.Object
}

// GTDeviceCapabilitiesXPCProxyFromID constructs a [GTDeviceCapabilitiesXPCProxy] from an objc.ID.
func GTDeviceCapabilitiesXPCProxyFromID(id objc.ID) GTDeviceCapabilitiesXPCProxy {
	return GTDeviceCapabilitiesXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTDeviceCapabilitiesXPCProxy implements IGTDeviceCapabilitiesXPCProxy.
var _ IGTDeviceCapabilitiesXPCProxy = GTDeviceCapabilitiesXPCProxy{}

// An interface definition for the [GTDeviceCapabilitiesXPCProxy] class.
//
// # Methods
//
//   - [IGTDeviceCapabilitiesXPCProxy.DaemonDeviceCapabilities]
//   - [IGTDeviceCapabilitiesXPCProxy.DeviceCompatibilityCapabilitiesWithHeapDescriptors]
//   - [IGTDeviceCapabilitiesXPCProxy.GpuToolsVersionQuery]
//   - [IGTDeviceCapabilitiesXPCProxy.InferiorEnvironment]
//   - [IGTDeviceCapabilitiesXPCProxy.InitWithConnectionRemoteProperties]
type IGTDeviceCapabilitiesXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DaemonDeviceCapabilities() objectivec.IObject
	DeviceCompatibilityCapabilitiesWithHeapDescriptors(descriptors objectivec.IObject) objectivec.IObject
	GpuToolsVersionQuery() objectivec.IObject
	InferiorEnvironment(environment objectivec.IObject) objectivec.IObject
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTDeviceCapabilitiesXPCProxy
}

// Init initializes the instance.
func (g GTDeviceCapabilitiesXPCProxy) Init() GTDeviceCapabilitiesXPCProxy {
	rv := objc.SendIfResponds[GTDeviceCapabilitiesXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDeviceCapabilitiesXPCProxy) Autorelease() GTDeviceCapabilitiesXPCProxy {
	rv := objc.SendIfResponds[GTDeviceCapabilitiesXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDeviceCapabilitiesXPCProxy creates a new GTDeviceCapabilitiesXPCProxy instance.
func NewGTDeviceCapabilitiesXPCProxy() GTDeviceCapabilitiesXPCProxy {
	class := getGTDeviceCapabilitiesXPCProxyClass()
	rv := objc.SendIfResponds[GTDeviceCapabilitiesXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDeviceCapabilitiesXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTDeviceCapabilitiesXPCProxy {
	instance := getGTDeviceCapabilitiesXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDeviceCapabilitiesXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTDeviceCapabilitiesXPCProxyFromID(rv)
}

func (g GTDeviceCapabilitiesXPCProxy) DaemonDeviceCapabilities() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("daemonDeviceCapabilities"))
	return objectivec.Object{ID: rv}
}
func (g GTDeviceCapabilitiesXPCProxy) DeviceCompatibilityCapabilitiesWithHeapDescriptors(descriptors objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceCompatibilityCapabilitiesWithHeapDescriptors:"), descriptors)
	return objectivec.Object{ID: rv}
}
func (g GTDeviceCapabilitiesXPCProxy) GpuToolsVersionQuery() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gpuToolsVersionQuery"))
	return objectivec.Object{ID: rv}
}
func (g GTDeviceCapabilitiesXPCProxy) InferiorEnvironment(environment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("inferiorEnvironment:"), environment)
	return objectivec.Object{ID: rv}
}
func (g GTDeviceCapabilitiesXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTDeviceCapabilitiesXPCProxy {
	rv := objc.SendIfResponds[GTDeviceCapabilitiesXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

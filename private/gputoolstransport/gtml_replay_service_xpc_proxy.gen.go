// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayServiceXPCProxy] class.
var (
	_GTMLReplayServiceXPCProxyClass     GTMLReplayServiceXPCProxyClass
	_GTMLReplayServiceXPCProxyClassOnce sync.Once
)

func getGTMLReplayServiceXPCProxyClass() GTMLReplayServiceXPCProxyClass {
	_GTMLReplayServiceXPCProxyClassOnce.Do(func() {
		_GTMLReplayServiceXPCProxyClass = GTMLReplayServiceXPCProxyClass{class: objc.GetClass("GTMLReplayServiceXPCProxy")}
	})
	return _GTMLReplayServiceXPCProxyClass
}

// GetGTMLReplayServiceXPCProxyClass returns the class object for GTMLReplayServiceXPCProxy.
func GetGTMLReplayServiceXPCProxyClass() GTMLReplayServiceXPCProxyClass {
	return getGTMLReplayServiceXPCProxyClass()
}

type GTMLReplayServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayServiceXPCProxyClass) Alloc() GTMLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMLReplayServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayServiceXPCProxy.DeregisterObserver]
//   - [GTMLReplayServiceXPCProxy.DeviceUDID]
//   - [GTMLReplayServiceXPCProxy.FetchDeviceCapabilities]
//   - [GTMLReplayServiceXPCProxy.FetchInputs]
//   - [GTMLReplayServiceXPCProxy.FetchIntermediates]
//   - [GTMLReplayServiceXPCProxy.FetchModelInfo]
//   - [GTMLReplayServiceXPCProxy.FetchViewerGraph]
//   - [GTMLReplayServiceXPCProxy.LoadCapture]
//   - [GTMLReplayServiceXPCProxy.LoadInference]
//   - [GTMLReplayServiceXPCProxy.LoadInputs]
//   - [GTMLReplayServiceXPCProxy.LoadModel]
//   - [GTMLReplayServiceXPCProxy.ProcessInfo]
//   - [GTMLReplayServiceXPCProxy.RegisterObserver]
//   - [GTMLReplayServiceXPCProxy.ServicePort]
//   - [GTMLReplayServiceXPCProxy.ServiceProperties]
//   - [GTMLReplayServiceXPCProxy.TerminateProcess]
//   - [GTMLReplayServiceXPCProxy.InitWithConnectionServiceInfo]
type GTMLReplayServiceXPCProxy struct {
	objectivec.Object
}

// GTMLReplayServiceXPCProxyFromID constructs a [GTMLReplayServiceXPCProxy] from an objc.ID.
func GTMLReplayServiceXPCProxyFromID(id objc.ID) GTMLReplayServiceXPCProxy {
	return GTMLReplayServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayServiceXPCProxy implements IGTMLReplayServiceXPCProxy.
var _ IGTMLReplayServiceXPCProxy = GTMLReplayServiceXPCProxy{}

// An interface definition for the [GTMLReplayServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTMLReplayServiceXPCProxy.DeregisterObserver]
//   - [IGTMLReplayServiceXPCProxy.DeviceUDID]
//   - [IGTMLReplayServiceXPCProxy.FetchDeviceCapabilities]
//   - [IGTMLReplayServiceXPCProxy.FetchInputs]
//   - [IGTMLReplayServiceXPCProxy.FetchIntermediates]
//   - [IGTMLReplayServiceXPCProxy.FetchModelInfo]
//   - [IGTMLReplayServiceXPCProxy.FetchViewerGraph]
//   - [IGTMLReplayServiceXPCProxy.LoadCapture]
//   - [IGTMLReplayServiceXPCProxy.LoadInference]
//   - [IGTMLReplayServiceXPCProxy.LoadInputs]
//   - [IGTMLReplayServiceXPCProxy.LoadModel]
//   - [IGTMLReplayServiceXPCProxy.ProcessInfo]
//   - [IGTMLReplayServiceXPCProxy.RegisterObserver]
//   - [IGTMLReplayServiceXPCProxy.ServicePort]
//   - [IGTMLReplayServiceXPCProxy.ServiceProperties]
//   - [IGTMLReplayServiceXPCProxy.TerminateProcess]
//   - [IGTMLReplayServiceXPCProxy.InitWithConnectionServiceInfo]
type IGTMLReplayServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DeregisterObserver(observer uint64)
	DeviceUDID() string
	FetchDeviceCapabilities(capabilities objectivec.IObject) objectivec.IObject
	FetchInputs(inputs objectivec.IObject) objectivec.IObject
	FetchIntermediates(intermediates objectivec.IObject) objectivec.IObject
	FetchModelInfo(info objectivec.IObject) objectivec.IObject
	FetchViewerGraph(graph objectivec.IObject) objectivec.IObject
	LoadCapture(capture objectivec.IObject) objectivec.IObject
	LoadInference(inference objectivec.IObject) objectivec.IObject
	LoadInputs(inputs objectivec.IObject) objectivec.IObject
	LoadModel(model objectivec.IObject) objectivec.IObject
	ProcessInfo() IGTProcessInfo
	RegisterObserver(observer objectivec.IObject) uint64
	ServicePort() uint64
	ServiceProperties() IGTServiceProperties
	TerminateProcess()
	InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTMLReplayServiceXPCProxy
}

// Init initializes the instance.
func (g GTMLReplayServiceXPCProxy) Init() GTMLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMLReplayServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayServiceXPCProxy) Autorelease() GTMLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMLReplayServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayServiceXPCProxy creates a new GTMLReplayServiceXPCProxy instance.
func NewGTMLReplayServiceXPCProxy() GTMLReplayServiceXPCProxy {
	class := getGTMLReplayServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTMLReplayServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayServiceXPCProxyWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTMLReplayServiceXPCProxy {
	instance := getGTMLReplayServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:serviceInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return GTMLReplayServiceXPCProxyFromID(rv)
}

func (g GTMLReplayServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTMLReplayServiceXPCProxy) FetchDeviceCapabilities(capabilities objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fetchDeviceCapabilities:"), capabilities)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) FetchInputs(inputs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fetchInputs:"), inputs)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) FetchIntermediates(intermediates objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fetchIntermediates:"), intermediates)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) FetchModelInfo(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fetchModelInfo:"), info)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) FetchViewerGraph(graph objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fetchViewerGraph:"), graph)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) LoadCapture(capture objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("loadCapture:"), capture)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) LoadInference(inference objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("loadInference:"), inference)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) LoadInputs(inputs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("loadInputs:"), inputs)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) LoadModel(model objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("loadModel:"), model)
	return objectivec.Object{ID: rv}
}
func (g GTMLReplayServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTMLReplayServiceXPCProxy) TerminateProcess() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("terminateProcess"))
}
func (g GTMLReplayServiceXPCProxy) InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTMLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMLReplayServiceXPCProxy](g.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return rv
}

func (g GTMLReplayServiceXPCProxy) DeviceUDID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceUDID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayServiceXPCProxy) ProcessInfo() IGTProcessInfo {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("processInfo"))
	return GTProcessInfoFromID(objc.ID(rv))
}
func (g GTMLReplayServiceXPCProxy) ServicePort() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("servicePort"))
	return rv
}
func (g GTMLReplayServiceXPCProxy) ServiceProperties() IGTServiceProperties {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("serviceProperties"))
	return GTServicePropertiesFromID(objc.ID(rv))
}

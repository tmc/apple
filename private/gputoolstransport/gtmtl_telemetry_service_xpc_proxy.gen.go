// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLTelemetryServiceXPCProxy] class.
var (
	_GTMTLTelemetryServiceXPCProxyClass     GTMTLTelemetryServiceXPCProxyClass
	_GTMTLTelemetryServiceXPCProxyClassOnce sync.Once
)

func getGTMTLTelemetryServiceXPCProxyClass() GTMTLTelemetryServiceXPCProxyClass {
	_GTMTLTelemetryServiceXPCProxyClassOnce.Do(func() {
		_GTMTLTelemetryServiceXPCProxyClass = GTMTLTelemetryServiceXPCProxyClass{class: objc.GetClass("GTMTLTelemetryServiceXPCProxy")}
	})
	return _GTMTLTelemetryServiceXPCProxyClass
}

// GetGTMTLTelemetryServiceXPCProxyClass returns the class object for GTMTLTelemetryServiceXPCProxy.
func GetGTMTLTelemetryServiceXPCProxyClass() GTMTLTelemetryServiceXPCProxyClass {
	return getGTMTLTelemetryServiceXPCProxyClass()
}

type GTMTLTelemetryServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLTelemetryServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLTelemetryServiceXPCProxyClass) Alloc() GTMTLTelemetryServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLTelemetryServiceXPCProxy.DeregisterObserver]
//   - [GTMTLTelemetryServiceXPCProxy.Query]
//   - [GTMTLTelemetryServiceXPCProxy.RegisterObserver]
//   - [GTMTLTelemetryServiceXPCProxy.Update]
//   - [GTMTLTelemetryServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTMTLTelemetryServiceXPCProxy struct {
	objectivec.Object
}

// GTMTLTelemetryServiceXPCProxyFromID constructs a [GTMTLTelemetryServiceXPCProxy] from an objc.ID.
func GTMTLTelemetryServiceXPCProxyFromID(id objc.ID) GTMTLTelemetryServiceXPCProxy {
	return GTMTLTelemetryServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTMTLTelemetryServiceXPCProxy implements IGTMTLTelemetryServiceXPCProxy.
var _ IGTMTLTelemetryServiceXPCProxy = GTMTLTelemetryServiceXPCProxy{}

// An interface definition for the [GTMTLTelemetryServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTMTLTelemetryServiceXPCProxy.DeregisterObserver]
//   - [IGTMTLTelemetryServiceXPCProxy.Query]
//   - [IGTMTLTelemetryServiceXPCProxy.RegisterObserver]
//   - [IGTMTLTelemetryServiceXPCProxy.Update]
//   - [IGTMTLTelemetryServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTMTLTelemetryServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DeregisterObserver(observer uint64)
	Query(query objectivec.IObject) objectivec.IObject
	RegisterObserver(observer objectivec.IObject) uint64
	Update(update objectivec.IObject) objectivec.IObject
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLTelemetryServiceXPCProxy
}

// Init initializes the instance.
func (g GTMTLTelemetryServiceXPCProxy) Init() GTMTLTelemetryServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLTelemetryServiceXPCProxy) Autorelease() GTMTLTelemetryServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLTelemetryServiceXPCProxy creates a new GTMTLTelemetryServiceXPCProxy instance.
func NewGTMTLTelemetryServiceXPCProxy() GTMTLTelemetryServiceXPCProxy {
	class := getGTMTLTelemetryServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTMTLTelemetryServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLTelemetryServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLTelemetryServiceXPCProxy {
	instance := getGTMTLTelemetryServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLTelemetryServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTMTLTelemetryServiceXPCProxyFromID(rv)
}

func (g GTMTLTelemetryServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTMTLTelemetryServiceXPCProxy) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
func (g GTMTLTelemetryServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTMTLTelemetryServiceXPCProxy) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
func (g GTMTLTelemetryServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLTelemetryServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLDiagnosticsServiceXPCProxy] class.
var (
	_GTMTLDiagnosticsServiceXPCProxyClass     GTMTLDiagnosticsServiceXPCProxyClass
	_GTMTLDiagnosticsServiceXPCProxyClassOnce sync.Once
)

func getGTMTLDiagnosticsServiceXPCProxyClass() GTMTLDiagnosticsServiceXPCProxyClass {
	_GTMTLDiagnosticsServiceXPCProxyClassOnce.Do(func() {
		_GTMTLDiagnosticsServiceXPCProxyClass = GTMTLDiagnosticsServiceXPCProxyClass{class: objc.GetClass("GTMTLDiagnosticsServiceXPCProxy")}
	})
	return _GTMTLDiagnosticsServiceXPCProxyClass
}

// GetGTMTLDiagnosticsServiceXPCProxyClass returns the class object for GTMTLDiagnosticsServiceXPCProxy.
func GetGTMTLDiagnosticsServiceXPCProxyClass() GTMTLDiagnosticsServiceXPCProxyClass {
	return getGTMTLDiagnosticsServiceXPCProxyClass()
}

type GTMTLDiagnosticsServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLDiagnosticsServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLDiagnosticsServiceXPCProxyClass) Alloc() GTMTLDiagnosticsServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLDiagnosticsServiceXPCProxy.DeregisterObserver]
//   - [GTMTLDiagnosticsServiceXPCProxy.RaiseRuntimeIssue]
//   - [GTMTLDiagnosticsServiceXPCProxy.RegisterObserver]
//   - [GTMTLDiagnosticsServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTMTLDiagnosticsServiceXPCProxy struct {
	objectivec.Object
}

// GTMTLDiagnosticsServiceXPCProxyFromID constructs a [GTMTLDiagnosticsServiceXPCProxy] from an objc.ID.
func GTMTLDiagnosticsServiceXPCProxyFromID(id objc.ID) GTMTLDiagnosticsServiceXPCProxy {
	return GTMTLDiagnosticsServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTMTLDiagnosticsServiceXPCProxy implements IGTMTLDiagnosticsServiceXPCProxy.
var _ IGTMTLDiagnosticsServiceXPCProxy = GTMTLDiagnosticsServiceXPCProxy{}

// An interface definition for the [GTMTLDiagnosticsServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTMTLDiagnosticsServiceXPCProxy.DeregisterObserver]
//   - [IGTMTLDiagnosticsServiceXPCProxy.RaiseRuntimeIssue]
//   - [IGTMTLDiagnosticsServiceXPCProxy.RegisterObserver]
//   - [IGTMTLDiagnosticsServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTMTLDiagnosticsServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DeregisterObserver(observer uint64)
	RaiseRuntimeIssue(issue objectivec.IObject)
	RegisterObserver(observer objectivec.IObject) uint64
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLDiagnosticsServiceXPCProxy
}

// Init initializes the instance.
func (g GTMTLDiagnosticsServiceXPCProxy) Init() GTMTLDiagnosticsServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLDiagnosticsServiceXPCProxy) Autorelease() GTMTLDiagnosticsServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLDiagnosticsServiceXPCProxy creates a new GTMTLDiagnosticsServiceXPCProxy instance.
func NewGTMTLDiagnosticsServiceXPCProxy() GTMTLDiagnosticsServiceXPCProxy {
	class := getGTMTLDiagnosticsServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLDiagnosticsServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLDiagnosticsServiceXPCProxy {
	instance := getGTMTLDiagnosticsServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLDiagnosticsServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTMTLDiagnosticsServiceXPCProxyFromID(rv)
}

func (g GTMTLDiagnosticsServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTMTLDiagnosticsServiceXPCProxy) RaiseRuntimeIssue(issue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("raiseRuntimeIssue:"), issue)
}
func (g GTMTLDiagnosticsServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTMTLDiagnosticsServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLDiagnosticsServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTErrorReportServiceXPCProxy] class.
var (
	_GTErrorReportServiceXPCProxyClass     GTErrorReportServiceXPCProxyClass
	_GTErrorReportServiceXPCProxyClassOnce sync.Once
)

func getGTErrorReportServiceXPCProxyClass() GTErrorReportServiceXPCProxyClass {
	_GTErrorReportServiceXPCProxyClassOnce.Do(func() {
		_GTErrorReportServiceXPCProxyClass = GTErrorReportServiceXPCProxyClass{class: objc.GetClass("GTErrorReportServiceXPCProxy")}
	})
	return _GTErrorReportServiceXPCProxyClass
}

// GetGTErrorReportServiceXPCProxyClass returns the class object for GTErrorReportServiceXPCProxy.
func GetGTErrorReportServiceXPCProxyClass() GTErrorReportServiceXPCProxyClass {
	return getGTErrorReportServiceXPCProxyClass()
}

type GTErrorReportServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTErrorReportServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTErrorReportServiceXPCProxyClass) Alloc() GTErrorReportServiceXPCProxy {
	rv := objc.SendIfResponds[GTErrorReportServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTErrorReportServiceXPCProxy.DeregisterObserver]
//   - [GTErrorReportServiceXPCProxy.FetchRejectedConnections]
//   - [GTErrorReportServiceXPCProxy.RegisterObserver]
//   - [GTErrorReportServiceXPCProxy.ReturnRejectedConnections]
//   - [GTErrorReportServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTErrorReportServiceXPCProxy struct {
	objectivec.Object
}

// GTErrorReportServiceXPCProxyFromID constructs a [GTErrorReportServiceXPCProxy] from an objc.ID.
func GTErrorReportServiceXPCProxyFromID(id objc.ID) GTErrorReportServiceXPCProxy {
	return GTErrorReportServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTErrorReportServiceXPCProxy implements IGTErrorReportServiceXPCProxy.
var _ IGTErrorReportServiceXPCProxy = GTErrorReportServiceXPCProxy{}

// An interface definition for the [GTErrorReportServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTErrorReportServiceXPCProxy.DeregisterObserver]
//   - [IGTErrorReportServiceXPCProxy.FetchRejectedConnections]
//   - [IGTErrorReportServiceXPCProxy.RegisterObserver]
//   - [IGTErrorReportServiceXPCProxy.ReturnRejectedConnections]
//   - [IGTErrorReportServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTErrorReportServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	DeregisterObserver(observer uint64)
	FetchRejectedConnections(connections VoidHandler)
	RegisterObserver(observer objectivec.IObject) uint64
	ReturnRejectedConnections(connections *objc.ID) objectivec.IObject
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTErrorReportServiceXPCProxy
}

// Init initializes the instance.
func (g GTErrorReportServiceXPCProxy) Init() GTErrorReportServiceXPCProxy {
	rv := objc.SendIfResponds[GTErrorReportServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTErrorReportServiceXPCProxy) Autorelease() GTErrorReportServiceXPCProxy {
	rv := objc.SendIfResponds[GTErrorReportServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTErrorReportServiceXPCProxy creates a new GTErrorReportServiceXPCProxy instance.
func NewGTErrorReportServiceXPCProxy() GTErrorReportServiceXPCProxy {
	class := getGTErrorReportServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTErrorReportServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTErrorReportServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTErrorReportServiceXPCProxy {
	instance := getGTErrorReportServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTErrorReportServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTErrorReportServiceXPCProxyFromID(rv)
}

func (g GTErrorReportServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTErrorReportServiceXPCProxy) FetchRejectedConnections(connections VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(connections)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("fetchRejectedConnections:"), _block0)
}
func (g GTErrorReportServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTErrorReportServiceXPCProxy) ReturnRejectedConnections(connections *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("returnRejectedConnections:"), unsafe.Pointer(connections))
	return objectivec.Object{ID: rv}
}
func (g GTErrorReportServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTErrorReportServiceXPCProxy {
	rv := objc.SendIfResponds[GTErrorReportServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// FetchRejectedConnectionsSync is a synchronous wrapper around [GTErrorReportServiceXPCProxy.FetchRejectedConnections].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTErrorReportServiceXPCProxy) FetchRejectedConnectionsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.FetchRejectedConnections(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

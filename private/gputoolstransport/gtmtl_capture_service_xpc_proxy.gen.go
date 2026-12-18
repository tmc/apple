// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCaptureServiceXPCProxy] class.
var (
	_GTMTLCaptureServiceXPCProxyClass     GTMTLCaptureServiceXPCProxyClass
	_GTMTLCaptureServiceXPCProxyClassOnce sync.Once
)

func getGTMTLCaptureServiceXPCProxyClass() GTMTLCaptureServiceXPCProxyClass {
	_GTMTLCaptureServiceXPCProxyClassOnce.Do(func() {
		_GTMTLCaptureServiceXPCProxyClass = GTMTLCaptureServiceXPCProxyClass{class: objc.GetClass("GTMTLCaptureServiceXPCProxy")}
	})
	return _GTMTLCaptureServiceXPCProxyClass
}

// GetGTMTLCaptureServiceXPCProxyClass returns the class object for GTMTLCaptureServiceXPCProxy.
func GetGTMTLCaptureServiceXPCProxyClass() GTMTLCaptureServiceXPCProxyClass {
	return getGTMTLCaptureServiceXPCProxyClass()
}

type GTMTLCaptureServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCaptureServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCaptureServiceXPCProxyClass) Alloc() GTMTLCaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLCaptureServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLCaptureServiceXPCProxy.Abort]
//   - [GTMTLCaptureServiceXPCProxy.CreateCaptureDescriptor]
//   - [GTMTLCaptureServiceXPCProxy.DeregisterObserver]
//   - [GTMTLCaptureServiceXPCProxy.NextRequestID]
//   - [GTMTLCaptureServiceXPCProxy.Query]
//   - [GTMTLCaptureServiceXPCProxy.RegisterObserver]
//   - [GTMTLCaptureServiceXPCProxy.Resume]
//   - [GTMTLCaptureServiceXPCProxy.ServiceProperties]
//   - [GTMTLCaptureServiceXPCProxy.StartWithDescriptorCompletionHandler]
//   - [GTMTLCaptureServiceXPCProxy.Stop]
//   - [GTMTLCaptureServiceXPCProxy.Update]
//   - [GTMTLCaptureServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTMTLCaptureServiceXPCProxy struct {
	objectivec.Object
}

// GTMTLCaptureServiceXPCProxyFromID constructs a [GTMTLCaptureServiceXPCProxy] from an objc.ID.
func GTMTLCaptureServiceXPCProxyFromID(id objc.ID) GTMTLCaptureServiceXPCProxy {
	return GTMTLCaptureServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTMTLCaptureServiceXPCProxy implements IGTMTLCaptureServiceXPCProxy.
var _ IGTMTLCaptureServiceXPCProxy = GTMTLCaptureServiceXPCProxy{}

// An interface definition for the [GTMTLCaptureServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTMTLCaptureServiceXPCProxy.Abort]
//   - [IGTMTLCaptureServiceXPCProxy.CreateCaptureDescriptor]
//   - [IGTMTLCaptureServiceXPCProxy.DeregisterObserver]
//   - [IGTMTLCaptureServiceXPCProxy.NextRequestID]
//   - [IGTMTLCaptureServiceXPCProxy.Query]
//   - [IGTMTLCaptureServiceXPCProxy.RegisterObserver]
//   - [IGTMTLCaptureServiceXPCProxy.Resume]
//   - [IGTMTLCaptureServiceXPCProxy.ServiceProperties]
//   - [IGTMTLCaptureServiceXPCProxy.StartWithDescriptorCompletionHandler]
//   - [IGTMTLCaptureServiceXPCProxy.Stop]
//   - [IGTMTLCaptureServiceXPCProxy.Update]
//   - [IGTMTLCaptureServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTMTLCaptureServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	Abort()
	CreateCaptureDescriptor() objectivec.IObject
	DeregisterObserver(observer uint64)
	NextRequestID() uint64
	Query(query objectivec.IObject) objectivec.IObject
	RegisterObserver(observer objectivec.IObject) uint64
	Resume()
	ServiceProperties() IGTServiceProperties
	StartWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) objectivec.IObject
	Stop()
	Update(update objectivec.IObject) objectivec.IObject
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLCaptureServiceXPCProxy
}

// Init initializes the instance.
func (g GTMTLCaptureServiceXPCProxy) Init() GTMTLCaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLCaptureServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCaptureServiceXPCProxy) Autorelease() GTMTLCaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLCaptureServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCaptureServiceXPCProxy creates a new GTMTLCaptureServiceXPCProxy instance.
func NewGTMTLCaptureServiceXPCProxy() GTMTLCaptureServiceXPCProxy {
	class := getGTMTLCaptureServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTMTLCaptureServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLCaptureServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLCaptureServiceXPCProxy {
	instance := getGTMTLCaptureServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLCaptureServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTMTLCaptureServiceXPCProxyFromID(rv)
}

func (g GTMTLCaptureServiceXPCProxy) Abort() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("abort"))
}
func (g GTMTLCaptureServiceXPCProxy) CreateCaptureDescriptor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("createCaptureDescriptor"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTMTLCaptureServiceXPCProxy) NextRequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("nextRequestID"))
	return rv
}
func (g GTMTLCaptureServiceXPCProxy) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTMTLCaptureServiceXPCProxy) Resume() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resume"))
}
func (g GTMTLCaptureServiceXPCProxy) StartWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("startWithDescriptor:completionHandler:"), descriptor, _block1)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureServiceXPCProxy) Stop() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stop"))
}
func (g GTMTLCaptureServiceXPCProxy) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTMTLCaptureServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLCaptureServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

func (g GTMTLCaptureServiceXPCProxy) ServiceProperties() IGTServiceProperties {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("serviceProperties"))
	return GTServicePropertiesFromID(objc.ID(rv))
}

// StartWithDescriptor is a synchronous wrapper around [GTMTLCaptureServiceXPCProxy.StartWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMTLCaptureServiceXPCProxy) StartWithDescriptor(ctx context.Context, descriptor objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := g.StartWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

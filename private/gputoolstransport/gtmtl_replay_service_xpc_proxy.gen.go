// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayServiceXPCProxy] class.
var (
	_GTMTLReplayServiceXPCProxyClass     GTMTLReplayServiceXPCProxyClass
	_GTMTLReplayServiceXPCProxyClassOnce sync.Once
)

func getGTMTLReplayServiceXPCProxyClass() GTMTLReplayServiceXPCProxyClass {
	_GTMTLReplayServiceXPCProxyClassOnce.Do(func() {
		_GTMTLReplayServiceXPCProxyClass = GTMTLReplayServiceXPCProxyClass{class: objc.GetClass("GTMTLReplayServiceXPCProxy")}
	})
	return _GTMTLReplayServiceXPCProxyClass
}

// GetGTMTLReplayServiceXPCProxyClass returns the class object for GTMTLReplayServiceXPCProxy.
func GetGTMTLReplayServiceXPCProxyClass() GTMTLReplayServiceXPCProxyClass {
	return getGTMTLReplayServiceXPCProxyClass()
}

type GTMTLReplayServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayServiceXPCProxyClass) Alloc() GTMTLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLReplayServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayServiceXPCProxy.BulkDataProxy]
//   - [GTMTLReplayServiceXPCProxy.Cancel]
//   - [GTMTLReplayServiceXPCProxy.Decode]
//   - [GTMTLReplayServiceXPCProxy.DeregisterObserver]
//   - [GTMTLReplayServiceXPCProxy.DeviceUDID]
//   - [GTMTLReplayServiceXPCProxy.Display]
//   - [GTMTLReplayServiceXPCProxy.Fetch]
//   - [GTMTLReplayServiceXPCProxy.FetchInto]
//   - [GTMTLReplayServiceXPCProxy.FlushRpackets]
//   - [GTMTLReplayServiceXPCProxy.LoadError]
//   - [GTMTLReplayServiceXPCProxy.Pause]
//   - [GTMTLReplayServiceXPCProxy.ProcessInfo]
//   - [GTMTLReplayServiceXPCProxy.Profile]
//   - [GTMTLReplayServiceXPCProxy.Query]
//   - [GTMTLReplayServiceXPCProxy.Raytrace]
//   - [GTMTLReplayServiceXPCProxy.RegisterObserver]
//   - [GTMTLReplayServiceXPCProxy.Resume]
//   - [GTMTLReplayServiceXPCProxy.ServicePort]
//   - [GTMTLReplayServiceXPCProxy.ServiceProperties]
//   - [GTMTLReplayServiceXPCProxy.Shaderdebug]
//   - [GTMTLReplayServiceXPCProxy.TerminateProcess]
//   - [GTMTLReplayServiceXPCProxy.Update]
//   - [GTMTLReplayServiceXPCProxy.InitWithConnectionServiceInfo]
type GTMTLReplayServiceXPCProxy struct {
	objectivec.Object
}

// GTMTLReplayServiceXPCProxyFromID constructs a [GTMTLReplayServiceXPCProxy] from an objc.ID.
func GTMTLReplayServiceXPCProxyFromID(id objc.ID) GTMTLReplayServiceXPCProxy {
	return GTMTLReplayServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplayServiceXPCProxy implements IGTMTLReplayServiceXPCProxy.
var _ IGTMTLReplayServiceXPCProxy = GTMTLReplayServiceXPCProxy{}

// An interface definition for the [GTMTLReplayServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTMTLReplayServiceXPCProxy.BulkDataProxy]
//   - [IGTMTLReplayServiceXPCProxy.Cancel]
//   - [IGTMTLReplayServiceXPCProxy.Decode]
//   - [IGTMTLReplayServiceXPCProxy.DeregisterObserver]
//   - [IGTMTLReplayServiceXPCProxy.DeviceUDID]
//   - [IGTMTLReplayServiceXPCProxy.Display]
//   - [IGTMTLReplayServiceXPCProxy.Fetch]
//   - [IGTMTLReplayServiceXPCProxy.FetchInto]
//   - [IGTMTLReplayServiceXPCProxy.FlushRpackets]
//   - [IGTMTLReplayServiceXPCProxy.LoadError]
//   - [IGTMTLReplayServiceXPCProxy.Pause]
//   - [IGTMTLReplayServiceXPCProxy.ProcessInfo]
//   - [IGTMTLReplayServiceXPCProxy.Profile]
//   - [IGTMTLReplayServiceXPCProxy.Query]
//   - [IGTMTLReplayServiceXPCProxy.Raytrace]
//   - [IGTMTLReplayServiceXPCProxy.RegisterObserver]
//   - [IGTMTLReplayServiceXPCProxy.Resume]
//   - [IGTMTLReplayServiceXPCProxy.ServicePort]
//   - [IGTMTLReplayServiceXPCProxy.ServiceProperties]
//   - [IGTMTLReplayServiceXPCProxy.Shaderdebug]
//   - [IGTMTLReplayServiceXPCProxy.TerminateProcess]
//   - [IGTMTLReplayServiceXPCProxy.Update]
//   - [IGTMTLReplayServiceXPCProxy.InitWithConnectionServiceInfo]
type IGTMTLReplayServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	BulkDataProxy() objectivec.IObject
	Cancel(cancel uint64) bool
	Decode(decode objectivec.IObject) objectivec.IObject
	DeregisterObserver(observer uint64)
	DeviceUDID() string
	Display(display objectivec.IObject)
	Fetch(fetch objectivec.IObject) objectivec.IObject
	FetchInto(into objectivec.IObject) objectivec.IObject
	FlushRpackets() objectivec.IObject
	LoadError(load objectivec.IObject) (bool, error)
	Pause(pause uint64) bool
	ProcessInfo() IGTProcessInfo
	Profile(profile objectivec.IObject) objectivec.IObject
	Query(query objectivec.IObject) objectivec.IObject
	Raytrace(raytrace objectivec.IObject) objectivec.IObject
	RegisterObserver(observer objectivec.IObject) uint64
	Resume(resume uint64) bool
	ServicePort() uint64
	ServiceProperties() IGTServiceProperties
	Shaderdebug(shaderdebug objectivec.IObject) objectivec.IObject
	TerminateProcess()
	Update(update objectivec.IObject) objectivec.IObject
	InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTMTLReplayServiceXPCProxy
}

// Init initializes the instance.
func (g GTMTLReplayServiceXPCProxy) Init() GTMTLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLReplayServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayServiceXPCProxy) Autorelease() GTMTLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLReplayServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayServiceXPCProxy creates a new GTMTLReplayServiceXPCProxy instance.
func NewGTMTLReplayServiceXPCProxy() GTMTLReplayServiceXPCProxy {
	class := getGTMTLReplayServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTMTLReplayServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayServiceXPCProxyWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTMTLReplayServiceXPCProxy {
	instance := getGTMTLReplayServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:serviceInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return GTMTLReplayServiceXPCProxyFromID(rv)
}

func (g GTMTLReplayServiceXPCProxy) BulkDataProxy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bulkDataProxy"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) Cancel(cancel uint64) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("cancel:"), cancel)
	return rv
}
func (g GTMTLReplayServiceXPCProxy) Decode(decode objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("decode:"), decode)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTMTLReplayServiceXPCProxy) Display(display objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("display:"), display)
}
func (g GTMTLReplayServiceXPCProxy) Fetch(fetch objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fetch:"), fetch)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) FetchInto(into objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fetchInto:"), into)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) FlushRpackets() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("flushRpackets"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) LoadError(load objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("load:error:"), load, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("load:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTMTLReplayServiceXPCProxy) Pause(pause uint64) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("pause:"), pause)
	return rv
}
func (g GTMTLReplayServiceXPCProxy) Profile(profile objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("profile:"), profile)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) Raytrace(raytrace objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("raytrace:"), raytrace)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTMTLReplayServiceXPCProxy) Resume(resume uint64) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("resume:"), resume)
	return rv
}
func (g GTMTLReplayServiceXPCProxy) Shaderdebug(shaderdebug objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("shaderdebug:"), shaderdebug)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) TerminateProcess() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("terminateProcess"))
}
func (g GTMTLReplayServiceXPCProxy) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplayServiceXPCProxy) InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTMTLReplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTMTLReplayServiceXPCProxy](g.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return rv
}

func (g GTMTLReplayServiceXPCProxy) DeviceUDID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceUDID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMTLReplayServiceXPCProxy) ProcessInfo() IGTProcessInfo {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("processInfo"))
	return GTProcessInfoFromID(objc.ID(rv))
}
func (g GTMTLReplayServiceXPCProxy) ServicePort() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("servicePort"))
	return rv
}
func (g GTMTLReplayServiceXPCProxy) ServiceProperties() IGTServiceProperties {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("serviceProperties"))
	return GTServicePropertiesFromID(objc.ID(rv))
}

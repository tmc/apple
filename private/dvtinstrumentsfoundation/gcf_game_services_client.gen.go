// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GCFGameServicesClient] class.
var (
	_GCFGameServicesClientClass     GCFGameServicesClientClass
	_GCFGameServicesClientClassOnce sync.Once
)

func getGCFGameServicesClientClass() GCFGameServicesClientClass {
	_GCFGameServicesClientClassOnce.Do(func() {
		_GCFGameServicesClientClass = GCFGameServicesClientClass{class: objc.GetClass("GCFGameServicesClient")}
	})
	return _GCFGameServicesClientClass
}

// GetGCFGameServicesClientClass returns the class object for GCFGameServicesClient.
func GetGCFGameServicesClientClass() GCFGameServicesClientClass {
	return getGCFGameServicesClientClass()
}

type GCFGameServicesClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GCFGameServicesClientClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GCFGameServicesClientClass) Alloc() GCFGameServicesClient {
	rv := objc.SendIfResponds[GCFGameServicesClient](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GCFGameServicesClient.BaseProxy]
//   - [GCFGameServicesClient.SetBaseProxy]
//   - [GCFGameServicesClient.Connection]
//   - [GCFGameServicesClient.SetConnection]
//   - [GCFGameServicesClient.DataUpdateDelegate]
//   - [GCFGameServicesClient.SetDataUpdateDelegate]
//   - [GCFGameServicesClient.DataUpdateDelegates]
//   - [GCFGameServicesClient.SetDataUpdateDelegates]
//   - [GCFGameServicesClient.DisconnectServiceConnection]
//   - [GCFGameServicesClient.GameServicesRemoteCallCompletionHandler]
//   - [GCFGameServicesClient.InvocationQueue]
//   - [GCFGameServicesClient.SetInvocationQueue]
//   - [GCFGameServicesClient.RefreshContentsForDataTypeUserInfo]
//   - [GCFGameServicesClient.RefreshServiceConnection]
//   - [GCFGameServicesClient.ServiceLookup]
//   - [GCFGameServicesClient.SetServiceLookup]
//   - [GCFGameServicesClient.SetDebugModeBundleIDReply]
//   - [GCFGameServicesClient.DebugDescription]
//   - [GCFGameServicesClient.Description]
//   - [GCFGameServicesClient.Hash]
//   - [GCFGameServicesClient.Superclass]
type GCFGameServicesClient struct {
	objectivec.Object
}

// GCFGameServicesClientFromID constructs a [GCFGameServicesClient] from an objc.ID.
func GCFGameServicesClientFromID(id objc.ID) GCFGameServicesClient {
	return GCFGameServicesClient{objectivec.Object{ID: id}}
}

// Ensure GCFGameServicesClient implements IGCFGameServicesClient.
var _ IGCFGameServicesClient = GCFGameServicesClient{}

// An interface definition for the [GCFGameServicesClient] class.
//
// # Methods
//
//   - [IGCFGameServicesClient.BaseProxy]
//   - [IGCFGameServicesClient.SetBaseProxy]
//   - [IGCFGameServicesClient.Connection]
//   - [IGCFGameServicesClient.SetConnection]
//   - [IGCFGameServicesClient.DataUpdateDelegate]
//   - [IGCFGameServicesClient.SetDataUpdateDelegate]
//   - [IGCFGameServicesClient.DataUpdateDelegates]
//   - [IGCFGameServicesClient.SetDataUpdateDelegates]
//   - [IGCFGameServicesClient.DisconnectServiceConnection]
//   - [IGCFGameServicesClient.GameServicesRemoteCallCompletionHandler]
//   - [IGCFGameServicesClient.InvocationQueue]
//   - [IGCFGameServicesClient.SetInvocationQueue]
//   - [IGCFGameServicesClient.RefreshContentsForDataTypeUserInfo]
//   - [IGCFGameServicesClient.RefreshServiceConnection]
//   - [IGCFGameServicesClient.ServiceLookup]
//   - [IGCFGameServicesClient.SetServiceLookup]
//   - [IGCFGameServicesClient.SetDebugModeBundleIDReply]
//   - [IGCFGameServicesClient.DebugDescription]
//   - [IGCFGameServicesClient.Description]
//   - [IGCFGameServicesClient.Hash]
//   - [IGCFGameServicesClient.Superclass]
type IGCFGameServicesClient interface {
	objectivec.IObject

	// Topic: Methods

	BaseProxy() IGCFGameServicesClient
	SetBaseProxy(value IGCFGameServicesClient)
	Connection() foundation.NSXPCConnection
	SetConnection(value foundation.NSXPCConnection)
	DataUpdateDelegate() unsafe.Pointer
	SetDataUpdateDelegate(value unsafe.Pointer)
	DataUpdateDelegates() foundation.NSHashTable
	SetDataUpdateDelegates(value foundation.NSHashTable)
	DisconnectServiceConnection()
	GameServicesRemoteCallCompletionHandler(call objectivec.IObject, handler ErrorHandler)
	InvocationQueue() objectivec.Object
	SetInvocationQueue(value objectivec.Object)
	RefreshContentsForDataTypeUserInfo(type_ uint32, info objectivec.IObject)
	RefreshServiceConnection()
	ServiceLookup() foundation.INSDictionary
	SetServiceLookup(value foundation.INSDictionary)
	SetDebugModeBundleIDReply(mode bool, id objectivec.IObject, reply VoidHandler)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GCFGameServicesClient) Init() GCFGameServicesClient {
	rv := objc.SendIfResponds[GCFGameServicesClient](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GCFGameServicesClient) Autorelease() GCFGameServicesClient {
	rv := objc.SendIfResponds[GCFGameServicesClient](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGCFGameServicesClient creates a new GCFGameServicesClient instance.
func NewGCFGameServicesClient() GCFGameServicesClient {
	class := getGCFGameServicesClientClass()
	rv := objc.SendIfResponds[GCFGameServicesClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GCFGameServicesClient) DisconnectServiceConnection() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("disconnectServiceConnection"))
}
func (g GCFGameServicesClient) GameServicesRemoteCallCompletionHandler(call objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("gameServicesRemoteCall:completionHandler:"), call, _block1)
}
func (g GCFGameServicesClient) RefreshContentsForDataTypeUserInfo(type_ uint32, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("refreshContentsForDataType:userInfo:"), type_, info)
}
func (g GCFGameServicesClient) RefreshServiceConnection() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("refreshServiceConnection"))
}
func (g GCFGameServicesClient) SetDebugModeBundleIDReply(mode bool, id objectivec.IObject, reply VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugMode:bundleID:reply:"), mode, id, _block2)
}

func (_GCFGameServicesClientClass GCFGameServicesClientClass) DaemonProxy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GCFGameServicesClientClass.class), objc.Sel("daemonProxy"))
	return objectivec.Object{ID: rv}
}

func (g GCFGameServicesClient) BaseProxy() IGCFGameServicesClient {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("baseProxy"))
	return GCFGameServicesClientFromID(objc.ID(rv))
}
func (g GCFGameServicesClient) SetBaseProxy(value IGCFGameServicesClient) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBaseProxy:"), value)
}
func (g GCFGameServicesClient) Connection() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connection"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (g GCFGameServicesClient) SetConnection(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setConnection:"), value)
}
func (g GCFGameServicesClient) DataUpdateDelegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dataUpdateDelegate"))
	return rv
}
func (g GCFGameServicesClient) SetDataUpdateDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDataUpdateDelegate:"), value)
}
func (g GCFGameServicesClient) DataUpdateDelegates() foundation.NSHashTable {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dataUpdateDelegates"))
	return foundation.NSHashTableFromID(objc.ID(rv))
}
func (g GCFGameServicesClient) SetDataUpdateDelegates(value foundation.NSHashTable) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDataUpdateDelegates:"), value)
}
func (g GCFGameServicesClient) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GCFGameServicesClient) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GCFGameServicesClient) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GCFGameServicesClient) InvocationQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("invocationQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GCFGameServicesClient) SetInvocationQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInvocationQueue:"), value)
}
func (g GCFGameServicesClient) ServiceLookup() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("serviceLookup"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GCFGameServicesClient) SetServiceLookup(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setServiceLookup:"), value)
}
func (g GCFGameServicesClient) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}

// GameServicesRemoteCall is a synchronous wrapper around [GCFGameServicesClient.GameServicesRemoteCallCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GCFGameServicesClient) GameServicesRemoteCall(ctx context.Context, call objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.GameServicesRemoteCallCompletionHandler(call, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SetDebugModeBundleIDReplySync is a synchronous wrapper around [GCFGameServicesClient.SetDebugModeBundleIDReply].
// It blocks until the completion handler fires or the context is cancelled.
func (g GCFGameServicesClient) SetDebugModeBundleIDReplySync(ctx context.Context, mode bool, id objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetDebugModeBundleIDReply(mode, id, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

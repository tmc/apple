// Code generated from Apple documentation for Network. DO NOT EDIT.

package network

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NWConnection] class.
var (
	_NWConnectionClass     NWConnectionClass
	_NWConnectionClassOnce sync.Once
)

func getNWConnectionClass() NWConnectionClass {
	_NWConnectionClassOnce.Do(func() {
		_NWConnectionClass = NWConnectionClass{class: objc.GetClass("NWConnection")}
	})
	return _NWConnectionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetNWConnectionClass returns the class object for NWConnection.
func GetNWConnectionClass() NWConnectionClass {
	return getNWConnectionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type NWConnectionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (nc NWConnectionClass) Class() objc.Class {
	return nc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (nc NWConnectionClass) Alloc() NWConnection {
	rv := objc.SendIfResponds[NWConnection](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [NWConnection.Cancel]
//   - [NWConnection.CancelCurrentEndpoint]
//   - [NWConnection.ConnectedLocalEndpoint]
//   - [NWConnection.ConnectedRemoteEndpoint]
//   - [NWConnection.ConnectionState]
//   - [NWConnection.CopyCurrentPath]
//   - [NWConnection.CopyError]
//   - [NWConnection.CurrentPath]
//   - [NWConnection.Endpoint]
//   - [NWConnection.Error]
//   - [NWConnection.ForceCancel]
//   - [NWConnection.GetConnectedSocket]
//   - [NWConnection.HasBetterPath]
//   - [NWConnection.InternalConnection]
//   - [NWConnection.SetInternalConnection]
//   - [NWConnection.InternalConnectionState]
//   - [NWConnection.SetInternalConnectionState]
//   - [NWConnection.InternalError]
//   - [NWConnection.SetInternalError]
//   - [NWConnection.InternalHasBetterPath]
//   - [NWConnection.SetInternalHasBetterPath]
//   - [NWConnection.InternalIsViable]
//   - [NWConnection.SetInternalIsViable]
//   - [NWConnection.InternalPath]
//   - [NWConnection.SetInternalPath]
//   - [NWConnection.Parameters]
//   - [NWConnection.Start]
//   - [NWConnection.TlsConnectionTime]
//   - [NWConnection.InitWithConnectedSocket]
//   - [NWConnection.InitWithEndpointParameters]
//   - [NWConnection.InitWithInternalConnection]
//   - [NWConnection.IsViable]
type NWConnection struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWConnectionFromID constructs a [NWConnection] from an objc.ID.
func NWConnectionFromID(id objc.ID) NWConnection {
	return NWConnection{objectivec.Object{ID: id}}
}

// Ensure NWConnection implements INWConnection.
var _ INWConnection = NWConnection{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [NWConnection] class.
//
// # Methods
//
//   - [INWConnection.Cancel]
//   - [INWConnection.CancelCurrentEndpoint]
//   - [INWConnection.ConnectedLocalEndpoint]
//   - [INWConnection.ConnectedRemoteEndpoint]
//   - [INWConnection.ConnectionState]
//   - [INWConnection.CopyCurrentPath]
//   - [INWConnection.CopyError]
//   - [INWConnection.CurrentPath]
//   - [INWConnection.Endpoint]
//   - [INWConnection.Error]
//   - [INWConnection.ForceCancel]
//   - [INWConnection.GetConnectedSocket]
//   - [INWConnection.HasBetterPath]
//   - [INWConnection.InternalConnection]
//   - [INWConnection.SetInternalConnection]
//   - [INWConnection.InternalConnectionState]
//   - [INWConnection.SetInternalConnectionState]
//   - [INWConnection.InternalError]
//   - [INWConnection.SetInternalError]
//   - [INWConnection.InternalHasBetterPath]
//   - [INWConnection.SetInternalHasBetterPath]
//   - [INWConnection.InternalIsViable]
//   - [INWConnection.SetInternalIsViable]
//   - [INWConnection.InternalPath]
//   - [INWConnection.SetInternalPath]
//   - [INWConnection.Parameters]
//   - [INWConnection.Start]
//   - [INWConnection.TlsConnectionTime]
//   - [INWConnection.InitWithConnectedSocket]
//   - [INWConnection.InitWithEndpointParameters]
//   - [INWConnection.InitWithInternalConnection]
//   - [INWConnection.IsViable]
type INWConnection interface {
	objectivec.IObject

	// Topic: Methods

	Cancel()
	CancelCurrentEndpoint()
	ConnectedLocalEndpoint() INWEndpoint
	ConnectedRemoteEndpoint() INWEndpoint
	ConnectionState() int64
	CopyCurrentPath() objectivec.IObject
	CopyError() objectivec.IObject
	CurrentPath() INWPath
	Endpoint() INWEndpoint
	Error() foundation.NSError
	ForceCancel()
	GetConnectedSocket() int32
	HasBetterPath() bool
	InternalConnection() unsafe.Pointer
	SetInternalConnection(value unsafe.Pointer)
	InternalConnectionState() int64
	SetInternalConnectionState(value int64)
	InternalError() foundation.NSError
	SetInternalError(value foundation.NSError)
	InternalHasBetterPath() bool
	SetInternalHasBetterPath(value bool)
	InternalIsViable() bool
	SetInternalIsViable(value bool)
	InternalPath() INWPath
	SetInternalPath(value INWPath)
	Parameters() INWParameters
	Start()
	TlsConnectionTime() uint32
	InitWithConnectedSocket(socket int32) NWConnection
	InitWithEndpointParameters(endpoint objectivec.IObject, parameters objectivec.IObject) NWConnection
	InitWithInternalConnection(connection objectivec.IObject) NWConnection
	IsViable() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (n NWConnection) Init() NWConnection {
	rv := objc.SendIfResponds[NWConnection](n.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (n NWConnection) Autorelease() NWConnection {
	rv := objc.SendIfResponds[NWConnection](n.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewNWConnection creates a new NWConnection instance.
func NewNWConnection() NWConnection {
	class := getNWConnectionClass()
	rv := objc.SendIfResponds[NWConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWConnectionWithConnectedSocket(socket int32) NWConnection {
	instance := getNWConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnectedSocket:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnectedSocket:"), socket)
	return NWConnectionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWConnectionWithEndpointParameters(endpoint objectivec.IObject, parameters objectivec.IObject) NWConnection {
	instance := getNWConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEndpoint:parameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEndpoint:parameters:"), endpoint, parameters)
	return NWConnectionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWConnectionWithInternalConnection(connection objectivec.IObject) NWConnection {
	instance := getNWConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInternalConnection:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInternalConnection:"), connection)
	return NWConnectionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) Cancel() {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("cancel"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) CancelCurrentEndpoint() {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("cancelCurrentEndpoint"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) CopyCurrentPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyCurrentPath"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) CopyError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyError"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) ForceCancel() {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("forceCancel"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) GetConnectedSocket() int32 {
	rv := objc.SendIfResponds[int32](n.ID, objc.Sel("getConnectedSocket"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) Start() {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("start"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InitWithConnectedSocket(socket int32) NWConnection {
	rv := objc.SendIfResponds[NWConnection](n.ID, objc.Sel("initWithConnectedSocket:"), socket)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InitWithEndpointParameters(endpoint objectivec.IObject, parameters objectivec.IObject) NWConnection {
	rv := objc.SendIfResponds[NWConnection](n.ID, objc.Sel("initWithEndpoint:parameters:"), endpoint, parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InitWithInternalConnection(connection objectivec.IObject) NWConnection {
	rv := objc.SendIfResponds[NWConnection](n.ID, objc.Sel("initWithInternalConnection:"), connection)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWConnectionClass NWConnectionClass) AutomaticallyNotifiesObserversForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_NWConnectionClass.class), objc.Sel("automaticallyNotifiesObserversForKey:"), key)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWConnectionClass NWConnectionClass) ConnectionWithConnectedSocket(socket int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWConnectionClass.class), objc.Sel("connectionWithConnectedSocket:"), socket)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWConnectionClass NWConnectionClass) ConnectionWithEndpointParameters(endpoint objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWConnectionClass.class), objc.Sel("connectionWithEndpoint:parameters:"), endpoint, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWConnectionClass NWConnectionClass) ConnectionWithInternalConnection(connection objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWConnectionClass.class), objc.Sel("connectionWithInternalConnection:"), connection)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) ConnectedLocalEndpoint() INWEndpoint {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("connectedLocalEndpoint"))
	return NWEndpointFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) ConnectedRemoteEndpoint() INWEndpoint {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("connectedRemoteEndpoint"))
	return NWEndpointFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) ConnectionState() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("connectionState"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) CurrentPath() INWPath {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("currentPath"))
	return NWPathFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) Endpoint() INWEndpoint {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("endpoint"))
	return NWEndpointFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) HasBetterPath() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("hasBetterPath"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InternalConnection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](n.ID, objc.Sel("internalConnection"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) SetInternalConnection(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalConnection:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InternalConnectionState() int64 {
	rv := objc.SendIfResponds[int64](n.ID, objc.Sel("internalConnectionState"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) SetInternalConnectionState(value int64) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalConnectionState:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InternalError() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalError"))
	return foundation.NSErrorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) SetInternalError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalError:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InternalHasBetterPath() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("internalHasBetterPath"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) SetInternalHasBetterPath(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalHasBetterPath:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InternalIsViable() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("internalIsViable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) SetInternalIsViable(value bool) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalIsViable:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) InternalPath() INWPath {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalPath"))
	return NWPathFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) SetInternalPath(value INWPath) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalPath:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) Parameters() INWParameters {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("parameters"))
	return NWParametersFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) TlsConnectionTime() uint32 {
	rv := objc.SendIfResponds[uint32](n.ID, objc.Sel("tlsConnectionTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWConnection) IsViable() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("isViable"))
	return rv
}

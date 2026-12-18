// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXRemoteViewEventPendingConnection] class.
var (
	_CPXRemoteViewEventPendingConnectionClass     CPXRemoteViewEventPendingConnectionClass
	_CPXRemoteViewEventPendingConnectionClassOnce sync.Once
)

func getCPXRemoteViewEventPendingConnectionClass() CPXRemoteViewEventPendingConnectionClass {
	_CPXRemoteViewEventPendingConnectionClassOnce.Do(func() {
		_CPXRemoteViewEventPendingConnectionClass = CPXRemoteViewEventPendingConnectionClass{class: objc.GetClass("_CPXRemoteViewEventPendingConnection")}
	})
	return _CPXRemoteViewEventPendingConnectionClass
}

// GetCPXRemoteViewEventPendingConnectionClass returns the class object for _CPXRemoteViewEventPendingConnection.
func GetCPXRemoteViewEventPendingConnectionClass() CPXRemoteViewEventPendingConnectionClass {
	return getCPXRemoteViewEventPendingConnectionClass()
}

type CPXRemoteViewEventPendingConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXRemoteViewEventPendingConnectionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXRemoteViewEventPendingConnectionClass) Alloc() CPXRemoteViewEventPendingConnection {
	rv := objc.SendIfResponds[CPXRemoteViewEventPendingConnection](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXRemoteViewEventPendingConnection.AcceptConnection]
//   - [CPXRemoteViewEventPendingConnection.Activate]
//   - [CPXRemoteViewEventPendingConnection.Connection]
//   - [CPXRemoteViewEventPendingConnection.ConnectionRevokedWithEvent]
//   - [CPXRemoteViewEventPendingConnection.Handler]
//   - [CPXRemoteViewEventPendingConnection.SetHandler]
//   - [CPXRemoteViewEventPendingConnection.RejectConnection]
//   - [CPXRemoteViewEventPendingConnection.InitWithConnectionHandler]
//   - [CPXRemoteViewEventPendingConnection.DebugDescription]
//   - [CPXRemoteViewEventPendingConnection.Description]
//   - [CPXRemoteViewEventPendingConnection.Hash]
//   - [CPXRemoteViewEventPendingConnection.Superclass]
type CPXRemoteViewEventPendingConnection struct {
	objectivec.Object
}

// CPXRemoteViewEventPendingConnectionFromID constructs a [CPXRemoteViewEventPendingConnection] from an objc.ID.
func CPXRemoteViewEventPendingConnectionFromID(id objc.ID) CPXRemoteViewEventPendingConnection {
	return CPXRemoteViewEventPendingConnection{objectivec.Object{ID: id}}
}

// Ensure CPXRemoteViewEventPendingConnection implements ICPXRemoteViewEventPendingConnection.
var _ ICPXRemoteViewEventPendingConnection = CPXRemoteViewEventPendingConnection{}

// An interface definition for the [CPXRemoteViewEventPendingConnection] class.
//
// # Methods
//
//   - [ICPXRemoteViewEventPendingConnection.AcceptConnection]
//   - [ICPXRemoteViewEventPendingConnection.Activate]
//   - [ICPXRemoteViewEventPendingConnection.Connection]
//   - [ICPXRemoteViewEventPendingConnection.ConnectionRevokedWithEvent]
//   - [ICPXRemoteViewEventPendingConnection.Handler]
//   - [ICPXRemoteViewEventPendingConnection.SetHandler]
//   - [ICPXRemoteViewEventPendingConnection.RejectConnection]
//   - [ICPXRemoteViewEventPendingConnection.InitWithConnectionHandler]
//   - [ICPXRemoteViewEventPendingConnection.DebugDescription]
//   - [ICPXRemoteViewEventPendingConnection.Description]
//   - [ICPXRemoteViewEventPendingConnection.Hash]
//   - [ICPXRemoteViewEventPendingConnection.Superclass]
type ICPXRemoteViewEventPendingConnection interface {
	objectivec.IObject

	// Topic: Methods

	AcceptConnection()
	Activate() bool
	Connection() unsafe.Pointer
	ConnectionRevokedWithEvent(connection objectivec.IObject, event objectivec.IObject)
	Handler() ICPXRemoteViewEventServer
	SetHandler(value ICPXRemoteViewEventServer)
	RejectConnection()
	InitWithConnectionHandler(connection objectivec.IObject, handler objectivec.IObject) CPXRemoteViewEventPendingConnection
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CPXRemoteViewEventPendingConnection) Init() CPXRemoteViewEventPendingConnection {
	rv := objc.SendIfResponds[CPXRemoteViewEventPendingConnection](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXRemoteViewEventPendingConnection) Autorelease() CPXRemoteViewEventPendingConnection {
	rv := objc.SendIfResponds[CPXRemoteViewEventPendingConnection](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXRemoteViewEventPendingConnection creates a new CPXRemoteViewEventPendingConnection instance.
func NewCPXRemoteViewEventPendingConnection() CPXRemoteViewEventPendingConnection {
	class := getCPXRemoteViewEventPendingConnectionClass()
	rv := objc.SendIfResponds[CPXRemoteViewEventPendingConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXRemoteViewEventPendingConnectionWithConnectionHandler(connection objectivec.IObject, handler objectivec.IObject) CPXRemoteViewEventPendingConnection {
	instance := getCPXRemoteViewEventPendingConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:handler:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXRemoteViewEventPendingConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:handler:"), connection, handler)
	return CPXRemoteViewEventPendingConnectionFromID(rv)
}

func (c CPXRemoteViewEventPendingConnection) AcceptConnection() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("acceptConnection"))
}
func (c CPXRemoteViewEventPendingConnection) Activate() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("activate"))
	return rv
}
func (c CPXRemoteViewEventPendingConnection) ConnectionRevokedWithEvent(connection objectivec.IObject, event objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("connection:revokedWithEvent:"), connection, event)
}
func (c CPXRemoteViewEventPendingConnection) RejectConnection() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("rejectConnection"))
}
func (c CPXRemoteViewEventPendingConnection) InitWithConnectionHandler(connection objectivec.IObject, handler objectivec.IObject) CPXRemoteViewEventPendingConnection {
	rv := objc.SendIfResponds[CPXRemoteViewEventPendingConnection](c.ID, objc.Sel("initWithConnection:handler:"), connection, handler)
	return rv
}

func (c CPXRemoteViewEventPendingConnection) Connection() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("connection"))
	return rv
}
func (c CPXRemoteViewEventPendingConnection) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXRemoteViewEventPendingConnection) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXRemoteViewEventPendingConnection) Handler() ICPXRemoteViewEventServer {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("handler"))
	return CPXRemoteViewEventServerFromID(objc.ID(rv))
}
func (c CPXRemoteViewEventPendingConnection) SetHandler(value ICPXRemoteViewEventServer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setHandler:"), value)
}
func (c CPXRemoteViewEventPendingConnection) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CPXRemoteViewEventPendingConnection) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}

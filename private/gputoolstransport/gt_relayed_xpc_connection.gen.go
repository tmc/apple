// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTRelayedXPCConnection] class.
var (
	_GTRelayedXPCConnectionClass     GTRelayedXPCConnectionClass
	_GTRelayedXPCConnectionClassOnce sync.Once
)

func getGTRelayedXPCConnectionClass() GTRelayedXPCConnectionClass {
	_GTRelayedXPCConnectionClassOnce.Do(func() {
		_GTRelayedXPCConnectionClass = GTRelayedXPCConnectionClass{class: objc.GetClass("GTRelayedXPCConnection")}
	})
	return _GTRelayedXPCConnectionClass
}

// GetGTRelayedXPCConnectionClass returns the class object for GTRelayedXPCConnection.
func GetGTRelayedXPCConnectionClass() GTRelayedXPCConnectionClass {
	return getGTRelayedXPCConnectionClass()
}

type GTRelayedXPCConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTRelayedXPCConnectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTRelayedXPCConnectionClass) Alloc() GTRelayedXPCConnection {
	rv := objc.SendIfResponds[GTRelayedXPCConnection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTRelayedXPCConnection.Cancel]
//   - [GTRelayedXPCConnection.IsTrusted]
//   - [GTRelayedXPCConnection.SendMessage]
//   - [GTRelayedXPCConnection.SendMessageReplyHandler]
//   - [GTRelayedXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTRelayedXPCConnection.DispatchMessageReplyConnection]
//   - [GTRelayedXPCConnection.RegisterDispatcherForPort]
//   - [GTRelayedXPCConnection.SendMessageWithReplySyncError]
//   - [GTRelayedXPCConnection._setRoutingPropertiesForMessage]
//   - [GTRelayedXPCConnection.DeregisterDispatcher]
//   - [GTRelayedXPCConnection.RegisterDispatcher]
//   - [GTRelayedXPCConnection.SendMessageAndWaitForDelivery]
//   - [GTRelayedXPCConnection.SetHandleDeviceLocally]
//   - [GTRelayedXPCConnection.InitWithConnectionRoutingInfo]
//   - [GTRelayedXPCConnection.Connection]
//   - [GTRelayedXPCConnection.Error]
//   - [GTRelayedXPCConnection.SetError]
type GTRelayedXPCConnection struct {
	objectivec.Object
}

// GTRelayedXPCConnectionFromID constructs a [GTRelayedXPCConnection] from an objc.ID.
func GTRelayedXPCConnectionFromID(id objc.ID) GTRelayedXPCConnection {
	return GTRelayedXPCConnection{objectivec.Object{ID: id}}
}

// Ensure GTRelayedXPCConnection implements IGTRelayedXPCConnection.
var _ IGTRelayedXPCConnection = GTRelayedXPCConnection{}

// An interface definition for the [GTRelayedXPCConnection] class.
//
// # Methods
//
//   - [IGTRelayedXPCConnection.Cancel]
//   - [IGTRelayedXPCConnection.IsTrusted]
//   - [IGTRelayedXPCConnection.SendMessage]
//   - [IGTRelayedXPCConnection.SendMessageReplyHandler]
//   - [IGTRelayedXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [IGTRelayedXPCConnection.DispatchMessageReplyConnection]
//   - [IGTRelayedXPCConnection.RegisterDispatcherForPort]
//   - [IGTRelayedXPCConnection.SendMessageWithReplySyncError]
//   - [IGTRelayedXPCConnection._setRoutingPropertiesForMessage]
//   - [IGTRelayedXPCConnection.DeregisterDispatcher]
//   - [IGTRelayedXPCConnection.RegisterDispatcher]
//   - [IGTRelayedXPCConnection.SendMessageAndWaitForDelivery]
//   - [IGTRelayedXPCConnection.SetHandleDeviceLocally]
//   - [IGTRelayedXPCConnection.InitWithConnectionRoutingInfo]
//   - [IGTRelayedXPCConnection.Connection]
//   - [IGTRelayedXPCConnection.Error]
//   - [IGTRelayedXPCConnection.SetError]
type IGTRelayedXPCConnection interface {
	objectivec.IObject

	// Topic: Methods

	Cancel()
	IsTrusted() bool
	SendMessage(message objectivec.IObject)
	SendMessageReplyHandler(message objectivec.IObject, handler unsafe.Pointer)
	ActivateWithMessageHandlerAndErrorHandler(handler unsafe.Pointer, handler2 unsafe.Pointer)
	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64)
	SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error)
	_setRoutingPropertiesForMessage(message objectivec.IObject)
	DeregisterDispatcher(dispatcher uint64)
	RegisterDispatcher(dispatcher objectivec.IObject) uint64
	SendMessageAndWaitForDelivery(delivery objectivec.IObject)
	SetHandleDeviceLocally()
	InitWithConnectionRoutingInfo(connection objectivec.IObject, info unsafe.Pointer) GTRelayedXPCConnection
	Connection() objectivec.Object
	Error() objectivec.Object
	SetError(value objectivec.Object)
}

// Init initializes the instance.
func (g GTRelayedXPCConnection) Init() GTRelayedXPCConnection {
	rv := objc.SendIfResponds[GTRelayedXPCConnection](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTRelayedXPCConnection) Autorelease() GTRelayedXPCConnection {
	rv := objc.SendIfResponds[GTRelayedXPCConnection](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTRelayedXPCConnection creates a new GTRelayedXPCConnection instance.
func NewGTRelayedXPCConnection() GTRelayedXPCConnection {
	class := getGTRelayedXPCConnectionClass()
	rv := objc.SendIfResponds[GTRelayedXPCConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTRelayedXPCConnectionWithConnectionRoutingInfo(connection objectivec.IObject, info unsafe.Pointer) GTRelayedXPCConnection {
	instance := getGTRelayedXPCConnectionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:routingInfo:"), connection, info)
	return GTRelayedXPCConnectionFromID(rv)
}

func (g GTRelayedXPCConnection) Cancel() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cancel"))
}
func (g GTRelayedXPCConnection) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isTrusted"))
	return rv
}
func (g GTRelayedXPCConnection) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:"), message)
}
func (g GTRelayedXPCConnection) SendMessageReplyHandler(message objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:replyHandler:"), message, handler)
}
func (g GTRelayedXPCConnection) ActivateWithMessageHandlerAndErrorHandler(handler unsafe.Pointer, handler2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), handler, handler2)
}
func (g GTRelayedXPCConnection) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTRelayedXPCConnection) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (g GTRelayedXPCConnection) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:error:"), sync, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTRelayedXPCConnection) _setRoutingPropertiesForMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_setRoutingPropertiesForMessage:"), message)
}

// SetRoutingPropertiesForMessage is an exported wrapper for the private method _setRoutingPropertiesForMessage.
func (g GTRelayedXPCConnection) SetRoutingPropertiesForMessage(message objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setRoutingPropertiesForMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setRoutingPropertiesForMessage:"}
		return err
	}
	g._setRoutingPropertiesForMessage(message)
	return nil
}

// CanSetRoutingPropertiesForMessage reports whether the receiver responds to the private selector _setRoutingPropertiesForMessage:.
func (g GTRelayedXPCConnection) CanSetRoutingPropertiesForMessage() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setRoutingPropertiesForMessage:"))
}
func (g GTRelayedXPCConnection) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (g GTRelayedXPCConnection) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (g GTRelayedXPCConnection) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}
func (g GTRelayedXPCConnection) SetHandleDeviceLocally() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setHandleDeviceLocally"))
}
func (g GTRelayedXPCConnection) InitWithConnectionRoutingInfo(connection objectivec.IObject, info unsafe.Pointer) GTRelayedXPCConnection {
	rv := objc.SendIfResponds[GTRelayedXPCConnection](g.ID, objc.Sel("initWithConnection:routingInfo:"), connection, info)
	return rv
}

func (g GTRelayedXPCConnection) Connection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTRelayedXPCConnection) Error() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTRelayedXPCConnection) SetError(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [GTRelayedXPCConnection._setRoutingPropertiesForMessage]
//   - [GTRelayedXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTRelayedXPCConnection.Cancel]
//   - [GTRelayedXPCConnection.Connection]
//   - [GTRelayedXPCConnection.DeregisterDispatcher]
//   - [GTRelayedXPCConnection.DispatchMessageReplyConnection]
//   - [GTRelayedXPCConnection.Error]
//   - [GTRelayedXPCConnection.SetError]
//   - [GTRelayedXPCConnection.IsTrusted]
//   - [GTRelayedXPCConnection.RegisterDispatcher]
//   - [GTRelayedXPCConnection.RegisterDispatcherForPort]
//   - [GTRelayedXPCConnection.SendMessage]
//   - [GTRelayedXPCConnection.SendMessageReplyHandler]
//   - [GTRelayedXPCConnection.SendMessageAndWaitForDelivery]
//   - [GTRelayedXPCConnection.SendMessageWithReplySyncError]
//   - [GTRelayedXPCConnection.SetHandleDeviceLocally]
//   - [GTRelayedXPCConnection.InitWithConnectionRoutingInfo]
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
//   - [IGTRelayedXPCConnection._setRoutingPropertiesForMessage]
//   - [IGTRelayedXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [IGTRelayedXPCConnection.Cancel]
//   - [IGTRelayedXPCConnection.Connection]
//   - [IGTRelayedXPCConnection.DeregisterDispatcher]
//   - [IGTRelayedXPCConnection.DispatchMessageReplyConnection]
//   - [IGTRelayedXPCConnection.Error]
//   - [IGTRelayedXPCConnection.SetError]
//   - [IGTRelayedXPCConnection.IsTrusted]
//   - [IGTRelayedXPCConnection.RegisterDispatcher]
//   - [IGTRelayedXPCConnection.RegisterDispatcherForPort]
//   - [IGTRelayedXPCConnection.SendMessage]
//   - [IGTRelayedXPCConnection.SendMessageReplyHandler]
//   - [IGTRelayedXPCConnection.SendMessageAndWaitForDelivery]
//   - [IGTRelayedXPCConnection.SendMessageWithReplySyncError]
//   - [IGTRelayedXPCConnection.SetHandleDeviceLocally]
//   - [IGTRelayedXPCConnection.InitWithConnectionRoutingInfo]
type IGTRelayedXPCConnection interface {
	objectivec.IObject

	// Topic: Methods

	_setRoutingPropertiesForMessage(message objectivec.IObject)
	ActivateWithMessageHandlerAndErrorHandler(handler VoidHandler, handler2 VoidHandler)
	Cancel()
	Connection() objectivec.Object
	DeregisterDispatcher(dispatcher uint64)
	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	Error() objectivec.Object
	SetError(value objectivec.Object)
	IsTrusted() bool
	RegisterDispatcher(dispatcher objectivec.IObject) uint64
	RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64)
	SendMessage(message objectivec.IObject)
	SendMessageReplyHandler(message objectivec.IObject, handler VoidHandler)
	SendMessageAndWaitForDelivery(delivery objectivec.IObject)
	SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error)
	SetHandleDeviceLocally()
	InitWithConnectionRoutingInfo(connection objectivec.IObject, info MessageRemoteRoutingInfo) GTRelayedXPCConnection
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

func NewGTRelayedXPCConnectionWithConnectionRoutingInfo(connection objectivec.IObject, info MessageRemoteRoutingInfo) GTRelayedXPCConnection {
	instance := getGTRelayedXPCConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:routingInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTRelayedXPCConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:routingInfo:"), connection, info)
	return GTRelayedXPCConnectionFromID(rv)
}

func (g GTRelayedXPCConnection) _setRoutingPropertiesForMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setRoutingPropertiesForMessage:"), message)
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
func (g GTRelayedXPCConnection) ActivateWithMessageHandlerAndErrorHandler(handler VoidHandler, handler2 VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(handler2)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), _block0, _block1)
}
func (g GTRelayedXPCConnection) Cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancel"))
}
func (g GTRelayedXPCConnection) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (g GTRelayedXPCConnection) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTRelayedXPCConnection) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isTrusted"))
	return rv
}
func (g GTRelayedXPCConnection) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (g GTRelayedXPCConnection) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (g GTRelayedXPCConnection) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:"), message)
}
func (g GTRelayedXPCConnection) SendMessageReplyHandler(message objectivec.IObject, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:replyHandler:"), message, _block1)
}
func (g GTRelayedXPCConnection) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}
func (g GTRelayedXPCConnection) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:error:"), sync, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTRelayedXPCConnection) SetHandleDeviceLocally() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHandleDeviceLocally"))
}
func (g GTRelayedXPCConnection) InitWithConnectionRoutingInfo(connection objectivec.IObject, info MessageRemoteRoutingInfo) GTRelayedXPCConnection {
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

// ActivateWithMessageHandlerAndErrorHandlerSync is a synchronous wrapper around [GTRelayedXPCConnection.ActivateWithMessageHandlerAndErrorHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTRelayedXPCConnection) ActivateWithMessageHandlerAndErrorHandlerSync(ctx context.Context, handler VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	g.ActivateWithMessageHandlerAndErrorHandler(handler, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SendMessageReplyHandlerSync is a synchronous wrapper around [GTRelayedXPCConnection.SendMessageReplyHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTRelayedXPCConnection) SendMessageReplyHandlerSync(ctx context.Context, message objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.SendMessageReplyHandler(message, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

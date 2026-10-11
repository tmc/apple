// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTServiceConnection] class.
var (
	_GTServiceConnectionClass     GTServiceConnectionClass
	_GTServiceConnectionClassOnce sync.Once
)

func getGTServiceConnectionClass() GTServiceConnectionClass {
	_GTServiceConnectionClassOnce.Do(func() {
		_GTServiceConnectionClass = GTServiceConnectionClass{class: objc.GetClass("GTServiceConnection")}
	})
	return _GTServiceConnectionClass
}

// GetGTServiceConnectionClass returns the class object for GTServiceConnection.
func GetGTServiceConnectionClass() GTServiceConnectionClass {
	return getGTServiceConnectionClass()
}

type GTServiceConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTServiceConnectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTServiceConnectionClass) Alloc() GTServiceConnection {
	rv := objc.SendIfResponds[GTServiceConnection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTServiceConnection.Cancel]
//   - [GTServiceConnection.IsTrusted]
//   - [GTServiceConnection.SendMessage]
//   - [GTServiceConnection.SendMessageReplyHandler]
//   - [GTServiceConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTServiceConnection.DispatchMessageReplyConnection]
//   - [GTServiceConnection.RegisterDispatcherForPort]
//   - [GTServiceConnection.SendMessageWithReplySyncError]
//   - [GTServiceConnection._setRoutingPropertiesForMessage]
//   - [GTServiceConnection._setRoutingPropertiesForMessageWithReplyStreamId]
//   - [GTServiceConnection.DeregisterDispatcher]
//   - [GTServiceConnection.RegisterDispatcher]
//   - [GTServiceConnection.SendMessageWithReplyStreamId]
//   - [GTServiceConnection.SendMessageWithReplyStreamIdReplyHandler]
//   - [GTServiceConnection.SendMessageAndWaitForDelivery]
//   - [GTServiceConnection.SendMessageWithReplySyncReplyStreamIdError]
//   - [GTServiceConnection.InitWithConnectionDevicePort]
//   - [GTServiceConnection.DeviceUDID]
//   - [GTServiceConnection.Connection]
//   - [GTServiceConnection.Error]
//   - [GTServiceConnection.SetError]
type GTServiceConnection struct {
	objectivec.Object
}

// GTServiceConnectionFromID constructs a [GTServiceConnection] from an objc.ID.
func GTServiceConnectionFromID(id objc.ID) GTServiceConnection {
	return GTServiceConnection{objectivec.Object{ID: id}}
}

// Ensure GTServiceConnection implements IGTServiceConnection.
var _ IGTServiceConnection = GTServiceConnection{}

// An interface definition for the [GTServiceConnection] class.
//
// # Methods
//
//   - [IGTServiceConnection.Cancel]
//   - [IGTServiceConnection.IsTrusted]
//   - [IGTServiceConnection.SendMessage]
//   - [IGTServiceConnection.SendMessageReplyHandler]
//   - [IGTServiceConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [IGTServiceConnection.DispatchMessageReplyConnection]
//   - [IGTServiceConnection.RegisterDispatcherForPort]
//   - [IGTServiceConnection.SendMessageWithReplySyncError]
//   - [IGTServiceConnection._setRoutingPropertiesForMessage]
//   - [IGTServiceConnection._setRoutingPropertiesForMessageWithReplyStreamId]
//   - [IGTServiceConnection.DeregisterDispatcher]
//   - [IGTServiceConnection.RegisterDispatcher]
//   - [IGTServiceConnection.SendMessageWithReplyStreamId]
//   - [IGTServiceConnection.SendMessageWithReplyStreamIdReplyHandler]
//   - [IGTServiceConnection.SendMessageAndWaitForDelivery]
//   - [IGTServiceConnection.SendMessageWithReplySyncReplyStreamIdError]
//   - [IGTServiceConnection.InitWithConnectionDevicePort]
//   - [IGTServiceConnection.DeviceUDID]
//   - [IGTServiceConnection.Connection]
//   - [IGTServiceConnection.Error]
//   - [IGTServiceConnection.SetError]
type IGTServiceConnection interface {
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
	_setRoutingPropertiesForMessageWithReplyStreamId(message objectivec.IObject, id uint64)
	DeregisterDispatcher(dispatcher uint64)
	RegisterDispatcher(dispatcher objectivec.IObject) uint64
	SendMessageWithReplyStreamId(message objectivec.IObject, id uint64)
	SendMessageWithReplyStreamIdReplyHandler(message objectivec.IObject, id uint64, handler unsafe.Pointer)
	SendMessageAndWaitForDelivery(delivery objectivec.IObject)
	SendMessageWithReplySyncReplyStreamIdError(sync objectivec.IObject, id uint64) (objectivec.IObject, error)
	InitWithConnectionDevicePort(connection objectivec.IObject, device objectivec.IObject, port uint64) GTServiceConnection
	DeviceUDID() string
	Connection() objectivec.Object
	Error() objectivec.Object
	SetError(value objectivec.Object)
}

// Init initializes the instance.
func (g GTServiceConnection) Init() GTServiceConnection {
	rv := objc.SendIfResponds[GTServiceConnection](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTServiceConnection) Autorelease() GTServiceConnection {
	rv := objc.SendIfResponds[GTServiceConnection](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTServiceConnection creates a new GTServiceConnection instance.
func NewGTServiceConnection() GTServiceConnection {
	class := getGTServiceConnectionClass()
	rv := objc.SendIfResponds[GTServiceConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTServiceConnectionWithConnectionDevicePort(connection objectivec.IObject, device objectivec.IObject, port uint64) GTServiceConnection {
	instance := getGTServiceConnectionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:device:port:"), connection, device, port)
	return GTServiceConnectionFromID(rv)
}

func (g GTServiceConnection) Cancel() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cancel"))
}
func (g GTServiceConnection) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isTrusted"))
	return rv
}
func (g GTServiceConnection) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:"), message)
}
func (g GTServiceConnection) SendMessageReplyHandler(message objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:replyHandler:"), message, handler)
}
func (g GTServiceConnection) ActivateWithMessageHandlerAndErrorHandler(handler unsafe.Pointer, handler2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), handler, handler2)
}
func (g GTServiceConnection) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTServiceConnection) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (g GTServiceConnection) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:error:"), sync, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTServiceConnection) _setRoutingPropertiesForMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_setRoutingPropertiesForMessage:"), message)
}

// SetRoutingPropertiesForMessage is an exported wrapper for the private method _setRoutingPropertiesForMessage.
func (g GTServiceConnection) SetRoutingPropertiesForMessage(message objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setRoutingPropertiesForMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setRoutingPropertiesForMessage:"}
		return err
	}
	g._setRoutingPropertiesForMessage(message)
	return nil
}

// CanSetRoutingPropertiesForMessage reports whether the receiver responds to the private selector _setRoutingPropertiesForMessage:.
func (g GTServiceConnection) CanSetRoutingPropertiesForMessage() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setRoutingPropertiesForMessage:"))
}
func (g GTServiceConnection) _setRoutingPropertiesForMessageWithReplyStreamId(message objectivec.IObject, id uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_setRoutingPropertiesForMessage:withReplyStreamId:"), message, id)
}

// SetRoutingPropertiesForMessageWithReplyStreamId is an exported wrapper for the private method _setRoutingPropertiesForMessageWithReplyStreamId.
func (g GTServiceConnection) SetRoutingPropertiesForMessageWithReplyStreamId(message objectivec.IObject, id uint64) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_setRoutingPropertiesForMessage:withReplyStreamId:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setRoutingPropertiesForMessage:withReplyStreamId:"}
		return err
	}
	g._setRoutingPropertiesForMessageWithReplyStreamId(message, id)
	return nil
}

// CanSetRoutingPropertiesForMessageWithReplyStreamId reports whether the receiver responds to the private selector _setRoutingPropertiesForMessage:withReplyStreamId:.
func (g GTServiceConnection) CanSetRoutingPropertiesForMessageWithReplyStreamId() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_setRoutingPropertiesForMessage:withReplyStreamId:"))
}
func (g GTServiceConnection) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (g GTServiceConnection) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (g GTServiceConnection) SendMessageWithReplyStreamId(message objectivec.IObject, id uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:withReplyStreamId:"), message, id)
}
func (g GTServiceConnection) SendMessageWithReplyStreamIdReplyHandler(message objectivec.IObject, id uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:withReplyStreamId:replyHandler:"), message, id, handler)
}
func (g GTServiceConnection) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}
func (g GTServiceConnection) SendMessageWithReplySyncReplyStreamIdError(sync objectivec.IObject, id uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:replyStreamId:error:"), sync, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTServiceConnection) InitWithConnectionDevicePort(connection objectivec.IObject, device objectivec.IObject, port uint64) GTServiceConnection {
	rv := objc.SendIfResponds[GTServiceConnection](g.ID, objc.Sel("initWithConnection:device:port:"), connection, device, port)
	return rv
}

func (g GTServiceConnection) DeviceUDID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceUDID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTServiceConnection) Connection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTServiceConnection) Error() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTServiceConnection) SetError(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}

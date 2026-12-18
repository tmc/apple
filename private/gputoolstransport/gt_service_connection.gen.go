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
//   - [GTServiceConnection._setRoutingPropertiesForMessage]
//   - [GTServiceConnection._setRoutingPropertiesForMessageWithReplyStreamId]
//   - [GTServiceConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTServiceConnection.Cancel]
//   - [GTServiceConnection.Connection]
//   - [GTServiceConnection.DeregisterDispatcher]
//   - [GTServiceConnection.DeviceUDID]
//   - [GTServiceConnection.DispatchMessageReplyConnection]
//   - [GTServiceConnection.Error]
//   - [GTServiceConnection.SetError]
//   - [GTServiceConnection.IsTrusted]
//   - [GTServiceConnection.RegisterDispatcher]
//   - [GTServiceConnection.RegisterDispatcherForPort]
//   - [GTServiceConnection.SendMessage]
//   - [GTServiceConnection.SendMessageReplyHandler]
//   - [GTServiceConnection.SendMessageWithReplyStreamId]
//   - [GTServiceConnection.SendMessageWithReplyStreamIdReplyHandler]
//   - [GTServiceConnection.SendMessageAndWaitForDelivery]
//   - [GTServiceConnection.SendMessageWithReplySyncError]
//   - [GTServiceConnection.SendMessageWithReplySyncReplyStreamIdError]
//   - [GTServiceConnection.InitWithConnectionDevicePort]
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
//   - [IGTServiceConnection._setRoutingPropertiesForMessage]
//   - [IGTServiceConnection._setRoutingPropertiesForMessageWithReplyStreamId]
//   - [IGTServiceConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [IGTServiceConnection.Cancel]
//   - [IGTServiceConnection.Connection]
//   - [IGTServiceConnection.DeregisterDispatcher]
//   - [IGTServiceConnection.DeviceUDID]
//   - [IGTServiceConnection.DispatchMessageReplyConnection]
//   - [IGTServiceConnection.Error]
//   - [IGTServiceConnection.SetError]
//   - [IGTServiceConnection.IsTrusted]
//   - [IGTServiceConnection.RegisterDispatcher]
//   - [IGTServiceConnection.RegisterDispatcherForPort]
//   - [IGTServiceConnection.SendMessage]
//   - [IGTServiceConnection.SendMessageReplyHandler]
//   - [IGTServiceConnection.SendMessageWithReplyStreamId]
//   - [IGTServiceConnection.SendMessageWithReplyStreamIdReplyHandler]
//   - [IGTServiceConnection.SendMessageAndWaitForDelivery]
//   - [IGTServiceConnection.SendMessageWithReplySyncError]
//   - [IGTServiceConnection.SendMessageWithReplySyncReplyStreamIdError]
//   - [IGTServiceConnection.InitWithConnectionDevicePort]
type IGTServiceConnection interface {
	objectivec.IObject

	// Topic: Methods

	_setRoutingPropertiesForMessage(message objectivec.IObject)
	_setRoutingPropertiesForMessageWithReplyStreamId(message objectivec.IObject, id uint64)
	ActivateWithMessageHandlerAndErrorHandler(handler VoidHandler, handler2 VoidHandler)
	Cancel()
	Connection() objectivec.Object
	DeregisterDispatcher(dispatcher uint64)
	DeviceUDID() string
	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	Error() objectivec.Object
	SetError(value objectivec.Object)
	IsTrusted() bool
	RegisterDispatcher(dispatcher objectivec.IObject) uint64
	RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64)
	SendMessage(message objectivec.IObject)
	SendMessageReplyHandler(message objectivec.IObject, handler VoidHandler)
	SendMessageWithReplyStreamId(message objectivec.IObject, id uint64)
	SendMessageWithReplyStreamIdReplyHandler(message objectivec.IObject, id uint64, handler VoidHandler)
	SendMessageAndWaitForDelivery(delivery objectivec.IObject)
	SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error)
	SendMessageWithReplySyncReplyStreamIdError(sync objectivec.IObject, id uint64) (objectivec.IObject, error)
	InitWithConnectionDevicePort(connection objectivec.IObject, device objectivec.IObject, port uint64) GTServiceConnection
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:device:port:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTServiceConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:device:port:"), connection, device, port)
	return GTServiceConnectionFromID(rv)
}

func (g GTServiceConnection) _setRoutingPropertiesForMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setRoutingPropertiesForMessage:"), message)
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
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_setRoutingPropertiesForMessage:withReplyStreamId:"), message, id)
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
func (g GTServiceConnection) ActivateWithMessageHandlerAndErrorHandler(handler VoidHandler, handler2 VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(handler2)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), _block0, _block1)
}
func (g GTServiceConnection) Cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancel"))
}
func (g GTServiceConnection) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (g GTServiceConnection) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTServiceConnection) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isTrusted"))
	return rv
}
func (g GTServiceConnection) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (g GTServiceConnection) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (g GTServiceConnection) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:"), message)
}
func (g GTServiceConnection) SendMessageReplyHandler(message objectivec.IObject, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:replyHandler:"), message, _block1)
}
func (g GTServiceConnection) SendMessageWithReplyStreamId(message objectivec.IObject, id uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:withReplyStreamId:"), message, id)
}
func (g GTServiceConnection) SendMessageWithReplyStreamIdReplyHandler(message objectivec.IObject, id uint64, handler VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:withReplyStreamId:replyHandler:"), message, id, _block2)
}
func (g GTServiceConnection) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}
func (g GTServiceConnection) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:error:"), sync, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTServiceConnection) SendMessageWithReplySyncReplyStreamIdError(sync objectivec.IObject, id uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:replyStreamId:error:"), sync, id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTServiceConnection) InitWithConnectionDevicePort(connection objectivec.IObject, device objectivec.IObject, port uint64) GTServiceConnection {
	rv := objc.SendIfResponds[GTServiceConnection](g.ID, objc.Sel("initWithConnection:device:port:"), connection, device, port)
	return rv
}

func (g GTServiceConnection) Connection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTServiceConnection) DeviceUDID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceUDID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTServiceConnection) Error() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTServiceConnection) SetError(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}

// ActivateWithMessageHandlerAndErrorHandlerSync is a synchronous wrapper around [GTServiceConnection.ActivateWithMessageHandlerAndErrorHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTServiceConnection) ActivateWithMessageHandlerAndErrorHandlerSync(ctx context.Context, handler VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	g.ActivateWithMessageHandlerAndErrorHandler(handler, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SendMessageReplyHandlerSync is a synchronous wrapper around [GTServiceConnection.SendMessageReplyHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTServiceConnection) SendMessageReplyHandlerSync(ctx context.Context, message objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.SendMessageReplyHandler(message, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SendMessageWithReplyStreamIdReplyHandlerSync is a synchronous wrapper around [GTServiceConnection.SendMessageWithReplyStreamIdReplyHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTServiceConnection) SendMessageWithReplyStreamIdReplyHandlerSync(ctx context.Context, message objectivec.IObject, id uint64) error {
	done := objcresult.New(func(*struct{}) {})
	g.SendMessageWithReplyStreamIdReplyHandler(message, id, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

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

// The class instance for the [GTLocalXPCConnection] class.
var (
	_GTLocalXPCConnectionClass     GTLocalXPCConnectionClass
	_GTLocalXPCConnectionClassOnce sync.Once
)

func getGTLocalXPCConnectionClass() GTLocalXPCConnectionClass {
	_GTLocalXPCConnectionClassOnce.Do(func() {
		_GTLocalXPCConnectionClass = GTLocalXPCConnectionClass{class: objc.GetClass("GTLocalXPCConnection")}
	})
	return _GTLocalXPCConnectionClass
}

// GetGTLocalXPCConnectionClass returns the class object for GTLocalXPCConnection.
func GetGTLocalXPCConnectionClass() GTLocalXPCConnectionClass {
	return getGTLocalXPCConnectionClass()
}

type GTLocalXPCConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTLocalXPCConnectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTLocalXPCConnectionClass) Alloc() GTLocalXPCConnection {
	rv := objc.SendIfResponds[GTLocalXPCConnection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTLocalXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTLocalXPCConnection.Cancel]
//   - [GTLocalXPCConnection.Connection]
//   - [GTLocalXPCConnection.DeregisterDispatcher]
//   - [GTLocalXPCConnection.DispatchMessageReplyConnection]
//   - [GTLocalXPCConnection.Error]
//   - [GTLocalXPCConnection.SetError]
//   - [GTLocalXPCConnection.IsTrusted]
//   - [GTLocalXPCConnection.RegisterDispatcher]
//   - [GTLocalXPCConnection.RegisterDispatcherForPort]
//   - [GTLocalXPCConnection.SendMessage]
//   - [GTLocalXPCConnection.SendMessageReplyHandler]
//   - [GTLocalXPCConnection.SendMessageAndWaitForDelivery]
//   - [GTLocalXPCConnection.SendMessageWithReplySync]
//   - [GTLocalXPCConnection.SendMessageWithReplySyncError]
//   - [GTLocalXPCConnection.InitWithTransactionScopedXPCConnectionMessageQueue]
//   - [GTLocalXPCConnection.InitWithXPCConnectionMessageQueue]
type GTLocalXPCConnection struct {
	objectivec.Object
}

// GTLocalXPCConnectionFromID constructs a [GTLocalXPCConnection] from an objc.ID.
func GTLocalXPCConnectionFromID(id objc.ID) GTLocalXPCConnection {
	return GTLocalXPCConnection{objectivec.Object{ID: id}}
}

// Ensure GTLocalXPCConnection implements IGTLocalXPCConnection.
var _ IGTLocalXPCConnection = GTLocalXPCConnection{}

// An interface definition for the [GTLocalXPCConnection] class.
//
// # Methods
//
//   - [IGTLocalXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [IGTLocalXPCConnection.Cancel]
//   - [IGTLocalXPCConnection.Connection]
//   - [IGTLocalXPCConnection.DeregisterDispatcher]
//   - [IGTLocalXPCConnection.DispatchMessageReplyConnection]
//   - [IGTLocalXPCConnection.Error]
//   - [IGTLocalXPCConnection.SetError]
//   - [IGTLocalXPCConnection.IsTrusted]
//   - [IGTLocalXPCConnection.RegisterDispatcher]
//   - [IGTLocalXPCConnection.RegisterDispatcherForPort]
//   - [IGTLocalXPCConnection.SendMessage]
//   - [IGTLocalXPCConnection.SendMessageReplyHandler]
//   - [IGTLocalXPCConnection.SendMessageAndWaitForDelivery]
//   - [IGTLocalXPCConnection.SendMessageWithReplySync]
//   - [IGTLocalXPCConnection.SendMessageWithReplySyncError]
//   - [IGTLocalXPCConnection.InitWithTransactionScopedXPCConnectionMessageQueue]
//   - [IGTLocalXPCConnection.InitWithXPCConnectionMessageQueue]
type IGTLocalXPCConnection interface {
	objectivec.IObject

	// Topic: Methods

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
	SendMessageWithReplySync(sync objectivec.IObject) objectivec.IObject
	SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error)
	InitWithTransactionScopedXPCConnectionMessageQueue(xPCConnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection
	InitWithXPCConnectionMessageQueue(xPCConnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection
}

// Init initializes the instance.
func (g GTLocalXPCConnection) Init() GTLocalXPCConnection {
	rv := objc.SendIfResponds[GTLocalXPCConnection](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTLocalXPCConnection) Autorelease() GTLocalXPCConnection {
	rv := objc.SendIfResponds[GTLocalXPCConnection](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTLocalXPCConnection creates a new GTLocalXPCConnection instance.
func NewGTLocalXPCConnection() GTLocalXPCConnection {
	class := getGTLocalXPCConnectionClass()
	rv := objc.SendIfResponds[GTLocalXPCConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTLocalXPCConnectionWithTransactionScopedXPCConnectionMessageQueue(xPCConnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	instance := getGTLocalXPCConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTransactionScopedXPCConnection:messageQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTLocalXPCConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTransactionScopedXPCConnection:messageQueue:"), xPCConnection, queue)
	return GTLocalXPCConnectionFromID(rv)
}

func NewGTLocalXPCConnectionWithXPCConnectionMessageQueue(xPCConnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	instance := getGTLocalXPCConnectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithXPCConnection:messageQueue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTLocalXPCConnection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithXPCConnection:messageQueue:"), xPCConnection, queue)
	return GTLocalXPCConnectionFromID(rv)
}

func (g GTLocalXPCConnection) ActivateWithMessageHandlerAndErrorHandler(handler VoidHandler, handler2 VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	_block1, _cleanup1 := NewVoidBlock(handler2)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), _block0, _block1)
}
func (g GTLocalXPCConnection) Cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancel"))
}
func (g GTLocalXPCConnection) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (g GTLocalXPCConnection) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTLocalXPCConnection) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isTrusted"))
	return rv
}
func (g GTLocalXPCConnection) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (g GTLocalXPCConnection) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (g GTLocalXPCConnection) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:"), message)
}
func (g GTLocalXPCConnection) SendMessageReplyHandler(message objectivec.IObject, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:replyHandler:"), message, _block1)
}
func (g GTLocalXPCConnection) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}
func (g GTLocalXPCConnection) SendMessageWithReplySync(sync objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:"), sync)
	return objectivec.Object{ID: rv}
}
func (g GTLocalXPCConnection) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:error:"), sync, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTLocalXPCConnection) InitWithTransactionScopedXPCConnectionMessageQueue(xPCConnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	rv := objc.SendIfResponds[GTLocalXPCConnection](g.ID, objc.Sel("initWithTransactionScopedXPCConnection:messageQueue:"), xPCConnection, queue)
	return rv
}
func (g GTLocalXPCConnection) InitWithXPCConnectionMessageQueue(xPCConnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	rv := objc.SendIfResponds[GTLocalXPCConnection](g.ID, objc.Sel("initWithXPCConnection:messageQueue:"), xPCConnection, queue)
	return rv
}

func (g GTLocalXPCConnection) Connection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTLocalXPCConnection) Error() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTLocalXPCConnection) SetError(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}

// ActivateWithMessageHandlerAndErrorHandlerSync is a synchronous wrapper around [GTLocalXPCConnection.ActivateWithMessageHandlerAndErrorHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTLocalXPCConnection) ActivateWithMessageHandlerAndErrorHandlerSync(ctx context.Context, handler VoidHandler) error {
	done := objcresult.New(func(*struct{}) {})
	g.ActivateWithMessageHandlerAndErrorHandler(handler, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SendMessageReplyHandlerSync is a synchronous wrapper around [GTLocalXPCConnection.SendMessageReplyHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTLocalXPCConnection) SendMessageReplyHandlerSync(ctx context.Context, message objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	g.SendMessageReplyHandler(message, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

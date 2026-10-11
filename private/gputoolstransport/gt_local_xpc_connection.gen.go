// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [GTLocalXPCConnection.Cancel]
//   - [GTLocalXPCConnection.SendMessageWithReplySync]
//   - [GTLocalXPCConnection.IsTrusted]
//   - [GTLocalXPCConnection.SendMessage]
//   - [GTLocalXPCConnection.SendMessageReplyHandler]
//   - [GTLocalXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTLocalXPCConnection.DispatchMessageReplyConnection]
//   - [GTLocalXPCConnection.RegisterDispatcherForPort]
//   - [GTLocalXPCConnection.SendMessageWithReplySyncError]
//   - [GTLocalXPCConnection.DeregisterDispatcher]
//   - [GTLocalXPCConnection.RegisterDispatcher]
//   - [GTLocalXPCConnection.SendMessageAndWaitForDelivery]
//   - [GTLocalXPCConnection.InitWithTransactionScopedXPCConnectionMessageQueue]
//   - [GTLocalXPCConnection.InitWithXPCConnectionMessageQueue]
//   - [GTLocalXPCConnection.Connection]
//   - [GTLocalXPCConnection.Error]
//   - [GTLocalXPCConnection.SetError]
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
//   - [IGTLocalXPCConnection.Cancel]
//   - [IGTLocalXPCConnection.SendMessageWithReplySync]
//   - [IGTLocalXPCConnection.IsTrusted]
//   - [IGTLocalXPCConnection.SendMessage]
//   - [IGTLocalXPCConnection.SendMessageReplyHandler]
//   - [IGTLocalXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [IGTLocalXPCConnection.DispatchMessageReplyConnection]
//   - [IGTLocalXPCConnection.RegisterDispatcherForPort]
//   - [IGTLocalXPCConnection.SendMessageWithReplySyncError]
//   - [IGTLocalXPCConnection.DeregisterDispatcher]
//   - [IGTLocalXPCConnection.RegisterDispatcher]
//   - [IGTLocalXPCConnection.SendMessageAndWaitForDelivery]
//   - [IGTLocalXPCConnection.InitWithTransactionScopedXPCConnectionMessageQueue]
//   - [IGTLocalXPCConnection.InitWithXPCConnectionMessageQueue]
//   - [IGTLocalXPCConnection.Connection]
//   - [IGTLocalXPCConnection.Error]
//   - [IGTLocalXPCConnection.SetError]
type IGTLocalXPCConnection interface {
	objectivec.IObject

	// Topic: Methods

	Cancel()
	SendMessageWithReplySync(sync objectivec.IObject) objectivec.IObject
	IsTrusted() bool
	SendMessage(message objectivec.IObject)
	SendMessageReplyHandler(message objectivec.IObject, handler unsafe.Pointer)
	ActivateWithMessageHandlerAndErrorHandler(handler unsafe.Pointer, handler2 unsafe.Pointer)
	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64)
	SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error)
	DeregisterDispatcher(dispatcher uint64)
	RegisterDispatcher(dispatcher objectivec.IObject) uint64
	SendMessageAndWaitForDelivery(delivery objectivec.IObject)
	InitWithTransactionScopedXPCConnectionMessageQueue(xpcconnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection
	InitWithXPCConnectionMessageQueue(xpcconnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection
	Connection() objectivec.Object
	Error() objectivec.Object
	SetError(value objectivec.Object)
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

func NewGTLocalXPCConnectionWithTransactionScopedXPCConnectionMessageQueue(xpcconnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	instance := getGTLocalXPCConnectionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTransactionScopedXPCConnection:messageQueue:"), xpcconnection, queue)
	return GTLocalXPCConnectionFromID(rv)
}

func NewGTLocalXPCConnectionWithXPCConnectionMessageQueue(xpcconnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	instance := getGTLocalXPCConnectionClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithXPCConnection:messageQueue:"), xpcconnection, queue)
	return GTLocalXPCConnectionFromID(rv)
}

func (g GTLocalXPCConnection) Cancel() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cancel"))
}
func (g GTLocalXPCConnection) SendMessageWithReplySync(sync objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:"), sync)
	return objectivec.Object{ID: rv}
}
func (g GTLocalXPCConnection) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isTrusted"))
	return rv
}
func (g GTLocalXPCConnection) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:"), message)
}
func (g GTLocalXPCConnection) SendMessageReplyHandler(message objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessage:replyHandler:"), message, handler)
}
func (g GTLocalXPCConnection) ActivateWithMessageHandlerAndErrorHandler(handler unsafe.Pointer, handler2 unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), handler, handler2)
}
func (g GTLocalXPCConnection) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTLocalXPCConnection) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (g GTLocalXPCConnection) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](g.ID, objc.Sel("sendMessageWithReplySync:error:"), sync, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTLocalXPCConnection) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (g GTLocalXPCConnection) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (g GTLocalXPCConnection) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}
func (g GTLocalXPCConnection) InitWithTransactionScopedXPCConnectionMessageQueue(xpcconnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	rv := objc.SendIfResponds[GTLocalXPCConnection](g.ID, objc.Sel("initWithTransactionScopedXPCConnection:messageQueue:"), xpcconnection, queue)
	return rv
}
func (g GTLocalXPCConnection) InitWithXPCConnectionMessageQueue(xpcconnection objectivec.IObject, queue objectivec.IObject) GTLocalXPCConnection {
	rv := objc.SendIfResponds[GTLocalXPCConnection](g.ID, objc.Sel("initWithXPCConnection:messageQueue:"), xpcconnection, queue)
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

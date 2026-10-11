// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTXPCConnection protocol.
type GTXPCConnection interface {
	objectivec.IObject

	// Cancel protocol.
	Cancel()

	// IsTrusted protocol.
	IsTrusted() bool

	// SendMessage protocol.
	SendMessage(message objectivec.IObject)

	// SendMessageReplyHandler protocol.
	SendMessageReplyHandler(message objectivec.IObject, handler unsafe.Pointer)

	// ActivateWithMessageHandlerAndErrorHandler protocol.
	ActivateWithMessageHandlerAndErrorHandler(handler unsafe.Pointer, handler2 unsafe.Pointer)

	// DispatchMessageReplyConnection protocol.
	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)

	// RegisterDispatcherForPort protocol.
	RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64)

	// SendMessageWithReplySyncError protocol.
	SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error)

	// DeregisterDispatcher protocol.
	DeregisterDispatcher(dispatcher uint64)

	// RegisterDispatcher protocol.
	RegisterDispatcher(dispatcher objectivec.IObject) uint64

	// SendMessageAndWaitForDelivery protocol.
	SendMessageAndWaitForDelivery(delivery objectivec.IObject)
}

// GTXPCConnectionObject wraps an existing Objective-C object that conforms to the GTXPCConnection protocol.
type GTXPCConnectionObject struct {
	objectivec.Object
}

func (o GTXPCConnectionObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTXPCConnectionObjectFromID constructs a [GTXPCConnectionObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTXPCConnectionObjectFromID(id objc.ID) GTXPCConnectionObject {
	return GTXPCConnectionObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTXPCConnectionObject) Cancel() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cancel"))
}
func (o GTXPCConnectionObject) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isTrusted"))
	return rv
}
func (o GTXPCConnectionObject) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMessage:"), message)
}
func (o GTXPCConnectionObject) SendMessageReplyHandler(message objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMessage:replyHandler:"), message, handler)
}
func (o GTXPCConnectionObject) ActivateWithMessageHandlerAndErrorHandler(handler unsafe.Pointer, handler2 unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), handler, handler2)
}
func (o GTXPCConnectionObject) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (o GTXPCConnectionObject) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (o GTXPCConnectionObject) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("sendMessageWithReplySync:error:"), sync)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTXPCConnectionObject) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (o GTXPCConnectionObject) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (o GTXPCConnectionObject) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}

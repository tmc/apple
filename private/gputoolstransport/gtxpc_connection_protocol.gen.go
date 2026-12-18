// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTXPCConnection protocol.
type GTXPCConnection interface {
	objectivec.IObject

	// ActivateWithMessageHandlerAndErrorHandler protocol.
	ActivateWithMessageHandlerAndErrorHandler(handler OSXPCObjectObjectHandler, handler2 OSXPCObjectObjectHandler)

	// Cancel protocol.
	Cancel()

	// Connection protocol.
	Connection() objectivec.IObject

	// DeregisterDispatcher protocol.
	DeregisterDispatcher(dispatcher uint64)

	// DispatchMessageReplyConnection protocol.
	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)

	// Error protocol.
	Error() objectivec.IObject

	// IsTrusted protocol.
	IsTrusted() bool

	// RegisterDispatcher protocol.
	RegisterDispatcher(dispatcher objectivec.IObject) uint64

	// RegisterDispatcherForPort protocol.
	RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64)

	// SendMessage protocol.
	SendMessage(message objectivec.IObject)

	// SendMessageReplyHandler protocol.
	SendMessageReplyHandler(message objectivec.IObject, handler OSXPCObjectObjectErrorHandler)

	// SendMessageAndWaitForDelivery protocol.
	SendMessageAndWaitForDelivery(delivery objectivec.IObject)

	// SendMessageWithReplySyncError protocol.
	SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error)

	// SetError protocol.
	SetError(error_ objectivec.IObject)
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

func (o GTXPCConnectionObject) ActivateWithMessageHandlerAndErrorHandler(handler OSXPCObjectObjectHandler, handler2 OSXPCObjectObjectHandler) {
	_block0, _cleanup0 := NewOSXPCObjectObjectBlock(handler)
	defer _cleanup0()
	_block1, _cleanup1 := NewOSXPCObjectObjectBlock(handler2)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("activateWithMessageHandler:andErrorHandler:"), _block0, _block1)
}
func (o GTXPCConnectionObject) Cancel() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cancel"))
}
func (o GTXPCConnectionObject) Connection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("connection"))
	return objectivec.Object{ID: rv}
}
func (o GTXPCConnectionObject) DeregisterDispatcher(dispatcher uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterDispatcher:"), dispatcher)
}
func (o GTXPCConnectionObject) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (o GTXPCConnectionObject) Error() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("error"))
	return objectivec.Object{ID: rv}
}
func (o GTXPCConnectionObject) IsTrusted() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isTrusted"))
	return rv
}
func (o GTXPCConnectionObject) RegisterDispatcher(dispatcher objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("registerDispatcher:"), dispatcher)
	return rv
}
func (o GTXPCConnectionObject) RegisterDispatcherForPort(dispatcher objectivec.IObject, port uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("registerDispatcher:forPort:"), dispatcher, port)
}
func (o GTXPCConnectionObject) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMessage:"), message)
}
func (o GTXPCConnectionObject) SendMessageReplyHandler(message objectivec.IObject, handler OSXPCObjectObjectErrorHandler) {
	_block1, _cleanup1 := NewOSXPCObjectObjectErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMessage:replyHandler:"), message, _block1)
}
func (o GTXPCConnectionObject) SendMessageAndWaitForDelivery(delivery objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendMessageAndWaitForDelivery:"), delivery)
}
func (o GTXPCConnectionObject) SendMessageWithReplySyncError(sync objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("sendMessageWithReplySync:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "sendMessageWithReplySync:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("sendMessageWithReplySync:error:"), sync)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTXPCConnectionObject) SetError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setError:"), error_)
}

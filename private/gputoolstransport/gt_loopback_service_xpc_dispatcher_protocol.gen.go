// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTLoopbackServiceXPCDispatcher protocol.
type GTLoopbackServiceXPCDispatcher interface {
	objectivec.IObject

	// Echo_ReplyConnection protocol.
	Echo_ReplyConnection(echo_ objectivec.IObject, connection objectivec.IObject)

	// Echo_completionHandler_ReplyConnection protocol.
	Echo_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// Echo_repeat_callback_ReplyConnection protocol.
	Echo_repeat_callback_ReplyConnection(echo_repeat_callback_ objectivec.IObject, connection objectivec.IObject)

	// Echo_repeat_callback_complete_ReplyConnection protocol.
	Echo_repeat_callback_complete_ReplyConnection(echo_repeat_callback_complete_ objectivec.IObject, connection objectivec.IObject)
}

// GTLoopbackServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTLoopbackServiceXPCDispatcher protocol.
type GTLoopbackServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTLoopbackServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTLoopbackServiceXPCDispatcherObjectFromID constructs a [GTLoopbackServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTLoopbackServiceXPCDispatcherObjectFromID(id objc.ID) GTLoopbackServiceXPCDispatcherObject {
	return GTLoopbackServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTLoopbackServiceXPCDispatcherObject) Echo_ReplyConnection(echo_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("echo_:replyConnection:"), echo_, connection)
}
func (o GTLoopbackServiceXPCDispatcherObject) Echo_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("echo_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTLoopbackServiceXPCDispatcherObject) Echo_repeat_callback_ReplyConnection(echo_repeat_callback_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("echo_repeat_callback_:replyConnection:"), echo_repeat_callback_, connection)
}
func (o GTLoopbackServiceXPCDispatcherObject) Echo_repeat_callback_complete_ReplyConnection(echo_repeat_callback_complete_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("echo_repeat_callback_complete_:replyConnection:"), echo_repeat_callback_complete_, connection)
}

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTDisplayServiceXPCDispatcher protocol.
type GTDisplayServiceXPCDispatcher interface {
	objectivec.IObject

	// BroadcastDisconnectReplyConnection protocol.
	BroadcastDisconnectReplyConnection(disconnect objectivec.IObject, connection objectivec.IObject)

	// Show_completionHandler_ReplyConnection protocol.
	Show_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// TerminateProcessReplyConnection protocol.
	TerminateProcessReplyConnection(process objectivec.IObject, connection objectivec.IObject)

	// Update_completionHandler_ReplyConnection protocol.
	Update_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)
}

// GTDisplayServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTDisplayServiceXPCDispatcher protocol.
type GTDisplayServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTDisplayServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTDisplayServiceXPCDispatcherObjectFromID constructs a [GTDisplayServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTDisplayServiceXPCDispatcherObjectFromID(id objc.ID) GTDisplayServiceXPCDispatcherObject {
	return GTDisplayServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTDisplayServiceXPCDispatcherObject) BroadcastDisconnectReplyConnection(disconnect objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("broadcastDisconnect:replyConnection:"), disconnect, connection)
}
func (o GTDisplayServiceXPCDispatcherObject) Show_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("show_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTDisplayServiceXPCDispatcherObject) TerminateProcessReplyConnection(process objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateProcess:replyConnection:"), process, connection)
}
func (o GTDisplayServiceXPCDispatcherObject) Update_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("update_completionHandler_:replyConnection:"), handler_, connection)
}

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLCaptureServiceXPCDispatcher protocol.
type GTMTLCaptureServiceXPCDispatcher interface {
	objectivec.IObject

	// NextRequestIDReplyConnection protocol.
	NextRequestIDReplyConnection(id objectivec.IObject, connection objectivec.IObject)

	// Query_ReplyConnection protocol.
	Query_ReplyConnection(query_ objectivec.IObject, connection objectivec.IObject)

	// StartWithDescriptor_completionHandler_ReplyConnection protocol.
	StartWithDescriptor_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// StopReplyConnection protocol.
	StopReplyConnection(stop objectivec.IObject, connection objectivec.IObject)

	// Update_ReplyConnection protocol.
	Update_ReplyConnection(update_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLCaptureServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLCaptureServiceXPCDispatcher protocol.
type GTMTLCaptureServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLCaptureServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLCaptureServiceXPCDispatcherObjectFromID constructs a [GTMTLCaptureServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLCaptureServiceXPCDispatcherObjectFromID(id objc.ID) GTMTLCaptureServiceXPCDispatcherObject {
	return GTMTLCaptureServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLCaptureServiceXPCDispatcherObject) NextRequestIDReplyConnection(id objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("nextRequestID:replyConnection:"), id, connection)
}
func (o GTMTLCaptureServiceXPCDispatcherObject) Query_ReplyConnection(query_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("query_:replyConnection:"), query_, connection)
}
func (o GTMTLCaptureServiceXPCDispatcherObject) StartWithDescriptor_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startWithDescriptor_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTMTLCaptureServiceXPCDispatcherObject) StopReplyConnection(stop objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stop:replyConnection:"), stop, connection)
}
func (o GTMTLCaptureServiceXPCDispatcherObject) Update_ReplyConnection(update_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("update_:replyConnection:"), update_, connection)
}

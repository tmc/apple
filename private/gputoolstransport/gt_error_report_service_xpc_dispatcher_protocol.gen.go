// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTErrorReportServiceXPCDispatcher protocol.
type GTErrorReportServiceXPCDispatcher interface {
	objectivec.IObject

	// FetchRejectedConnections_ReplyConnection protocol.
	FetchRejectedConnections_ReplyConnection(connections_ objectivec.IObject, connection objectivec.IObject)
}

// GTErrorReportServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTErrorReportServiceXPCDispatcher protocol.
type GTErrorReportServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTErrorReportServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTErrorReportServiceXPCDispatcherObjectFromID constructs a [GTErrorReportServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTErrorReportServiceXPCDispatcherObjectFromID(id objc.ID) GTErrorReportServiceXPCDispatcherObject {
	return GTErrorReportServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTErrorReportServiceXPCDispatcherObject) FetchRejectedConnections_ReplyConnection(connections_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchRejectedConnections_:replyConnection:"), connections_, connection)
}

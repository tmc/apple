// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTErrorReportServiceObserverXPCDispatcher protocol.
type GTErrorReportServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyRejectedConnections_ReplyConnection protocol.
	NotifyRejectedConnections_ReplyConnection(connections_ objectivec.IObject, connection objectivec.IObject)
}

// GTErrorReportServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTErrorReportServiceObserverXPCDispatcher protocol.
type GTErrorReportServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTErrorReportServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTErrorReportServiceObserverXPCDispatcherObjectFromID constructs a [GTErrorReportServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTErrorReportServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTErrorReportServiceObserverXPCDispatcherObject {
	return GTErrorReportServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTErrorReportServiceObserverXPCDispatcherObject) NotifyRejectedConnections_ReplyConnection(connections_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyRejectedConnections_:replyConnection:"), connections_, connection)
}

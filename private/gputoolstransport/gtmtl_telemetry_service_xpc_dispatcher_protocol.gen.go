// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLTelemetryServiceXPCDispatcher protocol.
type GTMTLTelemetryServiceXPCDispatcher interface {
	objectivec.IObject

	// Query_ReplyConnection protocol.
	Query_ReplyConnection(query_ objectivec.IObject, connection objectivec.IObject)

	// Update_ReplyConnection protocol.
	Update_ReplyConnection(update_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLTelemetryServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLTelemetryServiceXPCDispatcher protocol.
type GTMTLTelemetryServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLTelemetryServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLTelemetryServiceXPCDispatcherObjectFromID constructs a [GTMTLTelemetryServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLTelemetryServiceXPCDispatcherObjectFromID(id objc.ID) GTMTLTelemetryServiceXPCDispatcherObject {
	return GTMTLTelemetryServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLTelemetryServiceXPCDispatcherObject) Query_ReplyConnection(query_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("query_:replyConnection:"), query_, connection)
}
func (o GTMTLTelemetryServiceXPCDispatcherObject) Update_ReplyConnection(update_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("update_:replyConnection:"), update_, connection)
}

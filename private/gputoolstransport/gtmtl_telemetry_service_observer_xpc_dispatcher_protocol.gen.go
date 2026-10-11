// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLTelemetryServiceObserverXPCDispatcher protocol.
type GTMTLTelemetryServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyStatistics_ReplyConnection protocol.
	NotifyStatistics_ReplyConnection(statistics_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLTelemetryServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLTelemetryServiceObserverXPCDispatcher protocol.
type GTMTLTelemetryServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLTelemetryServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLTelemetryServiceObserverXPCDispatcherObjectFromID constructs a [GTMTLTelemetryServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLTelemetryServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTMTLTelemetryServiceObserverXPCDispatcherObject {
	return GTMTLTelemetryServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLTelemetryServiceObserverXPCDispatcherObject) NotifyStatistics_ReplyConnection(statistics_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyStatistics_:replyConnection:"), statistics_, connection)
}

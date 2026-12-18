// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMLReplayServiceObserverXPCDispatcher protocol.
type GTMLReplayServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyError_ReplyConnection protocol.
	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)
}

// GTMLReplayServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMLReplayServiceObserverXPCDispatcher protocol.
type GTMLReplayServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMLReplayServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMLReplayServiceObserverXPCDispatcherObjectFromID constructs a [GTMLReplayServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMLReplayServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTMLReplayServiceObserverXPCDispatcherObject {
	return GTMLReplayServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMLReplayServiceObserverXPCDispatcherObject) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}

// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLReplayServiceObserverXPCDispatcher protocol.
type GTMTLReplayServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyError_ReplyConnection protocol.
	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLReplayServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLReplayServiceObserverXPCDispatcher protocol.
type GTMTLReplayServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLReplayServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLReplayServiceObserverXPCDispatcherObjectFromID constructs a [GTMTLReplayServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLReplayServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTMTLReplayServiceObserverXPCDispatcherObject {
	return GTMTLReplayServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLReplayServiceObserverXPCDispatcherObject) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}

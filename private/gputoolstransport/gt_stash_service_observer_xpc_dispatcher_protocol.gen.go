// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTStashServiceObserverXPCDispatcher protocol.
type GTStashServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyItem_ReplyConnection protocol.
	NotifyItem_ReplyConnection(item_ objectivec.IObject, connection objectivec.IObject)
}

// GTStashServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTStashServiceObserverXPCDispatcher protocol.
type GTStashServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTStashServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTStashServiceObserverXPCDispatcherObjectFromID constructs a [GTStashServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTStashServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTStashServiceObserverXPCDispatcherObject {
	return GTStashServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTStashServiceObserverXPCDispatcherObject) NotifyItem_ReplyConnection(item_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyItem_:replyConnection:"), item_, connection)
}

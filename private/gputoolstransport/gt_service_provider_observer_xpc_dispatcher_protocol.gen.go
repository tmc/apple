// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTServiceProviderObserverXPCDispatcher protocol.
type GTServiceProviderObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyServiceListChanged_ReplyConnection protocol.
	NotifyServiceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject)
}

// GTServiceProviderObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTServiceProviderObserverXPCDispatcher protocol.
type GTServiceProviderObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTServiceProviderObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTServiceProviderObserverXPCDispatcherObjectFromID constructs a [GTServiceProviderObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTServiceProviderObserverXPCDispatcherObjectFromID(id objc.ID) GTServiceProviderObserverXPCDispatcherObject {
	return GTServiceProviderObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTServiceProviderObserverXPCDispatcherObject) NotifyServiceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyServiceListChanged_:replyConnection:"), changed_, connection)
}

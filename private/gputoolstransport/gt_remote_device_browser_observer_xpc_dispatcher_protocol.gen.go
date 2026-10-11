// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTRemoteDeviceBrowserObserverXPCDispatcher protocol.
type GTRemoteDeviceBrowserObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyDeviceListChanged_ReplyConnection protocol.
	NotifyDeviceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject)
}

// GTRemoteDeviceBrowserObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTRemoteDeviceBrowserObserverXPCDispatcher protocol.
type GTRemoteDeviceBrowserObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTRemoteDeviceBrowserObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTRemoteDeviceBrowserObserverXPCDispatcherObjectFromID constructs a [GTRemoteDeviceBrowserObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTRemoteDeviceBrowserObserverXPCDispatcherObjectFromID(id objc.ID) GTRemoteDeviceBrowserObserverXPCDispatcherObject {
	return GTRemoteDeviceBrowserObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTRemoteDeviceBrowserObserverXPCDispatcherObject) NotifyDeviceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyDeviceListChanged_:replyConnection:"), changed_, connection)
}

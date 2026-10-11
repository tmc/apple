// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTObserverXPCDispatcher protocol.
type GTObserverXPCDispatcher interface {
	objectivec.IObject

	// DeregisterObserver_ReplyConnection protocol.
	DeregisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject)

	// RegisterObserver_ReplyConnection protocol.
	RegisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject)
}

// GTObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTObserverXPCDispatcher protocol.
type GTObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTObserverXPCDispatcherObjectFromID constructs a [GTObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTObserverXPCDispatcherObjectFromID(id objc.ID) GTObserverXPCDispatcherObject {
	return GTObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTObserverXPCDispatcherObject) DeregisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterObserver_:replyConnection:"), observer_, connection)
}
func (o GTObserverXPCDispatcherObject) RegisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("registerObserver_:replyConnection:"), observer_, connection)
}

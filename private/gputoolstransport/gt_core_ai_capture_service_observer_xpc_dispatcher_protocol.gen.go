// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTCoreAICaptureServiceObserverXPCDispatcher protocol.
type GTCoreAICaptureServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyError_ReplyConnection protocol.
	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)

	// NotifyInference_ReplyConnection protocol.
	NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject)
}

// GTCoreAICaptureServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTCoreAICaptureServiceObserverXPCDispatcher protocol.
type GTCoreAICaptureServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTCoreAICaptureServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTCoreAICaptureServiceObserverXPCDispatcherObjectFromID constructs a [GTCoreAICaptureServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTCoreAICaptureServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTCoreAICaptureServiceObserverXPCDispatcherObject {
	return GTCoreAICaptureServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTCoreAICaptureServiceObserverXPCDispatcherObject) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}
func (o GTCoreAICaptureServiceObserverXPCDispatcherObject) NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyInference_:replyConnection:"), inference_, connection)
}

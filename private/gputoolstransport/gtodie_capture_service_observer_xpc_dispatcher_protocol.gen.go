// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTODIECaptureServiceObserverXPCDispatcher protocol.
type GTODIECaptureServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyError_ReplyConnection protocol.
	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)

	// NotifyInference_ReplyConnection protocol.
	NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject)
}

// GTODIECaptureServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTODIECaptureServiceObserverXPCDispatcher protocol.
type GTODIECaptureServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTODIECaptureServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTODIECaptureServiceObserverXPCDispatcherObjectFromID constructs a [GTODIECaptureServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTODIECaptureServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTODIECaptureServiceObserverXPCDispatcherObject {
	return GTODIECaptureServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTODIECaptureServiceObserverXPCDispatcherObject) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}
func (o GTODIECaptureServiceObserverXPCDispatcherObject) NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyInference_:replyConnection:"), inference_, connection)
}

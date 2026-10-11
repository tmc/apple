// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLCaptureServiceObserverXPCDispatcher protocol.
type GTMTLCaptureServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyCaptureObjectsChanged_ReplyConnection protocol.
	NotifyCaptureObjectsChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject)

	// NotifyCaptureProgress_ReplyConnection protocol.
	NotifyCaptureProgress_ReplyConnection(progress_ objectivec.IObject, connection objectivec.IObject)

	// NotifyCaptureRequest_ReplyConnection protocol.
	NotifyCaptureRequest_ReplyConnection(request_ objectivec.IObject, connection objectivec.IObject)

	// NotifyUnsupportedFenum_ReplyConnection protocol.
	NotifyUnsupportedFenum_ReplyConnection(fenum_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLCaptureServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLCaptureServiceObserverXPCDispatcher protocol.
type GTMTLCaptureServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLCaptureServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLCaptureServiceObserverXPCDispatcherObjectFromID constructs a [GTMTLCaptureServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLCaptureServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTMTLCaptureServiceObserverXPCDispatcherObject {
	return GTMTLCaptureServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLCaptureServiceObserverXPCDispatcherObject) NotifyCaptureObjectsChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCaptureObjectsChanged_:replyConnection:"), changed_, connection)
}
func (o GTMTLCaptureServiceObserverXPCDispatcherObject) NotifyCaptureProgress_ReplyConnection(progress_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCaptureProgress_:replyConnection:"), progress_, connection)
}
func (o GTMTLCaptureServiceObserverXPCDispatcherObject) NotifyCaptureRequest_ReplyConnection(request_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCaptureRequest_:replyConnection:"), request_, connection)
}
func (o GTMTLCaptureServiceObserverXPCDispatcherObject) NotifyUnsupportedFenum_ReplyConnection(fenum_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyUnsupportedFenum_:replyConnection:"), fenum_, connection)
}

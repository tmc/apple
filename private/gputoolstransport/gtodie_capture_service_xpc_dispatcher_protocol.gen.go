// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTODIECaptureServiceXPCDispatcher protocol.
type GTODIECaptureServiceXPCDispatcher interface {
	objectivec.IObject

	// StartCaptureWithDescriptor_error_ReplyConnection protocol.
	StartCaptureWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject)

	// StopCaptureReplyConnection protocol.
	StopCaptureReplyConnection(capture objectivec.IObject, connection objectivec.IObject)
}

// GTODIECaptureServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTODIECaptureServiceXPCDispatcher protocol.
type GTODIECaptureServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTODIECaptureServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTODIECaptureServiceXPCDispatcherObjectFromID constructs a [GTODIECaptureServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTODIECaptureServiceXPCDispatcherObjectFromID(id objc.ID) GTODIECaptureServiceXPCDispatcherObject {
	return GTODIECaptureServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTODIECaptureServiceXPCDispatcherObject) StartCaptureWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCaptureWithDescriptor_error_:replyConnection:"), descriptor_error_, connection)
}
func (o GTODIECaptureServiceXPCDispatcherObject) StopCaptureReplyConnection(capture objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopCapture:replyConnection:"), capture, connection)
}

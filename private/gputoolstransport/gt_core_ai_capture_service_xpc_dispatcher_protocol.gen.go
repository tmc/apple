// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTCoreAICaptureServiceXPCDispatcher protocol.
type GTCoreAICaptureServiceXPCDispatcher interface {
	objectivec.IObject

	// StartCaptureWithDescriptor_error_ReplyConnection protocol.
	StartCaptureWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject)

	// StopCaptureReplyConnection protocol.
	StopCaptureReplyConnection(capture objectivec.IObject, connection objectivec.IObject)
}

// GTCoreAICaptureServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTCoreAICaptureServiceXPCDispatcher protocol.
type GTCoreAICaptureServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTCoreAICaptureServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTCoreAICaptureServiceXPCDispatcherObjectFromID constructs a [GTCoreAICaptureServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTCoreAICaptureServiceXPCDispatcherObjectFromID(id objc.ID) GTCoreAICaptureServiceXPCDispatcherObject {
	return GTCoreAICaptureServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTCoreAICaptureServiceXPCDispatcherObject) StartCaptureWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCaptureWithDescriptor_error_:replyConnection:"), descriptor_error_, connection)
}
func (o GTCoreAICaptureServiceXPCDispatcherObject) StopCaptureReplyConnection(capture objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopCapture:replyConnection:"), capture, connection)
}

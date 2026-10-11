// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTXPCDispatcher protocol.
type GTXPCDispatcherProtocol interface {
	objectivec.IObject

	// DispatchMessageReplyConnection protocol.
	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
}

// GTXPCDispatcherProtocolObject wraps an existing Objective-C object that conforms to the GTXPCDispatcherProtocol protocol.
type GTXPCDispatcherProtocolObject struct {
	objectivec.Object
}

func (o GTXPCDispatcherProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTXPCDispatcherProtocolObjectFromID constructs a [GTXPCDispatcherProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTXPCDispatcherProtocolObjectFromID(id objc.ID) GTXPCDispatcherProtocolObject {
	return GTXPCDispatcherProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTXPCDispatcherProtocolObject) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}

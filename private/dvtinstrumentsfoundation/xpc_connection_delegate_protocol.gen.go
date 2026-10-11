// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSXPCConnectionDelegate protocol.
type NSXPCConnectionDelegate interface {
	objectivec.IObject

	// ConnectionHandleInvocationIsReply protocol.
	ConnectionHandleInvocationIsReply(connection objectivec.IObject, invocation objectivec.IObject, reply bool)

	// ReplacementObjectForXPCConnectionEncoderObject protocol.
	ReplacementObjectForXPCConnectionEncoderObject(xPCConnection objectivec.IObject, encoder objectivec.IObject, object objectivec.IObject) objectivec.IObject
}

// NSXPCConnectionDelegateObject wraps an existing Objective-C object that conforms to the NSXPCConnectionDelegate protocol.
type NSXPCConnectionDelegateObject struct {
	objectivec.Object
}

func (o NSXPCConnectionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSXPCConnectionDelegateObjectFromID constructs a [NSXPCConnectionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSXPCConnectionDelegateObjectFromID(id objc.ID) NSXPCConnectionDelegateObject {
	return NSXPCConnectionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSXPCConnectionDelegateObject) ConnectionHandleInvocationIsReply(connection objectivec.IObject, invocation objectivec.IObject, reply bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("connection:handleInvocation:isReply:"), connection, invocation, reply)
}
func (o NSXPCConnectionDelegateObject) ReplacementObjectForXPCConnectionEncoderObject(xPCConnection objectivec.IObject, encoder objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("replacementObjectForXPCConnection:encoder:object:"), xPCConnection, encoder, object)
	return objectivec.Object{ID: rv}
}

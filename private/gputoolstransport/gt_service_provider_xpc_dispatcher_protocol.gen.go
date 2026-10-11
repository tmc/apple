// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTServiceProviderXPCDispatcher protocol.
type GTServiceProviderXPCDispatcher interface {
	objectivec.IObject

	// AllServicesReplyConnection protocol.
	AllServicesReplyConnection(services objectivec.IObject, connection objectivec.IObject)

	// DeregisterService_ReplyConnection protocol.
	DeregisterService_ReplyConnection(service_ objectivec.IObject, connection objectivec.IObject)

	// RegisterService_forProcess_ReplyConnection protocol.
	RegisterService_forProcess_ReplyConnection(process_ objectivec.IObject, connection objectivec.IObject)

	// WaitForService_completionHandler_ReplyConnection protocol.
	WaitForService_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// WaitForService_error_ReplyConnection protocol.
	WaitForService_error_ReplyConnection(service_error_ objectivec.IObject, connection objectivec.IObject)
}

// GTServiceProviderXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTServiceProviderXPCDispatcher protocol.
type GTServiceProviderXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTServiceProviderXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTServiceProviderXPCDispatcherObjectFromID constructs a [GTServiceProviderXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTServiceProviderXPCDispatcherObjectFromID(id objc.ID) GTServiceProviderXPCDispatcherObject {
	return GTServiceProviderXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTServiceProviderXPCDispatcherObject) AllServicesReplyConnection(services objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("allServices:replyConnection:"), services, connection)
}
func (o GTServiceProviderXPCDispatcherObject) DeregisterService_ReplyConnection(service_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deregisterService_:replyConnection:"), service_, connection)
}
func (o GTServiceProviderXPCDispatcherObject) RegisterService_forProcess_ReplyConnection(process_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("registerService_forProcess_:replyConnection:"), process_, connection)
}
func (o GTServiceProviderXPCDispatcherObject) WaitForService_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForService_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTServiceProviderXPCDispatcherObject) WaitForService_error_ReplyConnection(service_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForService_error_:replyConnection:"), service_error_, connection)
}

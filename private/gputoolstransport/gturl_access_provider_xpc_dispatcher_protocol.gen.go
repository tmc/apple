// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTURLAccessProviderXPCDispatcher protocol.
type GTURLAccessProviderXPCDispatcher interface {
	objectivec.IObject

	// TransferIdentifier_toDevice_completionHandler_ReplyConnection protocol.
	TransferIdentifier_toDevice_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// CopyIdentifier_toDevice_completionHandler_ReplyConnection protocol.
	CopyIdentifier_toDevice_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// CopyIdentifier_toDevice_directory_completionHandler_ReplyConnection protocol.
	CopyIdentifier_toDevice_directory_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// MakeURL_ReplyConnection protocol.
	MakeURL_ReplyConnection(url_ objectivec.IObject, connection objectivec.IObject)

	// SecurityScopedURLFromSandboxID_completionHandler_ReplyConnection protocol.
	SecurityScopedURLFromSandboxID_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// UrlForPath_ReplyConnection protocol.
	UrlForPath_ReplyConnection(path_ objectivec.IObject, connection objectivec.IObject)
}

// GTURLAccessProviderXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTURLAccessProviderXPCDispatcher protocol.
type GTURLAccessProviderXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTURLAccessProviderXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTURLAccessProviderXPCDispatcherObjectFromID constructs a [GTURLAccessProviderXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTURLAccessProviderXPCDispatcherObjectFromID(id objc.ID) GTURLAccessProviderXPCDispatcherObject {
	return GTURLAccessProviderXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTURLAccessProviderXPCDispatcherObject) TransferIdentifier_toDevice_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("transferIdentifier_toDevice_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTURLAccessProviderXPCDispatcherObject) CopyIdentifier_toDevice_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyIdentifier_toDevice_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTURLAccessProviderXPCDispatcherObject) CopyIdentifier_toDevice_directory_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyIdentifier_toDevice_directory_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTURLAccessProviderXPCDispatcherObject) MakeURL_ReplyConnection(url_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("makeURL_:replyConnection:"), url_, connection)
}
func (o GTURLAccessProviderXPCDispatcherObject) SecurityScopedURLFromSandboxID_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("securityScopedURLFromSandboxID_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTURLAccessProviderXPCDispatcherObject) UrlForPath_ReplyConnection(path_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("urlForPath_:replyConnection:"), path_, connection)
}

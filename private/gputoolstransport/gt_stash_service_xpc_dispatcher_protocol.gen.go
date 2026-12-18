// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTStashServiceXPCDispatcher protocol.
type GTStashServiceXPCDispatcher interface {
	objectivec.IObject

	// AddItem_path_error_ReplyConnection protocol.
	AddItem_path_error_ReplyConnection(item_path_error_ objectivec.IObject, connection objectivec.IObject)

	// ClearStash_ReplyConnection protocol.
	ClearStash_ReplyConnection(stash_ objectivec.IObject, connection objectivec.IObject)

	// ListItemsWithError_ReplyConnection protocol.
	ListItemsWithError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)

	// ListItemsWithSessionId_error_ReplyConnection protocol.
	ListItemsWithSessionId_error_ReplyConnection(id_error_ objectivec.IObject, connection objectivec.IObject)

	// RegisterObserver_forSessionId_ReplyConnection protocol.
	RegisterObserver_forSessionId_ReplyConnection(id_ objectivec.IObject, connection objectivec.IObject)

	// ReleaseItem_error_ReplyConnection protocol.
	ReleaseItem_error_ReplyConnection(item_error_ objectivec.IObject, connection objectivec.IObject)

	// RetainItem_error_ReplyConnection protocol.
	RetainItem_error_ReplyConnection(item_error_ objectivec.IObject, connection objectivec.IObject)

	// StartSessionWithDescriptor_error_ReplyConnection protocol.
	StartSessionWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject)

	// StopSessionWithSessionId_error_ReplyConnection protocol.
	StopSessionWithSessionId_error_ReplyConnection(id_error_ objectivec.IObject, connection objectivec.IObject)

	// UrlForItem_error_ReplyConnection protocol.
	UrlForItem_error_ReplyConnection(item_error_ objectivec.IObject, connection objectivec.IObject)
}

// GTStashServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTStashServiceXPCDispatcher protocol.
type GTStashServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTStashServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTStashServiceXPCDispatcherObjectFromID constructs a [GTStashServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTStashServiceXPCDispatcherObjectFromID(id objc.ID) GTStashServiceXPCDispatcherObject {
	return GTStashServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTStashServiceXPCDispatcherObject) AddItem_path_error_ReplyConnection(item_path_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addItem_path_error_:replyConnection:"), item_path_error_, connection)
}
func (o GTStashServiceXPCDispatcherObject) ClearStash_ReplyConnection(stash_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("clearStash_:replyConnection:"), stash_, connection)
}
func (o GTStashServiceXPCDispatcherObject) ListItemsWithError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("listItemsWithError_:replyConnection:"), error_, connection)
}
func (o GTStashServiceXPCDispatcherObject) ListItemsWithSessionId_error_ReplyConnection(id_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("listItemsWithSessionId_error_:replyConnection:"), id_error_, connection)
}
func (o GTStashServiceXPCDispatcherObject) RegisterObserver_forSessionId_ReplyConnection(id_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("registerObserver_forSessionId_:replyConnection:"), id_, connection)
}
func (o GTStashServiceXPCDispatcherObject) ReleaseItem_error_ReplyConnection(item_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("releaseItem_error_:replyConnection:"), item_error_, connection)
}
func (o GTStashServiceXPCDispatcherObject) RetainItem_error_ReplyConnection(item_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("retainItem_error_:replyConnection:"), item_error_, connection)
}
func (o GTStashServiceXPCDispatcherObject) StartSessionWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startSessionWithDescriptor_error_:replyConnection:"), descriptor_error_, connection)
}
func (o GTStashServiceXPCDispatcherObject) StopSessionWithSessionId_error_ReplyConnection(id_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopSessionWithSessionId_error_:replyConnection:"), id_error_, connection)
}
func (o GTStashServiceXPCDispatcherObject) UrlForItem_error_ReplyConnection(item_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("urlForItem_error_:replyConnection:"), item_error_, connection)
}

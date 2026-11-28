// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTFileWriterServiceXPCDispatcher protocol.
type GTFileWriterServiceXPCDispatcher interface {
	objectivec.IObject

	// BeginTransferSessionWithFileEntries_basePath_toDevice_options_sessionID_completionHandler_ReplyConnection protocol.
	BeginTransferSessionWithFileEntries_basePath_toDevice_options_sessionID_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// InitiateTransfer_basePath_fromDevice_options_completionHandler_ReplyConnection protocol.
	InitiateTransfer_basePath_fromDevice_options_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// StartTransfer_basePath_fromDevice_options_completionHandler_ReplyConnection protocol.
	StartTransfer_basePath_fromDevice_options_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// StartTransfer_basePath_fromDevice_toDirectory_options_completionHandler_ReplyConnection protocol.
	StartTransfer_basePath_fromDevice_toDirectory_options_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// WriteFileData_sessionID_completionHandler_ReplyConnection protocol.
	WriteFileData_sessionID_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)
}

// GTFileWriterServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTFileWriterServiceXPCDispatcher protocol.
type GTFileWriterServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTFileWriterServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTFileWriterServiceXPCDispatcherObjectFromID constructs a [GTFileWriterServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTFileWriterServiceXPCDispatcherObjectFromID(id objc.ID) GTFileWriterServiceXPCDispatcherObject {
	return GTFileWriterServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTFileWriterServiceXPCDispatcherObject) BeginTransferSessionWithFileEntries_basePath_toDevice_options_sessionID_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("beginTransferSessionWithFileEntries_basePath_toDevice_options_sessionID_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTFileWriterServiceXPCDispatcherObject) InitiateTransfer_basePath_fromDevice_options_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("initiateTransfer_basePath_fromDevice_options_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTFileWriterServiceXPCDispatcherObject) StartTransfer_basePath_fromDevice_options_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startTransfer_basePath_fromDevice_options_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTFileWriterServiceXPCDispatcherObject) StartTransfer_basePath_fromDevice_toDirectory_options_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startTransfer_basePath_fromDevice_toDirectory_options_completionHandler_:replyConnection:"), handler_, connection)
}
func (o GTFileWriterServiceXPCDispatcherObject) WriteFileData_sessionID_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeFileData_sessionID_completionHandler_:replyConnection:"), handler_, connection)
}

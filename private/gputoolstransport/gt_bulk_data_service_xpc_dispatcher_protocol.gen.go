// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTBulkDataServiceXPCDispatcher protocol.
type GTBulkDataServiceXPCDispatcher interface {
	objectivec.IObject

	// DownloadData_usingTransferOptions_chunkHandler_ReplyConnection protocol.
	DownloadData_usingTransferOptions_chunkHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)

	// NewUploadWithDescriptor_error_ReplyConnection protocol.
	NewUploadWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject)

	// UploadChunk_forHandle_isFinalChunk_error_ReplyConnection protocol.
	UploadChunk_forHandle_isFinalChunk_error_ReplyConnection(chunk_error_ objectivec.IObject, connection objectivec.IObject)
}

// GTBulkDataServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTBulkDataServiceXPCDispatcher protocol.
type GTBulkDataServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTBulkDataServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTBulkDataServiceXPCDispatcherObjectFromID constructs a [GTBulkDataServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTBulkDataServiceXPCDispatcherObjectFromID(id objc.ID) GTBulkDataServiceXPCDispatcherObject {
	return GTBulkDataServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTBulkDataServiceXPCDispatcherObject) DownloadData_usingTransferOptions_chunkHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("downloadData_usingTransferOptions_chunkHandler_:replyConnection:"), handler_, connection)
}
func (o GTBulkDataServiceXPCDispatcherObject) NewUploadWithDescriptor_error_ReplyConnection(descriptor_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newUploadWithDescriptor_error_:replyConnection:"), descriptor_error_, connection)
}
func (o GTBulkDataServiceXPCDispatcherObject) UploadChunk_forHandle_isFinalChunk_error_ReplyConnection(chunk_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("uploadChunk_forHandle_isFinalChunk_error_:replyConnection:"), chunk_error_, connection)
}

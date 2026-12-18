// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTBulkDataService protocol.
type GTBulkDataService interface {
	objectivec.IObject

	// DownloadDataUsingTransferOptionsChunkHandler protocol.
	DownloadDataUsingTransferOptionsChunkHandler(data uint64, options objectivec.IObject, handler DataBoolErrorHandler)

	// NewUploadWithDescriptorError protocol.
	NewUploadWithDescriptorError(descriptor objectivec.IObject) (uint64, error)

	// UploadChunkForHandleIsFinalChunkError protocol.
	UploadChunkForHandleIsFinalChunkError(chunk objectivec.IObject, handle uint64, chunk2 bool) (bool, error)
}

// GTBulkDataServiceObject wraps an existing Objective-C object that conforms to the GTBulkDataService protocol.
type GTBulkDataServiceObject struct {
	objectivec.Object
}

func (o GTBulkDataServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTBulkDataServiceObjectFromID constructs a [GTBulkDataServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTBulkDataServiceObjectFromID(id objc.ID) GTBulkDataServiceObject {
	return GTBulkDataServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTBulkDataServiceObject) DownloadDataUsingTransferOptionsChunkHandler(data uint64, options objectivec.IObject, handler DataBoolErrorHandler) {
	_block2, _cleanup2 := NewDataBoolErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("downloadData:usingTransferOptions:chunkHandler:"), data, options, _block2)
}
func (o GTBulkDataServiceObject) NewUploadWithDescriptorError(descriptor objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newUploadWithDescriptor:error:")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "newUploadWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[uint64](o.ID, objc.Sel("newUploadWithDescriptor:error:"), descriptor)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
func (o GTBulkDataServiceObject) UploadChunkForHandleIsFinalChunkError(chunk objectivec.IObject, handle uint64, chunk2 bool) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("uploadChunk:forHandle:isFinalChunk:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "uploadChunk:forHandle:isFinalChunk:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("uploadChunk:forHandle:isFinalChunk:error:"), chunk, handle, chunk2)
	if err != nil {
		return false, err
	}
	return rv, nil
}

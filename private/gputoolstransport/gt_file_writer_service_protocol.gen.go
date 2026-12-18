// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTFileWriterService protocol.
type GTFileWriterService interface {
	objectivec.IObject

	// BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler protocol.
	BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler ErrorHandler)

	// InitiateTransferBasePathFromDeviceOptionsCompletionHandler protocol.
	InitiateTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler ErrorHandler)

	// StartTransferBasePathFromDeviceOptionsCompletionHandler protocol.
	StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler URLErrorHandler)

	// StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler protocol.
	StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler URLErrorHandler)

	// WriteFileDataSessionIDCompletionHandler protocol.
	WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler ErrorHandler)
}

// GTFileWriterServiceObject wraps an existing Objective-C object that conforms to the GTFileWriterService protocol.
type GTFileWriterServiceObject struct {
	objectivec.Object
}

func (o GTFileWriterServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTFileWriterServiceObjectFromID constructs a [GTFileWriterServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTFileWriterServiceObjectFromID(id objc.ID) GTFileWriterServiceObject {
	return GTFileWriterServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTFileWriterServiceObject) BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler ErrorHandler) {
	_block5, _cleanup5 := NewErrorBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("beginTransferSessionWithFileEntries:basePath:toDevice:options:sessionID:completionHandler:"), entries, path, device, options, id, _block5)
}
func (o GTFileWriterServiceObject) InitiateTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block4, _cleanup4 := NewErrorBlock(handler)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("initiateTransfer:basePath:fromDevice:options:completionHandler:"), transfer, path, device, options, _block4)
}
func (o GTFileWriterServiceObject) StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler URLErrorHandler) {
	_block4, _cleanup4 := NewURLErrorBlock(handler)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startTransfer:basePath:fromDevice:options:completionHandler:"), transfer, path, device, options, _block4)
}
func (o GTFileWriterServiceObject) StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler URLErrorHandler) {
	_block5, _cleanup5 := NewURLErrorBlock(handler)
	defer _cleanup5()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startTransfer:basePath:fromDevice:toDirectory:options:completionHandler:"), transfer, path, device, directory, options, _block5)
}
func (o GTFileWriterServiceObject) WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeFileData:sessionID:completionHandler:"), data, id, _block2)
}

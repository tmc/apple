// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTFileWriterService protocol.
type GTFileWriterService interface {
	objectivec.IObject

	// BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler protocol.
	BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler unsafe.Pointer)

	// StartTransferBasePathFromDeviceOptionsCompletionHandler protocol.
	StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer)

	// StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler protocol.
	StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer)

	// WriteFileDataSessionIDCompletionHandler protocol.
	WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler unsafe.Pointer)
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

func (o GTFileWriterServiceObject) BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler(entries objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, id uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("beginTransferSessionWithFileEntries:basePath:toDevice:options:sessionID:completionHandler:"), entries, path, device, options, id, handler)
}
func (o GTFileWriterServiceObject) StartTransferBasePathFromDeviceOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startTransfer:basePath:fromDevice:options:completionHandler:"), transfer, path, device, options, handler)
}
func (o GTFileWriterServiceObject) StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler(transfer objectivec.IObject, path objectivec.IObject, device objectivec.IObject, directory objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startTransfer:basePath:fromDevice:toDirectory:options:completionHandler:"), transfer, path, device, directory, options, handler)
}
func (o GTFileWriterServiceObject) WriteFileDataSessionIDCompletionHandler(data objectivec.IObject, id uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeFileData:sessionID:completionHandler:"), data, id, handler)
}

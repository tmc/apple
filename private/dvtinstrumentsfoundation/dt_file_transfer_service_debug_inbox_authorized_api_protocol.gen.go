// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTFileTransferServiceDebugInboxAuthorizedAPI protocol.
type DTFileTransferServiceDebugInboxAuthorizedAPI interface {
	objectivec.IObject

	// OpenFileInDocumentDebugInboxForApplicationWithBundleIdentifierWithAnnotation protocol.
	OpenFileInDocumentDebugInboxForApplicationWithBundleIdentifierWithAnnotation(inbox objectivec.IObject, identifier objectivec.IObject, annotation objectivec.IObject) objectivec.IObject

	// TransferDataIntoAppContainerForBundleIdentifierFilename protocol.
	TransferDataIntoAppContainerForBundleIdentifierFilename(data objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject

	// TransferFileToDebugInboxOfApplicationWithBundleIdentifierDestinationFilename protocol.
	TransferFileToDebugInboxOfApplicationWithBundleIdentifierDestinationFilename(file objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject
}

// DTFileTransferServiceDebugInboxAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTFileTransferServiceDebugInboxAuthorizedAPI protocol.
type DTFileTransferServiceDebugInboxAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTFileTransferServiceDebugInboxAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTFileTransferServiceDebugInboxAuthorizedAPIObjectFromID constructs a [DTFileTransferServiceDebugInboxAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTFileTransferServiceDebugInboxAuthorizedAPIObjectFromID(id objc.ID) DTFileTransferServiceDebugInboxAuthorizedAPIObject {
	return DTFileTransferServiceDebugInboxAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTFileTransferServiceDebugInboxAuthorizedAPIObject) OpenFileInDocumentDebugInboxForApplicationWithBundleIdentifierWithAnnotation(inbox objectivec.IObject, identifier objectivec.IObject, annotation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("openFileInDocumentDebugInbox:forApplicationWithBundleIdentifier:withAnnotation:"), inbox, identifier, annotation)
	return objectivec.Object{ID: rv}
}
func (o DTFileTransferServiceDebugInboxAuthorizedAPIObject) TransferDataIntoAppContainerForBundleIdentifierFilename(data objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("transferData:intoAppContainerForBundleIdentifier:filename:"), data, identifier, filename)
	return objectivec.Object{ID: rv}
}
func (o DTFileTransferServiceDebugInboxAuthorizedAPIObject) TransferFileToDebugInboxOfApplicationWithBundleIdentifierDestinationFilename(file objectivec.IObject, identifier objectivec.IObject, filename objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("transferFile:toDebugInboxOfApplicationWithBundleIdentifier:destinationFilename:"), file, identifier, filename)
	return objectivec.Object{ID: rv}
}

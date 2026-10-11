// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// ASDOctaneClientProtocol protocol.
type ASDOctaneClientProtocol interface {
	objectivec.IObject

	// ReceiveEventOfTypeEventDataIdentifier protocol.
	ReceiveEventOfTypeEventDataIdentifier(type_ int64, data objectivec.IObject, identifier objectivec.IObject)

	// TransactionDeletedForBundleID protocol.
	TransactionDeletedForBundleID(deleted uint64, id objectivec.IObject)

	// TransactionUpdatedForBundleID protocol.
	TransactionUpdatedForBundleID(updated objectivec.IObject, id objectivec.IObject)
}

// ASDOctaneClientProtocolObject wraps an existing Objective-C object that conforms to the ASDOctaneClientProtocol protocol.
type ASDOctaneClientProtocolObject struct {
	objectivec.Object
}

func (o ASDOctaneClientProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// ASDOctaneClientProtocolObjectFromID constructs a [ASDOctaneClientProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func ASDOctaneClientProtocolObjectFromID(id objc.ID) ASDOctaneClientProtocolObject {
	return ASDOctaneClientProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o ASDOctaneClientProtocolObject) ReceiveEventOfTypeEventDataIdentifier(type_ int64, data objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("receiveEventOfType:eventData:identifier:"), type_, data, identifier)
}
func (o ASDOctaneClientProtocolObject) TransactionDeletedForBundleID(deleted uint64, id objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("transactionDeleted:forBundleID:"), deleted, id)
}
func (o ASDOctaneClientProtocolObject) TransactionUpdatedForBundleID(updated objectivec.IObject, id objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("transactionUpdated:forBundleID:"), updated, id)
}

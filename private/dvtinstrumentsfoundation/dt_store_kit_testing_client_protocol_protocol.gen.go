// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTStoreKitTestingClientProtocol protocol.
type DTStoreKitTestingClientProtocol interface {
	objectivec.IObject
}

// DTStoreKitTestingClientProtocolObject wraps an existing Objective-C object that conforms to the DTStoreKitTestingClientProtocol protocol.
type DTStoreKitTestingClientProtocolObject struct {
	objectivec.Object
}

func (o DTStoreKitTestingClientProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTStoreKitTestingClientProtocolObjectFromID constructs a [DTStoreKitTestingClientProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTStoreKitTestingClientProtocolObjectFromID(id objc.ID) DTStoreKitTestingClientProtocolObject {
	return DTStoreKitTestingClientProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

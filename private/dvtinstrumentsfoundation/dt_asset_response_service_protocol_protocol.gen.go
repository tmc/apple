// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTAssetResponseServiceProtocol protocol.
type DTAssetResponseServiceProtocol interface {
	objectivec.IObject

	// CanContinueServingRequestWithIdentifier protocol.
	CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) objectivec.IObject
}

// DTAssetResponseServiceProtocolObject wraps an existing Objective-C object that conforms to the DTAssetResponseServiceProtocol protocol.
type DTAssetResponseServiceProtocolObject struct {
	objectivec.Object
}

func (o DTAssetResponseServiceProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTAssetResponseServiceProtocolObjectFromID constructs a [DTAssetResponseServiceProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTAssetResponseServiceProtocolObjectFromID(id objc.ID) DTAssetResponseServiceProtocolObject {
	return DTAssetResponseServiceProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTAssetResponseServiceProtocolObject) CanContinueServingRequestWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("canContinueServingRequestWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}

// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLModelSecurityServiceToClientProtocol protocol.
type CoreMLModelSecurityServiceToClientProtocol interface {
	objectivec.IObject

	// ClientFeatureValueForNameUniqueKeyForProviderWithReply protocol.
	ClientFeatureValueForNameUniqueKeyForProviderWithReply(name objectivec.IObject, provider objectivec.IObject, reply MLFeatureValueErrorHandler)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLModelSecurityServiceToClientProtocolObject wraps an existing Objective-C object that conforms to the CoreMLModelSecurityServiceToClientProtocol protocol.
type CoreMLModelSecurityServiceToClientProtocolObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CoreMLModelSecurityServiceToClientProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLModelSecurityServiceToClientProtocolObjectFromID constructs a [CoreMLModelSecurityServiceToClientProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CoreMLModelSecurityServiceToClientProtocolObjectFromID(id objc.ID) CoreMLModelSecurityServiceToClientProtocolObject {
	return CoreMLModelSecurityServiceToClientProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CoreMLModelSecurityServiceToClientProtocolObject) ClientFeatureValueForNameUniqueKeyForProviderWithReply(name objectivec.IObject, provider objectivec.IObject, reply MLFeatureValueErrorHandler) {
	_block2, _cleanup2 := NewMLFeatureValueErrorBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("clientFeatureValueForName:uniqueKeyForProvider:withReply:"), name, provider, objc.ID(_block2))
}

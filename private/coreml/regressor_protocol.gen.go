// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLRegressor protocol.
type MLRegressorProtocol interface {
	objectivec.IObject

	// RegressOptionsError protocol.
	RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLRegressorProtocolObject wraps an existing Objective-C object that conforms to the MLRegressorProtocol protocol.
type MLRegressorProtocolObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLRegressorProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLRegressorProtocolObjectFromID constructs a [MLRegressorProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLRegressorProtocolObjectFromID(id objc.ID) MLRegressorProtocolObject {
	return MLRegressorProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLRegressorProtocolObject) RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("regress:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "regress:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("regress:options:error:"), regress, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

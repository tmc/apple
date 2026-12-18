// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureValueConstraint protocol.
type MLFeatureValueConstraint interface {
	objectivec.IObject

	// IsAllowedValueError protocol.
	IsAllowedValueError(value objectivec.IObject) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureValueConstraintObject wraps an existing Objective-C object that conforms to the MLFeatureValueConstraint protocol.
type MLFeatureValueConstraintObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLFeatureValueConstraintObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureValueConstraintObjectFromID constructs a [MLFeatureValueConstraintObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLFeatureValueConstraintObjectFromID(id objc.ID) MLFeatureValueConstraintObject {
	return MLFeatureValueConstraintObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLFeatureValueConstraintObject) IsAllowedValueError(value objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("isAllowedValue:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "isAllowedValue:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("isAllowedValue:error:"), value)
	if err != nil {
		return false, err
	}
	return rv, nil
}

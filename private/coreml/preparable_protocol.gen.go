// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPreparable protocol.
type MLPreparable interface {
	objectivec.IObject

	// PrepareWithConcurrencyHintError protocol.
	PrepareWithConcurrencyHintError(hint int64) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPreparableObject wraps an existing Objective-C object that conforms to the MLPreparable protocol.
type MLPreparableObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPreparableObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPreparableObjectFromID constructs a [MLPreparableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLPreparableObjectFromID(id objc.ID) MLPreparableObject {
	return MLPreparableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPreparableObject) PrepareWithConcurrencyHintError(hint int64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("prepareWithConcurrencyHint:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "prepareWithConcurrencyHint:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("prepareWithConcurrencyHint:error:"), hint)
	if err != nil {
		return false, err
	}
	return rv, nil
}

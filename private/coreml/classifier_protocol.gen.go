// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLClassifier protocol.
type MLClassifierProtocol interface {
	objectivec.IObject

	// ClassLabels protocol.
	ClassLabels() objectivec.IObject

	// ClassifyOptionsError protocol.
	ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLClassifierProtocolObject wraps an existing Objective-C object that conforms to the MLClassifierProtocol protocol.
type MLClassifierProtocolObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLClassifierProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLClassifierProtocolObjectFromID constructs a [MLClassifierProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLClassifierProtocolObjectFromID(id objc.ID) MLClassifierProtocolObject {
	return MLClassifierProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLClassifierProtocolObject) ClassLabels() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("classLabels"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLClassifierProtocolObject) ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("classify:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "classify:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("classify:options:error:"), classify, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

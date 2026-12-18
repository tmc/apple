// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5ExecutionStreamOperationPool protocol.
type MLE5ExecutionStreamOperationPool interface {
	objectivec.IObject

	// PrepareWithInitialPoolSizeError protocol.
	PrepareWithInitialPoolSizeError(size int64) (bool, error)

	// PutBack protocol.
	PutBack(back objectivec.IObject)

	// TakeOutOperationForFeaturesError protocol.
	TakeOutOperationForFeaturesError(features objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5ExecutionStreamOperationPoolObject wraps an existing Objective-C object that conforms to the MLE5ExecutionStreamOperationPool protocol.
type MLE5ExecutionStreamOperationPoolObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5ExecutionStreamOperationPoolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5ExecutionStreamOperationPoolObjectFromID constructs a [MLE5ExecutionStreamOperationPoolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLE5ExecutionStreamOperationPoolObjectFromID(id objc.ID) MLE5ExecutionStreamOperationPoolObject {
	return MLE5ExecutionStreamOperationPoolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5ExecutionStreamOperationPoolObject) PrepareWithInitialPoolSizeError(size int64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("prepareWithInitialPoolSize:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "prepareWithInitialPoolSize:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("prepareWithInitialPoolSize:error:"), size)
	if err != nil {
		return false, err
	}
	return rv, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5ExecutionStreamOperationPoolObject) PutBack(back objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("putBack:"), back)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5ExecutionStreamOperationPoolObject) TakeOutOperationForFeaturesError(features objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("takeOutOperationForFeatures:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "takeOutOperationForFeatures:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("takeOutOperationForFeatures:error:"), features)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

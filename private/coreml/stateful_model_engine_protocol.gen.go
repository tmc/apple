// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLStatefulModelEngine protocol.
type MLStatefulModelEngine interface {
	objectivec.IObject

	// NewRequestForModelInputFeaturesUsingStateOptionsError protocol.
	NewRequestForModelInputFeaturesUsingStateOptionsError(model objectivec.IObject, features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// NewStateWithClientBuffers protocol.
	NewStateWithClientBuffers(buffers objectivec.IObject) objectivec.IObject

	// PredictionFromFeaturesUsingStateOptionsError protocol.
	PredictionFromFeaturesUsingStateOptionsError(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLStatefulModelEngineObject wraps an existing Objective-C object that conforms to the MLStatefulModelEngine protocol.
type MLStatefulModelEngineObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLStatefulModelEngineObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLStatefulModelEngineObjectFromID constructs a [MLStatefulModelEngineObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLStatefulModelEngineObjectFromID(id objc.ID) MLStatefulModelEngineObject {
	return MLStatefulModelEngineObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLStatefulModelEngineObject) NewRequestForModelInputFeaturesUsingStateOptionsError(model objectivec.IObject, features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRequestForModel:inputFeatures:usingState:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRequestForModel:inputFeatures:usingState:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRequestForModel:inputFeatures:usingState:options:error:"), model, features, state, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLStatefulModelEngineObject) NewStateWithClientBuffers(buffers objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newStateWithClientBuffers:"), buffers)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLStatefulModelEngineObject) PredictionFromFeaturesUsingStateOptionsError(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("predictionFromFeatures:usingState:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "predictionFromFeatures:usingState:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("predictionFromFeatures:usingState:options:error:"), features, state, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

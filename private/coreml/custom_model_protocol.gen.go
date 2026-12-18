// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomModel protocol.
type MLCustomModel interface {
	objectivec.IObject

	// PredictionFromFeaturesOptionsError protocol.
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// PredictionsFromBatchOptionsError protocol.
	PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomModelObject wraps an existing Objective-C object that conforms to the MLCustomModel protocol.
type MLCustomModelObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomModelObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomModelObjectFromID constructs a [MLCustomModelObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLCustomModelObjectFromID(id objc.ID) MLCustomModelObject {
	return MLCustomModelObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomModelObject) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("predictionFromFeatures:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "predictionFromFeatures:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomModelObject) PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("predictionsFromBatch:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "predictionsFromBatch:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("predictionsFromBatch:options:error:"), batch, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

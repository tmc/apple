// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPredictionRequest protocol.
type MLPredictionRequest interface {
	objectivec.IObject

	// Cancel protocol.
	Cancel()

	// InputFeatures protocol.
	InputFeatures() objectivec.IObject

	// IsCancelled protocol.
	IsCancelled() bool

	// PredictionOptions protocol.
	PredictionOptions() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPredictionRequestObject wraps an existing Objective-C object that conforms to the MLPredictionRequest protocol.
type MLPredictionRequestObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPredictionRequestObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPredictionRequestObjectFromID constructs a [MLPredictionRequestObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLPredictionRequestObjectFromID(id objc.ID) MLPredictionRequestObject {
	return MLPredictionRequestObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPredictionRequestObject) Cancel() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cancel"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPredictionRequestObject) InputFeatures() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("inputFeatures"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPredictionRequestObject) IsCancelled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isCancelled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPredictionRequestObject) PredictionOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("predictionOptions"))
	return objectivec.Object{ID: rv}
}

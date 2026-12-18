// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModeling protocol.
type MLModeling interface {
	objectivec.IObject

	// Configuration protocol.
	Configuration() objectivec.IObject

	// EnableInstrumentsTracing protocol.
	EnableInstrumentsTracing()

	// ExecutionSchedule protocol.
	ExecutionSchedule() objectivec.IObject

	// Metadata protocol.
	Metadata() objectivec.IObject

	// ModelDescription protocol.
	ModelDescription() objectivec.IObject

	// ModelPath protocol.
	ModelPath() objectivec.IObject

	// NewRequestForModelInputFeaturesOptionsError protocol.
	NewRequestForModelInputFeaturesOptionsError(model objectivec.IObject, features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// ParameterValueForKeyError protocol.
	ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error)

	// PredictionFromFeaturesError protocol.
	PredictionFromFeaturesError(features objectivec.IObject) (objectivec.IObject, error)

	// PredictionFromFeaturesOptionsError protocol.
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// PredictionTypeForKTrace protocol.
	PredictionTypeForKTrace() uint64

	// PredictionsFromBatchError protocol.
	PredictionsFromBatchError(batch objectivec.IObject) (objectivec.IObject, error)

	// PredictionsFromBatchOptionsError protocol.
	PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// RecordsPredictionEvent protocol.
	RecordsPredictionEvent() bool

	// SetModelPathModelName protocol.
	SetModelPathModelName(path objectivec.IObject, name objectivec.IObject)

	// SignpostID protocol.
	SignpostID() uint64

	// SupportsConcurrentSubmissions protocol.
	SupportsConcurrentSubmissions() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelingObject wraps an existing Objective-C object that conforms to the MLModeling protocol.
type MLModelingObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelingObjectFromID constructs a [MLModelingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLModelingObjectFromID(id objc.ID) MLModelingObject {
	return MLModelingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) Configuration() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("configuration"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) EnableInstrumentsTracing() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enableInstrumentsTracing"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) ExecutionSchedule() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("executionSchedule"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) Metadata() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("metadata"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) ModelDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("modelDescription"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) ModelPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("modelPath"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) NewRequestForModelInputFeaturesOptionsError(model objectivec.IObject, features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRequestForModel:inputFeatures:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRequestForModel:inputFeatures:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRequestForModel:inputFeatures:options:error:"), model, features, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("parameterValueForKey:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "parameterValueForKey:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("parameterValueForKey:error:"), key)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) PredictionFromFeaturesError(features objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("predictionFromFeatures:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "predictionFromFeatures:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("predictionFromFeatures:error:"), features)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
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
func (o MLModelingObject) PredictionTypeForKTrace() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("predictionTypeForKTrace"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) PredictionsFromBatchError(batch objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("predictionsFromBatch:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "predictionsFromBatch:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("predictionsFromBatch:error:"), batch)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("predictionsFromBatch:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "predictionsFromBatch:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("predictionsFromBatch:options:error:"), batch, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) RecordsPredictionEvent() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("recordsPredictionEvent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) SetModelPathModelName(path objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setModelPath:modelName:"), path, name)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("signpostID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelingObject) SupportsConcurrentSubmissions() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsConcurrentSubmissions"))
	return rv
}

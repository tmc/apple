// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNLPSentenceClassifierModel] class.
var (
	_MLNLPSentenceClassifierModelClass     MLNLPSentenceClassifierModelClass
	_MLNLPSentenceClassifierModelClassOnce sync.Once
)

func getMLNLPSentenceClassifierModelClass() MLNLPSentenceClassifierModelClass {
	_MLNLPSentenceClassifierModelClassOnce.Do(func() {
		_MLNLPSentenceClassifierModelClass = MLNLPSentenceClassifierModelClass{class: objc.GetClass("_MLNLPSentenceClassifierModel")}
	})
	return _MLNLPSentenceClassifierModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNLPSentenceClassifierModelClass returns the class object for _MLNLPSentenceClassifierModel.
func GetMLNLPSentenceClassifierModelClass() MLNLPSentenceClassifierModelClass {
	return getMLNLPSentenceClassifierModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNLPSentenceClassifierModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNLPSentenceClassifierModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNLPSentenceClassifierModelClass) Alloc() MLNLPSentenceClassifierModel {
	rv := objc.SendIfResponds[MLNLPSentenceClassifierModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNLPSentenceClassifierModel.ModelDescription]
//   - [MLNLPSentenceClassifierModel.SetModelDescription]
//   - [MLNLPSentenceClassifierModel.PredictionFromFeaturesOptionsError]
//   - [MLNLPSentenceClassifierModel.InitWithModelDescriptionParameterDictionaryError]
type MLNLPSentenceClassifierModel struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNLPSentenceClassifierModelFromID constructs a [MLNLPSentenceClassifierModel] from an objc.ID.
func MLNLPSentenceClassifierModelFromID(id objc.ID) MLNLPSentenceClassifierModel {
	return MLNLPSentenceClassifierModel{objectivec.Object{ID: id}}
}

// Ensure MLNLPSentenceClassifierModel implements IMLNLPSentenceClassifierModel.
var _ IMLNLPSentenceClassifierModel = MLNLPSentenceClassifierModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNLPSentenceClassifierModel] class.
//
// # Methods
//
//   - [IMLNLPSentenceClassifierModel.ModelDescription]
//   - [IMLNLPSentenceClassifierModel.SetModelDescription]
//   - [IMLNLPSentenceClassifierModel.PredictionFromFeaturesOptionsError]
//   - [IMLNLPSentenceClassifierModel.InitWithModelDescriptionParameterDictionaryError]
type IMLNLPSentenceClassifierModel interface {
	objectivec.IObject

	// Topic: Methods

	ModelDescription() publicapi.IMLModelDescription
	SetModelDescription(value publicapi.IMLModelDescription)
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLNLPSentenceClassifierModel, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNLPSentenceClassifierModel) Init() MLNLPSentenceClassifierModel {
	rv := objc.SendIfResponds[MLNLPSentenceClassifierModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNLPSentenceClassifierModel) Autorelease() MLNLPSentenceClassifierModel {
	rv := objc.SendIfResponds[MLNLPSentenceClassifierModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNLPSentenceClassifierModel creates a new MLNLPSentenceClassifierModel instance.
func NewMLNLPSentenceClassifierModel() MLNLPSentenceClassifierModel {
	class := getMLNLPSentenceClassifierModelClass()
	rv := objc.SendIfResponds[MLNLPSentenceClassifierModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNLPSentenceClassifierModelWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLNLPSentenceClassifierModel, error) {
	var errorPtr objc.ID
	instance := getMLNLPSentenceClassifierModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNLPSentenceClassifierModel{}, &objc.UnrecognizedSelectorError{Selector: "initWithModelDescription:parameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNLPSentenceClassifierModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNLPSentenceClassifierModel{}, objc.ErrInitFailed
	}
	return MLNLPSentenceClassifierModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPSentenceClassifierModel) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPSentenceClassifierModel) InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLNLPSentenceClassifierModel, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLNLPSentenceClassifierModel), foundation.NSErrorFrom(errorPtr)
	}
	return MLNLPSentenceClassifierModelFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPSentenceClassifierModel) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPSentenceClassifierModel) SetModelDescription(value publicapi.IMLModelDescription) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelDescription:"), value)
}

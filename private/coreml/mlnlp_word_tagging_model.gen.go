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

// The class instance for the [MLNLPWordTaggingModel] class.
var (
	_MLNLPWordTaggingModelClass     MLNLPWordTaggingModelClass
	_MLNLPWordTaggingModelClassOnce sync.Once
)

func getMLNLPWordTaggingModelClass() MLNLPWordTaggingModelClass {
	_MLNLPWordTaggingModelClassOnce.Do(func() {
		_MLNLPWordTaggingModelClass = MLNLPWordTaggingModelClass{class: objc.GetClass("_MLNLPWordTaggingModel")}
	})
	return _MLNLPWordTaggingModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNLPWordTaggingModelClass returns the class object for _MLNLPWordTaggingModel.
func GetMLNLPWordTaggingModelClass() MLNLPWordTaggingModelClass {
	return getMLNLPWordTaggingModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNLPWordTaggingModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNLPWordTaggingModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNLPWordTaggingModelClass) Alloc() MLNLPWordTaggingModel {
	rv := objc.SendIfResponds[MLNLPWordTaggingModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNLPWordTaggingModel.ModelDescription]
//   - [MLNLPWordTaggingModel.SetModelDescription]
//   - [MLNLPWordTaggingModel.PredictionFromFeaturesOptionsError]
//   - [MLNLPWordTaggingModel.InitWithModelDescriptionParameterDictionaryError]
type MLNLPWordTaggingModel struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNLPWordTaggingModelFromID constructs a [MLNLPWordTaggingModel] from an objc.ID.
func MLNLPWordTaggingModelFromID(id objc.ID) MLNLPWordTaggingModel {
	return MLNLPWordTaggingModel{objectivec.Object{ID: id}}
}

// Ensure MLNLPWordTaggingModel implements IMLNLPWordTaggingModel.
var _ IMLNLPWordTaggingModel = MLNLPWordTaggingModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNLPWordTaggingModel] class.
//
// # Methods
//
//   - [IMLNLPWordTaggingModel.ModelDescription]
//   - [IMLNLPWordTaggingModel.SetModelDescription]
//   - [IMLNLPWordTaggingModel.PredictionFromFeaturesOptionsError]
//   - [IMLNLPWordTaggingModel.InitWithModelDescriptionParameterDictionaryError]
type IMLNLPWordTaggingModel interface {
	objectivec.IObject

	// Topic: Methods

	ModelDescription() publicapi.IMLModelDescription
	SetModelDescription(value publicapi.IMLModelDescription)
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLNLPWordTaggingModel, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNLPWordTaggingModel) Init() MLNLPWordTaggingModel {
	rv := objc.SendIfResponds[MLNLPWordTaggingModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNLPWordTaggingModel) Autorelease() MLNLPWordTaggingModel {
	rv := objc.SendIfResponds[MLNLPWordTaggingModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNLPWordTaggingModel creates a new MLNLPWordTaggingModel instance.
func NewMLNLPWordTaggingModel() MLNLPWordTaggingModel {
	class := getMLNLPWordTaggingModelClass()
	rv := objc.SendIfResponds[MLNLPWordTaggingModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNLPWordTaggingModelWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLNLPWordTaggingModel, error) {
	var errorPtr objc.ID
	instance := getMLNLPWordTaggingModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNLPWordTaggingModel{}, &objc.UnrecognizedSelectorError{Selector: "initWithModelDescription:parameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNLPWordTaggingModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNLPWordTaggingModel{}, objc.ErrInitFailed
	}
	return MLNLPWordTaggingModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPWordTaggingModel) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPWordTaggingModel) InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLNLPWordTaggingModel, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLNLPWordTaggingModel), foundation.NSErrorFrom(errorPtr)
	}
	return MLNLPWordTaggingModelFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPWordTaggingModel) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNLPWordTaggingModel) SetModelDescription(value publicapi.IMLModelDescription) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelDescription:"), value)
}

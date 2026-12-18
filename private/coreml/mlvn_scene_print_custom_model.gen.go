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

// The class instance for the [MLVNScenePrintCustomModel] class.
var (
	_MLVNScenePrintCustomModelClass     MLVNScenePrintCustomModelClass
	_MLVNScenePrintCustomModelClassOnce sync.Once
)

func getMLVNScenePrintCustomModelClass() MLVNScenePrintCustomModelClass {
	_MLVNScenePrintCustomModelClassOnce.Do(func() {
		_MLVNScenePrintCustomModelClass = MLVNScenePrintCustomModelClass{class: objc.GetClass("_MLVNScenePrintCustomModel")}
	})
	return _MLVNScenePrintCustomModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLVNScenePrintCustomModelClass returns the class object for _MLVNScenePrintCustomModel.
func GetMLVNScenePrintCustomModelClass() MLVNScenePrintCustomModelClass {
	return getMLVNScenePrintCustomModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLVNScenePrintCustomModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLVNScenePrintCustomModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLVNScenePrintCustomModelClass) Alloc() MLVNScenePrintCustomModel {
	rv := objc.SendIfResponds[MLVNScenePrintCustomModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLVNScenePrintCustomModel.Configuration]
//   - [MLVNScenePrintCustomModel.FeatureValueFromScenePrintElementSize]
//   - [MLVNScenePrintCustomModel.ModelDescription]
//   - [MLVNScenePrintCustomModel.PredictionFromFeaturesOptionsError]
//   - [MLVNScenePrintCustomModel.ScenePrintRequestRevision]
//   - [MLVNScenePrintCustomModel.InitWithModelDescriptionParameterDictionaryError]
type MLVNScenePrintCustomModel struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLVNScenePrintCustomModelFromID constructs a [MLVNScenePrintCustomModel] from an objc.ID.
func MLVNScenePrintCustomModelFromID(id objc.ID) MLVNScenePrintCustomModel {
	return MLVNScenePrintCustomModel{objectivec.Object{ID: id}}
}

// Ensure MLVNScenePrintCustomModel implements IMLVNScenePrintCustomModel.
var _ IMLVNScenePrintCustomModel = MLVNScenePrintCustomModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLVNScenePrintCustomModel] class.
//
// # Methods
//
//   - [IMLVNScenePrintCustomModel.Configuration]
//   - [IMLVNScenePrintCustomModel.FeatureValueFromScenePrintElementSize]
//   - [IMLVNScenePrintCustomModel.ModelDescription]
//   - [IMLVNScenePrintCustomModel.PredictionFromFeaturesOptionsError]
//   - [IMLVNScenePrintCustomModel.ScenePrintRequestRevision]
//   - [IMLVNScenePrintCustomModel.InitWithModelDescriptionParameterDictionaryError]
type IMLVNScenePrintCustomModel interface {
	objectivec.IObject

	// Topic: Methods

	Configuration() publicapi.IMLModelConfiguration
	FeatureValueFromScenePrintElementSize(print_ objectivec.IObject, size uint64) objectivec.IObject
	ModelDescription() publicapi.IMLModelDescription
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	ScenePrintRequestRevision() uint64
	InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLVNScenePrintCustomModel, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLVNScenePrintCustomModel) Init() MLVNScenePrintCustomModel {
	rv := objc.SendIfResponds[MLVNScenePrintCustomModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLVNScenePrintCustomModel) Autorelease() MLVNScenePrintCustomModel {
	rv := objc.SendIfResponds[MLVNScenePrintCustomModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLVNScenePrintCustomModel creates a new MLVNScenePrintCustomModel instance.
func NewMLVNScenePrintCustomModel() MLVNScenePrintCustomModel {
	class := getMLVNScenePrintCustomModelClass()
	rv := objc.SendIfResponds[MLVNScenePrintCustomModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLVNScenePrintCustomModelWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLVNScenePrintCustomModel, error) {
	var errorPtr objc.ID
	instance := getMLVNScenePrintCustomModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLVNScenePrintCustomModel{}, &objc.UnrecognizedSelectorError{Selector: "initWithModelDescription:parameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLVNScenePrintCustomModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLVNScenePrintCustomModel{}, objc.ErrInitFailed
	}
	return MLVNScenePrintCustomModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNScenePrintCustomModel) FeatureValueFromScenePrintElementSize(print_ objectivec.IObject, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValueFromScenePrint:elementSize:"), print_, size)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNScenePrintCustomModel) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNScenePrintCustomModel) InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLVNScenePrintCustomModel, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLVNScenePrintCustomModel), foundation.NSErrorFrom(errorPtr)
	}
	return MLVNScenePrintCustomModelFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNScenePrintCustomModel) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNScenePrintCustomModel) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNScenePrintCustomModel) ScenePrintRequestRevision() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("scenePrintRequestRevision"))
	return rv
}

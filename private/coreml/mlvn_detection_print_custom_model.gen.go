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

// The class instance for the [MLVNDetectionPrintCustomModel] class.
var (
	_MLVNDetectionPrintCustomModelClass     MLVNDetectionPrintCustomModelClass
	_MLVNDetectionPrintCustomModelClassOnce sync.Once
)

func getMLVNDetectionPrintCustomModelClass() MLVNDetectionPrintCustomModelClass {
	_MLVNDetectionPrintCustomModelClassOnce.Do(func() {
		_MLVNDetectionPrintCustomModelClass = MLVNDetectionPrintCustomModelClass{class: objc.GetClass("_MLVNDetectionPrintCustomModel")}
	})
	return _MLVNDetectionPrintCustomModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLVNDetectionPrintCustomModelClass returns the class object for _MLVNDetectionPrintCustomModel.
func GetMLVNDetectionPrintCustomModelClass() MLVNDetectionPrintCustomModelClass {
	return getMLVNDetectionPrintCustomModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLVNDetectionPrintCustomModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLVNDetectionPrintCustomModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLVNDetectionPrintCustomModelClass) Alloc() MLVNDetectionPrintCustomModel {
	rv := objc.SendIfResponds[MLVNDetectionPrintCustomModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLVNDetectionPrintCustomModel.Configuration]
//   - [MLVNDetectionPrintCustomModel.DetectionPrintRequestRevision]
//   - [MLVNDetectionPrintCustomModel.ExpectedOutputShapeV1]
//   - [MLVNDetectionPrintCustomModel.FeatureValueFromDetectionPrintFeatureName]
//   - [MLVNDetectionPrintCustomModel.ModelDescription]
//   - [MLVNDetectionPrintCustomModel.PredictionFromFeaturesOptionsError]
//   - [MLVNDetectionPrintCustomModel.InitWithModelDescriptionParameterDictionaryError]
type MLVNDetectionPrintCustomModel struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLVNDetectionPrintCustomModelFromID constructs a [MLVNDetectionPrintCustomModel] from an objc.ID.
func MLVNDetectionPrintCustomModelFromID(id objc.ID) MLVNDetectionPrintCustomModel {
	return MLVNDetectionPrintCustomModel{objectivec.Object{ID: id}}
}

// Ensure MLVNDetectionPrintCustomModel implements IMLVNDetectionPrintCustomModel.
var _ IMLVNDetectionPrintCustomModel = MLVNDetectionPrintCustomModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLVNDetectionPrintCustomModel] class.
//
// # Methods
//
//   - [IMLVNDetectionPrintCustomModel.Configuration]
//   - [IMLVNDetectionPrintCustomModel.DetectionPrintRequestRevision]
//   - [IMLVNDetectionPrintCustomModel.ExpectedOutputShapeV1]
//   - [IMLVNDetectionPrintCustomModel.FeatureValueFromDetectionPrintFeatureName]
//   - [IMLVNDetectionPrintCustomModel.ModelDescription]
//   - [IMLVNDetectionPrintCustomModel.PredictionFromFeaturesOptionsError]
//   - [IMLVNDetectionPrintCustomModel.InitWithModelDescriptionParameterDictionaryError]
type IMLVNDetectionPrintCustomModel interface {
	objectivec.IObject

	// Topic: Methods

	Configuration() publicapi.IMLModelConfiguration
	DetectionPrintRequestRevision() uint64
	ExpectedOutputShapeV1() foundation.INSDictionary
	FeatureValueFromDetectionPrintFeatureName(print_ objectivec.IObject, name objectivec.IObject) objectivec.IObject
	ModelDescription() publicapi.IMLModelDescription
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLVNDetectionPrintCustomModel, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLVNDetectionPrintCustomModel) Init() MLVNDetectionPrintCustomModel {
	rv := objc.SendIfResponds[MLVNDetectionPrintCustomModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLVNDetectionPrintCustomModel) Autorelease() MLVNDetectionPrintCustomModel {
	rv := objc.SendIfResponds[MLVNDetectionPrintCustomModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLVNDetectionPrintCustomModel creates a new MLVNDetectionPrintCustomModel instance.
func NewMLVNDetectionPrintCustomModel() MLVNDetectionPrintCustomModel {
	class := getMLVNDetectionPrintCustomModelClass()
	rv := objc.SendIfResponds[MLVNDetectionPrintCustomModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLVNDetectionPrintCustomModelWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLVNDetectionPrintCustomModel, error) {
	var errorPtr objc.ID
	instance := getMLVNDetectionPrintCustomModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLVNDetectionPrintCustomModel{}, &objc.UnrecognizedSelectorError{Selector: "initWithModelDescription:parameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLVNDetectionPrintCustomModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLVNDetectionPrintCustomModel{}, objc.ErrInitFailed
	}
	return MLVNDetectionPrintCustomModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNDetectionPrintCustomModel) FeatureValueFromDetectionPrintFeatureName(print_ objectivec.IObject, name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValueFromDetectionPrint:featureName:"), print_, name)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNDetectionPrintCustomModel) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNDetectionPrintCustomModel) InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLVNDetectionPrintCustomModel, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLVNDetectionPrintCustomModel), foundation.NSErrorFrom(errorPtr)
	}
	return MLVNDetectionPrintCustomModelFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNDetectionPrintCustomModel) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNDetectionPrintCustomModel) DetectionPrintRequestRevision() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("detectionPrintRequestRevision"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNDetectionPrintCustomModel) ExpectedOutputShapeV1() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("expectedOutputShapeV1"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLVNDetectionPrintCustomModel) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

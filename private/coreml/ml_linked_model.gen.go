// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLLinkedModel] class.
var (
	_MLLinkedModelClass     MLLinkedModelClass
	_MLLinkedModelClassOnce sync.Once
)

func getMLLinkedModelClass() MLLinkedModelClass {
	_MLLinkedModelClassOnce.Do(func() {
		_MLLinkedModelClass = MLLinkedModelClass{class: objc.GetClass("MLLinkedModel")}
	})
	return _MLLinkedModelClass
}

// GetMLLinkedModelClass returns the class object for MLLinkedModel.
func GetMLLinkedModelClass() MLLinkedModelClass {
	return getMLLinkedModelClass()
}

type MLLinkedModelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLLinkedModelClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLLinkedModelClass) Alloc() MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLLinkedModel.LinkedModel]
//   - [MLLinkedModel.SetLinkedModel]
//   - [MLLinkedModel.ModelFileName]
//   - [MLLinkedModel.SetModelFileName]
//   - [MLLinkedModel.ModelSearchPath]
//   - [MLLinkedModel.SetModelSearchPath]
//   - [MLLinkedModel.ParameterValueForKeyError]
//   - [MLLinkedModel.PredictionFromFeaturesOptionsError]
//   - [MLLinkedModel.PredictionsFromBatchOptionsError]
//   - [MLLinkedModel.UpdateParameterDescriptionsByUnarchivingSpecification]
//   - [MLLinkedModel.InitWithLinkedModelModelFileNameModelSearchPathConfiguration]
type MLLinkedModel struct {
	MLModel
}

// MLLinkedModelFromID constructs a [MLLinkedModel] from an objc.ID.
func MLLinkedModelFromID(id objc.ID) MLLinkedModel {
	return MLLinkedModel{MLModel: MLModelFromID(id)}
}

// Ensure MLLinkedModel implements IMLLinkedModel.
var _ IMLLinkedModel = MLLinkedModel{}

// An interface definition for the [MLLinkedModel] class.
//
// # Methods
//
//   - [IMLLinkedModel.LinkedModel]
//   - [IMLLinkedModel.SetLinkedModel]
//   - [IMLLinkedModel.ModelFileName]
//   - [IMLLinkedModel.SetModelFileName]
//   - [IMLLinkedModel.ModelSearchPath]
//   - [IMLLinkedModel.SetModelSearchPath]
//   - [IMLLinkedModel.ParameterValueForKeyError]
//   - [IMLLinkedModel.PredictionFromFeaturesOptionsError]
//   - [IMLLinkedModel.PredictionsFromBatchOptionsError]
//   - [IMLLinkedModel.UpdateParameterDescriptionsByUnarchivingSpecification]
//   - [IMLLinkedModel.InitWithLinkedModelModelFileNameModelSearchPathConfiguration]
type IMLLinkedModel interface {
	IMLModel

	// Topic: Methods

	LinkedModel() IMLModel
	SetLinkedModel(value IMLModel)
	ModelFileName() string
	SetModelFileName(value string)
	ModelSearchPath() string
	SetModelSearchPath(value string)
	ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error)
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	UpdateParameterDescriptionsByUnarchivingSpecification(specification unsafe.Pointer)
	InitWithLinkedModelModelFileNameModelSearchPathConfiguration(model objectivec.IObject, name objectivec.IObject, path objectivec.IObject, configuration objectivec.IObject) MLLinkedModel
}

// Init initializes the instance.
func (m MLLinkedModel) Init() MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLLinkedModel) Autorelease() MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLLinkedModel creates a new MLLinkedModel instance.
func NewMLLinkedModel() MLLinkedModel {
	class := getMLLinkedModelClass()
	rv := objc.SendIfResponds[MLLinkedModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLLinkedModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLLinkedModel, error) {
	var errorPtr objc.ID
	instance := getMLLinkedModelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLLinkedModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLLinkedModel{}, objc.ErrInitFailed
	}
	return MLLinkedModelFromID(rv), nil
}

func NewMLLinkedModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLLinkedModel, error) {
	var errorPtr objc.ID
	instance := getMLLinkedModelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLLinkedModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLLinkedModel{}, objc.ErrInitFailed
	}
	return MLLinkedModelFromID(rv), nil
}

func NewMLLinkedModelWithConfiguration(configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLLinkedModelFromID(rv)
}

func NewMLLinkedModelWithDescription(description objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLLinkedModelFromID(rv)
}

func NewMLLinkedModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLLinkedModelFromID(rv)
}

func NewMLLinkedModelWithLinkedModelModelFileNameModelSearchPathConfiguration(model objectivec.IObject, name objectivec.IObject, path objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLinkedModel:modelFileName:modelSearchPath:configuration:"), model, name, path, configuration)
	return MLLinkedModelFromID(rv)
}

func NewMLLinkedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLLinkedModelFromID(rv)
}

func (m MLLinkedModel) ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterValueForKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (m MLLinkedModel) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (m MLLinkedModel) PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionsFromBatch:options:error:"), batch, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (m MLLinkedModel) UpdateParameterDescriptionsByUnarchivingSpecification(specification unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateParameterDescriptionsByUnarchivingSpecification:"), specification)
}
func (m MLLinkedModel) InitWithLinkedModelModelFileNameModelSearchPathConfiguration(model objectivec.IObject, name objectivec.IObject, path objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](m.ID, objc.Sel("initWithLinkedModel:modelFileName:modelSearchPath:configuration:"), model, name, path, configuration)
	return rv
}

func (_MLLinkedModelClass MLLinkedModelClass) AreFeaturesInModelNamedASubsetOfError(in objectivec.IObject, named objectivec.IObject, of objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLLinkedModelClass.class), objc.Sel("areFeaturesIn:modelNamed:aSubsetOf:error:"), in, named, of, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("areFeaturesIn:modelNamed:aSubsetOf:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (_MLLinkedModelClass MLLinkedModelClass) FindFileInSearchPathBasePath(file objectivec.IObject, path objectivec.IObject, path2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLLinkedModelClass.class), objc.Sel("findFile:inSearchPath:basePath:"), file, path, path2)
	return objectivec.Object{ID: rv}
}
func (_MLLinkedModelClass MLLinkedModelClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLLinkedModelClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (m MLLinkedModel) LinkedModel() IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("linkedModel"))
	return MLModelFromID(objc.ID(rv))
}
func (m MLLinkedModel) SetLinkedModel(value IMLModel) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLinkedModel:"), value)
}
func (m MLLinkedModel) ModelFileName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelFileName"))
	return foundation.NSStringFromID(rv).String()
}
func (m MLLinkedModel) SetModelFileName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelFileName:"), objc.String(value))
}
func (m MLLinkedModel) ModelSearchPath() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelSearchPath"))
	return foundation.NSStringFromID(rv).String()
}
func (m MLLinkedModel) SetModelSearchPath(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelSearchPath:"), objc.String(value))
}

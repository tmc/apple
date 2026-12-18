// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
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

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLLinkedModelClass returns the class object for MLLinkedModel.
func GetMLLinkedModelClass() MLLinkedModelClass {
	return getMLLinkedModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLLinkedModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLLinkedModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLLinkedModelClass) Alloc() MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLLinkedModel.LinkedModel]
//   - [MLLinkedModel.SetLinkedModel]
//   - [MLLinkedModel.ModelFileName]
//   - [MLLinkedModel.SetModelFileName]
//   - [MLLinkedModel.ModelSearchPath]
//   - [MLLinkedModel.SetModelSearchPath]
//   - [MLLinkedModel.UpdateParameterDescriptionsByUnarchivingSpecification]
//   - [MLLinkedModel.InitWithLinkedModelModelFileNameModelSearchPathConfiguration]
type MLLinkedModel struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLLinkedModelFromID constructs a [MLLinkedModel] from an objc.ID.
func MLLinkedModelFromID(id objc.ID) MLLinkedModel {
	return MLLinkedModel{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLLinkedModel implements IMLLinkedModel.
var _ IMLLinkedModel = MLLinkedModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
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
//   - [IMLLinkedModel.UpdateParameterDescriptionsByUnarchivingSpecification]
//   - [IMLLinkedModel.InitWithLinkedModelModelFileNameModelSearchPathConfiguration]
type IMLLinkedModel interface {
	publicapi.IMLModel

	// Topic: Methods

	LinkedModel() publicapi.IMLModel
	SetLinkedModel(value publicapi.IMLModel)
	ModelFileName() string
	SetModelFileName(value string)
	ModelSearchPath() string
	SetModelSearchPath(value string)

	UpdateParameterDescriptionsByUnarchivingSpecification(specification unsafe.Pointer)
	InitWithLinkedModelModelFileNameModelSearchPathConfiguration(model objectivec.IObject, name objectivec.IObject, path objectivec.IObject, configuration objectivec.IObject) MLLinkedModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLLinkedModel) Init() MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLLinkedModel) Autorelease() MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLLinkedModel creates a new MLLinkedModel instance.
func NewMLLinkedModel() MLLinkedModel {
	class := getMLLinkedModelClass()
	rv := objc.SendIfResponds[MLLinkedModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLinkedModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLLinkedModel, error) {
	var errorPtr objc.ID
	instance := getMLLinkedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLinkedModel{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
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

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLinkedModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLLinkedModel, error) {
	var errorPtr objc.ID
	instance := getMLLinkedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLinkedModel{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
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

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLinkedModelWithConfiguration(configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLinkedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLLinkedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLinkedModelWithDescription(description objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLinkedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLLinkedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLinkedModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLinkedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLLinkedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLinkedModelWithLinkedModelModelFileNameModelSearchPathConfiguration(model objectivec.IObject, name objectivec.IObject, path objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLinkedModel:modelFileName:modelSearchPath:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLinkedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLinkedModel:modelFileName:modelSearchPath:configuration:"), model, name, path, configuration)
	return MLLinkedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLinkedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	instance := getMLLinkedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLinkedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLLinkedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) UpdateParameterDescriptionsByUnarchivingSpecification(specification unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateParameterDescriptionsByUnarchivingSpecification:"), specification)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) InitWithLinkedModelModelFileNameModelSearchPathConfiguration(model objectivec.IObject, name objectivec.IObject, path objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	rv := objc.SendIfResponds[MLLinkedModel](m.ID, objc.Sel("initWithLinkedModel:modelFileName:modelSearchPath:configuration:"), model, name, path, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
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

// SPI: undocumented; may change or disappear between OS releases.
func (_MLLinkedModelClass MLLinkedModelClass) FindFileInSearchPathBasePath(file objectivec.IObject, path objectivec.IObject, path2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLLinkedModelClass.class), objc.Sel("findFile:inSearchPath:basePath:"), file, path, path2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLLinkedModelClass MLLinkedModelClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLLinkedModelClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) LinkedModel() publicapi.IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("linkedModel"))
	return publicapi.MLModelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) SetLinkedModel(value publicapi.IMLModel) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLinkedModel:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) ModelFileName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelFileName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) SetModelFileName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelFileName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) ModelSearchPath() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelSearchPath"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLinkedModel) SetModelSearchPath(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelSearchPath:"), objc.String(value))
}

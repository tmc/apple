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

// The class instance for the [MLWrappedModel] class.
var (
	_MLWrappedModelClass     MLWrappedModelClass
	_MLWrappedModelClassOnce sync.Once
)

func getMLWrappedModelClass() MLWrappedModelClass {
	_MLWrappedModelClassOnce.Do(func() {
		_MLWrappedModelClass = MLWrappedModelClass{class: objc.GetClass("MLWrappedModel")}
	})
	return _MLWrappedModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLWrappedModelClass returns the class object for MLWrappedModel.
func GetMLWrappedModelClass() MLWrappedModelClass {
	return getMLWrappedModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLWrappedModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLWrappedModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLWrappedModelClass) Alloc() MLWrappedModel {
	rv := objc.SendIfResponds[MLWrappedModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLWrappedModel.ClearInnerModelWithReason]
//   - [MLWrappedModel.InnerModel]
//   - [MLWrappedModel.SetInnerModel]
//   - [MLWrappedModel.Reason]
//   - [MLWrappedModel.SetReason]
//   - [MLWrappedModel.InitWithInnerModel]
type MLWrappedModel struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLWrappedModelFromID constructs a [MLWrappedModel] from an objc.ID.
func MLWrappedModelFromID(id objc.ID) MLWrappedModel {
	return MLWrappedModel{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLWrappedModel implements IMLWrappedModel.
var _ IMLWrappedModel = MLWrappedModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLWrappedModel] class.
//
// # Methods
//
//   - [IMLWrappedModel.ClearInnerModelWithReason]
//   - [IMLWrappedModel.InnerModel]
//   - [IMLWrappedModel.SetInnerModel]
//   - [IMLWrappedModel.Reason]
//   - [IMLWrappedModel.SetReason]
//   - [IMLWrappedModel.InitWithInnerModel]
type IMLWrappedModel interface {
	publicapi.IMLModel

	// Topic: Methods

	ClearInnerModelWithReason(reason objectivec.IObject)
	InnerModel() publicapi.IMLModel
	SetInnerModel(value publicapi.IMLModel)

	Reason() string
	SetReason(value string)
	InitWithInnerModel(model objectivec.IObject) MLWrappedModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLWrappedModel) Init() MLWrappedModel {
	rv := objc.SendIfResponds[MLWrappedModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLWrappedModel) Autorelease() MLWrappedModel {
	rv := objc.SendIfResponds[MLWrappedModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLWrappedModel creates a new MLWrappedModel instance.
func NewMLWrappedModel() MLWrappedModel {
	class := getMLWrappedModelClass()
	rv := objc.SendIfResponds[MLWrappedModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWrappedModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLWrappedModel, error) {
	var errorPtr objc.ID
	instance := getMLWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWrappedModel{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLWrappedModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLWrappedModel{}, objc.ErrInitFailed
	}
	return MLWrappedModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWrappedModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLWrappedModel, error) {
	var errorPtr objc.ID
	instance := getMLWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWrappedModel{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLWrappedModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLWrappedModel{}, objc.ErrInitFailed
	}
	return MLWrappedModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWrappedModelWithConfiguration(configuration objectivec.IObject) MLWrappedModel {
	instance := getMLWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWrappedModelWithDescription(description objectivec.IObject) MLWrappedModel {
	instance := getMLWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWrappedModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLWrappedModel {
	instance := getMLWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWrappedModelWithInnerModel(model objectivec.IObject) MLWrappedModel {
	instance := getMLWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInnerModel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInnerModel:"), model)
	return MLWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLWrappedModel {
	instance := getMLWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLWrappedModel) ClearInnerModelWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("clearInnerModelWithReason:"), reason)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLWrappedModel) InitWithInnerModel(model objectivec.IObject) MLWrappedModel {
	rv := objc.SendIfResponds[MLWrappedModel](m.ID, objc.Sel("initWithInnerModel:"), model)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLWrappedModel) InnerModel() publicapi.IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("innerModel"))
	return publicapi.MLModelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLWrappedModel) SetInnerModel(value publicapi.IMLModel) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInnerModel:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLWrappedModel) Reason() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("reason"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLWrappedModel) SetReason(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setReason:"), objc.String(value))
}

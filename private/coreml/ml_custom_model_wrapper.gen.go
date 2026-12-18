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

// The class instance for the [MLCustomModelWrapper] class.
var (
	_MLCustomModelWrapperClass     MLCustomModelWrapperClass
	_MLCustomModelWrapperClassOnce sync.Once
)

func getMLCustomModelWrapperClass() MLCustomModelWrapperClass {
	_MLCustomModelWrapperClassOnce.Do(func() {
		_MLCustomModelWrapperClass = MLCustomModelWrapperClass{class: objc.GetClass("MLCustomModelWrapper")}
	})
	return _MLCustomModelWrapperClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCustomModelWrapperClass returns the class object for MLCustomModelWrapper.
func GetMLCustomModelWrapperClass() MLCustomModelWrapperClass {
	return getMLCustomModelWrapperClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCustomModelWrapperClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCustomModelWrapperClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCustomModelWrapperClass) Alloc() MLCustomModelWrapper {
	rv := objc.SendIfResponds[MLCustomModelWrapper](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLCustomModelWrapper.CustomModel]
//   - [MLCustomModelWrapper.SetCustomModel]
//   - [MLCustomModelWrapper.InitWithModelDescriptionCustomModelConfiguration]
type MLCustomModelWrapper struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomModelWrapperFromID constructs a [MLCustomModelWrapper] from an objc.ID.
func MLCustomModelWrapperFromID(id objc.ID) MLCustomModelWrapper {
	return MLCustomModelWrapper{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLCustomModelWrapper implements IMLCustomModelWrapper.
var _ IMLCustomModelWrapper = MLCustomModelWrapper{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCustomModelWrapper] class.
//
// # Methods
//
//   - [IMLCustomModelWrapper.CustomModel]
//   - [IMLCustomModelWrapper.SetCustomModel]
//   - [IMLCustomModelWrapper.InitWithModelDescriptionCustomModelConfiguration]
type IMLCustomModelWrapper interface {
	publicapi.IMLModel

	// Topic: Methods

	CustomModel() objectivec.Object
	SetCustomModel(value objectivec.Object)

	InitWithModelDescriptionCustomModelConfiguration(description objectivec.IObject, model objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCustomModelWrapper) Init() MLCustomModelWrapper {
	rv := objc.SendIfResponds[MLCustomModelWrapper](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCustomModelWrapper) Autorelease() MLCustomModelWrapper {
	rv := objc.SendIfResponds[MLCustomModelWrapper](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCustomModelWrapper creates a new MLCustomModelWrapper instance.
func NewMLCustomModelWrapper() MLCustomModelWrapper {
	class := getMLCustomModelWrapperClass()
	rv := objc.SendIfResponds[MLCustomModelWrapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCustomModelWrapperDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLCustomModelWrapper, error) {
	var errorPtr objc.ID
	instance := getMLCustomModelWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCustomModelWrapper{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLCustomModelWrapper{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLCustomModelWrapper{}, objc.ErrInitFailed
	}
	return MLCustomModelWrapperFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCustomModelWrapperInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLCustomModelWrapper, error) {
	var errorPtr objc.ID
	instance := getMLCustomModelWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCustomModelWrapper{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLCustomModelWrapper{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLCustomModelWrapper{}, objc.ErrInitFailed
	}
	return MLCustomModelWrapperFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCustomModelWrapperWithConfiguration(configuration objectivec.IObject) MLCustomModelWrapper {
	instance := getMLCustomModelWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCustomModelWrapper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLCustomModelWrapperFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCustomModelWrapperWithDescription(description objectivec.IObject) MLCustomModelWrapper {
	instance := getMLCustomModelWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCustomModelWrapper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLCustomModelWrapperFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCustomModelWrapperWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper {
	instance := getMLCustomModelWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCustomModelWrapper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLCustomModelWrapperFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCustomModelWrapperWithModelDescriptionCustomModelConfiguration(description objectivec.IObject, model objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper {
	instance := getMLCustomModelWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:customModel:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCustomModelWrapper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:customModel:configuration:"), description, model, configuration)
	return MLCustomModelWrapperFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCustomModelWrapperWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper {
	instance := getMLCustomModelWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCustomModelWrapper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLCustomModelWrapperFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCustomModelWrapper) InitWithModelDescriptionCustomModelConfiguration(description objectivec.IObject, model objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper {
	rv := objc.SendIfResponds[MLCustomModelWrapper](m.ID, objc.Sel("initWithModelDescription:customModel:configuration:"), description, model, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCustomModelWrapper) CustomModel() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("customModel"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCustomModelWrapper) SetCustomModel(value objectivec.Object) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCustomModel:"), value)
}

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

// The class instance for the [MLWritableWrappedModel] class.
var (
	_MLWritableWrappedModelClass     MLWritableWrappedModelClass
	_MLWritableWrappedModelClassOnce sync.Once
)

func getMLWritableWrappedModelClass() MLWritableWrappedModelClass {
	_MLWritableWrappedModelClassOnce.Do(func() {
		_MLWritableWrappedModelClass = MLWritableWrappedModelClass{class: objc.GetClass("MLWritableWrappedModel")}
	})
	return _MLWritableWrappedModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLWritableWrappedModelClass returns the class object for MLWritableWrappedModel.
func GetMLWritableWrappedModelClass() MLWritableWrappedModelClass {
	return getMLWritableWrappedModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLWritableWrappedModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLWritableWrappedModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLWritableWrappedModelClass) Alloc() MLWritableWrappedModel {
	rv := objc.SendIfResponds[MLWritableWrappedModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLWritableWrappedModel.WriteToURLError]
type MLWritableWrappedModel struct {
	MLWrappedModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLWritableWrappedModelFromID constructs a [MLWritableWrappedModel] from an objc.ID.
func MLWritableWrappedModelFromID(id objc.ID) MLWritableWrappedModel {
	return MLWritableWrappedModel{MLWrappedModel: MLWrappedModelFromID(id)}
}

// Ensure MLWritableWrappedModel implements IMLWritableWrappedModel.
var _ IMLWritableWrappedModel = MLWritableWrappedModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLWritableWrappedModel] class.
//
// # Methods
//
//   - [IMLWritableWrappedModel.WriteToURLError]
type IMLWritableWrappedModel interface {
	IMLWrappedModel

	// Topic: Methods

	WriteToURLError(url foundation.NSURL) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLWritableWrappedModel) Init() MLWritableWrappedModel {
	rv := objc.SendIfResponds[MLWritableWrappedModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLWritableWrappedModel) Autorelease() MLWritableWrappedModel {
	rv := objc.SendIfResponds[MLWritableWrappedModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLWritableWrappedModel creates a new MLWritableWrappedModel instance.
func NewMLWritableWrappedModel() MLWritableWrappedModel {
	class := getMLWritableWrappedModelClass()
	rv := objc.SendIfResponds[MLWritableWrappedModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWritableWrappedModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLWritableWrappedModel, error) {
	var errorPtr objc.ID
	instance := getMLWritableWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWritableWrappedModel{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLWritableWrappedModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLWritableWrappedModel{}, objc.ErrInitFailed
	}
	return MLWritableWrappedModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWritableWrappedModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLWritableWrappedModel, error) {
	var errorPtr objc.ID
	instance := getMLWritableWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWritableWrappedModel{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLWritableWrappedModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLWritableWrappedModel{}, objc.ErrInitFailed
	}
	return MLWritableWrappedModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWritableWrappedModelWithConfiguration(configuration objectivec.IObject) MLWritableWrappedModel {
	instance := getMLWritableWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWritableWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLWritableWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWritableWrappedModelWithDescription(description objectivec.IObject) MLWritableWrappedModel {
	instance := getMLWritableWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWritableWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLWritableWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWritableWrappedModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLWritableWrappedModel {
	instance := getMLWritableWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWritableWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLWritableWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWritableWrappedModelWithInnerModel(model objectivec.IObject) MLWritableWrappedModel {
	instance := getMLWritableWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInnerModel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWritableWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInnerModel:"), model)
	return MLWritableWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLWritableWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLWritableWrappedModel {
	instance := getMLWritableWrappedModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLWritableWrappedModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLWritableWrappedModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLWritableWrappedModel) WriteToURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("writeToURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("writeToURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLWritableWrappedModelClass MLWritableWrappedModelClass) WrapperAroundWritableModel(model objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLWritableWrappedModelClass.class), objc.Sel("wrapperAroundWritableModel:"), model)
	return objectivec.Object{ID: rv}
}

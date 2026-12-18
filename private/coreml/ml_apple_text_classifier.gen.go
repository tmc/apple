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

// The class instance for the [MLAppleTextClassifier] class.
var (
	_MLAppleTextClassifierClass     MLAppleTextClassifierClass
	_MLAppleTextClassifierClassOnce sync.Once
)

func getMLAppleTextClassifierClass() MLAppleTextClassifierClass {
	_MLAppleTextClassifierClassOnce.Do(func() {
		_MLAppleTextClassifierClass = MLAppleTextClassifierClass{class: objc.GetClass("MLAppleTextClassifier")}
	})
	return _MLAppleTextClassifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleTextClassifierClass returns the class object for MLAppleTextClassifier.
func GetMLAppleTextClassifierClass() MLAppleTextClassifierClass {
	return getMLAppleTextClassifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleTextClassifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleTextClassifierClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleTextClassifierClass) Alloc() MLAppleTextClassifier {
	rv := objc.SendIfResponds[MLAppleTextClassifier](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleTextClassifier.Parameters]
//   - [MLAppleTextClassifier.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type MLAppleTextClassifier struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleTextClassifierFromID constructs a [MLAppleTextClassifier] from an objc.ID.
func MLAppleTextClassifierFromID(id objc.ID) MLAppleTextClassifier {
	return MLAppleTextClassifier{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLAppleTextClassifier implements IMLAppleTextClassifier.
var _ IMLAppleTextClassifier = MLAppleTextClassifier{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleTextClassifier] class.
//
// # Methods
//
//   - [IMLAppleTextClassifier.Parameters]
//   - [IMLAppleTextClassifier.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type IMLAppleTextClassifier interface {
	publicapi.IMLModel

	// Topic: Methods

	Parameters() IMLAppleTextClassifierParameters

	InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleTextClassifier, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleTextClassifier) Init() MLAppleTextClassifier {
	rv := objc.SendIfResponds[MLAppleTextClassifier](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleTextClassifier) Autorelease() MLAppleTextClassifier {
	rv := objc.SendIfResponds[MLAppleTextClassifier](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleTextClassifier creates a new MLAppleTextClassifier instance.
func NewMLAppleTextClassifier() MLAppleTextClassifier {
	class := getMLAppleTextClassifierClass()
	rv := objc.SendIfResponds[MLAppleTextClassifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleTextClassifierDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleTextClassifier, error) {
	var errorPtr objc.ID
	instance := getMLAppleTextClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleTextClassifier{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleTextClassifier{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleTextClassifier{}, objc.ErrInitFailed
	}
	return MLAppleTextClassifierFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleTextClassifierInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleTextClassifier, error) {
	var errorPtr objc.ID
	instance := getMLAppleTextClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleTextClassifier{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleTextClassifier{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleTextClassifier{}, objc.ErrInitFailed
	}
	return MLAppleTextClassifierFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleTextClassifierWithConfiguration(configuration objectivec.IObject) MLAppleTextClassifier {
	instance := getMLAppleTextClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleTextClassifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLAppleTextClassifierFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleTextClassifierWithDescription(description objectivec.IObject) MLAppleTextClassifier {
	instance := getMLAppleTextClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleTextClassifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLAppleTextClassifierFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleTextClassifierWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleTextClassifier {
	instance := getMLAppleTextClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleTextClassifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLAppleTextClassifierFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleTextClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleTextClassifier {
	instance := getMLAppleTextClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleTextClassifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLAppleTextClassifierFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleTextClassifierWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleTextClassifier, error) {
	var errorPtr objc.ID
	instance := getMLAppleTextClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleTextClassifier{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameters:modelDescription:nlpHandle:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleTextClassifier{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleTextClassifier{}, objc.ErrInitFailed
	}
	return MLAppleTextClassifierFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleTextClassifier) InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleTextClassifier, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleTextClassifier{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleTextClassifierFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleTextClassifierClass MLAppleTextClassifierClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAppleTextClassifierClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleTextClassifierClass MLAppleTextClassifierClass) SaveAppleTextClassifierModelToURLTextClassifierParametersError(url foundation.NSURL, parameters objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLAppleTextClassifierClass.class), objc.Sel("saveAppleTextClassifierModelToURL:textClassifierParameters:error:"), url, parameters, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveAppleTextClassifierModelToURL:textClassifierParameters:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleTextClassifier) Parameters() IMLAppleTextClassifierParameters {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameters"))
	return MLAppleTextClassifierParametersFromID(objc.ID(rv))
}

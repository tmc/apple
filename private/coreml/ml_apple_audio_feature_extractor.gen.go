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

// The class instance for the [MLAppleAudioFeatureExtractor] class.
var (
	_MLAppleAudioFeatureExtractorClass     MLAppleAudioFeatureExtractorClass
	_MLAppleAudioFeatureExtractorClassOnce sync.Once
)

func getMLAppleAudioFeatureExtractorClass() MLAppleAudioFeatureExtractorClass {
	_MLAppleAudioFeatureExtractorClassOnce.Do(func() {
		_MLAppleAudioFeatureExtractorClass = MLAppleAudioFeatureExtractorClass{class: objc.GetClass("MLAppleAudioFeatureExtractor")}
	})
	return _MLAppleAudioFeatureExtractorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleAudioFeatureExtractorClass returns the class object for MLAppleAudioFeatureExtractor.
func GetMLAppleAudioFeatureExtractorClass() MLAppleAudioFeatureExtractorClass {
	return getMLAppleAudioFeatureExtractorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleAudioFeatureExtractorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleAudioFeatureExtractorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleAudioFeatureExtractorClass) Alloc() MLAppleAudioFeatureExtractor {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleAudioFeatureExtractor.Parameters]
//   - [MLAppleAudioFeatureExtractor.InitWithParametersModelDescriptionConfigurationError]
type MLAppleAudioFeatureExtractor struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleAudioFeatureExtractorFromID constructs a [MLAppleAudioFeatureExtractor] from an objc.ID.
func MLAppleAudioFeatureExtractorFromID(id objc.ID) MLAppleAudioFeatureExtractor {
	return MLAppleAudioFeatureExtractor{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLAppleAudioFeatureExtractor implements IMLAppleAudioFeatureExtractor.
var _ IMLAppleAudioFeatureExtractor = MLAppleAudioFeatureExtractor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleAudioFeatureExtractor] class.
//
// # Methods
//
//   - [IMLAppleAudioFeatureExtractor.Parameters]
//   - [IMLAppleAudioFeatureExtractor.InitWithParametersModelDescriptionConfigurationError]
type IMLAppleAudioFeatureExtractor interface {
	publicapi.IMLModel

	// Topic: Methods

	Parameters() IMLAppleAudioFeatureExtractorParameters

	InitWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLAppleAudioFeatureExtractor, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleAudioFeatureExtractor) Init() MLAppleAudioFeatureExtractor {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleAudioFeatureExtractor) Autorelease() MLAppleAudioFeatureExtractor {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleAudioFeatureExtractor creates a new MLAppleAudioFeatureExtractor instance.
func NewMLAppleAudioFeatureExtractor() MLAppleAudioFeatureExtractor {
	class := getMLAppleAudioFeatureExtractorClass()
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleAudioFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLAppleAudioFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleAudioFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleAudioFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLAppleAudioFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleAudioFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLAppleAudioFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleAudioFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleAudioFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLAppleAudioFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorWithConfiguration(configuration objectivec.IObject) MLAppleAudioFeatureExtractor {
	instance := getMLAppleAudioFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLAppleAudioFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorWithDescription(description objectivec.IObject) MLAppleAudioFeatureExtractor {
	instance := getMLAppleAudioFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLAppleAudioFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleAudioFeatureExtractor {
	instance := getMLAppleAudioFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLAppleAudioFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleAudioFeatureExtractor {
	instance := getMLAppleAudioFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLAppleAudioFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLAppleAudioFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLAppleAudioFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:modelDescription:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameters:modelDescription:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:modelDescription:configuration:error:"), parameters, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleAudioFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleAudioFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLAppleAudioFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleAudioFeatureExtractor) InitWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLAppleAudioFeatureExtractor, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithParameters:modelDescription:configuration:error:"), parameters, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleAudioFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleAudioFeatureExtractorFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleAudioFeatureExtractorClass MLAppleAudioFeatureExtractorClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAppleAudioFeatureExtractorClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleAudioFeatureExtractor) Parameters() IMLAppleAudioFeatureExtractorParameters {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameters"))
	return MLAppleAudioFeatureExtractorParametersFromID(objc.ID(rv))
}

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

// The class instance for the [MLAppleWordTagger] class.
var (
	_MLAppleWordTaggerClass     MLAppleWordTaggerClass
	_MLAppleWordTaggerClassOnce sync.Once
)

func getMLAppleWordTaggerClass() MLAppleWordTaggerClass {
	_MLAppleWordTaggerClassOnce.Do(func() {
		_MLAppleWordTaggerClass = MLAppleWordTaggerClass{class: objc.GetClass("MLAppleWordTagger")}
	})
	return _MLAppleWordTaggerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleWordTaggerClass returns the class object for MLAppleWordTagger.
func GetMLAppleWordTaggerClass() MLAppleWordTaggerClass {
	return getMLAppleWordTaggerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleWordTaggerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleWordTaggerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleWordTaggerClass) Alloc() MLAppleWordTagger {
	rv := objc.SendIfResponds[MLAppleWordTagger](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleWordTagger.Parameters]
//   - [MLAppleWordTagger.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type MLAppleWordTagger struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleWordTaggerFromID constructs a [MLAppleWordTagger] from an objc.ID.
func MLAppleWordTaggerFromID(id objc.ID) MLAppleWordTagger {
	return MLAppleWordTagger{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLAppleWordTagger implements IMLAppleWordTagger.
var _ IMLAppleWordTagger = MLAppleWordTagger{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleWordTagger] class.
//
// # Methods
//
//   - [IMLAppleWordTagger.Parameters]
//   - [IMLAppleWordTagger.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type IMLAppleWordTagger interface {
	publicapi.IMLModel

	// Topic: Methods

	Parameters() IMLAppleWordTaggerParameters

	InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordTagger, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleWordTagger) Init() MLAppleWordTagger {
	rv := objc.SendIfResponds[MLAppleWordTagger](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleWordTagger) Autorelease() MLAppleWordTagger {
	rv := objc.SendIfResponds[MLAppleWordTagger](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleWordTagger creates a new MLAppleWordTagger instance.
func NewMLAppleWordTagger() MLAppleWordTagger {
	class := getMLAppleWordTaggerClass()
	rv := objc.SendIfResponds[MLAppleWordTagger](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleWordTagger, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordTaggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTagger{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTagger{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordTagger{}, objc.ErrInitFailed
	}
	return MLAppleWordTaggerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleWordTagger, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordTaggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTagger{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTagger{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordTagger{}, objc.ErrInitFailed
	}
	return MLAppleWordTaggerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerWithConfiguration(configuration objectivec.IObject) MLAppleWordTagger {
	instance := getMLAppleWordTaggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTagger{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLAppleWordTaggerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerWithDescription(description objectivec.IObject) MLAppleWordTagger {
	instance := getMLAppleWordTaggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTagger{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLAppleWordTaggerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleWordTagger {
	instance := getMLAppleWordTaggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTagger{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLAppleWordTaggerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleWordTagger {
	instance := getMLAppleWordTaggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTagger{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLAppleWordTaggerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordTagger, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordTaggerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTagger{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameters:modelDescription:nlpHandle:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTagger{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordTagger{}, objc.ErrInitFailed
	}
	return MLAppleWordTaggerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTagger) InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordTagger, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTagger{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleWordTaggerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleWordTaggerClass MLAppleWordTaggerClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAppleWordTaggerClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleWordTaggerClass MLAppleWordTaggerClass) SaveAppleWordTaggingModelToURLWordTaggerParametersError(url foundation.NSURL, parameters objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLAppleWordTaggerClass.class), objc.Sel("saveAppleWordTaggingModelToURL:wordTaggerParameters:error:"), url, parameters, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveAppleWordTaggingModelToURL:wordTaggerParameters:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTagger) Parameters() IMLAppleWordTaggerParameters {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameters"))
	return MLAppleWordTaggerParametersFromID(objc.ID(rv))
}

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

// The class instance for the [MLAppleWordEmbedding] class.
var (
	_MLAppleWordEmbeddingClass     MLAppleWordEmbeddingClass
	_MLAppleWordEmbeddingClassOnce sync.Once
)

func getMLAppleWordEmbeddingClass() MLAppleWordEmbeddingClass {
	_MLAppleWordEmbeddingClassOnce.Do(func() {
		_MLAppleWordEmbeddingClass = MLAppleWordEmbeddingClass{class: objc.GetClass("MLAppleWordEmbedding")}
	})
	return _MLAppleWordEmbeddingClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleWordEmbeddingClass returns the class object for MLAppleWordEmbedding.
func GetMLAppleWordEmbeddingClass() MLAppleWordEmbeddingClass {
	return getMLAppleWordEmbeddingClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleWordEmbeddingClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleWordEmbeddingClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleWordEmbeddingClass) Alloc() MLAppleWordEmbedding {
	rv := objc.SendIfResponds[MLAppleWordEmbedding](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleWordEmbedding.Parameters]
//   - [MLAppleWordEmbedding.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type MLAppleWordEmbedding struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleWordEmbeddingFromID constructs a [MLAppleWordEmbedding] from an objc.ID.
func MLAppleWordEmbeddingFromID(id objc.ID) MLAppleWordEmbedding {
	return MLAppleWordEmbedding{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLAppleWordEmbedding implements IMLAppleWordEmbedding.
var _ IMLAppleWordEmbedding = MLAppleWordEmbedding{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleWordEmbedding] class.
//
// # Methods
//
//   - [IMLAppleWordEmbedding.Parameters]
//   - [IMLAppleWordEmbedding.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type IMLAppleWordEmbedding interface {
	publicapi.IMLModel

	// Topic: Methods

	Parameters() IMLAppleWordEmbeddingParameters

	InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordEmbedding, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleWordEmbedding) Init() MLAppleWordEmbedding {
	rv := objc.SendIfResponds[MLAppleWordEmbedding](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleWordEmbedding) Autorelease() MLAppleWordEmbedding {
	rv := objc.SendIfResponds[MLAppleWordEmbedding](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleWordEmbedding creates a new MLAppleWordEmbedding instance.
func NewMLAppleWordEmbedding() MLAppleWordEmbedding {
	class := getMLAppleWordEmbeddingClass()
	rv := objc.SendIfResponds[MLAppleWordEmbedding](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordEmbeddingDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleWordEmbedding, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordEmbedding{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordEmbedding{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordEmbedding{}, objc.ErrInitFailed
	}
	return MLAppleWordEmbeddingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordEmbeddingInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleWordEmbedding, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordEmbedding{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordEmbedding{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordEmbedding{}, objc.ErrInitFailed
	}
	return MLAppleWordEmbeddingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordEmbeddingWithConfiguration(configuration objectivec.IObject) MLAppleWordEmbedding {
	instance := getMLAppleWordEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordEmbedding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLAppleWordEmbeddingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordEmbeddingWithDescription(description objectivec.IObject) MLAppleWordEmbedding {
	instance := getMLAppleWordEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordEmbedding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLAppleWordEmbeddingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordEmbeddingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleWordEmbedding {
	instance := getMLAppleWordEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordEmbedding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLAppleWordEmbeddingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordEmbeddingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleWordEmbedding {
	instance := getMLAppleWordEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordEmbedding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLAppleWordEmbeddingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordEmbeddingWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordEmbedding, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordEmbedding{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameters:modelDescription:nlpHandle:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordEmbedding{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordEmbedding{}, objc.ErrInitFailed
	}
	return MLAppleWordEmbeddingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordEmbedding) InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordEmbedding, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordEmbedding{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleWordEmbeddingFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleWordEmbeddingClass MLAppleWordEmbeddingClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAppleWordEmbeddingClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleWordEmbeddingClass MLAppleWordEmbeddingClass) SaveAppleWordEmbeddingModelToURLWordEmbeddingParametersError(url foundation.NSURL, parameters objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLAppleWordEmbeddingClass.class), objc.Sel("saveAppleWordEmbeddingModelToURL:wordEmbeddingParameters:error:"), url, parameters, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveAppleWordEmbeddingModelToURL:wordEmbeddingParameters:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordEmbedding) Parameters() IMLAppleWordEmbeddingParameters {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameters"))
	return MLAppleWordEmbeddingParametersFromID(objc.ID(rv))
}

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

// The class instance for the [MLAppleGazetteer] class.
var (
	_MLAppleGazetteerClass     MLAppleGazetteerClass
	_MLAppleGazetteerClassOnce sync.Once
)

func getMLAppleGazetteerClass() MLAppleGazetteerClass {
	_MLAppleGazetteerClassOnce.Do(func() {
		_MLAppleGazetteerClass = MLAppleGazetteerClass{class: objc.GetClass("MLAppleGazetteer")}
	})
	return _MLAppleGazetteerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleGazetteerClass returns the class object for MLAppleGazetteer.
func GetMLAppleGazetteerClass() MLAppleGazetteerClass {
	return getMLAppleGazetteerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleGazetteerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleGazetteerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleGazetteerClass) Alloc() MLAppleGazetteer {
	rv := objc.SendIfResponds[MLAppleGazetteer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleGazetteer.Parameters]
//   - [MLAppleGazetteer.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type MLAppleGazetteer struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleGazetteerFromID constructs a [MLAppleGazetteer] from an objc.ID.
func MLAppleGazetteerFromID(id objc.ID) MLAppleGazetteer {
	return MLAppleGazetteer{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLAppleGazetteer implements IMLAppleGazetteer.
var _ IMLAppleGazetteer = MLAppleGazetteer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleGazetteer] class.
//
// # Methods
//
//   - [IMLAppleGazetteer.Parameters]
//   - [IMLAppleGazetteer.InitWithParametersModelDescriptionNlpHandleConfigurationError]
type IMLAppleGazetteer interface {
	publicapi.IMLModel

	// Topic: Methods

	Parameters() IMLAppleGazetteerParameters

	InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleGazetteer, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleGazetteer) Init() MLAppleGazetteer {
	rv := objc.SendIfResponds[MLAppleGazetteer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleGazetteer) Autorelease() MLAppleGazetteer {
	rv := objc.SendIfResponds[MLAppleGazetteer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleGazetteer creates a new MLAppleGazetteer instance.
func NewMLAppleGazetteer() MLAppleGazetteer {
	class := getMLAppleGazetteerClass()
	rv := objc.SendIfResponds[MLAppleGazetteer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleGazetteer, error) {
	var errorPtr objc.ID
	instance := getMLAppleGazetteerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteer{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleGazetteer{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleGazetteer{}, objc.ErrInitFailed
	}
	return MLAppleGazetteerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleGazetteer, error) {
	var errorPtr objc.ID
	instance := getMLAppleGazetteerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteer{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleGazetteer{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleGazetteer{}, objc.ErrInitFailed
	}
	return MLAppleGazetteerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerWithConfiguration(configuration objectivec.IObject) MLAppleGazetteer {
	instance := getMLAppleGazetteerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLAppleGazetteerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerWithDescription(description objectivec.IObject) MLAppleGazetteer {
	instance := getMLAppleGazetteerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLAppleGazetteerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleGazetteer {
	instance := getMLAppleGazetteerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLAppleGazetteerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleGazetteer {
	instance := getMLAppleGazetteerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLAppleGazetteerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleGazetteer, error) {
	var errorPtr objc.ID
	instance := getMLAppleGazetteerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteer{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameters:modelDescription:nlpHandle:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleGazetteer{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleGazetteer{}, objc.ErrInitFailed
	}
	return MLAppleGazetteerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteer) InitWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleGazetteer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithParameters:modelDescription:nlpHandle:configuration:error:"), parameters, description, handle, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleGazetteer{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleGazetteerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleGazetteerClass MLAppleGazetteerClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAppleGazetteerClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleGazetteerClass MLAppleGazetteerClass) SaveAppleGazetteerModelToURLGazetteerParametersError(url foundation.NSURL, parameters objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLAppleGazetteerClass.class), objc.Sel("saveAppleGazetteerModelToURL:gazetteerParameters:error:"), url, parameters, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveAppleGazetteerModelToURL:gazetteerParameters:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteer) Parameters() IMLAppleGazetteerParameters {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameters"))
	return MLAppleGazetteerParametersFromID(objc.ID(rv))
}

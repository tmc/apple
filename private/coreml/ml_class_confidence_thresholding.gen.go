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

// The class instance for the [MLClassConfidenceThresholding] class.
var (
	_MLClassConfidenceThresholdingClass     MLClassConfidenceThresholdingClass
	_MLClassConfidenceThresholdingClassOnce sync.Once
)

func getMLClassConfidenceThresholdingClass() MLClassConfidenceThresholdingClass {
	_MLClassConfidenceThresholdingClassOnce.Do(func() {
		_MLClassConfidenceThresholdingClass = MLClassConfidenceThresholdingClass{class: objc.GetClass("MLClassConfidenceThresholding")}
	})
	return _MLClassConfidenceThresholdingClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLClassConfidenceThresholdingClass returns the class object for MLClassConfidenceThresholding.
func GetMLClassConfidenceThresholdingClass() MLClassConfidenceThresholdingClass {
	return getMLClassConfidenceThresholdingClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLClassConfidenceThresholdingClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLClassConfidenceThresholdingClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLClassConfidenceThresholdingClass) Alloc() MLClassConfidenceThresholding {
	rv := objc.SendIfResponds[MLClassConfidenceThresholding](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLClassConfidenceThresholding.InputFeatureConformer]
//   - [MLClassConfidenceThresholding.ParameterContainer]
//   - [MLClassConfidenceThresholding.SetParameterContainer]
//   - [MLClassConfidenceThresholding.InitWithDescriptionConfigurationPrecisionRecallCurvesError]
type MLClassConfidenceThresholding struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLClassConfidenceThresholdingFromID constructs a [MLClassConfidenceThresholding] from an objc.ID.
func MLClassConfidenceThresholdingFromID(id objc.ID) MLClassConfidenceThresholding {
	return MLClassConfidenceThresholding{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLClassConfidenceThresholding implements IMLClassConfidenceThresholding.
var _ IMLClassConfidenceThresholding = MLClassConfidenceThresholding{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLClassConfidenceThresholding] class.
//
// # Methods
//
//   - [IMLClassConfidenceThresholding.InputFeatureConformer]
//   - [IMLClassConfidenceThresholding.ParameterContainer]
//   - [IMLClassConfidenceThresholding.SetParameterContainer]
//   - [IMLClassConfidenceThresholding.InitWithDescriptionConfigurationPrecisionRecallCurvesError]
type IMLClassConfidenceThresholding interface {
	publicapi.IMLModel

	// Topic: Methods

	InputFeatureConformer() IMLFeatureProviderConformer
	ParameterContainer() IMLParameterContainer
	SetParameterContainer(value IMLParameterContainer)

	InitWithDescriptionConfigurationPrecisionRecallCurvesError(description objectivec.IObject, configuration objectivec.IObject, curves objectivec.IObject) (MLClassConfidenceThresholding, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLClassConfidenceThresholding) Init() MLClassConfidenceThresholding {
	rv := objc.SendIfResponds[MLClassConfidenceThresholding](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLClassConfidenceThresholding) Autorelease() MLClassConfidenceThresholding {
	rv := objc.SendIfResponds[MLClassConfidenceThresholding](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLClassConfidenceThresholding creates a new MLClassConfidenceThresholding instance.
func NewMLClassConfidenceThresholding() MLClassConfidenceThresholding {
	class := getMLClassConfidenceThresholdingClass()
	rv := objc.SendIfResponds[MLClassConfidenceThresholding](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassConfidenceThresholdingDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLClassConfidenceThresholding, error) {
	var errorPtr objc.ID
	instance := getMLClassConfidenceThresholdingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassConfidenceThresholding{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLClassConfidenceThresholding{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLClassConfidenceThresholding{}, objc.ErrInitFailed
	}
	return MLClassConfidenceThresholdingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassConfidenceThresholdingInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLClassConfidenceThresholding, error) {
	var errorPtr objc.ID
	instance := getMLClassConfidenceThresholdingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassConfidenceThresholding{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLClassConfidenceThresholding{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLClassConfidenceThresholding{}, objc.ErrInitFailed
	}
	return MLClassConfidenceThresholdingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassConfidenceThresholdingWithConfiguration(configuration objectivec.IObject) MLClassConfidenceThresholding {
	instance := getMLClassConfidenceThresholdingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassConfidenceThresholding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLClassConfidenceThresholdingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassConfidenceThresholdingWithDescription(description objectivec.IObject) MLClassConfidenceThresholding {
	instance := getMLClassConfidenceThresholdingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassConfidenceThresholding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLClassConfidenceThresholdingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassConfidenceThresholdingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLClassConfidenceThresholding {
	instance := getMLClassConfidenceThresholdingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassConfidenceThresholding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLClassConfidenceThresholdingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassConfidenceThresholdingWithDescriptionConfigurationPrecisionRecallCurvesError(description objectivec.IObject, configuration objectivec.IObject, curves objectivec.IObject) (MLClassConfidenceThresholding, error) {
	var errorPtr objc.ID
	instance := getMLClassConfidenceThresholdingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:precisionRecallCurves:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassConfidenceThresholding{}, &objc.UnrecognizedSelectorError{Selector: "initWithDescription:configuration:precisionRecallCurves:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:precisionRecallCurves:error:"), description, configuration, curves, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLClassConfidenceThresholding{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLClassConfidenceThresholding{}, objc.ErrInitFailed
	}
	return MLClassConfidenceThresholdingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassConfidenceThresholdingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLClassConfidenceThresholding {
	instance := getMLClassConfidenceThresholdingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassConfidenceThresholding{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLClassConfidenceThresholdingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassConfidenceThresholding) InitWithDescriptionConfigurationPrecisionRecallCurvesError(description objectivec.IObject, configuration objectivec.IObject, curves objectivec.IObject) (MLClassConfidenceThresholding, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithDescription:configuration:precisionRecallCurves:error:"), description, configuration, curves, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLClassConfidenceThresholding{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLClassConfidenceThresholdingFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLClassConfidenceThresholdingClass MLClassConfidenceThresholdingClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLClassConfidenceThresholdingClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassConfidenceThresholding) InputFeatureConformer() IMLFeatureProviderConformer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputFeatureConformer"))
	return MLFeatureProviderConformerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassConfidenceThresholding) ParameterContainer() IMLParameterContainer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterContainer"))
	return MLParameterContainerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassConfidenceThresholding) SetParameterContainer(value IMLParameterContainer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParameterContainer:"), value)
}

// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleSoundAnalysisPreprocessing] class.
var (
	_MLAppleSoundAnalysisPreprocessingClass     MLAppleSoundAnalysisPreprocessingClass
	_MLAppleSoundAnalysisPreprocessingClassOnce sync.Once
)

func getMLAppleSoundAnalysisPreprocessingClass() MLAppleSoundAnalysisPreprocessingClass {
	_MLAppleSoundAnalysisPreprocessingClassOnce.Do(func() {
		_MLAppleSoundAnalysisPreprocessingClass = MLAppleSoundAnalysisPreprocessingClass{class: objc.GetClass("MLAppleSoundAnalysisPreprocessing")}
	})
	return _MLAppleSoundAnalysisPreprocessingClass
}

// GetMLAppleSoundAnalysisPreprocessingClass returns the class object for MLAppleSoundAnalysisPreprocessing.
func GetMLAppleSoundAnalysisPreprocessingClass() MLAppleSoundAnalysisPreprocessingClass {
	return getMLAppleSoundAnalysisPreprocessingClass()
}

type MLAppleSoundAnalysisPreprocessingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLAppleSoundAnalysisPreprocessingClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLAppleSoundAnalysisPreprocessingClass) Alloc() MLAppleSoundAnalysisPreprocessing {
	rv := objc.SendIfResponds[MLAppleSoundAnalysisPreprocessing](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLAppleSoundAnalysisPreprocessing.PredictionFromFeaturesOptionsError]
//   - [MLAppleSoundAnalysisPreprocessing.InitWithDescriptionConfigurationError]
type MLAppleSoundAnalysisPreprocessing struct {
	MLModel
}

// MLAppleSoundAnalysisPreprocessingFromID constructs a [MLAppleSoundAnalysisPreprocessing] from an objc.ID.
func MLAppleSoundAnalysisPreprocessingFromID(id objc.ID) MLAppleSoundAnalysisPreprocessing {
	return MLAppleSoundAnalysisPreprocessing{MLModel: MLModelFromID(id)}
}

// Ensure MLAppleSoundAnalysisPreprocessing implements IMLAppleSoundAnalysisPreprocessing.
var _ IMLAppleSoundAnalysisPreprocessing = MLAppleSoundAnalysisPreprocessing{}

// An interface definition for the [MLAppleSoundAnalysisPreprocessing] class.
//
// # Methods
//
//   - [IMLAppleSoundAnalysisPreprocessing.PredictionFromFeaturesOptionsError]
//   - [IMLAppleSoundAnalysisPreprocessing.InitWithDescriptionConfigurationError]
type IMLAppleSoundAnalysisPreprocessing interface {
	IMLModel

	// Topic: Methods

	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithDescriptionConfigurationError(description objectivec.IObject, configuration objectivec.IObject) (MLAppleSoundAnalysisPreprocessing, error)
}

// Init initializes the instance.
func (m MLAppleSoundAnalysisPreprocessing) Init() MLAppleSoundAnalysisPreprocessing {
	rv := objc.SendIfResponds[MLAppleSoundAnalysisPreprocessing](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleSoundAnalysisPreprocessing) Autorelease() MLAppleSoundAnalysisPreprocessing {
	rv := objc.SendIfResponds[MLAppleSoundAnalysisPreprocessing](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLAppleSoundAnalysisPreprocessing creates a new MLAppleSoundAnalysisPreprocessing instance.
func NewMLAppleSoundAnalysisPreprocessing() MLAppleSoundAnalysisPreprocessing {
	class := getMLAppleSoundAnalysisPreprocessingClass()
	rv := objc.SendIfResponds[MLAppleSoundAnalysisPreprocessing](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLAppleSoundAnalysisPreprocessingDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleSoundAnalysisPreprocessing, error) {
	var errorPtr objc.ID
	instance := getMLAppleSoundAnalysisPreprocessingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleSoundAnalysisPreprocessing{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleSoundAnalysisPreprocessing{}, objc.ErrInitFailed
	}
	return MLAppleSoundAnalysisPreprocessingFromID(rv), nil
}

func NewMLAppleSoundAnalysisPreprocessingInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleSoundAnalysisPreprocessing, error) {
	var errorPtr objc.ID
	instance := getMLAppleSoundAnalysisPreprocessingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleSoundAnalysisPreprocessing{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleSoundAnalysisPreprocessing{}, objc.ErrInitFailed
	}
	return MLAppleSoundAnalysisPreprocessingFromID(rv), nil
}

func NewMLAppleSoundAnalysisPreprocessingWithConfiguration(configuration objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	instance := getMLAppleSoundAnalysisPreprocessingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLAppleSoundAnalysisPreprocessingFromID(rv)
}

func NewMLAppleSoundAnalysisPreprocessingWithDescription(description objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	instance := getMLAppleSoundAnalysisPreprocessingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLAppleSoundAnalysisPreprocessingFromID(rv)
}

func NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	instance := getMLAppleSoundAnalysisPreprocessingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLAppleSoundAnalysisPreprocessingFromID(rv)
}

func NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfigurationError(description objectivec.IObject, configuration objectivec.IObject) (MLAppleSoundAnalysisPreprocessing, error) {
	var errorPtr objc.ID
	instance := getMLAppleSoundAnalysisPreprocessingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:error:"), description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleSoundAnalysisPreprocessing{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleSoundAnalysisPreprocessing{}, objc.ErrInitFailed
	}
	return MLAppleSoundAnalysisPreprocessingFromID(rv), nil
}

func NewMLAppleSoundAnalysisPreprocessingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	instance := getMLAppleSoundAnalysisPreprocessingClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLAppleSoundAnalysisPreprocessingFromID(rv)
}

func (m MLAppleSoundAnalysisPreprocessing) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (m MLAppleSoundAnalysisPreprocessing) InitWithDescriptionConfigurationError(description objectivec.IObject, configuration objectivec.IObject) (MLAppleSoundAnalysisPreprocessing, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithDescription:configuration:error:"), description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleSoundAnalysisPreprocessing{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleSoundAnalysisPreprocessingFromID(rv), nil

}

func (_MLAppleSoundAnalysisPreprocessingClass MLAppleSoundAnalysisPreprocessingClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAppleSoundAnalysisPreprocessingClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

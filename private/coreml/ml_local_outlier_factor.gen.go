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

// The class instance for the [MLLocalOutlierFactor] class.
var (
	_MLLocalOutlierFactorClass     MLLocalOutlierFactorClass
	_MLLocalOutlierFactorClassOnce sync.Once
)

func getMLLocalOutlierFactorClass() MLLocalOutlierFactorClass {
	_MLLocalOutlierFactorClassOnce.Do(func() {
		_MLLocalOutlierFactorClass = MLLocalOutlierFactorClass{class: objc.GetClass("MLLocalOutlierFactor")}
	})
	return _MLLocalOutlierFactorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLLocalOutlierFactorClass returns the class object for MLLocalOutlierFactor.
func GetMLLocalOutlierFactorClass() MLLocalOutlierFactorClass {
	return getMLLocalOutlierFactorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLLocalOutlierFactorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLLocalOutlierFactorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLLocalOutlierFactorClass) Alloc() MLLocalOutlierFactor {
	rv := objc.SendIfResponds[MLLocalOutlierFactor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLLocalOutlierFactor.ComputeLOFForQueryPoint]
//   - [MLLocalOutlierFactor.InputMultiArrayError]
//   - [MLLocalOutlierFactor.KDistanceToIndex]
//   - [MLLocalOutlierFactor.LocalReachabilityDensityForIndex]
//   - [MLLocalOutlierFactor.LocalReachabilityDensityForQeuryPoint]
//   - [MLLocalOutlierFactor.LocalReachabilityDensityOfNeighbors]
//   - [MLLocalOutlierFactor.UpdateToValidDistance]
//   - [MLLocalOutlierFactor.InitWithKNearestNeighborsModelAtURLConfigurationError]
type MLLocalOutlierFactor struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLLocalOutlierFactorFromID constructs a [MLLocalOutlierFactor] from an objc.ID.
func MLLocalOutlierFactorFromID(id objc.ID) MLLocalOutlierFactor {
	return MLLocalOutlierFactor{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLLocalOutlierFactor implements IMLLocalOutlierFactor.
var _ IMLLocalOutlierFactor = MLLocalOutlierFactor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLLocalOutlierFactor] class.
//
// # Methods
//
//   - [IMLLocalOutlierFactor.ComputeLOFForQueryPoint]
//   - [IMLLocalOutlierFactor.InputMultiArrayError]
//   - [IMLLocalOutlierFactor.KDistanceToIndex]
//   - [IMLLocalOutlierFactor.LocalReachabilityDensityForIndex]
//   - [IMLLocalOutlierFactor.LocalReachabilityDensityForQeuryPoint]
//   - [IMLLocalOutlierFactor.LocalReachabilityDensityOfNeighbors]
//   - [IMLLocalOutlierFactor.UpdateToValidDistance]
//   - [IMLLocalOutlierFactor.InitWithKNearestNeighborsModelAtURLConfigurationError]
type IMLLocalOutlierFactor interface {
	publicapi.IMLModel

	// Topic: Methods

	ComputeLOFForQueryPoint(point objectivec.IObject) float64
	InputMultiArrayError(array objectivec.IObject) (objectivec.IObject, error)
	KDistanceToIndex(index uint64) float32
	LocalReachabilityDensityForIndex(index uint64) float64
	LocalReachabilityDensityForQeuryPoint(point unsafe.Pointer) float64
	LocalReachabilityDensityOfNeighbors(neighbors unsafe.Pointer) float64

	UpdateToValidDistance(distance unsafe.Pointer)
	InitWithKNearestNeighborsModelAtURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (MLLocalOutlierFactor, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLLocalOutlierFactor) Init() MLLocalOutlierFactor {
	rv := objc.SendIfResponds[MLLocalOutlierFactor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLLocalOutlierFactor) Autorelease() MLLocalOutlierFactor {
	rv := objc.SendIfResponds[MLLocalOutlierFactor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLLocalOutlierFactor creates a new MLLocalOutlierFactor instance.
func NewMLLocalOutlierFactor() MLLocalOutlierFactor {
	class := getMLLocalOutlierFactorClass()
	rv := objc.SendIfResponds[MLLocalOutlierFactor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLocalOutlierFactorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLLocalOutlierFactor, error) {
	var errorPtr objc.ID
	instance := getMLLocalOutlierFactorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLocalOutlierFactor{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLLocalOutlierFactor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLLocalOutlierFactor{}, objc.ErrInitFailed
	}
	return MLLocalOutlierFactorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLocalOutlierFactorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLLocalOutlierFactor, error) {
	var errorPtr objc.ID
	instance := getMLLocalOutlierFactorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLocalOutlierFactor{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLLocalOutlierFactor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLLocalOutlierFactor{}, objc.ErrInitFailed
	}
	return MLLocalOutlierFactorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLocalOutlierFactorWithConfiguration(configuration objectivec.IObject) MLLocalOutlierFactor {
	instance := getMLLocalOutlierFactorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLocalOutlierFactor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLLocalOutlierFactorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLocalOutlierFactorWithDescription(description objectivec.IObject) MLLocalOutlierFactor {
	instance := getMLLocalOutlierFactorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLocalOutlierFactor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLLocalOutlierFactorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLocalOutlierFactorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLLocalOutlierFactor {
	instance := getMLLocalOutlierFactorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLocalOutlierFactor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLLocalOutlierFactorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLocalOutlierFactorWithKNearestNeighborsModelAtURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (MLLocalOutlierFactor, error) {
	var errorPtr objc.ID
	instance := getMLLocalOutlierFactorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKNearestNeighborsModelAtURL:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLocalOutlierFactor{}, &objc.UnrecognizedSelectorError{Selector: "initWithKNearestNeighborsModelAtURL:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKNearestNeighborsModelAtURL:configuration:error:"), url, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLLocalOutlierFactor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLLocalOutlierFactor{}, objc.ErrInitFailed
	}
	return MLLocalOutlierFactorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLocalOutlierFactorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLLocalOutlierFactor {
	instance := getMLLocalOutlierFactorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLocalOutlierFactor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLLocalOutlierFactorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) ComputeLOFForQueryPoint(point objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("computeLOFForQueryPoint:"), point)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) InputMultiArrayError(array objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputMultiArray:error:"), array, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) KDistanceToIndex(index uint64) float32 {
	rv := objc.SendIfResponds[float32](m.ID, objc.Sel("kDistanceToIndex:"), index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) LocalReachabilityDensityForIndex(index uint64) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("localReachabilityDensityForIndex:"), index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) LocalReachabilityDensityForQeuryPoint(point unsafe.Pointer) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("localReachabilityDensityForQeuryPoint:"), point)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) LocalReachabilityDensityOfNeighbors(neighbors unsafe.Pointer) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("localReachabilityDensityOfNeighbors:"), neighbors)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) UpdateToValidDistance(distance unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateToValidDistance:"), distance)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLocalOutlierFactor) InitWithKNearestNeighborsModelAtURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (MLLocalOutlierFactor, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithKNearestNeighborsModelAtURL:configuration:error:"), url, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLLocalOutlierFactor{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLLocalOutlierFactorFromID(rv), nil

}

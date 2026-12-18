// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleImageFeatureExtractorScenePrintParameters] class.
var (
	_MLAppleImageFeatureExtractorScenePrintParametersClass     MLAppleImageFeatureExtractorScenePrintParametersClass
	_MLAppleImageFeatureExtractorScenePrintParametersClassOnce sync.Once
)

func getMLAppleImageFeatureExtractorScenePrintParametersClass() MLAppleImageFeatureExtractorScenePrintParametersClass {
	_MLAppleImageFeatureExtractorScenePrintParametersClassOnce.Do(func() {
		_MLAppleImageFeatureExtractorScenePrintParametersClass = MLAppleImageFeatureExtractorScenePrintParametersClass{class: objc.GetClass("MLAppleImageFeatureExtractorScenePrintParameters")}
	})
	return _MLAppleImageFeatureExtractorScenePrintParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleImageFeatureExtractorScenePrintParametersClass returns the class object for MLAppleImageFeatureExtractorScenePrintParameters.
func GetMLAppleImageFeatureExtractorScenePrintParametersClass() MLAppleImageFeatureExtractorScenePrintParametersClass {
	return getMLAppleImageFeatureExtractorScenePrintParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleImageFeatureExtractorScenePrintParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleImageFeatureExtractorScenePrintParametersClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleImageFeatureExtractorScenePrintParametersClass) Alloc() MLAppleImageFeatureExtractorScenePrintParameters {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorScenePrintParameters](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleImageFeatureExtractorScenePrintParameters.RequestClassName]
//   - [MLAppleImageFeatureExtractorScenePrintParameters.ScenePrintVersion]
//   - [MLAppleImageFeatureExtractorScenePrintParameters.InitScenePrintParametersRequestClassError]
type MLAppleImageFeatureExtractorScenePrintParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleImageFeatureExtractorScenePrintParametersFromID constructs a [MLAppleImageFeatureExtractorScenePrintParameters] from an objc.ID.
func MLAppleImageFeatureExtractorScenePrintParametersFromID(id objc.ID) MLAppleImageFeatureExtractorScenePrintParameters {
	return MLAppleImageFeatureExtractorScenePrintParameters{objectivec.Object{ID: id}}
}

// Ensure MLAppleImageFeatureExtractorScenePrintParameters implements IMLAppleImageFeatureExtractorScenePrintParameters.
var _ IMLAppleImageFeatureExtractorScenePrintParameters = MLAppleImageFeatureExtractorScenePrintParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleImageFeatureExtractorScenePrintParameters] class.
//
// # Methods
//
//   - [IMLAppleImageFeatureExtractorScenePrintParameters.RequestClassName]
//   - [IMLAppleImageFeatureExtractorScenePrintParameters.ScenePrintVersion]
//   - [IMLAppleImageFeatureExtractorScenePrintParameters.InitScenePrintParametersRequestClassError]
type IMLAppleImageFeatureExtractorScenePrintParameters interface {
	objectivec.IObject

	// Topic: Methods

	RequestClassName() string
	ScenePrintVersion() uint64
	InitScenePrintParametersRequestClassError(parameters uint64, class objectivec.IObject) (MLAppleImageFeatureExtractorScenePrintParameters, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleImageFeatureExtractorScenePrintParameters) Init() MLAppleImageFeatureExtractorScenePrintParameters {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorScenePrintParameters](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleImageFeatureExtractorScenePrintParameters) Autorelease() MLAppleImageFeatureExtractorScenePrintParameters {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorScenePrintParameters](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleImageFeatureExtractorScenePrintParameters creates a new MLAppleImageFeatureExtractorScenePrintParameters instance.
func NewMLAppleImageFeatureExtractorScenePrintParameters() MLAppleImageFeatureExtractorScenePrintParameters {
	class := getMLAppleImageFeatureExtractorScenePrintParametersClass()
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorScenePrintParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorScenePrintParametersScenePrintParametersRequestClassError(parameters uint64, class objectivec.IObject) (MLAppleImageFeatureExtractorScenePrintParameters, error) {
	var errorPtr objc.ID
	instance := getMLAppleImageFeatureExtractorScenePrintParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initScenePrintParameters:requestClass:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractorScenePrintParameters{}, &objc.UnrecognizedSelectorError{Selector: "initScenePrintParameters:requestClass:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initScenePrintParameters:requestClass:error:"), parameters, class, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractorScenePrintParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleImageFeatureExtractorScenePrintParameters{}, objc.ErrInitFailed
	}
	return MLAppleImageFeatureExtractorScenePrintParametersFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractorScenePrintParameters) InitScenePrintParametersRequestClassError(parameters uint64, class objectivec.IObject) (MLAppleImageFeatureExtractorScenePrintParameters, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initScenePrintParameters:requestClass:error:"), parameters, class, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractorScenePrintParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleImageFeatureExtractorScenePrintParametersFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractorScenePrintParameters) RequestClassName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("requestClassName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractorScenePrintParameters) ScenePrintVersion() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("scenePrintVersion"))
	return rv
}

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

// The class instance for the [MLSNVGGishFrontendProcessing] class.
var (
	_MLSNVGGishFrontendProcessingClass     MLSNVGGishFrontendProcessingClass
	_MLSNVGGishFrontendProcessingClassOnce sync.Once
)

func getMLSNVGGishFrontendProcessingClass() MLSNVGGishFrontendProcessingClass {
	_MLSNVGGishFrontendProcessingClassOnce.Do(func() {
		_MLSNVGGishFrontendProcessingClass = MLSNVGGishFrontendProcessingClass{class: objc.GetClass("_MLSNVGGishFrontendProcessing")}
	})
	return _MLSNVGGishFrontendProcessingClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSNVGGishFrontendProcessingClass returns the class object for _MLSNVGGishFrontendProcessing.
func GetMLSNVGGishFrontendProcessingClass() MLSNVGGishFrontendProcessingClass {
	return getMLSNVGGishFrontendProcessingClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSNVGGishFrontendProcessingClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSNVGGishFrontendProcessingClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSNVGGishFrontendProcessingClass) Alloc() MLSNVGGishFrontendProcessing {
	rv := objc.SendIfResponds[MLSNVGGishFrontendProcessing](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSNVGGishFrontendProcessing.ModelDescription]
//   - [MLSNVGGishFrontendProcessing.PredictionFromFeaturesOptionsError]
//   - [MLSNVGGishFrontendProcessing.InitWithModelDescriptionParameterDictionaryError]
type MLSNVGGishFrontendProcessing struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSNVGGishFrontendProcessingFromID constructs a [MLSNVGGishFrontendProcessing] from an objc.ID.
func MLSNVGGishFrontendProcessingFromID(id objc.ID) MLSNVGGishFrontendProcessing {
	return MLSNVGGishFrontendProcessing{objectivec.Object{ID: id}}
}

// Ensure MLSNVGGishFrontendProcessing implements IMLSNVGGishFrontendProcessing.
var _ IMLSNVGGishFrontendProcessing = MLSNVGGishFrontendProcessing{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSNVGGishFrontendProcessing] class.
//
// # Methods
//
//   - [IMLSNVGGishFrontendProcessing.ModelDescription]
//   - [IMLSNVGGishFrontendProcessing.PredictionFromFeaturesOptionsError]
//   - [IMLSNVGGishFrontendProcessing.InitWithModelDescriptionParameterDictionaryError]
type IMLSNVGGishFrontendProcessing interface {
	objectivec.IObject

	// Topic: Methods

	ModelDescription() publicapi.IMLModelDescription
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNVGGishFrontendProcessing, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSNVGGishFrontendProcessing) Init() MLSNVGGishFrontendProcessing {
	rv := objc.SendIfResponds[MLSNVGGishFrontendProcessing](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSNVGGishFrontendProcessing) Autorelease() MLSNVGGishFrontendProcessing {
	rv := objc.SendIfResponds[MLSNVGGishFrontendProcessing](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSNVGGishFrontendProcessing creates a new MLSNVGGishFrontendProcessing instance.
func NewMLSNVGGishFrontendProcessing() MLSNVGGishFrontendProcessing {
	class := getMLSNVGGishFrontendProcessingClass()
	rv := objc.SendIfResponds[MLSNVGGishFrontendProcessing](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSNVGGishFrontendProcessingWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNVGGishFrontendProcessing, error) {
	var errorPtr objc.ID
	instance := getMLSNVGGishFrontendProcessingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSNVGGishFrontendProcessing{}, &objc.UnrecognizedSelectorError{Selector: "initWithModelDescription:parameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLSNVGGishFrontendProcessing{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLSNVGGishFrontendProcessing{}, objc.ErrInitFailed
	}
	return MLSNVGGishFrontendProcessingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNVGGishFrontendProcessing) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNVGGishFrontendProcessing) InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNVGGishFrontendProcessing, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLSNVGGishFrontendProcessing), foundation.NSErrorFrom(errorPtr)
	}
	return MLSNVGGishFrontendProcessingFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNVGGishFrontendProcessing) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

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

// The class instance for the [MLSNVGGishFeatureEmbedding] class.
var (
	_MLSNVGGishFeatureEmbeddingClass     MLSNVGGishFeatureEmbeddingClass
	_MLSNVGGishFeatureEmbeddingClassOnce sync.Once
)

func getMLSNVGGishFeatureEmbeddingClass() MLSNVGGishFeatureEmbeddingClass {
	_MLSNVGGishFeatureEmbeddingClassOnce.Do(func() {
		_MLSNVGGishFeatureEmbeddingClass = MLSNVGGishFeatureEmbeddingClass{class: objc.GetClass("_MLSNVGGishFeatureEmbedding")}
	})
	return _MLSNVGGishFeatureEmbeddingClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSNVGGishFeatureEmbeddingClass returns the class object for _MLSNVGGishFeatureEmbedding.
func GetMLSNVGGishFeatureEmbeddingClass() MLSNVGGishFeatureEmbeddingClass {
	return getMLSNVGGishFeatureEmbeddingClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSNVGGishFeatureEmbeddingClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSNVGGishFeatureEmbeddingClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSNVGGishFeatureEmbeddingClass) Alloc() MLSNVGGishFeatureEmbedding {
	rv := objc.SendIfResponds[MLSNVGGishFeatureEmbedding](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSNVGGishFeatureEmbedding.ModelDescription]
//   - [MLSNVGGishFeatureEmbedding.PredictionFromFeaturesOptionsError]
//   - [MLSNVGGishFeatureEmbedding.InitWithModelDescriptionParameterDictionaryError]
type MLSNVGGishFeatureEmbedding struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSNVGGishFeatureEmbeddingFromID constructs a [MLSNVGGishFeatureEmbedding] from an objc.ID.
func MLSNVGGishFeatureEmbeddingFromID(id objc.ID) MLSNVGGishFeatureEmbedding {
	return MLSNVGGishFeatureEmbedding{objectivec.Object{ID: id}}
}

// Ensure MLSNVGGishFeatureEmbedding implements IMLSNVGGishFeatureEmbedding.
var _ IMLSNVGGishFeatureEmbedding = MLSNVGGishFeatureEmbedding{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSNVGGishFeatureEmbedding] class.
//
// # Methods
//
//   - [IMLSNVGGishFeatureEmbedding.ModelDescription]
//   - [IMLSNVGGishFeatureEmbedding.PredictionFromFeaturesOptionsError]
//   - [IMLSNVGGishFeatureEmbedding.InitWithModelDescriptionParameterDictionaryError]
type IMLSNVGGishFeatureEmbedding interface {
	objectivec.IObject

	// Topic: Methods

	ModelDescription() publicapi.IMLModelDescription
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNVGGishFeatureEmbedding, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSNVGGishFeatureEmbedding) Init() MLSNVGGishFeatureEmbedding {
	rv := objc.SendIfResponds[MLSNVGGishFeatureEmbedding](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSNVGGishFeatureEmbedding) Autorelease() MLSNVGGishFeatureEmbedding {
	rv := objc.SendIfResponds[MLSNVGGishFeatureEmbedding](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSNVGGishFeatureEmbedding creates a new MLSNVGGishFeatureEmbedding instance.
func NewMLSNVGGishFeatureEmbedding() MLSNVGGishFeatureEmbedding {
	class := getMLSNVGGishFeatureEmbeddingClass()
	rv := objc.SendIfResponds[MLSNVGGishFeatureEmbedding](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSNVGGishFeatureEmbeddingWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNVGGishFeatureEmbedding, error) {
	var errorPtr objc.ID
	instance := getMLSNVGGishFeatureEmbeddingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSNVGGishFeatureEmbedding{}, &objc.UnrecognizedSelectorError{Selector: "initWithModelDescription:parameterDictionary:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLSNVGGishFeatureEmbedding{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLSNVGGishFeatureEmbedding{}, objc.ErrInitFailed
	}
	return MLSNVGGishFeatureEmbeddingFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNVGGishFeatureEmbedding) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNVGGishFeatureEmbedding) InitWithModelDescriptionParameterDictionaryError(description objectivec.IObject, dictionary objectivec.IObject) (MLSNVGGishFeatureEmbedding, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescription:parameterDictionary:error:"), description, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLSNVGGishFeatureEmbedding), foundation.NSErrorFrom(errorPtr)
	}
	return MLSNVGGishFeatureEmbeddingFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSNVGGishFeatureEmbedding) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

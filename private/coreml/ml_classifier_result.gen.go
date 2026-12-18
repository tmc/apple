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

// The class instance for the [MLClassifierResult] class.
var (
	_MLClassifierResultClass     MLClassifierResultClass
	_MLClassifierResultClassOnce sync.Once
)

func getMLClassifierResultClass() MLClassifierResultClass {
	_MLClassifierResultClassOnce.Do(func() {
		_MLClassifierResultClass = MLClassifierResultClass{class: objc.GetClass("MLClassifierResult")}
	})
	return _MLClassifierResultClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLClassifierResultClass returns the class object for MLClassifierResult.
func GetMLClassifierResultClass() MLClassifierResultClass {
	return getMLClassifierResultClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLClassifierResultClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLClassifierResultClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLClassifierResultClass) Alloc() MLClassifierResult {
	rv := objc.SendIfResponds[MLClassifierResult](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLClassifierResult.AdditionalFeatures]
//   - [MLClassifierResult.AsFeatureDictionaryWithPredictedClassDescriptionClassProbabilityDescription]
//   - [MLClassifierResult.ClassProbability]
//   - [MLClassifierResult.PredictedClass]
//   - [MLClassifierResult.PredictedClassFeatureType]
//   - [MLClassifierResult.InitWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability]
//   - [MLClassifierResult.InitWithIntClassProbabilityClassFeatureTypeAdditionalFeatures]
//   - [MLClassifierResult.InitWithStringClassProbabilityClassFeatureTypeAdditionalFeatures]
type MLClassifierResult struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLClassifierResultFromID constructs a [MLClassifierResult] from an objc.ID.
func MLClassifierResultFromID(id objc.ID) MLClassifierResult {
	return MLClassifierResult{objectivec.Object{ID: id}}
}

// Ensure MLClassifierResult implements IMLClassifierResult.
var _ IMLClassifierResult = MLClassifierResult{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLClassifierResult] class.
//
// # Methods
//
//   - [IMLClassifierResult.AdditionalFeatures]
//   - [IMLClassifierResult.AsFeatureDictionaryWithPredictedClassDescriptionClassProbabilityDescription]
//   - [IMLClassifierResult.ClassProbability]
//   - [IMLClassifierResult.PredictedClass]
//   - [IMLClassifierResult.PredictedClassFeatureType]
//   - [IMLClassifierResult.InitWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability]
//   - [IMLClassifierResult.InitWithIntClassProbabilityClassFeatureTypeAdditionalFeatures]
//   - [IMLClassifierResult.InitWithStringClassProbabilityClassFeatureTypeAdditionalFeatures]
type IMLClassifierResult interface {
	objectivec.IObject

	// Topic: Methods

	AdditionalFeatures() unsafe.Pointer
	AsFeatureDictionaryWithPredictedClassDescriptionClassProbabilityDescription(description objectivec.IObject, description2 objectivec.IObject) objectivec.IObject
	ClassProbability() foundation.INSDictionary
	PredictedClass() publicapi.IMLFeatureValue
	PredictedClassFeatureType() int64
	InitWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability(probability objectivec.IObject, features objectivec.IObject, probability2 objectivec.IObject) MLClassifierResult
	InitWithIntClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult
	InitWithStringClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLClassifierResult) Init() MLClassifierResult {
	rv := objc.SendIfResponds[MLClassifierResult](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLClassifierResult) Autorelease() MLClassifierResult {
	rv := objc.SendIfResponds[MLClassifierResult](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLClassifierResult creates a new MLClassifierResult instance.
func NewMLClassifierResult() MLClassifierResult {
	class := getMLClassifierResultClass()
	rv := objc.SendIfResponds[MLClassifierResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassifierResultWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability(probability objectivec.IObject, features objectivec.IObject, probability2 objectivec.IObject) MLClassifierResult {
	instance := getMLClassifierResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClassProbability:additionalFeatures:classLabelOfMaxProbability:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassifierResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassProbability:additionalFeatures:classLabelOfMaxProbability:"), probability, features, probability2)
	return MLClassifierResultFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassifierResultWithIntClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult {
	instance := getMLClassifierResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIntClassProbability:classFeatureType:additionalFeatures:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassifierResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIntClassProbability:classFeatureType:additionalFeatures:"), probability, type_, features)
	return MLClassifierResultFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLClassifierResultWithStringClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult {
	instance := getMLClassifierResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStringClassProbability:classFeatureType:additionalFeatures:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLClassifierResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStringClassProbability:classFeatureType:additionalFeatures:"), probability, type_, features)
	return MLClassifierResultFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) AsFeatureDictionaryWithPredictedClassDescriptionClassProbabilityDescription(description objectivec.IObject, description2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("asFeatureDictionaryWithPredictedClassDescription:classProbabilityDescription:"), description, description2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) InitWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability(probability objectivec.IObject, features objectivec.IObject, probability2 objectivec.IObject) MLClassifierResult {
	rv := objc.SendIfResponds[MLClassifierResult](m.ID, objc.Sel("initWithClassProbability:additionalFeatures:classLabelOfMaxProbability:"), probability, features, probability2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) InitWithIntClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult {
	rv := objc.SendIfResponds[MLClassifierResult](m.ID, objc.Sel("initWithIntClassProbability:classFeatureType:additionalFeatures:"), probability, type_, features)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) InitWithStringClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult {
	rv := objc.SendIfResponds[MLClassifierResult](m.ID, objc.Sel("initWithStringClassProbability:classFeatureType:additionalFeatures:"), probability, type_, features)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLClassifierResultClass MLClassifierResultClass) ResultWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability(probability objectivec.IObject, features objectivec.IObject, probability2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLClassifierResultClass.class), objc.Sel("resultWithClassProbability:additionalFeatures:classLabelOfMaxProbability:"), probability, features, probability2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLClassifierResultClass MLClassifierResultClass) ResultWithIntClassProbability(probability objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLClassifierResultClass.class), objc.Sel("resultWithIntClassProbability:"), probability)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLClassifierResultClass MLClassifierResultClass) ResultWithIntClassProbabilityAdditionalFeatures(probability objectivec.IObject, features objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLClassifierResultClass.class), objc.Sel("resultWithIntClassProbability:additionalFeatures:"), probability, features)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLClassifierResultClass MLClassifierResultClass) ResultWithStringClassProbability(probability objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLClassifierResultClass.class), objc.Sel("resultWithStringClassProbability:"), probability)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLClassifierResultClass MLClassifierResultClass) ResultWithStringClassProbabilityAdditionalFeatures(probability objectivec.IObject, features objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLClassifierResultClass.class), objc.Sel("resultWithStringClassProbability:additionalFeatures:"), probability, features)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) AdditionalFeatures() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("additionalFeatures"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) ClassProbability() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classProbability"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) PredictedClass() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictedClass"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLClassifierResult) PredictedClassFeatureType() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("predictedClassFeatureType"))
	return rv
}

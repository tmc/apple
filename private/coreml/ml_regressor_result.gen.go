// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLRegressorResult] class.
var (
	_MLRegressorResultClass     MLRegressorResultClass
	_MLRegressorResultClassOnce sync.Once
)

func getMLRegressorResultClass() MLRegressorResultClass {
	_MLRegressorResultClassOnce.Do(func() {
		_MLRegressorResultClass = MLRegressorResultClass{class: objc.GetClass("MLRegressorResult")}
	})
	return _MLRegressorResultClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLRegressorResultClass returns the class object for MLRegressorResult.
func GetMLRegressorResultClass() MLRegressorResultClass {
	return getMLRegressorResultClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLRegressorResultClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLRegressorResultClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLRegressorResultClass) Alloc() MLRegressorResult {
	rv := objc.SendIfResponds[MLRegressorResult](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLRegressorResult.AdditionalFeatures]
//   - [MLRegressorResult.AsFeatureDictionaryWithPredictedValueDescription]
//   - [MLRegressorResult.PredictedValue]
//   - [MLRegressorResult.InitWithValueAdditionalFeatures]
type MLRegressorResult struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLRegressorResultFromID constructs a [MLRegressorResult] from an objc.ID.
func MLRegressorResultFromID(id objc.ID) MLRegressorResult {
	return MLRegressorResult{objectivec.Object{ID: id}}
}

// Ensure MLRegressorResult implements IMLRegressorResult.
var _ IMLRegressorResult = MLRegressorResult{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLRegressorResult] class.
//
// # Methods
//
//   - [IMLRegressorResult.AdditionalFeatures]
//   - [IMLRegressorResult.AsFeatureDictionaryWithPredictedValueDescription]
//   - [IMLRegressorResult.PredictedValue]
//   - [IMLRegressorResult.InitWithValueAdditionalFeatures]
type IMLRegressorResult interface {
	objectivec.IObject

	// Topic: Methods

	AdditionalFeatures() unsafe.Pointer
	AsFeatureDictionaryWithPredictedValueDescription(description objectivec.IObject) objectivec.IObject
	PredictedValue() publicapi.IMLMultiArray
	InitWithValueAdditionalFeatures(value objectivec.IObject, features objectivec.IObject) MLRegressorResult
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLRegressorResult) Init() MLRegressorResult {
	rv := objc.SendIfResponds[MLRegressorResult](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLRegressorResult) Autorelease() MLRegressorResult {
	rv := objc.SendIfResponds[MLRegressorResult](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLRegressorResult creates a new MLRegressorResult instance.
func NewMLRegressorResult() MLRegressorResult {
	class := getMLRegressorResultClass()
	rv := objc.SendIfResponds[MLRegressorResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLRegressorResultWithValueAdditionalFeatures(value objectivec.IObject, features objectivec.IObject) MLRegressorResult {
	instance := getMLRegressorResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithValue:additionalFeatures:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLRegressorResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValue:additionalFeatures:"), value, features)
	return MLRegressorResultFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRegressorResult) AsFeatureDictionaryWithPredictedValueDescription(description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("asFeatureDictionaryWithPredictedValueDescription:"), description)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRegressorResult) InitWithValueAdditionalFeatures(value objectivec.IObject, features objectivec.IObject) MLRegressorResult {
	rv := objc.SendIfResponds[MLRegressorResult](m.ID, objc.Sel("initWithValue:additionalFeatures:"), value, features)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLRegressorResultClass MLRegressorResultClass) ResultWithValue(value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLRegressorResultClass.class), objc.Sel("resultWithValue:"), value)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLRegressorResultClass MLRegressorResultClass) ResultWithValueAdditionalFeatures(value objectivec.IObject, features objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLRegressorResultClass.class), objc.Sel("resultWithValue:additionalFeatures:"), value, features)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRegressorResult) AdditionalFeatures() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("additionalFeatures"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRegressorResult) PredictedValue() publicapi.IMLMultiArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictedValue"))
	return publicapi.MLMultiArrayFromID(objc.ID(rv))
}

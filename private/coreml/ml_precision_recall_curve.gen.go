// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPrecisionRecallCurve] class.
var (
	_MLPrecisionRecallCurveClass     MLPrecisionRecallCurveClass
	_MLPrecisionRecallCurveClassOnce sync.Once
)

func getMLPrecisionRecallCurveClass() MLPrecisionRecallCurveClass {
	_MLPrecisionRecallCurveClassOnce.Do(func() {
		_MLPrecisionRecallCurveClass = MLPrecisionRecallCurveClass{class: objc.GetClass("MLPrecisionRecallCurve")}
	})
	return _MLPrecisionRecallCurveClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPrecisionRecallCurveClass returns the class object for MLPrecisionRecallCurve.
func GetMLPrecisionRecallCurveClass() MLPrecisionRecallCurveClass {
	return getMLPrecisionRecallCurveClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPrecisionRecallCurveClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPrecisionRecallCurveClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPrecisionRecallCurveClass) Alloc() MLPrecisionRecallCurve {
	rv := objc.SendIfResponds[MLPrecisionRecallCurve](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPrecisionRecallCurve.EncodeWithCoder]
//   - [MLPrecisionRecallCurve.PrecisionConfidenceThresholds]
//   - [MLPrecisionRecallCurve.PrecisionValues]
//   - [MLPrecisionRecallCurve.RecallConfidenceThresholds]
//   - [MLPrecisionRecallCurve.RecallValues]
//   - [MLPrecisionRecallCurve.InitWithCoder]
//   - [MLPrecisionRecallCurve.InitWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds]
type MLPrecisionRecallCurve struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPrecisionRecallCurveFromID constructs a [MLPrecisionRecallCurve] from an objc.ID.
func MLPrecisionRecallCurveFromID(id objc.ID) MLPrecisionRecallCurve {
	return MLPrecisionRecallCurve{objectivec.Object{ID: id}}
}

// Ensure MLPrecisionRecallCurve implements IMLPrecisionRecallCurve.
var _ IMLPrecisionRecallCurve = MLPrecisionRecallCurve{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPrecisionRecallCurve] class.
//
// # Methods
//
//   - [IMLPrecisionRecallCurve.EncodeWithCoder]
//   - [IMLPrecisionRecallCurve.PrecisionConfidenceThresholds]
//   - [IMLPrecisionRecallCurve.PrecisionValues]
//   - [IMLPrecisionRecallCurve.RecallConfidenceThresholds]
//   - [IMLPrecisionRecallCurve.RecallValues]
//   - [IMLPrecisionRecallCurve.InitWithCoder]
//   - [IMLPrecisionRecallCurve.InitWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds]
type IMLPrecisionRecallCurve interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	PrecisionConfidenceThresholds() foundation.INSArray
	PrecisionValues() foundation.INSArray
	RecallConfidenceThresholds() foundation.INSArray
	RecallValues() foundation.INSArray
	InitWithCoder(coder foundation.INSCoder) MLPrecisionRecallCurve
	InitWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds(values objectivec.IObject, thresholds objectivec.IObject, values2 objectivec.IObject, thresholds2 objectivec.IObject) MLPrecisionRecallCurve
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPrecisionRecallCurve) Init() MLPrecisionRecallCurve {
	rv := objc.SendIfResponds[MLPrecisionRecallCurve](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPrecisionRecallCurve) Autorelease() MLPrecisionRecallCurve {
	rv := objc.SendIfResponds[MLPrecisionRecallCurve](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPrecisionRecallCurve creates a new MLPrecisionRecallCurve instance.
func NewMLPrecisionRecallCurve() MLPrecisionRecallCurve {
	class := getMLPrecisionRecallCurveClass()
	rv := objc.SendIfResponds[MLPrecisionRecallCurve](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLPrecisionRecallCurveWithCoder(coder objectivec.IObject) MLPrecisionRecallCurve {
	instance := getMLPrecisionRecallCurveClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLPrecisionRecallCurve{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLPrecisionRecallCurveFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLPrecisionRecallCurveWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds(values objectivec.IObject, thresholds objectivec.IObject, values2 objectivec.IObject, thresholds2 objectivec.IObject) MLPrecisionRecallCurve {
	instance := getMLPrecisionRecallCurveClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPrecisionValues:precisionConfidenceThresholds:recallValues:recallConfidenceThresholds:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLPrecisionRecallCurve{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPrecisionValues:precisionConfidenceThresholds:recallValues:recallConfidenceThresholds:"), values, thresholds, values2, thresholds2)
	return MLPrecisionRecallCurveFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPrecisionRecallCurve) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPrecisionRecallCurve) InitWithCoder(coder foundation.INSCoder) MLPrecisionRecallCurve {
	rv := objc.SendIfResponds[MLPrecisionRecallCurve](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPrecisionRecallCurve) InitWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds(values objectivec.IObject, thresholds objectivec.IObject, values2 objectivec.IObject, thresholds2 objectivec.IObject) MLPrecisionRecallCurve {
	rv := objc.SendIfResponds[MLPrecisionRecallCurve](m.ID, objc.Sel("initWithPrecisionValues:precisionConfidenceThresholds:recallValues:recallConfidenceThresholds:"), values, thresholds, values2, thresholds2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPrecisionRecallCurveClass MLPrecisionRecallCurveClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLPrecisionRecallCurveClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPrecisionRecallCurve) PrecisionConfidenceThresholds() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("precisionConfidenceThresholds"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPrecisionRecallCurve) PrecisionValues() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("precisionValues"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPrecisionRecallCurve) RecallConfidenceThresholds() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("recallConfidenceThresholds"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPrecisionRecallCurve) RecallValues() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("recallValues"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

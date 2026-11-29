// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOptimizationHints] class.
var (
	_MLOptimizationHintsClass     MLOptimizationHintsClass
	_MLOptimizationHintsClassOnce sync.Once
)

func getMLOptimizationHintsClass() MLOptimizationHintsClass {
	_MLOptimizationHintsClassOnce.Do(func() {
		_MLOptimizationHintsClass = MLOptimizationHintsClass{class: objc.GetClass("MLOptimizationHints")}
	})
	return _MLOptimizationHintsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLOptimizationHintsClass returns the class object for MLOptimizationHints.
func GetMLOptimizationHintsClass() MLOptimizationHintsClass {
	return getMLOptimizationHintsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLOptimizationHintsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLOptimizationHintsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLOptimizationHints extends [publicapi.MLOptimizationHints] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLOptimizationHints{MLOptimizationHints: x}
//
// # Methods
//
//   - [MLOptimizationHints.ReshapeFrequencyToString]
//   - [MLOptimizationHints.SpecializationStrategyToString]
//   - [MLOptimizationHints.InitWithCoder]
//   - [MLOptimizationHints.HotHandDuration]
//   - [MLOptimizationHints.SetHotHandDuration]
type MLOptimizationHints struct {
	publicapi.MLOptimizationHints
}

var _ publicapi.IMLOptimizationHints = MLOptimizationHints{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOptimizationHints) ReshapeFrequencyToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("reshapeFrequencyToString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOptimizationHints) SpecializationStrategyToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("specializationStrategyToString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOptimizationHints) InitWithCoder(coder foundation.INSCoder) publicapi.MLOptimizationHints {
	rv := objc.SendIfResponds[publicapi.MLOptimizationHints](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLOptimizationHintsClass MLOptimizationHintsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLOptimizationHintsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOptimizationHints) HotHandDuration() float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("hotHandDuration"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOptimizationHints) SetHotHandDuration(value float64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setHotHandDuration:"), value)
}

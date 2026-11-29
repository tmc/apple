// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNumericConstraint] class.
var (
	_MLNumericConstraintClass     MLNumericConstraintClass
	_MLNumericConstraintClassOnce sync.Once
)

func getMLNumericConstraintClass() MLNumericConstraintClass {
	_MLNumericConstraintClassOnce.Do(func() {
		_MLNumericConstraintClass = MLNumericConstraintClass{class: objc.GetClass("MLNumericConstraint")}
	})
	return _MLNumericConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNumericConstraintClass returns the class object for MLNumericConstraint.
func GetMLNumericConstraintClass() MLNumericConstraintClass {
	return getMLNumericConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNumericConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNumericConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNumericConstraint extends [publicapi.MLNumericConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLNumericConstraint{MLNumericConstraint: x}
//
// # Methods
//
//   - [MLNumericConstraint.SetEnumeratedNumbers]
//   - [MLNumericConstraint.SetMaxNumber]
//   - [MLNumericConstraint.SetMinNumber]
type MLNumericConstraint struct {
	publicapi.MLNumericConstraint
}

var _ publicapi.IMLNumericConstraint = MLNumericConstraint{}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNumericConstraintClass MLNumericConstraintClass) NumericConstraintWithEnumeratedNumbers(numbers objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNumericConstraintClass.class), objc.Sel("numericConstraintWithEnumeratedNumbers:"), numbers)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNumericConstraintClass MLNumericConstraintClass) NumericConstraintWithMinNumberMaxNumber(number objectivec.IObject, number2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNumericConstraintClass.class), objc.Sel("numericConstraintWithMinNumber:maxNumber:"), number, number2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNumericConstraintClass MLNumericConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLNumericConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNumericConstraint) SetEnumeratedNumbers(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEnumeratedNumbers:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNumericConstraint) SetMaxNumber(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMaxNumber:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNumericConstraint) SetMinNumber(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMinNumber:"), value)
}

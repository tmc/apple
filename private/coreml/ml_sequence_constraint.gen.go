// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSequenceConstraint] class.
var (
	_MLSequenceConstraintClass     MLSequenceConstraintClass
	_MLSequenceConstraintClassOnce sync.Once
)

func getMLSequenceConstraintClass() MLSequenceConstraintClass {
	_MLSequenceConstraintClassOnce.Do(func() {
		_MLSequenceConstraintClass = MLSequenceConstraintClass{class: objc.GetClass("MLSequenceConstraint")}
	})
	return _MLSequenceConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSequenceConstraintClass returns the class object for MLSequenceConstraint.
func GetMLSequenceConstraintClass() MLSequenceConstraintClass {
	return getMLSequenceConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSequenceConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSequenceConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSequenceConstraint extends [publicapi.MLSequenceConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLSequenceConstraint{MLSequenceConstraint: x}
//
// # Methods
//
//   - [MLSequenceConstraint.IsAllowedValueError]
type MLSequenceConstraint struct {
	publicapi.MLSequenceConstraint
}

var _ publicapi.IMLSequenceConstraint = MLSequenceConstraint{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSequenceConstraint) IsAllowedValueError(value objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isAllowedValue:error:"), value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isAllowedValue:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSequenceConstraintClass MLSequenceConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLSequenceConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

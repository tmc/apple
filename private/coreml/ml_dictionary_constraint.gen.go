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

// The class instance for the [MLDictionaryConstraint] class.
var (
	_MLDictionaryConstraintClass     MLDictionaryConstraintClass
	_MLDictionaryConstraintClassOnce sync.Once
)

func getMLDictionaryConstraintClass() MLDictionaryConstraintClass {
	_MLDictionaryConstraintClassOnce.Do(func() {
		_MLDictionaryConstraintClass = MLDictionaryConstraintClass{class: objc.GetClass("MLDictionaryConstraint")}
	})
	return _MLDictionaryConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLDictionaryConstraintClass returns the class object for MLDictionaryConstraint.
func GetMLDictionaryConstraintClass() MLDictionaryConstraintClass {
	return getMLDictionaryConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDictionaryConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLDictionaryConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLDictionaryConstraint extends [publicapi.MLDictionaryConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLDictionaryConstraint{MLDictionaryConstraint: x}
//
// # Methods
//
//   - [MLDictionaryConstraint.IsAllowedValueError]
//   - [MLDictionaryConstraint.InitWithKeyType]
type MLDictionaryConstraint struct {
	publicapi.MLDictionaryConstraint
}

var _ publicapi.IMLDictionaryConstraint = MLDictionaryConstraint{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictionaryConstraint) IsAllowedValueError(value objectivec.IObject) (bool, error) {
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
func (m MLDictionaryConstraint) InitWithKeyType(type_ int64) publicapi.MLDictionaryConstraint {
	rv := objc.SendIfResponds[publicapi.MLDictionaryConstraint](m.ID, objc.Sel("initWithKeyType:"), type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDictionaryConstraintClass MLDictionaryConstraintClass) ConstraintWithInt64Keys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDictionaryConstraintClass.class), objc.Sel("constraintWithInt64Keys"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDictionaryConstraintClass MLDictionaryConstraintClass) ConstraintWithStringKeys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDictionaryConstraintClass.class), objc.Sel("constraintWithStringKeys"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDictionaryConstraintClass MLDictionaryConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLDictionaryConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

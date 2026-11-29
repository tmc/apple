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

// The class instance for the [MLStateConstraint] class.
var (
	_MLStateConstraintClass     MLStateConstraintClass
	_MLStateConstraintClassOnce sync.Once
)

func getMLStateConstraintClass() MLStateConstraintClass {
	_MLStateConstraintClassOnce.Do(func() {
		_MLStateConstraintClass = MLStateConstraintClass{class: objc.GetClass("MLStateConstraint")}
	})
	return _MLStateConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLStateConstraintClass returns the class object for MLStateConstraint.
func GetMLStateConstraintClass() MLStateConstraintClass {
	return getMLStateConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLStateConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLStateConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLStateConstraint extends [publicapi.MLStateConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLStateConstraint{MLStateConstraint: x}
//
// # Methods
//
//   - [MLStateConstraint.IsAllowedDataTypeError]
//   - [MLStateConstraint.IsAllowedShapeError]
//   - [MLStateConstraint.IsAllowedValueError]
//   - [MLStateConstraint.Shape]
//   - [MLStateConstraint.InitWithShapeDataTypeShapeConstraintDefaultOptionalValue]
type MLStateConstraint struct {
	publicapi.MLStateConstraint
}

var _ publicapi.IMLStateConstraint = MLStateConstraint{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStateConstraint) IsAllowedDataTypeError(type_ int64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isAllowedDataType:error:"), type_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isAllowedDataType:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStateConstraint) IsAllowedShapeError(shape objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isAllowedShape:error:"), shape, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isAllowedShape:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStateConstraint) IsAllowedValueError(value objectivec.IObject) (bool, error) {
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
func (m MLStateConstraint) Shape() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("shape"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStateConstraint) InitWithShapeDataTypeShapeConstraintDefaultOptionalValue(shape objectivec.IObject, type_ int64, constraint objectivec.IObject, value objectivec.IObject) publicapi.MLStateConstraint {
	rv := objc.SendIfResponds[publicapi.MLStateConstraint](m.ID, objc.Sel("initWithShape:dataType:shapeConstraint:defaultOptionalValue:"), shape, type_, constraint, value)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLStateConstraintClass MLStateConstraintClass) ConstraintWithBufferShapeDataType(shape objectivec.IObject, type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLStateConstraintClass.class), objc.Sel("constraintWithBufferShape:dataType:"), shape, type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLStateConstraintClass MLStateConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLStateConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

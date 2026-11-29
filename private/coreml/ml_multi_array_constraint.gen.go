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

// The class instance for the [MLMultiArrayConstraint] class.
var (
	_MLMultiArrayConstraintClass     MLMultiArrayConstraintClass
	_MLMultiArrayConstraintClassOnce sync.Once
)

func getMLMultiArrayConstraintClass() MLMultiArrayConstraintClass {
	_MLMultiArrayConstraintClassOnce.Do(func() {
		_MLMultiArrayConstraintClass = MLMultiArrayConstraintClass{class: objc.GetClass("MLMultiArrayConstraint")}
	})
	return _MLMultiArrayConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiArrayConstraintClass returns the class object for MLMultiArrayConstraint.
func GetMLMultiArrayConstraintClass() MLMultiArrayConstraintClass {
	return getMLMultiArrayConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiArrayConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiArrayConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiArrayConstraint extends [publicapi.MLMultiArrayConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLMultiArrayConstraint{MLMultiArrayConstraint: x}
//
// # Methods
//
//   - [MLMultiArrayConstraint.DefaultOptionalValue]
//   - [MLMultiArrayConstraint.IsAllowedDataTypeError]
//   - [MLMultiArrayConstraint.IsAllowedShapeError]
//   - [MLMultiArrayConstraint.IsAllowedValueError]
//   - [MLMultiArrayConstraint.IsAllowedValueIsNeuralNetworkInputOrOutputUsingRank5MappingFeatureNameError]
//   - [MLMultiArrayConstraint.InitWithShapeDataTypeShapeConstraint]
//   - [MLMultiArrayConstraint.InitWithShapeDataTypeShapeConstraintDefaultOptionalValue]
type MLMultiArrayConstraint struct {
	publicapi.MLMultiArrayConstraint
}

var _ publicapi.IMLMultiArrayConstraint = MLMultiArrayConstraint{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayConstraint) DefaultOptionalValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("defaultOptionalValue"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayConstraint) IsAllowedDataTypeError(type_ int64) (bool, error) {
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
func (m MLMultiArrayConstraint) IsAllowedShapeError(shape objectivec.IObject) (bool, error) {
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
func (m MLMultiArrayConstraint) IsAllowedValueError(value objectivec.IObject) (bool, error) {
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
func (m MLMultiArrayConstraint) IsAllowedValueIsNeuralNetworkInputOrOutputUsingRank5MappingFeatureNameError(value objectivec.IObject, output bool, rank5Mapping bool, name objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isAllowedValue:isNeuralNetworkInputOrOutput:usingRank5Mapping:featureName:error:"), value, output, rank5Mapping, name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isAllowedValue:isNeuralNetworkInputOrOutput:usingRank5Mapping:featureName:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayConstraint) InitWithShapeDataTypeShapeConstraint(shape objectivec.IObject, type_ int64, constraint objectivec.IObject) publicapi.MLMultiArrayConstraint {
	rv := objc.SendIfResponds[publicapi.MLMultiArrayConstraint](m.ID, objc.Sel("initWithShape:dataType:shapeConstraint:"), shape, type_, constraint)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayConstraint) InitWithShapeDataTypeShapeConstraintDefaultOptionalValue(shape objectivec.IObject, type_ int64, constraint objectivec.IObject, value objectivec.IObject) publicapi.MLMultiArrayConstraint {
	rv := objc.SendIfResponds[publicapi.MLMultiArrayConstraint](m.ID, objc.Sel("initWithShape:dataType:shapeConstraint:defaultOptionalValue:"), shape, type_, constraint, value)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayConstraintClass MLMultiArrayConstraintClass) ConstraintWithShapeDataType(shape objectivec.IObject, type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayConstraintClass.class), objc.Sel("constraintWithShape:dataType:"), shape, type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayConstraintClass MLMultiArrayConstraintClass) ConstraintWithShapeDataTypeShapeConstraint(shape objectivec.IObject, type_ int64, constraint objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayConstraintClass.class), objc.Sel("constraintWithShape:dataType:shapeConstraint:"), shape, type_, constraint)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayConstraintClass MLMultiArrayConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLMultiArrayConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

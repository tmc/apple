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

// The class instance for the [MLMultiArrayShapeConstraint] class.
var (
	_MLMultiArrayShapeConstraintClass     MLMultiArrayShapeConstraintClass
	_MLMultiArrayShapeConstraintClassOnce sync.Once
)

func getMLMultiArrayShapeConstraintClass() MLMultiArrayShapeConstraintClass {
	_MLMultiArrayShapeConstraintClassOnce.Do(func() {
		_MLMultiArrayShapeConstraintClass = MLMultiArrayShapeConstraintClass{class: objc.GetClass("MLMultiArrayShapeConstraint")}
	})
	return _MLMultiArrayShapeConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiArrayShapeConstraintClass returns the class object for MLMultiArrayShapeConstraint.
func GetMLMultiArrayShapeConstraintClass() MLMultiArrayShapeConstraintClass {
	return getMLMultiArrayShapeConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiArrayShapeConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiArrayShapeConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiArrayShapeConstraint extends [publicapi.MLMultiArrayShapeConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLMultiArrayShapeConstraint{MLMultiArrayShapeConstraint: x}
//
// # Methods
//
//   - [MLMultiArrayShapeConstraint.FindAvailableShape]
//   - [MLMultiArrayShapeConstraint.IsAllowedShapeError]
//   - [MLMultiArrayShapeConstraint.InitUnspecified]
//   - [MLMultiArrayShapeConstraint.InitWithEnumeratedShapes]
//   - [MLMultiArrayShapeConstraint.InitWithSizeRangeForDimension]
//   - [MLMultiArrayShapeConstraint.ShapeSet]
type MLMultiArrayShapeConstraint struct {
	publicapi.MLMultiArrayShapeConstraint
}

var _ publicapi.IMLMultiArrayShapeConstraint = MLMultiArrayShapeConstraint{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayShapeConstraint) FindAvailableShape(shape objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("findAvailableShape:"), shape)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayShapeConstraint) IsAllowedShapeError(shape objectivec.IObject) (bool, error) {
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
func (m MLMultiArrayShapeConstraint) InitUnspecified() publicapi.MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[publicapi.MLMultiArrayShapeConstraint](m.ID, objc.Sel("initUnspecified"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayShapeConstraint) InitWithEnumeratedShapes(shapes objectivec.IObject) publicapi.MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[publicapi.MLMultiArrayShapeConstraint](m.ID, objc.Sel("initWithEnumeratedShapes:"), shapes)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayShapeConstraint) InitWithSizeRangeForDimension(dimension objectivec.IObject) publicapi.MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[publicapi.MLMultiArrayShapeConstraint](m.ID, objc.Sel("initWithSizeRangeForDimension:"), dimension)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayShapeConstraintClass MLMultiArrayShapeConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLMultiArrayShapeConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayShapeConstraint) ShapeSet() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("shapeSet"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}

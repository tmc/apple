// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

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

// GetMLMultiArrayShapeConstraintClass returns the class object for MLMultiArrayShapeConstraint.
func GetMLMultiArrayShapeConstraintClass() MLMultiArrayShapeConstraintClass {
	return getMLMultiArrayShapeConstraintClass()
}

type MLMultiArrayShapeConstraintClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLMultiArrayShapeConstraintClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLMultiArrayShapeConstraintClass) Alloc() MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[MLMultiArrayShapeConstraint](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLMultiArrayShapeConstraint.FindAvailableShape]
//   - [MLMultiArrayShapeConstraint.IsAllowedShapeError]
//   - [MLMultiArrayShapeConstraint.ShapeSet]
//   - [MLMultiArrayShapeConstraint.InitUnspecified]
//   - [MLMultiArrayShapeConstraint.InitWithEnumeratedShapes]
//   - [MLMultiArrayShapeConstraint.InitWithSizeRangeForDimension]
type MLMultiArrayShapeConstraint struct {
	objectivec.Object
}

// MLMultiArrayShapeConstraintFromID constructs a [MLMultiArrayShapeConstraint] from an objc.ID.
func MLMultiArrayShapeConstraintFromID(id objc.ID) MLMultiArrayShapeConstraint {
	return MLMultiArrayShapeConstraint{objectivec.Object{ID: id}}
}

// Ensure MLMultiArrayShapeConstraint implements IMLMultiArrayShapeConstraint.
var _ IMLMultiArrayShapeConstraint = MLMultiArrayShapeConstraint{}

// An interface definition for the [MLMultiArrayShapeConstraint] class.
//
// # Methods
//
//   - [IMLMultiArrayShapeConstraint.FindAvailableShape]
//   - [IMLMultiArrayShapeConstraint.IsAllowedShapeError]
//   - [IMLMultiArrayShapeConstraint.ShapeSet]
//   - [IMLMultiArrayShapeConstraint.InitUnspecified]
//   - [IMLMultiArrayShapeConstraint.InitWithEnumeratedShapes]
//   - [IMLMultiArrayShapeConstraint.InitWithSizeRangeForDimension]
type IMLMultiArrayShapeConstraint interface {
	objectivec.IObject

	// Topic: Methods

	FindAvailableShape(shape objectivec.IObject) objectivec.IObject
	IsAllowedShapeError(shape objectivec.IObject) (bool, error)
	ShapeSet() foundation.INSOrderedSet
	InitUnspecified() MLMultiArrayShapeConstraint
	InitWithEnumeratedShapes(shapes objectivec.IObject) MLMultiArrayShapeConstraint
	InitWithSizeRangeForDimension(dimension objectivec.IObject) MLMultiArrayShapeConstraint
}

// Init initializes the instance.
func (m MLMultiArrayShapeConstraint) Init() MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[MLMultiArrayShapeConstraint](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLMultiArrayShapeConstraint) Autorelease() MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[MLMultiArrayShapeConstraint](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLMultiArrayShapeConstraint creates a new MLMultiArrayShapeConstraint instance.
func NewMLMultiArrayShapeConstraint() MLMultiArrayShapeConstraint {
	class := getMLMultiArrayShapeConstraintClass()
	rv := objc.SendIfResponds[MLMultiArrayShapeConstraint](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLMultiArrayShapeConstraintUnspecified() MLMultiArrayShapeConstraint {
	instance := getMLMultiArrayShapeConstraintClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initUnspecified"))
	return MLMultiArrayShapeConstraintFromID(rv)
}

func NewMLMultiArrayShapeConstraintWithEnumeratedShapes(shapes objectivec.IObject) MLMultiArrayShapeConstraint {
	instance := getMLMultiArrayShapeConstraintClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEnumeratedShapes:"), shapes)
	return MLMultiArrayShapeConstraintFromID(rv)
}

func NewMLMultiArrayShapeConstraintWithSizeRangeForDimension(dimension objectivec.IObject) MLMultiArrayShapeConstraint {
	instance := getMLMultiArrayShapeConstraintClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSizeRangeForDimension:"), dimension)
	return MLMultiArrayShapeConstraintFromID(rv)
}

func (m MLMultiArrayShapeConstraint) FindAvailableShape(shape objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("findAvailableShape:"), shape)
	return objectivec.Object{ID: rv}
}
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
func (m MLMultiArrayShapeConstraint) InitUnspecified() MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[MLMultiArrayShapeConstraint](m.ID, objc.Sel("initUnspecified"))
	return rv
}
func (m MLMultiArrayShapeConstraint) InitWithEnumeratedShapes(shapes objectivec.IObject) MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[MLMultiArrayShapeConstraint](m.ID, objc.Sel("initWithEnumeratedShapes:"), shapes)
	return rv
}
func (m MLMultiArrayShapeConstraint) InitWithSizeRangeForDimension(dimension objectivec.IObject) MLMultiArrayShapeConstraint {
	rv := objc.SendIfResponds[MLMultiArrayShapeConstraint](m.ID, objc.Sel("initWithSizeRangeForDimension:"), dimension)
	return rv
}

func (_MLMultiArrayShapeConstraintClass MLMultiArrayShapeConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLMultiArrayShapeConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (m MLMultiArrayShapeConstraint) ShapeSet() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("shapeSet"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}

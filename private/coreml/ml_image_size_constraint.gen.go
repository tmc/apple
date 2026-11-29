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

// The class instance for the [MLImageSizeConstraint] class.
var (
	_MLImageSizeConstraintClass     MLImageSizeConstraintClass
	_MLImageSizeConstraintClassOnce sync.Once
)

func getMLImageSizeConstraintClass() MLImageSizeConstraintClass {
	_MLImageSizeConstraintClassOnce.Do(func() {
		_MLImageSizeConstraintClass = MLImageSizeConstraintClass{class: objc.GetClass("MLImageSizeConstraint")}
	})
	return _MLImageSizeConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLImageSizeConstraintClass returns the class object for MLImageSizeConstraint.
func GetMLImageSizeConstraintClass() MLImageSizeConstraintClass {
	return getMLImageSizeConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLImageSizeConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLImageSizeConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLImageSizeConstraint extends [publicapi.MLImageSizeConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLImageSizeConstraint{MLImageSizeConstraint: x}
//
// # Methods
//
//   - [MLImageSizeConstraint.AllowedImageSizeClosestToPixelsWidePixelsHighPreferDownScalingPreferInputAspectRatio]
//   - [MLImageSizeConstraint.IsAllowedImageSizeError]
//   - [MLImageSizeConstraint.InitUnspecified]
//   - [MLImageSizeConstraint.InitWithEnumeratedImageSizes]
//   - [MLImageSizeConstraint.ImageSizeSet]
type MLImageSizeConstraint struct {
	publicapi.MLImageSizeConstraint
}

var _ publicapi.IMLImageSizeConstraint = MLImageSizeConstraint{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageSizeConstraint) AllowedImageSizeClosestToPixelsWidePixelsHighPreferDownScalingPreferInputAspectRatio(wide int64, high int64, scaling bool, ratio bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("allowedImageSizeClosestToPixelsWide:pixelsHigh:preferDownScaling:preferInputAspectRatio:"), wide, high, scaling, ratio)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageSizeConstraint) IsAllowedImageSizeError(size objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isAllowedImageSize:error:"), size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isAllowedImageSize:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageSizeConstraint) InitUnspecified() publicapi.MLImageSizeConstraint {
	rv := objc.SendIfResponds[publicapi.MLImageSizeConstraint](m.ID, objc.Sel("initUnspecified"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageSizeConstraint) InitWithEnumeratedImageSizes(sizes objectivec.IObject) publicapi.MLImageSizeConstraint {
	rv := objc.SendIfResponds[publicapi.MLImageSizeConstraint](m.ID, objc.Sel("initWithEnumeratedImageSizes:"), sizes)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageSizeConstraintClass MLImageSizeConstraintClass) ClosestImageSizeInArrayToImageSizePreferDownScaling(array objectivec.IObject, size objectivec.IObject, scaling bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImageSizeConstraintClass.class), objc.Sel("closestImageSizeInArray:toImageSize:preferDownScaling:"), array, size, scaling)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageSizeConstraintClass MLImageSizeConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLImageSizeConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageSizeConstraint) ImageSizeSet() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("imageSizeSet"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}

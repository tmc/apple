// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLImageConstraint] class.
var (
	_MLImageConstraintClass     MLImageConstraintClass
	_MLImageConstraintClassOnce sync.Once
)

func getMLImageConstraintClass() MLImageConstraintClass {
	_MLImageConstraintClassOnce.Do(func() {
		_MLImageConstraintClass = MLImageConstraintClass{class: objc.GetClass("MLImageConstraint")}
	})
	return _MLImageConstraintClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLImageConstraintClass returns the class object for MLImageConstraint.
func GetMLImageConstraintClass() MLImageConstraintClass {
	return getMLImageConstraintClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLImageConstraintClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLImageConstraintClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLImageConstraint extends [publicapi.MLImageConstraint] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLImageConstraint{MLImageConstraint: x}
//
// # Methods
//
//   - [MLImageConstraint._stringForAllowedOSTypes]
//   - [MLImageConstraint.StringForAllowedOSTypes]
//   - [MLImageConstraint.CanStringForAllowedOSTypes]
//   - [MLImageConstraint.AllowsPixelBufferError]
//   - [MLImageConstraint.IsAllowedValueError]
//   - [MLImageConstraint.InitWithPixelsWidePixelsHighPixelTypeSizeConstraint]
//   - [MLImageConstraint.ImageHeight]
//   - [MLImageConstraint.ImageWidth]
//   - [MLImageConstraint.OsType]
//   - [MLImageConstraint.PixelType]
type MLImageConstraint struct {
	publicapi.MLImageConstraint
}

var _ publicapi.IMLImageConstraint = MLImageConstraint{}

func (m MLImageConstraint) _stringForAllowedOSTypes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_stringForAllowedOSTypes"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StringForAllowedOSTypes is an exported wrapper for the private method _stringForAllowedOSTypes.
func (m MLImageConstraint) StringForAllowedOSTypes() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_stringForAllowedOSTypes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_stringForAllowedOSTypes"}
		return nil, err
	}
	return m._stringForAllowedOSTypes(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanStringForAllowedOSTypes reports whether the receiver responds to the private selector _stringForAllowedOSTypes.
func (m MLImageConstraint) CanStringForAllowedOSTypes() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_stringForAllowedOSTypes"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageConstraint) AllowsPixelBufferError(buffer corevideo.CVImageBufferRef) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("allowsPixelBuffer:error:"), buffer, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("allowsPixelBuffer:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageConstraint) IsAllowedValueError(value objectivec.IObject) (bool, error) {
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
func (m MLImageConstraint) InitWithPixelsWidePixelsHighPixelTypeSizeConstraint(wide int64, high int64, type_ uint64, constraint objectivec.IObject) publicapi.MLImageConstraint {
	rv := objc.SendIfResponds[publicapi.MLImageConstraint](m.ID, objc.Sel("initWithPixelsWide:pixelsHigh:pixelType:sizeConstraint:"), wide, high, type_, constraint)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageConstraintClass MLImageConstraintClass) ConstraintWithPixelsWidePixelsHighPixelType(wide int64, high int64, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImageConstraintClass.class), objc.Sel("constraintWithPixelsWide:pixelsHigh:pixelType:"), wide, high, type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageConstraintClass MLImageConstraintClass) ConstraintWithPixelsWidePixelsHighPixelTypeSizeConstraint(wide int64, high int64, type_ uint64, constraint objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImageConstraintClass.class), objc.Sel("constraintWithPixelsWide:pixelsHigh:pixelType:sizeConstraint:"), wide, high, type_, constraint)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageConstraintClass MLImageConstraintClass) ImagePixelTypeFromOSType(oSType uint32) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_MLImageConstraintClass.class), objc.Sel("imagePixelTypeFromOSType:"), oSType)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageConstraintClass MLImageConstraintClass) StringForImagePixelType(type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImageConstraintClass.class), objc.Sel("stringForImagePixelType:"), type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageConstraintClass MLImageConstraintClass) StringForPixelFormatType(type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImageConstraintClass.class), objc.Sel("stringForPixelFormatType:"), type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageConstraintClass MLImageConstraintClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLImageConstraintClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageConstraint) ImageHeight() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("imageHeight"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageConstraint) ImageWidth() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("imageWidth"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageConstraint) OsType() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("osType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageConstraint) PixelType() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("pixelType"))
	return rv
}

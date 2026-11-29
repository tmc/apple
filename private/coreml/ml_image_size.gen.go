// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLImageSize] class.
var (
	_MLImageSizeClass     MLImageSizeClass
	_MLImageSizeClassOnce sync.Once
)

func getMLImageSizeClass() MLImageSizeClass {
	_MLImageSizeClassOnce.Do(func() {
		_MLImageSizeClass = MLImageSizeClass{class: objc.GetClass("MLImageSize")}
	})
	return _MLImageSizeClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLImageSizeClass returns the class object for MLImageSize.
func GetMLImageSizeClass() MLImageSizeClass {
	return getMLImageSizeClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLImageSizeClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLImageSizeClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLImageSize extends [publicapi.MLImageSize] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLImageSize{MLImageSize: x}
//
// # Methods
//
//   - [MLImageSize.IsEqualToImageSize]
//   - [MLImageSize.InitWithPixelsWidePixelsHigh]
type MLImageSize struct {
	publicapi.MLImageSize
}

var _ publicapi.IMLImageSize = MLImageSize{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageSize) IsEqualToImageSize(size objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isEqualToImageSize:"), size)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImageSize) InitWithPixelsWidePixelsHigh(wide int64, high int64) publicapi.MLImageSize {
	rv := objc.SendIfResponds[publicapi.MLImageSize](m.ID, objc.Sel("initWithPixelsWide:pixelsHigh:"), wide, high)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImageSizeClass MLImageSizeClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLImageSizeClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

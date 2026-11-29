// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZVirtioGraphicsDeviceConfiguration] class.
var (
	_VZVirtioGraphicsDeviceConfigurationClass     VZVirtioGraphicsDeviceConfigurationClass
	_VZVirtioGraphicsDeviceConfigurationClassOnce sync.Once
)

func getVZVirtioGraphicsDeviceConfigurationClass() VZVirtioGraphicsDeviceConfigurationClass {
	_VZVirtioGraphicsDeviceConfigurationClassOnce.Do(func() {
		_VZVirtioGraphicsDeviceConfigurationClass = VZVirtioGraphicsDeviceConfigurationClass{class: objc.GetClass("VZVirtioGraphicsDeviceConfiguration")}
	})
	return _VZVirtioGraphicsDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioGraphicsDeviceConfigurationClass returns the class object for VZVirtioGraphicsDeviceConfiguration.
func GetVZVirtioGraphicsDeviceConfigurationClass() VZVirtioGraphicsDeviceConfigurationClass {
	return getVZVirtioGraphicsDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioGraphicsDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioGraphicsDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

func (_VZVirtioGraphicsDeviceConfigurationClass VZVirtioGraphicsDeviceConfigurationClass) _maximumAllowedDisplayCount() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_VZVirtioGraphicsDeviceConfigurationClass.class), objc.Sel("_maximumAllowedDisplayCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MaximumAllowedDisplayCount is an exported wrapper for the private method _maximumAllowedDisplayCount.
func (_VZVirtioGraphicsDeviceConfigurationClass VZVirtioGraphicsDeviceConfigurationClass) MaximumAllowedDisplayCount() (uint64, error) {
	if !objc.RespondsToSelector(objc.ID(_VZVirtioGraphicsDeviceConfigurationClass.class), objc.Sel("_maximumAllowedDisplayCount")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_maximumAllowedDisplayCount"}
		return 0, err
	}
	return _VZVirtioGraphicsDeviceConfigurationClass._maximumAllowedDisplayCount(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMaximumAllowedDisplayCount reports whether the receiver responds to the private selector _maximumAllowedDisplayCount.
func (_VZVirtioGraphicsDeviceConfigurationClass VZVirtioGraphicsDeviceConfigurationClass) CanMaximumAllowedDisplayCount() bool {
	return objc.RespondsToSelector(objc.ID(_VZVirtioGraphicsDeviceConfigurationClass.class), objc.Sel("_maximumAllowedDisplayCount"))
}

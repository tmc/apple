// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacVideoToolboxDeviceConfiguration] class.
var (
	_VZMacVideoToolboxDeviceConfigurationClass     VZMacVideoToolboxDeviceConfigurationClass
	_VZMacVideoToolboxDeviceConfigurationClassOnce sync.Once
)

func getVZMacVideoToolboxDeviceConfigurationClass() VZMacVideoToolboxDeviceConfigurationClass {
	_VZMacVideoToolboxDeviceConfigurationClassOnce.Do(func() {
		_VZMacVideoToolboxDeviceConfigurationClass = VZMacVideoToolboxDeviceConfigurationClass{class: objc.GetClass("_VZMacVideoToolboxDeviceConfiguration")}
	})
	return _VZMacVideoToolboxDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacVideoToolboxDeviceConfigurationClass returns the class object for _VZMacVideoToolboxDeviceConfiguration.
func GetVZMacVideoToolboxDeviceConfigurationClass() VZMacVideoToolboxDeviceConfigurationClass {
	return getVZMacVideoToolboxDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacVideoToolboxDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacVideoToolboxDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacVideoToolboxDeviceConfigurationClass) Alloc() VZMacVideoToolboxDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacVideoToolboxDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacVideoToolboxDeviceConfiguration struct {
	VZAcceleratorDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacVideoToolboxDeviceConfigurationFromID constructs a [VZMacVideoToolboxDeviceConfiguration] from an objc.ID.
func VZMacVideoToolboxDeviceConfigurationFromID(id objc.ID) VZMacVideoToolboxDeviceConfiguration {
	return VZMacVideoToolboxDeviceConfiguration{VZAcceleratorDeviceConfiguration: VZAcceleratorDeviceConfigurationFromID(id)}
}

// Ensure VZMacVideoToolboxDeviceConfiguration implements IVZMacVideoToolboxDeviceConfiguration.
var _ IVZMacVideoToolboxDeviceConfiguration = VZMacVideoToolboxDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacVideoToolboxDeviceConfiguration] class.
type IVZMacVideoToolboxDeviceConfiguration interface {
	IVZAcceleratorDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacVideoToolboxDeviceConfiguration) Init() VZMacVideoToolboxDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacVideoToolboxDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacVideoToolboxDeviceConfiguration) Autorelease() VZMacVideoToolboxDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacVideoToolboxDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacVideoToolboxDeviceConfiguration creates a new VZMacVideoToolboxDeviceConfiguration instance.
func NewVZMacVideoToolboxDeviceConfiguration() VZMacVideoToolboxDeviceConfiguration {
	class := getVZMacVideoToolboxDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMacVideoToolboxDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_VZMacVideoToolboxDeviceConfigurationClass VZMacVideoToolboxDeviceConfigurationClass) _isSupported() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VZMacVideoToolboxDeviceConfigurationClass.class), objc.Sel("_isSupported"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IsSupported is an exported wrapper for the private method _isSupported.
func (_VZMacVideoToolboxDeviceConfigurationClass VZMacVideoToolboxDeviceConfigurationClass) IsSupported() (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacVideoToolboxDeviceConfigurationClass.class), objc.Sel("_isSupported")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isSupported"}
		return false, err
	}
	return _VZMacVideoToolboxDeviceConfigurationClass._isSupported(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanIsSupported reports whether the receiver responds to the private selector _isSupported.
func (_VZMacVideoToolboxDeviceConfigurationClass VZMacVideoToolboxDeviceConfigurationClass) CanIsSupported() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacVideoToolboxDeviceConfigurationClass.class), objc.Sel("_isSupported"))
}

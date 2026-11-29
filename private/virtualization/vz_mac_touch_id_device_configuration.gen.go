// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacTouchIDDeviceConfiguration] class.
var (
	_VZMacTouchIDDeviceConfigurationClass     VZMacTouchIDDeviceConfigurationClass
	_VZMacTouchIDDeviceConfigurationClassOnce sync.Once
)

func getVZMacTouchIDDeviceConfigurationClass() VZMacTouchIDDeviceConfigurationClass {
	_VZMacTouchIDDeviceConfigurationClassOnce.Do(func() {
		_VZMacTouchIDDeviceConfigurationClass = VZMacTouchIDDeviceConfigurationClass{class: objc.GetClass("_VZMacTouchIDDeviceConfiguration")}
	})
	return _VZMacTouchIDDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacTouchIDDeviceConfigurationClass returns the class object for _VZMacTouchIDDeviceConfiguration.
func GetVZMacTouchIDDeviceConfigurationClass() VZMacTouchIDDeviceConfigurationClass {
	return getVZMacTouchIDDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacTouchIDDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacTouchIDDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacTouchIDDeviceConfigurationClass) Alloc() VZMacTouchIDDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacTouchIDDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacTouchIDDeviceConfiguration struct {
	VZBiometricDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacTouchIDDeviceConfigurationFromID constructs a [VZMacTouchIDDeviceConfiguration] from an objc.ID.
func VZMacTouchIDDeviceConfigurationFromID(id objc.ID) VZMacTouchIDDeviceConfiguration {
	return VZMacTouchIDDeviceConfiguration{VZBiometricDeviceConfiguration: VZBiometricDeviceConfigurationFromID(id)}
}

// Ensure VZMacTouchIDDeviceConfiguration implements IVZMacTouchIDDeviceConfiguration.
var _ IVZMacTouchIDDeviceConfiguration = VZMacTouchIDDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacTouchIDDeviceConfiguration] class.
type IVZMacTouchIDDeviceConfiguration interface {
	IVZBiometricDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacTouchIDDeviceConfiguration) Init() VZMacTouchIDDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacTouchIDDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacTouchIDDeviceConfiguration) Autorelease() VZMacTouchIDDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacTouchIDDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacTouchIDDeviceConfiguration creates a new VZMacTouchIDDeviceConfiguration instance.
func NewVZMacTouchIDDeviceConfiguration() VZMacTouchIDDeviceConfiguration {
	class := getVZMacTouchIDDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMacTouchIDDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

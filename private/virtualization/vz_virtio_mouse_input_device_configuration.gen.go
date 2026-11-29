// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZVirtioMouseInputDeviceConfiguration] class.
var (
	_VZVirtioMouseInputDeviceConfigurationClass     VZVirtioMouseInputDeviceConfigurationClass
	_VZVirtioMouseInputDeviceConfigurationClassOnce sync.Once
)

func getVZVirtioMouseInputDeviceConfigurationClass() VZVirtioMouseInputDeviceConfigurationClass {
	_VZVirtioMouseInputDeviceConfigurationClassOnce.Do(func() {
		_VZVirtioMouseInputDeviceConfigurationClass = VZVirtioMouseInputDeviceConfigurationClass{class: objc.GetClass("_VZVirtioMouseInputDeviceConfiguration")}
	})
	return _VZVirtioMouseInputDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioMouseInputDeviceConfigurationClass returns the class object for _VZVirtioMouseInputDeviceConfiguration.
func GetVZVirtioMouseInputDeviceConfigurationClass() VZVirtioMouseInputDeviceConfigurationClass {
	return getVZVirtioMouseInputDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioMouseInputDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioMouseInputDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioMouseInputDeviceConfigurationClass) Alloc() VZVirtioMouseInputDeviceConfiguration {
	rv := objc.SendIfResponds[VZVirtioMouseInputDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioMouseInputDeviceConfiguration struct {
	publicapi.VZPointingDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioMouseInputDeviceConfigurationFromID constructs a [VZVirtioMouseInputDeviceConfiguration] from an objc.ID.
func VZVirtioMouseInputDeviceConfigurationFromID(id objc.ID) VZVirtioMouseInputDeviceConfiguration {
	return VZVirtioMouseInputDeviceConfiguration{VZPointingDeviceConfiguration: publicapi.VZPointingDeviceConfigurationFromID(id)}
}

// Ensure VZVirtioMouseInputDeviceConfiguration implements IVZVirtioMouseInputDeviceConfiguration.
var _ IVZVirtioMouseInputDeviceConfiguration = VZVirtioMouseInputDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioMouseInputDeviceConfiguration] class.
type IVZVirtioMouseInputDeviceConfiguration interface {
	publicapi.IVZPointingDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioMouseInputDeviceConfiguration) Init() VZVirtioMouseInputDeviceConfiguration {
	rv := objc.SendIfResponds[VZVirtioMouseInputDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioMouseInputDeviceConfiguration) Autorelease() VZVirtioMouseInputDeviceConfiguration {
	rv := objc.SendIfResponds[VZVirtioMouseInputDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioMouseInputDeviceConfiguration creates a new VZVirtioMouseInputDeviceConfiguration instance.
func NewVZVirtioMouseInputDeviceConfiguration() VZVirtioMouseInputDeviceConfiguration {
	class := getVZVirtioMouseInputDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZVirtioMouseInputDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

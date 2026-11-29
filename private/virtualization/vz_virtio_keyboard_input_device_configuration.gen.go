// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZVirtioKeyboardInputDeviceConfiguration] class.
var (
	_VZVirtioKeyboardInputDeviceConfigurationClass     VZVirtioKeyboardInputDeviceConfigurationClass
	_VZVirtioKeyboardInputDeviceConfigurationClassOnce sync.Once
)

func getVZVirtioKeyboardInputDeviceConfigurationClass() VZVirtioKeyboardInputDeviceConfigurationClass {
	_VZVirtioKeyboardInputDeviceConfigurationClassOnce.Do(func() {
		_VZVirtioKeyboardInputDeviceConfigurationClass = VZVirtioKeyboardInputDeviceConfigurationClass{class: objc.GetClass("_VZVirtioKeyboardInputDeviceConfiguration")}
	})
	return _VZVirtioKeyboardInputDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioKeyboardInputDeviceConfigurationClass returns the class object for _VZVirtioKeyboardInputDeviceConfiguration.
func GetVZVirtioKeyboardInputDeviceConfigurationClass() VZVirtioKeyboardInputDeviceConfigurationClass {
	return getVZVirtioKeyboardInputDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioKeyboardInputDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioKeyboardInputDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioKeyboardInputDeviceConfigurationClass) Alloc() VZVirtioKeyboardInputDeviceConfiguration {
	rv := objc.SendIfResponds[VZVirtioKeyboardInputDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioKeyboardInputDeviceConfiguration struct {
	publicapi.VZKeyboardConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioKeyboardInputDeviceConfigurationFromID constructs a [VZVirtioKeyboardInputDeviceConfiguration] from an objc.ID.
func VZVirtioKeyboardInputDeviceConfigurationFromID(id objc.ID) VZVirtioKeyboardInputDeviceConfiguration {
	return VZVirtioKeyboardInputDeviceConfiguration{VZKeyboardConfiguration: publicapi.VZKeyboardConfigurationFromID(id)}
}

// Ensure VZVirtioKeyboardInputDeviceConfiguration implements IVZVirtioKeyboardInputDeviceConfiguration.
var _ IVZVirtioKeyboardInputDeviceConfiguration = VZVirtioKeyboardInputDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioKeyboardInputDeviceConfiguration] class.
type IVZVirtioKeyboardInputDeviceConfiguration interface {
	publicapi.IVZKeyboardConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioKeyboardInputDeviceConfiguration) Init() VZVirtioKeyboardInputDeviceConfiguration {
	rv := objc.SendIfResponds[VZVirtioKeyboardInputDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioKeyboardInputDeviceConfiguration) Autorelease() VZVirtioKeyboardInputDeviceConfiguration {
	rv := objc.SendIfResponds[VZVirtioKeyboardInputDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioKeyboardInputDeviceConfiguration creates a new VZVirtioKeyboardInputDeviceConfiguration instance.
func NewVZVirtioKeyboardInputDeviceConfiguration() VZVirtioKeyboardInputDeviceConfiguration {
	class := getVZVirtioKeyboardInputDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZVirtioKeyboardInputDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

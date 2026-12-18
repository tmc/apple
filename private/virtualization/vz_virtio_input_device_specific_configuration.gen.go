// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtioInputDeviceSpecificConfiguration] class.
var (
	_VZVirtioInputDeviceSpecificConfigurationClass     VZVirtioInputDeviceSpecificConfigurationClass
	_VZVirtioInputDeviceSpecificConfigurationClassOnce sync.Once
)

func getVZVirtioInputDeviceSpecificConfigurationClass() VZVirtioInputDeviceSpecificConfigurationClass {
	_VZVirtioInputDeviceSpecificConfigurationClassOnce.Do(func() {
		_VZVirtioInputDeviceSpecificConfigurationClass = VZVirtioInputDeviceSpecificConfigurationClass{class: objc.GetClass("_VZVirtioInputDeviceSpecificConfiguration")}
	})
	return _VZVirtioInputDeviceSpecificConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioInputDeviceSpecificConfigurationClass returns the class object for _VZVirtioInputDeviceSpecificConfiguration.
func GetVZVirtioInputDeviceSpecificConfigurationClass() VZVirtioInputDeviceSpecificConfigurationClass {
	return getVZVirtioInputDeviceSpecificConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioInputDeviceSpecificConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioInputDeviceSpecificConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioInputDeviceSpecificConfigurationClass) Alloc() VZVirtioInputDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioInputDeviceSpecificConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtioInputDeviceSpecificConfiguration.InitWithConfigurations]
//   - [VZVirtioInputDeviceSpecificConfiguration.Configurations]
type VZVirtioInputDeviceSpecificConfiguration struct {
	VZVirtioDeviceSpecificConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioInputDeviceSpecificConfigurationFromID constructs a [VZVirtioInputDeviceSpecificConfiguration] from an objc.ID.
func VZVirtioInputDeviceSpecificConfigurationFromID(id objc.ID) VZVirtioInputDeviceSpecificConfiguration {
	return VZVirtioInputDeviceSpecificConfiguration{VZVirtioDeviceSpecificConfiguration: VZVirtioDeviceSpecificConfigurationFromID(id)}
}

// Ensure VZVirtioInputDeviceSpecificConfiguration implements IVZVirtioInputDeviceSpecificConfiguration.
var _ IVZVirtioInputDeviceSpecificConfiguration = VZVirtioInputDeviceSpecificConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioInputDeviceSpecificConfiguration] class.
//
// # Methods
//
//   - [IVZVirtioInputDeviceSpecificConfiguration.InitWithConfigurations]
//   - [IVZVirtioInputDeviceSpecificConfiguration.Configurations]
type IVZVirtioInputDeviceSpecificConfiguration interface {
	IVZVirtioDeviceSpecificConfiguration

	// Topic: Methods

	InitWithConfigurations(configurations objectivec.IObject) VZVirtioInputDeviceSpecificConfiguration
	Configurations() foundation.INSArray
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioInputDeviceSpecificConfiguration) Init() VZVirtioInputDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioInputDeviceSpecificConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioInputDeviceSpecificConfiguration) Autorelease() VZVirtioInputDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioInputDeviceSpecificConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioInputDeviceSpecificConfiguration creates a new VZVirtioInputDeviceSpecificConfiguration instance.
func NewVZVirtioInputDeviceSpecificConfiguration() VZVirtioInputDeviceSpecificConfiguration {
	class := getVZVirtioInputDeviceSpecificConfigurationClass()
	rv := objc.SendIfResponds[VZVirtioInputDeviceSpecificConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVirtioInputDeviceSpecificConfigurationWithConfigurations(configurations objectivec.IObject) VZVirtioInputDeviceSpecificConfiguration {
	instance := getVZVirtioInputDeviceSpecificConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfigurations:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVirtioInputDeviceSpecificConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfigurations:"), configurations)
	return VZVirtioInputDeviceSpecificConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioInputDeviceSpecificConfiguration) InitWithConfigurations(configurations objectivec.IObject) VZVirtioInputDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioInputDeviceSpecificConfiguration](v.ID, objc.Sel("initWithConfigurations:"), configurations)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioInputDeviceSpecificConfiguration) Configurations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("configurations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

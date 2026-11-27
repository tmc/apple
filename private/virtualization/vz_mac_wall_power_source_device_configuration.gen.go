// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacWallPowerSourceDeviceConfiguration] class.
var (
	_VZMacWallPowerSourceDeviceConfigurationClass     VZMacWallPowerSourceDeviceConfigurationClass
	_VZMacWallPowerSourceDeviceConfigurationClassOnce sync.Once
)

func getVZMacWallPowerSourceDeviceConfigurationClass() VZMacWallPowerSourceDeviceConfigurationClass {
	_VZMacWallPowerSourceDeviceConfigurationClassOnce.Do(func() {
		_VZMacWallPowerSourceDeviceConfigurationClass = VZMacWallPowerSourceDeviceConfigurationClass{class: objc.GetClass("_VZMacWallPowerSourceDeviceConfiguration")}
	})
	return _VZMacWallPowerSourceDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacWallPowerSourceDeviceConfigurationClass returns the class object for _VZMacWallPowerSourceDeviceConfiguration.
func GetVZMacWallPowerSourceDeviceConfigurationClass() VZMacWallPowerSourceDeviceConfigurationClass {
	return getVZMacWallPowerSourceDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacWallPowerSourceDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacWallPowerSourceDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacWallPowerSourceDeviceConfigurationClass) Alloc() VZMacWallPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacWallPowerSourceDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacWallPowerSourceDeviceConfiguration struct {
	VZPowerSourceDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacWallPowerSourceDeviceConfigurationFromID constructs a [VZMacWallPowerSourceDeviceConfiguration] from an objc.ID.
func VZMacWallPowerSourceDeviceConfigurationFromID(id objc.ID) VZMacWallPowerSourceDeviceConfiguration {
	return VZMacWallPowerSourceDeviceConfiguration{VZPowerSourceDeviceConfiguration: VZPowerSourceDeviceConfigurationFromID(id)}
}

// Ensure VZMacWallPowerSourceDeviceConfiguration implements IVZMacWallPowerSourceDeviceConfiguration.
var _ IVZMacWallPowerSourceDeviceConfiguration = VZMacWallPowerSourceDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacWallPowerSourceDeviceConfiguration] class.
type IVZMacWallPowerSourceDeviceConfiguration interface {
	IVZPowerSourceDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacWallPowerSourceDeviceConfiguration) Init() VZMacWallPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacWallPowerSourceDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacWallPowerSourceDeviceConfiguration) Autorelease() VZMacWallPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacWallPowerSourceDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacWallPowerSourceDeviceConfiguration creates a new VZMacWallPowerSourceDeviceConfiguration instance.
func NewVZMacWallPowerSourceDeviceConfiguration() VZMacWallPowerSourceDeviceConfiguration {
	class := getVZMacWallPowerSourceDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMacWallPowerSourceDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacBatteryPowerSourceDeviceConfiguration] class.
var (
	_VZMacBatteryPowerSourceDeviceConfigurationClass     VZMacBatteryPowerSourceDeviceConfigurationClass
	_VZMacBatteryPowerSourceDeviceConfigurationClassOnce sync.Once
)

func getVZMacBatteryPowerSourceDeviceConfigurationClass() VZMacBatteryPowerSourceDeviceConfigurationClass {
	_VZMacBatteryPowerSourceDeviceConfigurationClassOnce.Do(func() {
		_VZMacBatteryPowerSourceDeviceConfigurationClass = VZMacBatteryPowerSourceDeviceConfigurationClass{class: objc.GetClass("_VZMacBatteryPowerSourceDeviceConfiguration")}
	})
	return _VZMacBatteryPowerSourceDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacBatteryPowerSourceDeviceConfigurationClass returns the class object for _VZMacBatteryPowerSourceDeviceConfiguration.
func GetVZMacBatteryPowerSourceDeviceConfigurationClass() VZMacBatteryPowerSourceDeviceConfigurationClass {
	return getVZMacBatteryPowerSourceDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacBatteryPowerSourceDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacBatteryPowerSourceDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacBatteryPowerSourceDeviceConfigurationClass) Alloc() VZMacBatteryPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacBatteryPowerSourceDeviceConfiguration.Source]
//   - [VZMacBatteryPowerSourceDeviceConfiguration.SetSource]
type VZMacBatteryPowerSourceDeviceConfiguration struct {
	VZPowerSourceDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacBatteryPowerSourceDeviceConfigurationFromID constructs a [VZMacBatteryPowerSourceDeviceConfiguration] from an objc.ID.
func VZMacBatteryPowerSourceDeviceConfigurationFromID(id objc.ID) VZMacBatteryPowerSourceDeviceConfiguration {
	return VZMacBatteryPowerSourceDeviceConfiguration{VZPowerSourceDeviceConfiguration: VZPowerSourceDeviceConfigurationFromID(id)}
}

// Ensure VZMacBatteryPowerSourceDeviceConfiguration implements IVZMacBatteryPowerSourceDeviceConfiguration.
var _ IVZMacBatteryPowerSourceDeviceConfiguration = VZMacBatteryPowerSourceDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacBatteryPowerSourceDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZMacBatteryPowerSourceDeviceConfiguration.Source]
//   - [IVZMacBatteryPowerSourceDeviceConfiguration.SetSource]
type IVZMacBatteryPowerSourceDeviceConfiguration interface {
	IVZPowerSourceDeviceConfiguration

	// Topic: Methods

	Source() IVZMacBatterySource
	SetSource(value IVZMacBatterySource)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacBatteryPowerSourceDeviceConfiguration) Init() VZMacBatteryPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacBatteryPowerSourceDeviceConfiguration) Autorelease() VZMacBatteryPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacBatteryPowerSourceDeviceConfiguration creates a new VZMacBatteryPowerSourceDeviceConfiguration instance.
func NewVZMacBatteryPowerSourceDeviceConfiguration() VZMacBatteryPowerSourceDeviceConfiguration {
	class := getVZMacBatteryPowerSourceDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDeviceConfiguration) Source() IVZMacBatterySource {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("source"))
	return VZMacBatterySourceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDeviceConfiguration) SetSource(value IVZMacBatterySource) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSource:"), value)
}

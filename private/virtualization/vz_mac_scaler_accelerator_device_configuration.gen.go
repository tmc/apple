// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacScalerAcceleratorDeviceConfiguration] class.
var (
	_VZMacScalerAcceleratorDeviceConfigurationClass     VZMacScalerAcceleratorDeviceConfigurationClass
	_VZMacScalerAcceleratorDeviceConfigurationClassOnce sync.Once
)

func getVZMacScalerAcceleratorDeviceConfigurationClass() VZMacScalerAcceleratorDeviceConfigurationClass {
	_VZMacScalerAcceleratorDeviceConfigurationClassOnce.Do(func() {
		_VZMacScalerAcceleratorDeviceConfigurationClass = VZMacScalerAcceleratorDeviceConfigurationClass{class: objc.GetClass("_VZMacScalerAcceleratorDeviceConfiguration")}
	})
	return _VZMacScalerAcceleratorDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacScalerAcceleratorDeviceConfigurationClass returns the class object for _VZMacScalerAcceleratorDeviceConfiguration.
func GetVZMacScalerAcceleratorDeviceConfigurationClass() VZMacScalerAcceleratorDeviceConfigurationClass {
	return getVZMacScalerAcceleratorDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacScalerAcceleratorDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacScalerAcceleratorDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacScalerAcceleratorDeviceConfigurationClass) Alloc() VZMacScalerAcceleratorDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacScalerAcceleratorDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacScalerAcceleratorDeviceConfiguration struct {
	VZAcceleratorDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacScalerAcceleratorDeviceConfigurationFromID constructs a [VZMacScalerAcceleratorDeviceConfiguration] from an objc.ID.
func VZMacScalerAcceleratorDeviceConfigurationFromID(id objc.ID) VZMacScalerAcceleratorDeviceConfiguration {
	return VZMacScalerAcceleratorDeviceConfiguration{VZAcceleratorDeviceConfiguration: VZAcceleratorDeviceConfigurationFromID(id)}
}

// Ensure VZMacScalerAcceleratorDeviceConfiguration implements IVZMacScalerAcceleratorDeviceConfiguration.
var _ IVZMacScalerAcceleratorDeviceConfiguration = VZMacScalerAcceleratorDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacScalerAcceleratorDeviceConfiguration] class.
type IVZMacScalerAcceleratorDeviceConfiguration interface {
	IVZAcceleratorDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacScalerAcceleratorDeviceConfiguration) Init() VZMacScalerAcceleratorDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacScalerAcceleratorDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacScalerAcceleratorDeviceConfiguration) Autorelease() VZMacScalerAcceleratorDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacScalerAcceleratorDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacScalerAcceleratorDeviceConfiguration creates a new VZMacScalerAcceleratorDeviceConfiguration instance.
func NewVZMacScalerAcceleratorDeviceConfiguration() VZMacScalerAcceleratorDeviceConfiguration {
	class := getVZMacScalerAcceleratorDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMacScalerAcceleratorDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

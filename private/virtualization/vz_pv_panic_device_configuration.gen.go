// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZPvPanicDeviceConfiguration] class.
var (
	_VZPvPanicDeviceConfigurationClass     VZPvPanicDeviceConfigurationClass
	_VZPvPanicDeviceConfigurationClassOnce sync.Once
)

func getVZPvPanicDeviceConfigurationClass() VZPvPanicDeviceConfigurationClass {
	_VZPvPanicDeviceConfigurationClassOnce.Do(func() {
		_VZPvPanicDeviceConfigurationClass = VZPvPanicDeviceConfigurationClass{class: objc.GetClass("_VZPvPanicDeviceConfiguration")}
	})
	return _VZPvPanicDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPvPanicDeviceConfigurationClass returns the class object for _VZPvPanicDeviceConfiguration.
func GetVZPvPanicDeviceConfigurationClass() VZPvPanicDeviceConfigurationClass {
	return getVZPvPanicDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPvPanicDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPvPanicDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPvPanicDeviceConfigurationClass) Alloc() VZPvPanicDeviceConfiguration {
	rv := objc.SendIfResponds[VZPvPanicDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPvPanicDeviceConfiguration struct {
	VZPanicDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPvPanicDeviceConfigurationFromID constructs a [VZPvPanicDeviceConfiguration] from an objc.ID.
func VZPvPanicDeviceConfigurationFromID(id objc.ID) VZPvPanicDeviceConfiguration {
	return VZPvPanicDeviceConfiguration{VZPanicDeviceConfiguration: VZPanicDeviceConfigurationFromID(id)}
}

// Ensure VZPvPanicDeviceConfiguration implements IVZPvPanicDeviceConfiguration.
var _ IVZPvPanicDeviceConfiguration = VZPvPanicDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPvPanicDeviceConfiguration] class.
type IVZPvPanicDeviceConfiguration interface {
	IVZPanicDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZPvPanicDeviceConfiguration) Init() VZPvPanicDeviceConfiguration {
	rv := objc.SendIfResponds[VZPvPanicDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPvPanicDeviceConfiguration) Autorelease() VZPvPanicDeviceConfiguration {
	rv := objc.SendIfResponds[VZPvPanicDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPvPanicDeviceConfiguration creates a new VZPvPanicDeviceConfiguration instance.
func NewVZPvPanicDeviceConfiguration() VZPvPanicDeviceConfiguration {
	class := getVZPvPanicDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZPvPanicDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

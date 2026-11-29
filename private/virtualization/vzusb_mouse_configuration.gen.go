// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZUSBMouseConfiguration] class.
var (
	_VZUSBMouseConfigurationClass     VZUSBMouseConfigurationClass
	_VZUSBMouseConfigurationClassOnce sync.Once
)

func getVZUSBMouseConfigurationClass() VZUSBMouseConfigurationClass {
	_VZUSBMouseConfigurationClassOnce.Do(func() {
		_VZUSBMouseConfigurationClass = VZUSBMouseConfigurationClass{class: objc.GetClass("_VZUSBMouseConfiguration")}
	})
	return _VZUSBMouseConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUSBMouseConfigurationClass returns the class object for _VZUSBMouseConfiguration.
func GetVZUSBMouseConfigurationClass() VZUSBMouseConfigurationClass {
	return getVZUSBMouseConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBMouseConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUSBMouseConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUSBMouseConfigurationClass) Alloc() VZUSBMouseConfiguration {
	rv := objc.SendIfResponds[VZUSBMouseConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBMouseConfiguration struct {
	publicapi.VZPointingDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBMouseConfigurationFromID constructs a [VZUSBMouseConfiguration] from an objc.ID.
func VZUSBMouseConfigurationFromID(id objc.ID) VZUSBMouseConfiguration {
	return VZUSBMouseConfiguration{VZPointingDeviceConfiguration: publicapi.VZPointingDeviceConfigurationFromID(id)}
}

// Ensure VZUSBMouseConfiguration implements IVZUSBMouseConfiguration.
var _ IVZUSBMouseConfiguration = VZUSBMouseConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUSBMouseConfiguration] class.
type IVZUSBMouseConfiguration interface {
	publicapi.IVZPointingDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZUSBMouseConfiguration) Init() VZUSBMouseConfiguration {
	rv := objc.SendIfResponds[VZUSBMouseConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUSBMouseConfiguration) Autorelease() VZUSBMouseConfiguration {
	rv := objc.SendIfResponds[VZUSBMouseConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBMouseConfiguration creates a new VZUSBMouseConfiguration instance.
func NewVZUSBMouseConfiguration() VZUSBMouseConfiguration {
	class := getVZUSBMouseConfigurationClass()
	rv := objc.SendIfResponds[VZUSBMouseConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

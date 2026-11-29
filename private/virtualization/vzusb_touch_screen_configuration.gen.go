// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZUSBTouchScreenConfiguration] class.
var (
	_VZUSBTouchScreenConfigurationClass     VZUSBTouchScreenConfigurationClass
	_VZUSBTouchScreenConfigurationClassOnce sync.Once
)

func getVZUSBTouchScreenConfigurationClass() VZUSBTouchScreenConfigurationClass {
	_VZUSBTouchScreenConfigurationClassOnce.Do(func() {
		_VZUSBTouchScreenConfigurationClass = VZUSBTouchScreenConfigurationClass{class: objc.GetClass("_VZUSBTouchScreenConfiguration")}
	})
	return _VZUSBTouchScreenConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUSBTouchScreenConfigurationClass returns the class object for _VZUSBTouchScreenConfiguration.
func GetVZUSBTouchScreenConfigurationClass() VZUSBTouchScreenConfigurationClass {
	return getVZUSBTouchScreenConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBTouchScreenConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUSBTouchScreenConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUSBTouchScreenConfigurationClass) Alloc() VZUSBTouchScreenConfiguration {
	rv := objc.SendIfResponds[VZUSBTouchScreenConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBTouchScreenConfiguration struct {
	VZMultiTouchDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBTouchScreenConfigurationFromID constructs a [VZUSBTouchScreenConfiguration] from an objc.ID.
func VZUSBTouchScreenConfigurationFromID(id objc.ID) VZUSBTouchScreenConfiguration {
	return VZUSBTouchScreenConfiguration{VZMultiTouchDeviceConfiguration: VZMultiTouchDeviceConfigurationFromID(id)}
}

// Ensure VZUSBTouchScreenConfiguration implements IVZUSBTouchScreenConfiguration.
var _ IVZUSBTouchScreenConfiguration = VZUSBTouchScreenConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUSBTouchScreenConfiguration] class.
type IVZUSBTouchScreenConfiguration interface {
	IVZMultiTouchDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZUSBTouchScreenConfiguration) Init() VZUSBTouchScreenConfiguration {
	rv := objc.SendIfResponds[VZUSBTouchScreenConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUSBTouchScreenConfiguration) Autorelease() VZUSBTouchScreenConfiguration {
	rv := objc.SendIfResponds[VZUSBTouchScreenConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBTouchScreenConfiguration creates a new VZUSBTouchScreenConfiguration instance.
func NewVZUSBTouchScreenConfiguration() VZUSBTouchScreenConfiguration {
	class := getVZUSBTouchScreenConfigurationClass()
	rv := objc.SendIfResponds[VZUSBTouchScreenConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

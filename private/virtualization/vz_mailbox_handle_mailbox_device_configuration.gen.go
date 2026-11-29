// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMailboxHandleMailboxDeviceConfiguration] class.
var (
	_VZMailboxHandleMailboxDeviceConfigurationClass     VZMailboxHandleMailboxDeviceConfigurationClass
	_VZMailboxHandleMailboxDeviceConfigurationClassOnce sync.Once
)

func getVZMailboxHandleMailboxDeviceConfigurationClass() VZMailboxHandleMailboxDeviceConfigurationClass {
	_VZMailboxHandleMailboxDeviceConfigurationClassOnce.Do(func() {
		_VZMailboxHandleMailboxDeviceConfigurationClass = VZMailboxHandleMailboxDeviceConfigurationClass{class: objc.GetClass("_VZMailboxHandleMailboxDeviceConfiguration")}
	})
	return _VZMailboxHandleMailboxDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMailboxHandleMailboxDeviceConfigurationClass returns the class object for _VZMailboxHandleMailboxDeviceConfiguration.
func GetVZMailboxHandleMailboxDeviceConfigurationClass() VZMailboxHandleMailboxDeviceConfigurationClass {
	return getVZMailboxHandleMailboxDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMailboxHandleMailboxDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMailboxHandleMailboxDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMailboxHandleMailboxDeviceConfigurationClass) Alloc() VZMailboxHandleMailboxDeviceConfiguration {
	rv := objc.SendIfResponds[VZMailboxHandleMailboxDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMailboxHandleMailboxDeviceConfiguration struct {
	VZMailboxDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMailboxHandleMailboxDeviceConfigurationFromID constructs a [VZMailboxHandleMailboxDeviceConfiguration] from an objc.ID.
func VZMailboxHandleMailboxDeviceConfigurationFromID(id objc.ID) VZMailboxHandleMailboxDeviceConfiguration {
	return VZMailboxHandleMailboxDeviceConfiguration{VZMailboxDeviceConfiguration: VZMailboxDeviceConfigurationFromID(id)}
}

// Ensure VZMailboxHandleMailboxDeviceConfiguration implements IVZMailboxHandleMailboxDeviceConfiguration.
var _ IVZMailboxHandleMailboxDeviceConfiguration = VZMailboxHandleMailboxDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMailboxHandleMailboxDeviceConfiguration] class.
type IVZMailboxHandleMailboxDeviceConfiguration interface {
	IVZMailboxDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMailboxHandleMailboxDeviceConfiguration) Init() VZMailboxHandleMailboxDeviceConfiguration {
	rv := objc.SendIfResponds[VZMailboxHandleMailboxDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMailboxHandleMailboxDeviceConfiguration) Autorelease() VZMailboxHandleMailboxDeviceConfiguration {
	rv := objc.SendIfResponds[VZMailboxHandleMailboxDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMailboxHandleMailboxDeviceConfiguration creates a new VZMailboxHandleMailboxDeviceConfiguration instance.
func NewVZMailboxHandleMailboxDeviceConfiguration() VZMailboxHandleMailboxDeviceConfiguration {
	class := getVZMailboxHandleMailboxDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMailboxHandleMailboxDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

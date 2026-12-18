// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtioGenericDeviceSpecificConfiguration] class.
var (
	_VZVirtioGenericDeviceSpecificConfigurationClass     VZVirtioGenericDeviceSpecificConfigurationClass
	_VZVirtioGenericDeviceSpecificConfigurationClassOnce sync.Once
)

func getVZVirtioGenericDeviceSpecificConfigurationClass() VZVirtioGenericDeviceSpecificConfigurationClass {
	_VZVirtioGenericDeviceSpecificConfigurationClassOnce.Do(func() {
		_VZVirtioGenericDeviceSpecificConfigurationClass = VZVirtioGenericDeviceSpecificConfigurationClass{class: objc.GetClass("_VZVirtioGenericDeviceSpecificConfiguration")}
	})
	return _VZVirtioGenericDeviceSpecificConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioGenericDeviceSpecificConfigurationClass returns the class object for _VZVirtioGenericDeviceSpecificConfiguration.
func GetVZVirtioGenericDeviceSpecificConfigurationClass() VZVirtioGenericDeviceSpecificConfigurationClass {
	return getVZVirtioGenericDeviceSpecificConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioGenericDeviceSpecificConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioGenericDeviceSpecificConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioGenericDeviceSpecificConfigurationClass) Alloc() VZVirtioGenericDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioGenericDeviceSpecificConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtioGenericDeviceSpecificConfiguration.InitWithConfigurationData]
//   - [VZVirtioGenericDeviceSpecificConfiguration.ConfigurationData]
type VZVirtioGenericDeviceSpecificConfiguration struct {
	VZVirtioDeviceSpecificConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioGenericDeviceSpecificConfigurationFromID constructs a [VZVirtioGenericDeviceSpecificConfiguration] from an objc.ID.
func VZVirtioGenericDeviceSpecificConfigurationFromID(id objc.ID) VZVirtioGenericDeviceSpecificConfiguration {
	return VZVirtioGenericDeviceSpecificConfiguration{VZVirtioDeviceSpecificConfiguration: VZVirtioDeviceSpecificConfigurationFromID(id)}
}

// Ensure VZVirtioGenericDeviceSpecificConfiguration implements IVZVirtioGenericDeviceSpecificConfiguration.
var _ IVZVirtioGenericDeviceSpecificConfiguration = VZVirtioGenericDeviceSpecificConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioGenericDeviceSpecificConfiguration] class.
//
// # Methods
//
//   - [IVZVirtioGenericDeviceSpecificConfiguration.InitWithConfigurationData]
//   - [IVZVirtioGenericDeviceSpecificConfiguration.ConfigurationData]
type IVZVirtioGenericDeviceSpecificConfiguration interface {
	IVZVirtioDeviceSpecificConfiguration

	// Topic: Methods

	InitWithConfigurationData(data objectivec.IObject) VZVirtioGenericDeviceSpecificConfiguration
	ConfigurationData() foundation.NSData
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioGenericDeviceSpecificConfiguration) Init() VZVirtioGenericDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioGenericDeviceSpecificConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioGenericDeviceSpecificConfiguration) Autorelease() VZVirtioGenericDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioGenericDeviceSpecificConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioGenericDeviceSpecificConfiguration creates a new VZVirtioGenericDeviceSpecificConfiguration instance.
func NewVZVirtioGenericDeviceSpecificConfiguration() VZVirtioGenericDeviceSpecificConfiguration {
	class := getVZVirtioGenericDeviceSpecificConfigurationClass()
	rv := objc.SendIfResponds[VZVirtioGenericDeviceSpecificConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVirtioGenericDeviceSpecificConfigurationWithConfigurationData(data objectivec.IObject) VZVirtioGenericDeviceSpecificConfiguration {
	instance := getVZVirtioGenericDeviceSpecificConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfigurationData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVirtioGenericDeviceSpecificConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfigurationData:"), data)
	return VZVirtioGenericDeviceSpecificConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioGenericDeviceSpecificConfiguration) InitWithConfigurationData(data objectivec.IObject) VZVirtioGenericDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioGenericDeviceSpecificConfiguration](v.ID, objc.Sel("initWithConfigurationData:"), data)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioGenericDeviceSpecificConfiguration) ConfigurationData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("configurationData"))
	return foundation.NSDataFromID(objc.ID(rv))
}

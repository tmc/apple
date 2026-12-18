// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZPCIPassthroughDeviceConfiguration] class.
var (
	_VZPCIPassthroughDeviceConfigurationClass     VZPCIPassthroughDeviceConfigurationClass
	_VZPCIPassthroughDeviceConfigurationClassOnce sync.Once
)

func getVZPCIPassthroughDeviceConfigurationClass() VZPCIPassthroughDeviceConfigurationClass {
	_VZPCIPassthroughDeviceConfigurationClassOnce.Do(func() {
		_VZPCIPassthroughDeviceConfigurationClass = VZPCIPassthroughDeviceConfigurationClass{class: objc.GetClass("_VZPCIPassthroughDeviceConfiguration")}
	})
	return _VZPCIPassthroughDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPCIPassthroughDeviceConfigurationClass returns the class object for _VZPCIPassthroughDeviceConfiguration.
func GetVZPCIPassthroughDeviceConfigurationClass() VZPCIPassthroughDeviceConfigurationClass {
	return getVZPCIPassthroughDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPCIPassthroughDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPCIPassthroughDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPCIPassthroughDeviceConfigurationClass) Alloc() VZPCIPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZPCIPassthroughDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZPCIPassthroughDeviceConfiguration.InitWithDomainBusDeviceFunction]
type VZPCIPassthroughDeviceConfiguration struct {
	VZPCIDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPCIPassthroughDeviceConfigurationFromID constructs a [VZPCIPassthroughDeviceConfiguration] from an objc.ID.
func VZPCIPassthroughDeviceConfigurationFromID(id objc.ID) VZPCIPassthroughDeviceConfiguration {
	return VZPCIPassthroughDeviceConfiguration{VZPCIDeviceConfiguration: VZPCIDeviceConfigurationFromID(id)}
}

// Ensure VZPCIPassthroughDeviceConfiguration implements IVZPCIPassthroughDeviceConfiguration.
var _ IVZPCIPassthroughDeviceConfiguration = VZPCIPassthroughDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPCIPassthroughDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZPCIPassthroughDeviceConfiguration.InitWithDomainBusDeviceFunction]
type IVZPCIPassthroughDeviceConfiguration interface {
	IVZPCIDeviceConfiguration

	// Topic: Methods

	InitWithDomainBusDeviceFunction(domain uint32, bus byte, device byte, function byte) VZPCIPassthroughDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZPCIPassthroughDeviceConfiguration) Init() VZPCIPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZPCIPassthroughDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPCIPassthroughDeviceConfiguration) Autorelease() VZPCIPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZPCIPassthroughDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPCIPassthroughDeviceConfiguration creates a new VZPCIPassthroughDeviceConfiguration instance.
func NewVZPCIPassthroughDeviceConfiguration() VZPCIPassthroughDeviceConfiguration {
	class := getVZPCIPassthroughDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZPCIPassthroughDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZPCIPassthroughDeviceConfigurationWithDomainBusDeviceFunction(domain uint32, bus byte, device byte, function byte) VZPCIPassthroughDeviceConfiguration {
	instance := getVZPCIPassthroughDeviceConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDomain:bus:device:function:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZPCIPassthroughDeviceConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDomain:bus:device:function:"), domain, bus, device, function)
	return VZPCIPassthroughDeviceConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPCIPassthroughDeviceConfiguration) InitWithDomainBusDeviceFunction(domain uint32, bus byte, device byte, function byte) VZPCIPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZPCIPassthroughDeviceConfiguration](v.ID, objc.Sel("initWithDomain:bus:device:function:"), domain, bus, device, function)
	return rv
}

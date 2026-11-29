// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtioDeviceSpecificConfiguration] class.
var (
	_VZVirtioDeviceSpecificConfigurationClass     VZVirtioDeviceSpecificConfigurationClass
	_VZVirtioDeviceSpecificConfigurationClassOnce sync.Once
)

func getVZVirtioDeviceSpecificConfigurationClass() VZVirtioDeviceSpecificConfigurationClass {
	_VZVirtioDeviceSpecificConfigurationClassOnce.Do(func() {
		_VZVirtioDeviceSpecificConfigurationClass = VZVirtioDeviceSpecificConfigurationClass{class: objc.GetClass("_VZVirtioDeviceSpecificConfiguration")}
	})
	return _VZVirtioDeviceSpecificConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioDeviceSpecificConfigurationClass returns the class object for _VZVirtioDeviceSpecificConfiguration.
func GetVZVirtioDeviceSpecificConfigurationClass() VZVirtioDeviceSpecificConfigurationClass {
	return getVZVirtioDeviceSpecificConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioDeviceSpecificConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioDeviceSpecificConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioDeviceSpecificConfigurationClass) Alloc() VZVirtioDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioDeviceSpecificConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtioDeviceSpecificConfiguration._init]
type VZVirtioDeviceSpecificConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioDeviceSpecificConfigurationFromID constructs a [VZVirtioDeviceSpecificConfiguration] from an objc.ID.
func VZVirtioDeviceSpecificConfigurationFromID(id objc.ID) VZVirtioDeviceSpecificConfiguration {
	return VZVirtioDeviceSpecificConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZVirtioDeviceSpecificConfiguration implements IVZVirtioDeviceSpecificConfiguration.
var _ IVZVirtioDeviceSpecificConfiguration = VZVirtioDeviceSpecificConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioDeviceSpecificConfiguration] class.
//
// # Methods
//
//   - [IVZVirtioDeviceSpecificConfiguration._init]
type IVZVirtioDeviceSpecificConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioDeviceSpecificConfiguration) Init() VZVirtioDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioDeviceSpecificConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioDeviceSpecificConfiguration) Autorelease() VZVirtioDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[VZVirtioDeviceSpecificConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioDeviceSpecificConfiguration creates a new VZVirtioDeviceSpecificConfiguration instance.
func NewVZVirtioDeviceSpecificConfiguration() VZVirtioDeviceSpecificConfiguration {
	class := getVZVirtioDeviceSpecificConfigurationClass()
	rv := objc.SendIfResponds[VZVirtioDeviceSpecificConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZVirtioDeviceSpecificConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

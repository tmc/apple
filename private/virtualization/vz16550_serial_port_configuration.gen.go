// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZ16550SerialPortConfiguration] class.
var (
	_VZ16550SerialPortConfigurationClass     VZ16550SerialPortConfigurationClass
	_VZ16550SerialPortConfigurationClassOnce sync.Once
)

func getVZ16550SerialPortConfigurationClass() VZ16550SerialPortConfigurationClass {
	_VZ16550SerialPortConfigurationClassOnce.Do(func() {
		_VZ16550SerialPortConfigurationClass = VZ16550SerialPortConfigurationClass{class: objc.GetClass("_VZ16550SerialPortConfiguration")}
	})
	return _VZ16550SerialPortConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZ16550SerialPortConfigurationClass returns the class object for _VZ16550SerialPortConfiguration.
func GetVZ16550SerialPortConfigurationClass() VZ16550SerialPortConfigurationClass {
	return getVZ16550SerialPortConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZ16550SerialPortConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZ16550SerialPortConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZ16550SerialPortConfigurationClass) Alloc() VZ16550SerialPortConfiguration {
	rv := objc.SendIfResponds[VZ16550SerialPortConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZ16550SerialPortConfiguration struct {
	publicapi.VZSerialPortConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZ16550SerialPortConfigurationFromID constructs a [VZ16550SerialPortConfiguration] from an objc.ID.
func VZ16550SerialPortConfigurationFromID(id objc.ID) VZ16550SerialPortConfiguration {
	return VZ16550SerialPortConfiguration{VZSerialPortConfiguration: publicapi.VZSerialPortConfigurationFromID(id)}
}

// Ensure VZ16550SerialPortConfiguration implements IVZ16550SerialPortConfiguration.
var _ IVZ16550SerialPortConfiguration = VZ16550SerialPortConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZ16550SerialPortConfiguration] class.
type IVZ16550SerialPortConfiguration interface {
	publicapi.IVZSerialPortConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZ16550SerialPortConfiguration) Init() VZ16550SerialPortConfiguration {
	rv := objc.SendIfResponds[VZ16550SerialPortConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZ16550SerialPortConfiguration) Autorelease() VZ16550SerialPortConfiguration {
	rv := objc.SendIfResponds[VZ16550SerialPortConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZ16550SerialPortConfiguration creates a new VZ16550SerialPortConfiguration instance.
func NewVZ16550SerialPortConfiguration() VZ16550SerialPortConfiguration {
	class := getVZ16550SerialPortConfigurationClass()
	rv := objc.SendIfResponds[VZ16550SerialPortConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

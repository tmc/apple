// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZPL011SerialPortConfiguration] class.
var (
	_VZPL011SerialPortConfigurationClass     VZPL011SerialPortConfigurationClass
	_VZPL011SerialPortConfigurationClassOnce sync.Once
)

func getVZPL011SerialPortConfigurationClass() VZPL011SerialPortConfigurationClass {
	_VZPL011SerialPortConfigurationClassOnce.Do(func() {
		_VZPL011SerialPortConfigurationClass = VZPL011SerialPortConfigurationClass{class: objc.GetClass("_VZPL011SerialPortConfiguration")}
	})
	return _VZPL011SerialPortConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPL011SerialPortConfigurationClass returns the class object for _VZPL011SerialPortConfiguration.
func GetVZPL011SerialPortConfigurationClass() VZPL011SerialPortConfigurationClass {
	return getVZPL011SerialPortConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPL011SerialPortConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPL011SerialPortConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPL011SerialPortConfigurationClass) Alloc() VZPL011SerialPortConfiguration {
	rv := objc.SendIfResponds[VZPL011SerialPortConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPL011SerialPortConfiguration struct {
	publicapi.VZSerialPortConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPL011SerialPortConfigurationFromID constructs a [VZPL011SerialPortConfiguration] from an objc.ID.
func VZPL011SerialPortConfigurationFromID(id objc.ID) VZPL011SerialPortConfiguration {
	return VZPL011SerialPortConfiguration{VZSerialPortConfiguration: publicapi.VZSerialPortConfigurationFromID(id)}
}

// Ensure VZPL011SerialPortConfiguration implements IVZPL011SerialPortConfiguration.
var _ IVZPL011SerialPortConfiguration = VZPL011SerialPortConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPL011SerialPortConfiguration] class.
type IVZPL011SerialPortConfiguration interface {
	publicapi.IVZSerialPortConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZPL011SerialPortConfiguration) Init() VZPL011SerialPortConfiguration {
	rv := objc.SendIfResponds[VZPL011SerialPortConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPL011SerialPortConfiguration) Autorelease() VZPL011SerialPortConfiguration {
	rv := objc.SendIfResponds[VZPL011SerialPortConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPL011SerialPortConfiguration creates a new VZPL011SerialPortConfiguration instance.
func NewVZPL011SerialPortConfiguration() VZPL011SerialPortConfiguration {
	class := getVZPL011SerialPortConfigurationClass()
	rv := objc.SendIfResponds[VZPL011SerialPortConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

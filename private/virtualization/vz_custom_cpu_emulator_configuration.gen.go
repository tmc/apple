// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VZCustomCPUEmulatorConfiguration] class.
var (
	_VZCustomCPUEmulatorConfigurationClass     VZCustomCPUEmulatorConfigurationClass
	_VZCustomCPUEmulatorConfigurationClassOnce sync.Once
)

func getVZCustomCPUEmulatorConfigurationClass() VZCustomCPUEmulatorConfigurationClass {
	_VZCustomCPUEmulatorConfigurationClassOnce.Do(func() {
		_VZCustomCPUEmulatorConfigurationClass = VZCustomCPUEmulatorConfigurationClass{class: objc.GetClass("_VZCustomCPUEmulatorConfiguration")}
	})
	return _VZCustomCPUEmulatorConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomCPUEmulatorConfigurationClass returns the class object for _VZCustomCPUEmulatorConfiguration.
func GetVZCustomCPUEmulatorConfigurationClass() VZCustomCPUEmulatorConfigurationClass {
	return getVZCustomCPUEmulatorConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomCPUEmulatorConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomCPUEmulatorConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomCPUEmulatorConfigurationClass) Alloc() VZCustomCPUEmulatorConfiguration {
	rv := objc.SendIfResponds[VZCustomCPUEmulatorConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomCPUEmulatorConfiguration.EmulatorURL]
//   - [VZCustomCPUEmulatorConfiguration.SetEmulatorURL]
//   - [VZCustomCPUEmulatorConfiguration.MemorySize]
//   - [VZCustomCPUEmulatorConfiguration.SetMemorySize]
//   - [VZCustomCPUEmulatorConfiguration.Options]
//   - [VZCustomCPUEmulatorConfiguration.SetOptions]
type VZCustomCPUEmulatorConfiguration struct {
	VZCPUEmulatorConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomCPUEmulatorConfigurationFromID constructs a [VZCustomCPUEmulatorConfiguration] from an objc.ID.
func VZCustomCPUEmulatorConfigurationFromID(id objc.ID) VZCustomCPUEmulatorConfiguration {
	return VZCustomCPUEmulatorConfiguration{VZCPUEmulatorConfiguration: VZCPUEmulatorConfigurationFromID(id)}
}

// Ensure VZCustomCPUEmulatorConfiguration implements IVZCustomCPUEmulatorConfiguration.
var _ IVZCustomCPUEmulatorConfiguration = VZCustomCPUEmulatorConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomCPUEmulatorConfiguration] class.
//
// # Methods
//
//   - [IVZCustomCPUEmulatorConfiguration.EmulatorURL]
//   - [IVZCustomCPUEmulatorConfiguration.SetEmulatorURL]
//   - [IVZCustomCPUEmulatorConfiguration.MemorySize]
//   - [IVZCustomCPUEmulatorConfiguration.SetMemorySize]
//   - [IVZCustomCPUEmulatorConfiguration.Options]
//   - [IVZCustomCPUEmulatorConfiguration.SetOptions]
type IVZCustomCPUEmulatorConfiguration interface {
	IVZCPUEmulatorConfiguration

	// Topic: Methods

	EmulatorURL() foundation.NSURL
	SetEmulatorURL(value foundation.NSURL)
	MemorySize() foundation.NSNumber
	SetMemorySize(value foundation.NSNumber)
	Options() string
	SetOptions(value string)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomCPUEmulatorConfiguration) Init() VZCustomCPUEmulatorConfiguration {
	rv := objc.SendIfResponds[VZCustomCPUEmulatorConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomCPUEmulatorConfiguration) Autorelease() VZCustomCPUEmulatorConfiguration {
	rv := objc.SendIfResponds[VZCustomCPUEmulatorConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomCPUEmulatorConfiguration creates a new VZCustomCPUEmulatorConfiguration instance.
func NewVZCustomCPUEmulatorConfiguration() VZCustomCPUEmulatorConfiguration {
	class := getVZCustomCPUEmulatorConfigurationClass()
	rv := objc.SendIfResponds[VZCustomCPUEmulatorConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomCPUEmulatorConfiguration) EmulatorURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("emulatorURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomCPUEmulatorConfiguration) SetEmulatorURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setEmulatorURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomCPUEmulatorConfiguration) MemorySize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("memorySize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomCPUEmulatorConfiguration) SetMemorySize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMemorySize:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomCPUEmulatorConfiguration) Options() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("options"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomCPUEmulatorConfiguration) SetOptions(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setOptions:"), objc.String(value))
}

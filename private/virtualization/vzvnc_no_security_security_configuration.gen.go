// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZVNCNoSecuritySecurityConfiguration] class.
var (
	_VZVNCNoSecuritySecurityConfigurationClass     VZVNCNoSecuritySecurityConfigurationClass
	_VZVNCNoSecuritySecurityConfigurationClassOnce sync.Once
)

func getVZVNCNoSecuritySecurityConfigurationClass() VZVNCNoSecuritySecurityConfigurationClass {
	_VZVNCNoSecuritySecurityConfigurationClassOnce.Do(func() {
		_VZVNCNoSecuritySecurityConfigurationClass = VZVNCNoSecuritySecurityConfigurationClass{class: objc.GetClass("_VZVNCNoSecuritySecurityConfiguration")}
	})
	return _VZVNCNoSecuritySecurityConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVNCNoSecuritySecurityConfigurationClass returns the class object for _VZVNCNoSecuritySecurityConfiguration.
func GetVZVNCNoSecuritySecurityConfigurationClass() VZVNCNoSecuritySecurityConfigurationClass {
	return getVZVNCNoSecuritySecurityConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVNCNoSecuritySecurityConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVNCNoSecuritySecurityConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVNCNoSecuritySecurityConfigurationClass) Alloc() VZVNCNoSecuritySecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCNoSecuritySecurityConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVNCNoSecuritySecurityConfiguration struct {
	VZVNCSecurityConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVNCNoSecuritySecurityConfigurationFromID constructs a [VZVNCNoSecuritySecurityConfiguration] from an objc.ID.
func VZVNCNoSecuritySecurityConfigurationFromID(id objc.ID) VZVNCNoSecuritySecurityConfiguration {
	return VZVNCNoSecuritySecurityConfiguration{VZVNCSecurityConfiguration: VZVNCSecurityConfigurationFromID(id)}
}

// Ensure VZVNCNoSecuritySecurityConfiguration implements IVZVNCNoSecuritySecurityConfiguration.
var _ IVZVNCNoSecuritySecurityConfiguration = VZVNCNoSecuritySecurityConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVNCNoSecuritySecurityConfiguration] class.
type IVZVNCNoSecuritySecurityConfiguration interface {
	IVZVNCSecurityConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVNCNoSecuritySecurityConfiguration) Init() VZVNCNoSecuritySecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCNoSecuritySecurityConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVNCNoSecuritySecurityConfiguration) Autorelease() VZVNCNoSecuritySecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCNoSecuritySecurityConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVNCNoSecuritySecurityConfiguration creates a new VZVNCNoSecuritySecurityConfiguration instance.
func NewVZVNCNoSecuritySecurityConfiguration() VZVNCNoSecuritySecurityConfiguration {
	class := getVZVNCNoSecuritySecurityConfigurationClass()
	rv := objc.SendIfResponds[VZVNCNoSecuritySecurityConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

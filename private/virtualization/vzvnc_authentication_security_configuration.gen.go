// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVNCAuthenticationSecurityConfiguration] class.
var (
	_VZVNCAuthenticationSecurityConfigurationClass     VZVNCAuthenticationSecurityConfigurationClass
	_VZVNCAuthenticationSecurityConfigurationClassOnce sync.Once
)

func getVZVNCAuthenticationSecurityConfigurationClass() VZVNCAuthenticationSecurityConfigurationClass {
	_VZVNCAuthenticationSecurityConfigurationClassOnce.Do(func() {
		_VZVNCAuthenticationSecurityConfigurationClass = VZVNCAuthenticationSecurityConfigurationClass{class: objc.GetClass("_VZVNCAuthenticationSecurityConfiguration")}
	})
	return _VZVNCAuthenticationSecurityConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVNCAuthenticationSecurityConfigurationClass returns the class object for _VZVNCAuthenticationSecurityConfiguration.
func GetVZVNCAuthenticationSecurityConfigurationClass() VZVNCAuthenticationSecurityConfigurationClass {
	return getVZVNCAuthenticationSecurityConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVNCAuthenticationSecurityConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVNCAuthenticationSecurityConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVNCAuthenticationSecurityConfigurationClass) Alloc() VZVNCAuthenticationSecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCAuthenticationSecurityConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVNCAuthenticationSecurityConfiguration.Password]
//   - [VZVNCAuthenticationSecurityConfiguration.InitWithPassword]
type VZVNCAuthenticationSecurityConfiguration struct {
	VZVNCSecurityConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVNCAuthenticationSecurityConfigurationFromID constructs a [VZVNCAuthenticationSecurityConfiguration] from an objc.ID.
func VZVNCAuthenticationSecurityConfigurationFromID(id objc.ID) VZVNCAuthenticationSecurityConfiguration {
	return VZVNCAuthenticationSecurityConfiguration{VZVNCSecurityConfiguration: VZVNCSecurityConfigurationFromID(id)}
}

// Ensure VZVNCAuthenticationSecurityConfiguration implements IVZVNCAuthenticationSecurityConfiguration.
var _ IVZVNCAuthenticationSecurityConfiguration = VZVNCAuthenticationSecurityConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVNCAuthenticationSecurityConfiguration] class.
//
// # Methods
//
//   - [IVZVNCAuthenticationSecurityConfiguration.Password]
//   - [IVZVNCAuthenticationSecurityConfiguration.InitWithPassword]
type IVZVNCAuthenticationSecurityConfiguration interface {
	IVZVNCSecurityConfiguration

	// Topic: Methods

	Password() string
	InitWithPassword(password objectivec.IObject) VZVNCAuthenticationSecurityConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVNCAuthenticationSecurityConfiguration) Init() VZVNCAuthenticationSecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCAuthenticationSecurityConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVNCAuthenticationSecurityConfiguration) Autorelease() VZVNCAuthenticationSecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCAuthenticationSecurityConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVNCAuthenticationSecurityConfiguration creates a new VZVNCAuthenticationSecurityConfiguration instance.
func NewVZVNCAuthenticationSecurityConfiguration() VZVNCAuthenticationSecurityConfiguration {
	class := getVZVNCAuthenticationSecurityConfigurationClass()
	rv := objc.SendIfResponds[VZVNCAuthenticationSecurityConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVNCAuthenticationSecurityConfigurationWithPassword(password objectivec.IObject) VZVNCAuthenticationSecurityConfiguration {
	instance := getVZVNCAuthenticationSecurityConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPassword:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVNCAuthenticationSecurityConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPassword:"), password)
	return VZVNCAuthenticationSecurityConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCAuthenticationSecurityConfiguration) InitWithPassword(password objectivec.IObject) VZVNCAuthenticationSecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCAuthenticationSecurityConfiguration](v.ID, objc.Sel("initWithPassword:"), password)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVNCAuthenticationSecurityConfiguration) Password() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("password"))
	return foundation.NSStringFromID(rv).String()
}

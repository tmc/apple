// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVNCSecurityConfiguration] class.
var (
	_VZVNCSecurityConfigurationClass     VZVNCSecurityConfigurationClass
	_VZVNCSecurityConfigurationClassOnce sync.Once
)

func getVZVNCSecurityConfigurationClass() VZVNCSecurityConfigurationClass {
	_VZVNCSecurityConfigurationClassOnce.Do(func() {
		_VZVNCSecurityConfigurationClass = VZVNCSecurityConfigurationClass{class: objc.GetClass("_VZVNCSecurityConfiguration")}
	})
	return _VZVNCSecurityConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVNCSecurityConfigurationClass returns the class object for _VZVNCSecurityConfiguration.
func GetVZVNCSecurityConfigurationClass() VZVNCSecurityConfigurationClass {
	return getVZVNCSecurityConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVNCSecurityConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVNCSecurityConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVNCSecurityConfigurationClass) Alloc() VZVNCSecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCSecurityConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVNCSecurityConfiguration._init]
type VZVNCSecurityConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVNCSecurityConfigurationFromID constructs a [VZVNCSecurityConfiguration] from an objc.ID.
func VZVNCSecurityConfigurationFromID(id objc.ID) VZVNCSecurityConfiguration {
	return VZVNCSecurityConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZVNCSecurityConfiguration implements IVZVNCSecurityConfiguration.
var _ IVZVNCSecurityConfiguration = VZVNCSecurityConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVNCSecurityConfiguration] class.
//
// # Methods
//
//   - [IVZVNCSecurityConfiguration._init]
type IVZVNCSecurityConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVNCSecurityConfiguration) Init() VZVNCSecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCSecurityConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVNCSecurityConfiguration) Autorelease() VZVNCSecurityConfiguration {
	rv := objc.SendIfResponds[VZVNCSecurityConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVNCSecurityConfiguration creates a new VZVNCSecurityConfiguration instance.
func NewVZVNCSecurityConfiguration() VZVNCSecurityConfiguration {
	class := getVZVNCSecurityConfigurationClass()
	rv := objc.SendIfResponds[VZVNCSecurityConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZVNCSecurityConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

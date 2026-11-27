// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZBiometricDeviceConfiguration] class.
var (
	_VZBiometricDeviceConfigurationClass     VZBiometricDeviceConfigurationClass
	_VZBiometricDeviceConfigurationClassOnce sync.Once
)

func getVZBiometricDeviceConfigurationClass() VZBiometricDeviceConfigurationClass {
	_VZBiometricDeviceConfigurationClassOnce.Do(func() {
		_VZBiometricDeviceConfigurationClass = VZBiometricDeviceConfigurationClass{class: objc.GetClass("_VZBiometricDeviceConfiguration")}
	})
	return _VZBiometricDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZBiometricDeviceConfigurationClass returns the class object for _VZBiometricDeviceConfiguration.
func GetVZBiometricDeviceConfigurationClass() VZBiometricDeviceConfigurationClass {
	return getVZBiometricDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZBiometricDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZBiometricDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZBiometricDeviceConfigurationClass) Alloc() VZBiometricDeviceConfiguration {
	rv := objc.SendIfResponds[VZBiometricDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZBiometricDeviceConfiguration._init]
//   - [VZBiometricDeviceConfiguration.DebugDescription]
//   - [VZBiometricDeviceConfiguration.Description]
//   - [VZBiometricDeviceConfiguration.Hash]
//   - [VZBiometricDeviceConfiguration.Superclass]
type VZBiometricDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZBiometricDeviceConfigurationFromID constructs a [VZBiometricDeviceConfiguration] from an objc.ID.
func VZBiometricDeviceConfigurationFromID(id objc.ID) VZBiometricDeviceConfiguration {
	return VZBiometricDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZBiometricDeviceConfiguration implements IVZBiometricDeviceConfiguration.
var _ IVZBiometricDeviceConfiguration = VZBiometricDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZBiometricDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZBiometricDeviceConfiguration._init]
//   - [IVZBiometricDeviceConfiguration.DebugDescription]
//   - [IVZBiometricDeviceConfiguration.Description]
//   - [IVZBiometricDeviceConfiguration.Hash]
//   - [IVZBiometricDeviceConfiguration.Superclass]
type IVZBiometricDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZBiometricDeviceConfiguration) Init() VZBiometricDeviceConfiguration {
	rv := objc.SendIfResponds[VZBiometricDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZBiometricDeviceConfiguration) Autorelease() VZBiometricDeviceConfiguration {
	rv := objc.SendIfResponds[VZBiometricDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZBiometricDeviceConfiguration creates a new VZBiometricDeviceConfiguration instance.
func NewVZBiometricDeviceConfiguration() VZBiometricDeviceConfiguration {
	class := getVZBiometricDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZBiometricDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZBiometricDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBiometricDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBiometricDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBiometricDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBiometricDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZPowerSourceDeviceConfiguration] class.
var (
	_VZPowerSourceDeviceConfigurationClass     VZPowerSourceDeviceConfigurationClass
	_VZPowerSourceDeviceConfigurationClassOnce sync.Once
)

func getVZPowerSourceDeviceConfigurationClass() VZPowerSourceDeviceConfigurationClass {
	_VZPowerSourceDeviceConfigurationClassOnce.Do(func() {
		_VZPowerSourceDeviceConfigurationClass = VZPowerSourceDeviceConfigurationClass{class: objc.GetClass("_VZPowerSourceDeviceConfiguration")}
	})
	return _VZPowerSourceDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPowerSourceDeviceConfigurationClass returns the class object for _VZPowerSourceDeviceConfiguration.
func GetVZPowerSourceDeviceConfigurationClass() VZPowerSourceDeviceConfigurationClass {
	return getVZPowerSourceDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPowerSourceDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPowerSourceDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPowerSourceDeviceConfigurationClass) Alloc() VZPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZPowerSourceDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZPowerSourceDeviceConfiguration._init]
//   - [VZPowerSourceDeviceConfiguration.MakePowerSourceDeviceForVirtualMachinePowerSourceDeviceIndex]
//   - [VZPowerSourceDeviceConfiguration.DebugDescription]
//   - [VZPowerSourceDeviceConfiguration.Description]
//   - [VZPowerSourceDeviceConfiguration.Hash]
//   - [VZPowerSourceDeviceConfiguration.Superclass]
type VZPowerSourceDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPowerSourceDeviceConfigurationFromID constructs a [VZPowerSourceDeviceConfiguration] from an objc.ID.
func VZPowerSourceDeviceConfigurationFromID(id objc.ID) VZPowerSourceDeviceConfiguration {
	return VZPowerSourceDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZPowerSourceDeviceConfiguration implements IVZPowerSourceDeviceConfiguration.
var _ IVZPowerSourceDeviceConfiguration = VZPowerSourceDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPowerSourceDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZPowerSourceDeviceConfiguration._init]
//   - [IVZPowerSourceDeviceConfiguration.MakePowerSourceDeviceForVirtualMachinePowerSourceDeviceIndex]
//   - [IVZPowerSourceDeviceConfiguration.DebugDescription]
//   - [IVZPowerSourceDeviceConfiguration.Description]
//   - [IVZPowerSourceDeviceConfiguration.Hash]
//   - [IVZPowerSourceDeviceConfiguration.Superclass]
type IVZPowerSourceDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
	MakePowerSourceDeviceForVirtualMachinePowerSourceDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZPowerSourceDeviceConfiguration) Init() VZPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZPowerSourceDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPowerSourceDeviceConfiguration) Autorelease() VZPowerSourceDeviceConfiguration {
	rv := objc.SendIfResponds[VZPowerSourceDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPowerSourceDeviceConfiguration creates a new VZPowerSourceDeviceConfiguration instance.
func NewVZPowerSourceDeviceConfiguration() VZPowerSourceDeviceConfiguration {
	class := getVZPowerSourceDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZPowerSourceDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZPowerSourceDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPowerSourceDeviceConfiguration) MakePowerSourceDeviceForVirtualMachinePowerSourceDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makePowerSourceDeviceForVirtualMachine:powerSourceDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPowerSourceDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPowerSourceDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPowerSourceDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPowerSourceDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZAcceleratorDeviceConfiguration] class.
var (
	_VZAcceleratorDeviceConfigurationClass     VZAcceleratorDeviceConfigurationClass
	_VZAcceleratorDeviceConfigurationClassOnce sync.Once
)

func getVZAcceleratorDeviceConfigurationClass() VZAcceleratorDeviceConfigurationClass {
	_VZAcceleratorDeviceConfigurationClassOnce.Do(func() {
		_VZAcceleratorDeviceConfigurationClass = VZAcceleratorDeviceConfigurationClass{class: objc.GetClass("_VZAcceleratorDeviceConfiguration")}
	})
	return _VZAcceleratorDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZAcceleratorDeviceConfigurationClass returns the class object for _VZAcceleratorDeviceConfiguration.
func GetVZAcceleratorDeviceConfigurationClass() VZAcceleratorDeviceConfigurationClass {
	return getVZAcceleratorDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZAcceleratorDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZAcceleratorDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZAcceleratorDeviceConfigurationClass) Alloc() VZAcceleratorDeviceConfiguration {
	rv := objc.SendIfResponds[VZAcceleratorDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZAcceleratorDeviceConfiguration._init]
//   - [VZAcceleratorDeviceConfiguration.DebugDescription]
//   - [VZAcceleratorDeviceConfiguration.Description]
//   - [VZAcceleratorDeviceConfiguration.Hash]
//   - [VZAcceleratorDeviceConfiguration.Superclass]
type VZAcceleratorDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZAcceleratorDeviceConfigurationFromID constructs a [VZAcceleratorDeviceConfiguration] from an objc.ID.
func VZAcceleratorDeviceConfigurationFromID(id objc.ID) VZAcceleratorDeviceConfiguration {
	return VZAcceleratorDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZAcceleratorDeviceConfiguration implements IVZAcceleratorDeviceConfiguration.
var _ IVZAcceleratorDeviceConfiguration = VZAcceleratorDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZAcceleratorDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZAcceleratorDeviceConfiguration._init]
//   - [IVZAcceleratorDeviceConfiguration.DebugDescription]
//   - [IVZAcceleratorDeviceConfiguration.Description]
//   - [IVZAcceleratorDeviceConfiguration.Hash]
//   - [IVZAcceleratorDeviceConfiguration.Superclass]
type IVZAcceleratorDeviceConfiguration interface {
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
func (v VZAcceleratorDeviceConfiguration) Init() VZAcceleratorDeviceConfiguration {
	rv := objc.SendIfResponds[VZAcceleratorDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZAcceleratorDeviceConfiguration) Autorelease() VZAcceleratorDeviceConfiguration {
	rv := objc.SendIfResponds[VZAcceleratorDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZAcceleratorDeviceConfiguration creates a new VZAcceleratorDeviceConfiguration instance.
func NewVZAcceleratorDeviceConfiguration() VZAcceleratorDeviceConfiguration {
	class := getVZAcceleratorDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZAcceleratorDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZAcceleratorDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAcceleratorDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAcceleratorDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAcceleratorDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAcceleratorDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

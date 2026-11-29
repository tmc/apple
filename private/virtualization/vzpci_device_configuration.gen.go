// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZPCIDeviceConfiguration] class.
var (
	_VZPCIDeviceConfigurationClass     VZPCIDeviceConfigurationClass
	_VZPCIDeviceConfigurationClassOnce sync.Once
)

func getVZPCIDeviceConfigurationClass() VZPCIDeviceConfigurationClass {
	_VZPCIDeviceConfigurationClassOnce.Do(func() {
		_VZPCIDeviceConfigurationClass = VZPCIDeviceConfigurationClass{class: objc.GetClass("_VZPCIDeviceConfiguration")}
	})
	return _VZPCIDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPCIDeviceConfigurationClass returns the class object for _VZPCIDeviceConfiguration.
func GetVZPCIDeviceConfigurationClass() VZPCIDeviceConfigurationClass {
	return getVZPCIDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPCIDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPCIDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPCIDeviceConfigurationClass) Alloc() VZPCIDeviceConfiguration {
	rv := objc.SendIfResponds[VZPCIDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZPCIDeviceConfiguration._init]
//   - [VZPCIDeviceConfiguration.DebugDescription]
//   - [VZPCIDeviceConfiguration.Description]
//   - [VZPCIDeviceConfiguration.Hash]
//   - [VZPCIDeviceConfiguration.Superclass]
type VZPCIDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPCIDeviceConfigurationFromID constructs a [VZPCIDeviceConfiguration] from an objc.ID.
func VZPCIDeviceConfigurationFromID(id objc.ID) VZPCIDeviceConfiguration {
	return VZPCIDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZPCIDeviceConfiguration implements IVZPCIDeviceConfiguration.
var _ IVZPCIDeviceConfiguration = VZPCIDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPCIDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZPCIDeviceConfiguration._init]
//   - [IVZPCIDeviceConfiguration.DebugDescription]
//   - [IVZPCIDeviceConfiguration.Description]
//   - [IVZPCIDeviceConfiguration.Hash]
//   - [IVZPCIDeviceConfiguration.Superclass]
type IVZPCIDeviceConfiguration interface {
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
func (v VZPCIDeviceConfiguration) Init() VZPCIDeviceConfiguration {
	rv := objc.SendIfResponds[VZPCIDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPCIDeviceConfiguration) Autorelease() VZPCIDeviceConfiguration {
	rv := objc.SendIfResponds[VZPCIDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPCIDeviceConfiguration creates a new VZPCIDeviceConfiguration instance.
func NewVZPCIDeviceConfiguration() VZPCIDeviceConfiguration {
	class := getVZPCIDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZPCIDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZPCIDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPCIDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPCIDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPCIDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPCIDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

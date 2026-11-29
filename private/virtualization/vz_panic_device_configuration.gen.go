// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZPanicDeviceConfiguration] class.
var (
	_VZPanicDeviceConfigurationClass     VZPanicDeviceConfigurationClass
	_VZPanicDeviceConfigurationClassOnce sync.Once
)

func getVZPanicDeviceConfigurationClass() VZPanicDeviceConfigurationClass {
	_VZPanicDeviceConfigurationClassOnce.Do(func() {
		_VZPanicDeviceConfigurationClass = VZPanicDeviceConfigurationClass{class: objc.GetClass("_VZPanicDeviceConfiguration")}
	})
	return _VZPanicDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPanicDeviceConfigurationClass returns the class object for _VZPanicDeviceConfiguration.
func GetVZPanicDeviceConfigurationClass() VZPanicDeviceConfigurationClass {
	return getVZPanicDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPanicDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPanicDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPanicDeviceConfigurationClass) Alloc() VZPanicDeviceConfiguration {
	rv := objc.SendIfResponds[VZPanicDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZPanicDeviceConfiguration._init]
//   - [VZPanicDeviceConfiguration.DebugDescription]
//   - [VZPanicDeviceConfiguration.Description]
//   - [VZPanicDeviceConfiguration.Hash]
//   - [VZPanicDeviceConfiguration.Superclass]
type VZPanicDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPanicDeviceConfigurationFromID constructs a [VZPanicDeviceConfiguration] from an objc.ID.
func VZPanicDeviceConfigurationFromID(id objc.ID) VZPanicDeviceConfiguration {
	return VZPanicDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZPanicDeviceConfiguration implements IVZPanicDeviceConfiguration.
var _ IVZPanicDeviceConfiguration = VZPanicDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPanicDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZPanicDeviceConfiguration._init]
//   - [IVZPanicDeviceConfiguration.DebugDescription]
//   - [IVZPanicDeviceConfiguration.Description]
//   - [IVZPanicDeviceConfiguration.Hash]
//   - [IVZPanicDeviceConfiguration.Superclass]
type IVZPanicDeviceConfiguration interface {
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
func (v VZPanicDeviceConfiguration) Init() VZPanicDeviceConfiguration {
	rv := objc.SendIfResponds[VZPanicDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPanicDeviceConfiguration) Autorelease() VZPanicDeviceConfiguration {
	rv := objc.SendIfResponds[VZPanicDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPanicDeviceConfiguration creates a new VZPanicDeviceConfiguration instance.
func NewVZPanicDeviceConfiguration() VZPanicDeviceConfiguration {
	class := getVZPanicDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZPanicDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZPanicDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPanicDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPanicDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPanicDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPanicDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

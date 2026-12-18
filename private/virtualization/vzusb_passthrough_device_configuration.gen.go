// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZUSBPassthroughDeviceConfiguration] class.
var (
	_VZUSBPassthroughDeviceConfigurationClass     VZUSBPassthroughDeviceConfigurationClass
	_VZUSBPassthroughDeviceConfigurationClassOnce sync.Once
)

func getVZUSBPassthroughDeviceConfigurationClass() VZUSBPassthroughDeviceConfigurationClass {
	_VZUSBPassthroughDeviceConfigurationClassOnce.Do(func() {
		_VZUSBPassthroughDeviceConfigurationClass = VZUSBPassthroughDeviceConfigurationClass{class: objc.GetClass("_VZUSBPassthroughDeviceConfiguration")}
		// macOS 27 promotes this USB class to the public framework.
		if _VZUSBPassthroughDeviceConfigurationClass.class == 0 {
			_VZUSBPassthroughDeviceConfigurationClass.class = objc.GetClass("VZUSBPassthroughDeviceConfiguration")
		}
	})
	return _VZUSBPassthroughDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUSBPassthroughDeviceConfigurationClass returns the class object for _VZUSBPassthroughDeviceConfiguration.
// If the private class is absent, it returns the public macOS 27 class.
// The public class requires a designated initializer.
func GetVZUSBPassthroughDeviceConfigurationClass() VZUSBPassthroughDeviceConfigurationClass {
	return getVZUSBPassthroughDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBPassthroughDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUSBPassthroughDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUSBPassthroughDeviceConfigurationClass) Alloc() VZUSBPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZUSBPassthroughDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZUSBPassthroughDeviceConfiguration.Accessory]
//   - [VZUSBPassthroughDeviceConfiguration.IsDuplicateConfiguration]
//   - [VZUSBPassthroughDeviceConfiguration.MakeUSBDeviceWithVirtualMachine]
//   - [VZUSBPassthroughDeviceConfiguration.InitWithDevice]
//   - [VZUSBPassthroughDeviceConfiguration.DebugDescription]
//   - [VZUSBPassthroughDeviceConfiguration.Description]
//   - [VZUSBPassthroughDeviceConfiguration.Hash]
//   - [VZUSBPassthroughDeviceConfiguration.Signature]
//   - [VZUSBPassthroughDeviceConfiguration.Superclass]
//   - [VZUSBPassthroughDeviceConfiguration.Uuid]
//   - [VZUSBPassthroughDeviceConfiguration.SetUuid]
type VZUSBPassthroughDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBPassthroughDeviceConfigurationFromID constructs a [VZUSBPassthroughDeviceConfiguration] from an objc.ID.
func VZUSBPassthroughDeviceConfigurationFromID(id objc.ID) VZUSBPassthroughDeviceConfiguration {
	return VZUSBPassthroughDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZUSBPassthroughDeviceConfiguration implements IVZUSBPassthroughDeviceConfiguration.
var _ IVZUSBPassthroughDeviceConfiguration = VZUSBPassthroughDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUSBPassthroughDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZUSBPassthroughDeviceConfiguration.Accessory]
//   - [IVZUSBPassthroughDeviceConfiguration.IsDuplicateConfiguration]
//   - [IVZUSBPassthroughDeviceConfiguration.MakeUSBDeviceWithVirtualMachine]
//   - [IVZUSBPassthroughDeviceConfiguration.InitWithDevice]
//   - [IVZUSBPassthroughDeviceConfiguration.DebugDescription]
//   - [IVZUSBPassthroughDeviceConfiguration.Description]
//   - [IVZUSBPassthroughDeviceConfiguration.Hash]
//   - [IVZUSBPassthroughDeviceConfiguration.Signature]
//   - [IVZUSBPassthroughDeviceConfiguration.Superclass]
//   - [IVZUSBPassthroughDeviceConfiguration.Uuid]
//   - [IVZUSBPassthroughDeviceConfiguration.SetUuid]
type IVZUSBPassthroughDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	Accessory() objectivec.IObject
	IsDuplicateConfiguration(configuration objectivec.IObject) bool
	MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject
	InitWithDevice(device objectivec.IObject) VZUSBPassthroughDeviceConfiguration
	DebugDescription() string
	Description() string
	Hash() uint64
	Signature() foundation.NSData
	Superclass() objc.Class
	Uuid() foundation.NSUUID
	SetUuid(value foundation.NSUUID)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
// It returns a zero value when the private class is absent.
func (v VZUSBPassthroughDeviceConfiguration) Init() VZUSBPassthroughDeviceConfiguration {
	// The public class declares -init unavailable.
	if objc.GetClass("_VZUSBPassthroughDeviceConfiguration") == 0 {
		return VZUSBPassthroughDeviceConfiguration{}
	}
	rv := objc.SendIfResponds[VZUSBPassthroughDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUSBPassthroughDeviceConfiguration) Autorelease() VZUSBPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZUSBPassthroughDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBPassthroughDeviceConfiguration creates a new VZUSBPassthroughDeviceConfiguration instance.
// It returns a zero value when the private class is absent.
func NewVZUSBPassthroughDeviceConfiguration() VZUSBPassthroughDeviceConfiguration {
	// The public class declares +new unavailable.
	if objc.GetClass("_VZUSBPassthroughDeviceConfiguration") == 0 {
		return VZUSBPassthroughDeviceConfiguration{}
	}
	class := getVZUSBPassthroughDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZUSBPassthroughDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZUSBPassthroughDeviceConfigurationWithDevice(device objectivec.IObject) VZUSBPassthroughDeviceConfiguration {
	instance := getVZUSBPassthroughDeviceConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZUSBPassthroughDeviceConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return VZUSBPassthroughDeviceConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) Accessory() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("accessory"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) IsDuplicateConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDuplicateConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeUSBDeviceWithVirtualMachine:"), machine)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) InitWithDevice(device objectivec.IObject) VZUSBPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZUSBPassthroughDeviceConfiguration](v.ID, objc.Sel("initWithDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) Signature() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("signature"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDeviceConfiguration) SetUuid(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUuid:"), value)
}

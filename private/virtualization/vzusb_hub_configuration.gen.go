// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZUSBHubConfiguration] class.
var (
	_VZUSBHubConfigurationClass     VZUSBHubConfigurationClass
	_VZUSBHubConfigurationClassOnce sync.Once
)

func getVZUSBHubConfigurationClass() VZUSBHubConfigurationClass {
	_VZUSBHubConfigurationClassOnce.Do(func() {
		_VZUSBHubConfigurationClass = VZUSBHubConfigurationClass{class: objc.GetClass("_VZUSBHubConfiguration")}
	})
	return _VZUSBHubConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUSBHubConfigurationClass returns the class object for _VZUSBHubConfiguration.
func GetVZUSBHubConfigurationClass() VZUSBHubConfigurationClass {
	return getVZUSBHubConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBHubConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUSBHubConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUSBHubConfigurationClass) Alloc() VZUSBHubConfiguration {
	rv := objc.SendIfResponds[VZUSBHubConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZUSBHubConfiguration.IsDuplicateConfiguration]
//   - [VZUSBHubConfiguration.MakeUSBDeviceWithVirtualMachine]
//   - [VZUSBHubConfiguration.DebugDescription]
//   - [VZUSBHubConfiguration.Description]
//   - [VZUSBHubConfiguration.Hash]
//   - [VZUSBHubConfiguration.Signature]
//   - [VZUSBHubConfiguration.Superclass]
//   - [VZUSBHubConfiguration.Uuid]
//   - [VZUSBHubConfiguration.SetUuid]
type VZUSBHubConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBHubConfigurationFromID constructs a [VZUSBHubConfiguration] from an objc.ID.
func VZUSBHubConfigurationFromID(id objc.ID) VZUSBHubConfiguration {
	return VZUSBHubConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZUSBHubConfiguration implements IVZUSBHubConfiguration.
var _ IVZUSBHubConfiguration = VZUSBHubConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUSBHubConfiguration] class.
//
// # Methods
//
//   - [IVZUSBHubConfiguration.IsDuplicateConfiguration]
//   - [IVZUSBHubConfiguration.MakeUSBDeviceWithVirtualMachine]
//   - [IVZUSBHubConfiguration.DebugDescription]
//   - [IVZUSBHubConfiguration.Description]
//   - [IVZUSBHubConfiguration.Hash]
//   - [IVZUSBHubConfiguration.Signature]
//   - [IVZUSBHubConfiguration.Superclass]
//   - [IVZUSBHubConfiguration.Uuid]
//   - [IVZUSBHubConfiguration.SetUuid]
type IVZUSBHubConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	IsDuplicateConfiguration(configuration objectivec.IObject) bool
	MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject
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
func (v VZUSBHubConfiguration) Init() VZUSBHubConfiguration {
	rv := objc.SendIfResponds[VZUSBHubConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUSBHubConfiguration) Autorelease() VZUSBHubConfiguration {
	rv := objc.SendIfResponds[VZUSBHubConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBHubConfiguration creates a new VZUSBHubConfiguration instance.
func NewVZUSBHubConfiguration() VZUSBHubConfiguration {
	class := getVZUSBHubConfigurationClass()
	rv := objc.SendIfResponds[VZUSBHubConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) IsDuplicateConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDuplicateConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeUSBDeviceWithVirtualMachine:"), machine)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) Signature() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("signature"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHubConfiguration) SetUuid(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUuid:"), value)
}

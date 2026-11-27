// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMultiTouchDeviceConfiguration] class.
var (
	_VZMultiTouchDeviceConfigurationClass     VZMultiTouchDeviceConfigurationClass
	_VZMultiTouchDeviceConfigurationClassOnce sync.Once
)

func getVZMultiTouchDeviceConfigurationClass() VZMultiTouchDeviceConfigurationClass {
	_VZMultiTouchDeviceConfigurationClassOnce.Do(func() {
		_VZMultiTouchDeviceConfigurationClass = VZMultiTouchDeviceConfigurationClass{class: objc.GetClass("_VZMultiTouchDeviceConfiguration")}
	})
	return _VZMultiTouchDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMultiTouchDeviceConfigurationClass returns the class object for _VZMultiTouchDeviceConfiguration.
func GetVZMultiTouchDeviceConfigurationClass() VZMultiTouchDeviceConfigurationClass {
	return getVZMultiTouchDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMultiTouchDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMultiTouchDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMultiTouchDeviceConfigurationClass) Alloc() VZMultiTouchDeviceConfiguration {
	rv := objc.SendIfResponds[VZMultiTouchDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMultiTouchDeviceConfiguration._init]
//   - [VZMultiTouchDeviceConfiguration.AssociationIdentifier]
//   - [VZMultiTouchDeviceConfiguration.SetAssociationIdentifier]
//   - [VZMultiTouchDeviceConfiguration.MakeMultiTouchDeviceForVirtualMachineMultiTouchDeviceIndex]
//   - [VZMultiTouchDeviceConfiguration.DebugDescription]
//   - [VZMultiTouchDeviceConfiguration.Description]
//   - [VZMultiTouchDeviceConfiguration.Hash]
//   - [VZMultiTouchDeviceConfiguration.Superclass]
type VZMultiTouchDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMultiTouchDeviceConfigurationFromID constructs a [VZMultiTouchDeviceConfiguration] from an objc.ID.
func VZMultiTouchDeviceConfigurationFromID(id objc.ID) VZMultiTouchDeviceConfiguration {
	return VZMultiTouchDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZMultiTouchDeviceConfiguration implements IVZMultiTouchDeviceConfiguration.
var _ IVZMultiTouchDeviceConfiguration = VZMultiTouchDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMultiTouchDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZMultiTouchDeviceConfiguration._init]
//   - [IVZMultiTouchDeviceConfiguration.AssociationIdentifier]
//   - [IVZMultiTouchDeviceConfiguration.SetAssociationIdentifier]
//   - [IVZMultiTouchDeviceConfiguration.MakeMultiTouchDeviceForVirtualMachineMultiTouchDeviceIndex]
//   - [IVZMultiTouchDeviceConfiguration.DebugDescription]
//   - [IVZMultiTouchDeviceConfiguration.Description]
//   - [IVZMultiTouchDeviceConfiguration.Hash]
//   - [IVZMultiTouchDeviceConfiguration.Superclass]
type IVZMultiTouchDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
	AssociationIdentifier() foundation.NSUUID
	SetAssociationIdentifier(value foundation.NSUUID)
	MakeMultiTouchDeviceForVirtualMachineMultiTouchDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMultiTouchDeviceConfiguration) Init() VZMultiTouchDeviceConfiguration {
	rv := objc.SendIfResponds[VZMultiTouchDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMultiTouchDeviceConfiguration) Autorelease() VZMultiTouchDeviceConfiguration {
	rv := objc.SendIfResponds[VZMultiTouchDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMultiTouchDeviceConfiguration creates a new VZMultiTouchDeviceConfiguration instance.
func NewVZMultiTouchDeviceConfiguration() VZMultiTouchDeviceConfiguration {
	class := getVZMultiTouchDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMultiTouchDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZMultiTouchDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDeviceConfiguration) MakeMultiTouchDeviceForVirtualMachineMultiTouchDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeMultiTouchDeviceForVirtualMachine:multiTouchDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDeviceConfiguration) AssociationIdentifier() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("associationIdentifier"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDeviceConfiguration) SetAssociationIdentifier(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAssociationIdentifier:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

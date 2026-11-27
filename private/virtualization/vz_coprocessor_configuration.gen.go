// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCoprocessorConfiguration] class.
var (
	_VZCoprocessorConfigurationClass     VZCoprocessorConfigurationClass
	_VZCoprocessorConfigurationClassOnce sync.Once
)

func getVZCoprocessorConfigurationClass() VZCoprocessorConfigurationClass {
	_VZCoprocessorConfigurationClassOnce.Do(func() {
		_VZCoprocessorConfigurationClass = VZCoprocessorConfigurationClass{class: objc.GetClass("_VZCoprocessorConfiguration")}
	})
	return _VZCoprocessorConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCoprocessorConfigurationClass returns the class object for _VZCoprocessorConfiguration.
func GetVZCoprocessorConfigurationClass() VZCoprocessorConfigurationClass {
	return getVZCoprocessorConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCoprocessorConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCoprocessorConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCoprocessorConfigurationClass) Alloc() VZCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZCoprocessorConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCoprocessorConfiguration._init]
//   - [VZCoprocessorConfiguration.MakeCoprocessorForVirtualMachineCoprocessorIndex]
//   - [VZCoprocessorConfiguration.DebugDescription]
//   - [VZCoprocessorConfiguration.Description]
//   - [VZCoprocessorConfiguration.Hash]
//   - [VZCoprocessorConfiguration.Superclass]
type VZCoprocessorConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCoprocessorConfigurationFromID constructs a [VZCoprocessorConfiguration] from an objc.ID.
func VZCoprocessorConfigurationFromID(id objc.ID) VZCoprocessorConfiguration {
	return VZCoprocessorConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZCoprocessorConfiguration implements IVZCoprocessorConfiguration.
var _ IVZCoprocessorConfiguration = VZCoprocessorConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCoprocessorConfiguration] class.
//
// # Methods
//
//   - [IVZCoprocessorConfiguration._init]
//   - [IVZCoprocessorConfiguration.MakeCoprocessorForVirtualMachineCoprocessorIndex]
//   - [IVZCoprocessorConfiguration.DebugDescription]
//   - [IVZCoprocessorConfiguration.Description]
//   - [IVZCoprocessorConfiguration.Hash]
//   - [IVZCoprocessorConfiguration.Superclass]
type IVZCoprocessorConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
	MakeCoprocessorForVirtualMachineCoprocessorIndex(machine objectivec.IObject, index uint64) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCoprocessorConfiguration) Init() VZCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZCoprocessorConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCoprocessorConfiguration) Autorelease() VZCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZCoprocessorConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCoprocessorConfiguration creates a new VZCoprocessorConfiguration instance.
func NewVZCoprocessorConfiguration() VZCoprocessorConfiguration {
	class := getVZCoprocessorConfigurationClass()
	rv := objc.SendIfResponds[VZCoprocessorConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZCoprocessorConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCoprocessorConfiguration) MakeCoprocessorForVirtualMachineCoprocessorIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeCoprocessorForVirtualMachine:coprocessorIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCoprocessorConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCoprocessorConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCoprocessorConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCoprocessorConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

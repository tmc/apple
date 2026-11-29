// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZDebugStubConfiguration] class.
var (
	_VZDebugStubConfigurationClass     VZDebugStubConfigurationClass
	_VZDebugStubConfigurationClassOnce sync.Once
)

func getVZDebugStubConfigurationClass() VZDebugStubConfigurationClass {
	_VZDebugStubConfigurationClassOnce.Do(func() {
		_VZDebugStubConfigurationClass = VZDebugStubConfigurationClass{class: objc.GetClass("_VZDebugStubConfiguration")}
	})
	return _VZDebugStubConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZDebugStubConfigurationClass returns the class object for _VZDebugStubConfiguration.
func GetVZDebugStubConfigurationClass() VZDebugStubConfigurationClass {
	return getVZDebugStubConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZDebugStubConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZDebugStubConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZDebugStubConfigurationClass) Alloc() VZDebugStubConfiguration {
	rv := objc.SendIfResponds[VZDebugStubConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZDebugStubConfiguration._init]
//   - [VZDebugStubConfiguration.MakeDebugStubForCoprocessor]
//   - [VZDebugStubConfiguration.MakeDebugStubForVirtualMachine]
//   - [VZDebugStubConfiguration.DebugDescription]
//   - [VZDebugStubConfiguration.Description]
//   - [VZDebugStubConfiguration.Hash]
//   - [VZDebugStubConfiguration.Superclass]
type VZDebugStubConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDebugStubConfigurationFromID constructs a [VZDebugStubConfiguration] from an objc.ID.
func VZDebugStubConfigurationFromID(id objc.ID) VZDebugStubConfiguration {
	return VZDebugStubConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZDebugStubConfiguration implements IVZDebugStubConfiguration.
var _ IVZDebugStubConfiguration = VZDebugStubConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZDebugStubConfiguration] class.
//
// # Methods
//
//   - [IVZDebugStubConfiguration._init]
//   - [IVZDebugStubConfiguration.MakeDebugStubForCoprocessor]
//   - [IVZDebugStubConfiguration.MakeDebugStubForVirtualMachine]
//   - [IVZDebugStubConfiguration.DebugDescription]
//   - [IVZDebugStubConfiguration.Description]
//   - [IVZDebugStubConfiguration.Hash]
//   - [IVZDebugStubConfiguration.Superclass]
type IVZDebugStubConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
	MakeDebugStubForCoprocessor() objectivec.IObject
	MakeDebugStubForVirtualMachine(machine objectivec.IObject) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZDebugStubConfiguration) Init() VZDebugStubConfiguration {
	rv := objc.SendIfResponds[VZDebugStubConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZDebugStubConfiguration) Autorelease() VZDebugStubConfiguration {
	rv := objc.SendIfResponds[VZDebugStubConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZDebugStubConfiguration creates a new VZDebugStubConfiguration instance.
func NewVZDebugStubConfiguration() VZDebugStubConfiguration {
	class := getVZDebugStubConfigurationClass()
	rv := objc.SendIfResponds[VZDebugStubConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZDebugStubConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDebugStubConfiguration) MakeDebugStubForCoprocessor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeDebugStubForCoprocessor"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDebugStubConfiguration) MakeDebugStubForVirtualMachine(machine objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeDebugStubForVirtualMachine:"), machine)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDebugStubConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDebugStubConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDebugStubConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDebugStubConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZHIDDeviceConfiguration] class.
var (
	_VZHIDDeviceConfigurationClass     VZHIDDeviceConfigurationClass
	_VZHIDDeviceConfigurationClassOnce sync.Once
)

func getVZHIDDeviceConfigurationClass() VZHIDDeviceConfigurationClass {
	_VZHIDDeviceConfigurationClassOnce.Do(func() {
		_VZHIDDeviceConfigurationClass = VZHIDDeviceConfigurationClass{class: objc.GetClass("_VZHIDDeviceConfiguration")}
	})
	return _VZHIDDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZHIDDeviceConfigurationClass returns the class object for _VZHIDDeviceConfiguration.
func GetVZHIDDeviceConfigurationClass() VZHIDDeviceConfigurationClass {
	return getVZHIDDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZHIDDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZHIDDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZHIDDeviceConfigurationClass) Alloc() VZHIDDeviceConfiguration {
	rv := objc.SendIfResponds[VZHIDDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZHIDDeviceConfiguration._hidDevice]
//   - [VZHIDDeviceConfiguration._init]
//   - [VZHIDDeviceConfiguration.MakeHIDDeviceForVirtualMachineHidDeviceIndex]
//   - [VZHIDDeviceConfiguration.DebugDescription]
//   - [VZHIDDeviceConfiguration.Description]
//   - [VZHIDDeviceConfiguration.Hash]
//   - [VZHIDDeviceConfiguration.Superclass]
type VZHIDDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZHIDDeviceConfigurationFromID constructs a [VZHIDDeviceConfiguration] from an objc.ID.
func VZHIDDeviceConfigurationFromID(id objc.ID) VZHIDDeviceConfiguration {
	return VZHIDDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZHIDDeviceConfiguration implements IVZHIDDeviceConfiguration.
var _ IVZHIDDeviceConfiguration = VZHIDDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZHIDDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZHIDDeviceConfiguration._hidDevice]
//   - [IVZHIDDeviceConfiguration._init]
//   - [IVZHIDDeviceConfiguration.MakeHIDDeviceForVirtualMachineHidDeviceIndex]
//   - [IVZHIDDeviceConfiguration.DebugDescription]
//   - [IVZHIDDeviceConfiguration.Description]
//   - [IVZHIDDeviceConfiguration.Hash]
//   - [IVZHIDDeviceConfiguration.Superclass]
type IVZHIDDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_hidDevice() AvpHidGenericDevice
	_init() objectivec.IObject
	MakeHIDDeviceForVirtualMachineHidDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZHIDDeviceConfiguration) Init() VZHIDDeviceConfiguration {
	rv := objc.SendIfResponds[VZHIDDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZHIDDeviceConfiguration) Autorelease() VZHIDDeviceConfiguration {
	rv := objc.SendIfResponds[VZHIDDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZHIDDeviceConfiguration creates a new VZHIDDeviceConfiguration instance.
func NewVZHIDDeviceConfiguration() VZHIDDeviceConfiguration {
	class := getVZHIDDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZHIDDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZHIDDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDDeviceConfiguration) MakeHIDDeviceForVirtualMachineHidDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeHIDDeviceForVirtualMachine:hidDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

func (v VZHIDDeviceConfiguration) _hidDevice() AvpHidGenericDevice {
	rv := objc.SendIfResponds[AvpHidGenericDevice](v.ID, objc.Sel("_hidDevice"))
	return AvpHidGenericDevice(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHidDevice reports whether the receiver responds to the private selector _hidDevice.
func (v VZHIDDeviceConfiguration) CanHidDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_hidDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HidDevice is an exported wrapper for the private property _hidDevice.
func (v VZHIDDeviceConfiguration) HidDevice() (AvpHidGenericDevice, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_hidDevice")) {
		return AvpHidGenericDevice{}, &objc.UnrecognizedSelectorError{Selector: "_hidDevice"}
	}
	return v._hidDevice(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

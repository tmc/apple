// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZSerialPortConfiguration] class.
var (
	_VZSerialPortConfigurationClass     VZSerialPortConfigurationClass
	_VZSerialPortConfigurationClassOnce sync.Once
)

func getVZSerialPortConfigurationClass() VZSerialPortConfigurationClass {
	_VZSerialPortConfigurationClassOnce.Do(func() {
		_VZSerialPortConfigurationClass = VZSerialPortConfigurationClass{class: objc.GetClass("VZSerialPortConfiguration")}
	})
	return _VZSerialPortConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSerialPortConfigurationClass returns the class object for VZSerialPortConfiguration.
func GetVZSerialPortConfigurationClass() VZSerialPortConfigurationClass {
	return getVZSerialPortConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSerialPortConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSerialPortConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSerialPortConfiguration extends [publicapi.VZSerialPortConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZSerialPortConfiguration{VZSerialPortConfiguration: x}
//
// # Methods
//
//   - [VZSerialPortConfiguration._init]
//   - [VZSerialPortConfiguration.MakeSerialPortForVirtualMachineSerialPortIndex]
//   - [VZSerialPortConfiguration.Hash]
//   - [VZSerialPortConfiguration.Superclass]
type VZSerialPortConfiguration struct {
	publicapi.VZSerialPortConfiguration
}

var _ publicapi.IVZSerialPortConfiguration = VZSerialPortConfiguration{}

func (v VZSerialPortConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSerialPortConfiguration) MakeSerialPortForVirtualMachineSerialPortIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeSerialPortForVirtualMachine:serialPortIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZSerialPortConfigurationClass VZSerialPortConfigurationClass) SerialPortType() int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_VZSerialPortConfigurationClass.class), objc.Sel("serialPortType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSerialPortConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSerialPortConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

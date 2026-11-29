// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZAudioDevice] class.
var (
	_VZAudioDeviceClass     VZAudioDeviceClass
	_VZAudioDeviceClassOnce sync.Once
)

func getVZAudioDeviceClass() VZAudioDeviceClass {
	_VZAudioDeviceClassOnce.Do(func() {
		_VZAudioDeviceClass = VZAudioDeviceClass{class: objc.GetClass("_VZAudioDevice")}
	})
	return _VZAudioDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZAudioDeviceClass returns the class object for _VZAudioDevice.
func GetVZAudioDeviceClass() VZAudioDeviceClass {
	return getVZAudioDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZAudioDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZAudioDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZAudioDeviceClass) Alloc() VZAudioDevice {
	rv := objc.SendIfResponds[VZAudioDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZAudioDevice._initWithVirtualMachineAudioDeviceIndex]
type VZAudioDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZAudioDeviceFromID constructs a [VZAudioDevice] from an objc.ID.
func VZAudioDeviceFromID(id objc.ID) VZAudioDevice {
	return VZAudioDevice{objectivec.Object{ID: id}}
}

// Ensure VZAudioDevice implements IVZAudioDevice.
var _ IVZAudioDevice = VZAudioDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZAudioDevice] class.
//
// # Methods
//
//   - [IVZAudioDevice._initWithVirtualMachineAudioDeviceIndex]
type IVZAudioDevice interface {
	objectivec.IObject

	// Topic: Methods

	_initWithVirtualMachineAudioDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZAudioDevice) Init() VZAudioDevice {
	rv := objc.SendIfResponds[VZAudioDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZAudioDevice) Autorelease() VZAudioDevice {
	rv := objc.SendIfResponds[VZAudioDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZAudioDevice creates a new VZAudioDevice instance.
func NewVZAudioDevice() VZAudioDevice {
	class := getVZAudioDeviceClass()
	rv := objc.SendIfResponds[VZAudioDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZAudioDevice) _initWithVirtualMachineAudioDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithVirtualMachine:audioDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithVirtualMachineAudioDeviceIndex is an exported wrapper for the private method _initWithVirtualMachineAudioDeviceIndex.
func (v VZAudioDevice) InitWithVirtualMachineAudioDeviceIndex(machine objectivec.IObject, index uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:audioDeviceIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithVirtualMachine:audioDeviceIndex:"}
		return nil, err
	}
	return v._initWithVirtualMachineAudioDeviceIndex(machine, index), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithVirtualMachineAudioDeviceIndex reports whether the receiver responds to the private selector _initWithVirtualMachine:audioDeviceIndex:.
func (v VZAudioDevice) CanInitWithVirtualMachineAudioDeviceIndex() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:audioDeviceIndex:"))
}

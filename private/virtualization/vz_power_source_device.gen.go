// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZPowerSourceDevice] class.
var (
	_VZPowerSourceDeviceClass     VZPowerSourceDeviceClass
	_VZPowerSourceDeviceClassOnce sync.Once
)

func getVZPowerSourceDeviceClass() VZPowerSourceDeviceClass {
	_VZPowerSourceDeviceClassOnce.Do(func() {
		_VZPowerSourceDeviceClass = VZPowerSourceDeviceClass{class: objc.GetClass("_VZPowerSourceDevice")}
	})
	return _VZPowerSourceDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPowerSourceDeviceClass returns the class object for _VZPowerSourceDevice.
func GetVZPowerSourceDeviceClass() VZPowerSourceDeviceClass {
	return getVZPowerSourceDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPowerSourceDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPowerSourceDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPowerSourceDeviceClass) Alloc() VZPowerSourceDevice {
	rv := objc.SendIfResponds[VZPowerSourceDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZPowerSourceDevice._init]
type VZPowerSourceDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPowerSourceDeviceFromID constructs a [VZPowerSourceDevice] from an objc.ID.
func VZPowerSourceDeviceFromID(id objc.ID) VZPowerSourceDevice {
	return VZPowerSourceDevice{objectivec.Object{ID: id}}
}

// Ensure VZPowerSourceDevice implements IVZPowerSourceDevice.
var _ IVZPowerSourceDevice = VZPowerSourceDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPowerSourceDevice] class.
//
// # Methods
//
//   - [IVZPowerSourceDevice._init]
type IVZPowerSourceDevice interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZPowerSourceDevice) Init() VZPowerSourceDevice {
	rv := objc.SendIfResponds[VZPowerSourceDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPowerSourceDevice) Autorelease() VZPowerSourceDevice {
	rv := objc.SendIfResponds[VZPowerSourceDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPowerSourceDevice creates a new VZPowerSourceDevice instance.
func NewVZPowerSourceDevice() VZPowerSourceDevice {
	class := getVZPowerSourceDeviceClass()
	rv := objc.SendIfResponds[VZPowerSourceDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZPowerSourceDevice) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

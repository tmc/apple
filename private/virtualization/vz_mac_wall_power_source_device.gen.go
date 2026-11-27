// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacWallPowerSourceDevice] class.
var (
	_VZMacWallPowerSourceDeviceClass     VZMacWallPowerSourceDeviceClass
	_VZMacWallPowerSourceDeviceClassOnce sync.Once
)

func getVZMacWallPowerSourceDeviceClass() VZMacWallPowerSourceDeviceClass {
	_VZMacWallPowerSourceDeviceClassOnce.Do(func() {
		_VZMacWallPowerSourceDeviceClass = VZMacWallPowerSourceDeviceClass{class: objc.GetClass("_VZMacWallPowerSourceDevice")}
	})
	return _VZMacWallPowerSourceDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacWallPowerSourceDeviceClass returns the class object for _VZMacWallPowerSourceDevice.
func GetVZMacWallPowerSourceDeviceClass() VZMacWallPowerSourceDeviceClass {
	return getVZMacWallPowerSourceDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacWallPowerSourceDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacWallPowerSourceDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacWallPowerSourceDeviceClass) Alloc() VZMacWallPowerSourceDevice {
	rv := objc.SendIfResponds[VZMacWallPowerSourceDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacWallPowerSourceDevice struct {
	VZPowerSourceDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacWallPowerSourceDeviceFromID constructs a [VZMacWallPowerSourceDevice] from an objc.ID.
func VZMacWallPowerSourceDeviceFromID(id objc.ID) VZMacWallPowerSourceDevice {
	return VZMacWallPowerSourceDevice{VZPowerSourceDevice: VZPowerSourceDeviceFromID(id)}
}

// Ensure VZMacWallPowerSourceDevice implements IVZMacWallPowerSourceDevice.
var _ IVZMacWallPowerSourceDevice = VZMacWallPowerSourceDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacWallPowerSourceDevice] class.
type IVZMacWallPowerSourceDevice interface {
	IVZPowerSourceDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacWallPowerSourceDevice) Init() VZMacWallPowerSourceDevice {
	rv := objc.SendIfResponds[VZMacWallPowerSourceDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacWallPowerSourceDevice) Autorelease() VZMacWallPowerSourceDevice {
	rv := objc.SendIfResponds[VZMacWallPowerSourceDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacWallPowerSourceDevice creates a new VZMacWallPowerSourceDevice instance.
func NewVZMacWallPowerSourceDevice() VZMacWallPowerSourceDevice {
	class := getVZMacWallPowerSourceDeviceClass()
	rv := objc.SendIfResponds[VZMacWallPowerSourceDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

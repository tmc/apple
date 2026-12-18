// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZScreenCoordinatePointingDevice] class.
var (
	_VZScreenCoordinatePointingDeviceClass     VZScreenCoordinatePointingDeviceClass
	_VZScreenCoordinatePointingDeviceClassOnce sync.Once
)

func getVZScreenCoordinatePointingDeviceClass() VZScreenCoordinatePointingDeviceClass {
	_VZScreenCoordinatePointingDeviceClassOnce.Do(func() {
		_VZScreenCoordinatePointingDeviceClass = VZScreenCoordinatePointingDeviceClass{class: objc.GetClass("_VZScreenCoordinatePointingDevice")}
	})
	return _VZScreenCoordinatePointingDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZScreenCoordinatePointingDeviceClass returns the class object for _VZScreenCoordinatePointingDevice.
func GetVZScreenCoordinatePointingDeviceClass() VZScreenCoordinatePointingDeviceClass {
	return getVZScreenCoordinatePointingDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZScreenCoordinatePointingDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZScreenCoordinatePointingDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZScreenCoordinatePointingDeviceClass) Alloc() VZScreenCoordinatePointingDevice {
	rv := objc.SendIfResponds[VZScreenCoordinatePointingDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZScreenCoordinatePointingDevice.SendPointerEvents]
type VZScreenCoordinatePointingDevice struct {
	VZPointingDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZScreenCoordinatePointingDeviceFromID constructs a [VZScreenCoordinatePointingDevice] from an objc.ID.
func VZScreenCoordinatePointingDeviceFromID(id objc.ID) VZScreenCoordinatePointingDevice {
	return VZScreenCoordinatePointingDevice{VZPointingDevice: VZPointingDeviceFromID(id)}
}

// Ensure VZScreenCoordinatePointingDevice implements IVZScreenCoordinatePointingDevice.
var _ IVZScreenCoordinatePointingDevice = VZScreenCoordinatePointingDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZScreenCoordinatePointingDevice] class.
//
// # Methods
//
//   - [IVZScreenCoordinatePointingDevice.SendPointerEvents]
type IVZScreenCoordinatePointingDevice interface {
	IVZPointingDevice

	// Topic: Methods

	SendPointerEvents(events objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZScreenCoordinatePointingDevice) Init() VZScreenCoordinatePointingDevice {
	rv := objc.SendIfResponds[VZScreenCoordinatePointingDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZScreenCoordinatePointingDevice) Autorelease() VZScreenCoordinatePointingDevice {
	rv := objc.SendIfResponds[VZScreenCoordinatePointingDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZScreenCoordinatePointingDevice creates a new VZScreenCoordinatePointingDevice instance.
func NewVZScreenCoordinatePointingDevice() VZScreenCoordinatePointingDevice {
	class := getVZScreenCoordinatePointingDeviceClass()
	rv := objc.SendIfResponds[VZScreenCoordinatePointingDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZScreenCoordinatePointingDeviceWithTypeVirtualMachinePointingDeviceIndex(type_ int64, machine objectivec.IObject, index uint64) VZScreenCoordinatePointingDevice {
	instance := getVZScreenCoordinatePointingDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:virtualMachine:pointingDeviceIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZScreenCoordinatePointingDevice{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:virtualMachine:pointingDeviceIndex:"), type_, machine, index)
	return VZScreenCoordinatePointingDeviceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZScreenCoordinatePointingDevice) SendPointerEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendPointerEvents:"), events)
}

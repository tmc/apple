// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZHIDDevice] class.
var (
	_VZHIDDeviceClass     VZHIDDeviceClass
	_VZHIDDeviceClassOnce sync.Once
)

func getVZHIDDeviceClass() VZHIDDeviceClass {
	_VZHIDDeviceClassOnce.Do(func() {
		_VZHIDDeviceClass = VZHIDDeviceClass{class: objc.GetClass("_VZHIDDevice")}
	})
	return _VZHIDDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZHIDDeviceClass returns the class object for _VZHIDDevice.
func GetVZHIDDeviceClass() VZHIDDeviceClass {
	return getVZHIDDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZHIDDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZHIDDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZHIDDeviceClass) Alloc() VZHIDDevice {
	rv := objc.SendIfResponds[VZHIDDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZHIDDevice.SendIOHIDEvents]
type VZHIDDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZHIDDeviceFromID constructs a [VZHIDDevice] from an objc.ID.
func VZHIDDeviceFromID(id objc.ID) VZHIDDevice {
	return VZHIDDevice{objectivec.Object{ID: id}}
}

// Ensure VZHIDDevice implements IVZHIDDevice.
var _ IVZHIDDevice = VZHIDDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZHIDDevice] class.
//
// # Methods
//
//   - [IVZHIDDevice.SendIOHIDEvents]
type IVZHIDDevice interface {
	objectivec.IObject

	// Topic: Methods

	SendIOHIDEvents(iOHIDEvents objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZHIDDevice) Init() VZHIDDevice {
	rv := objc.SendIfResponds[VZHIDDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZHIDDevice) Autorelease() VZHIDDevice {
	rv := objc.SendIfResponds[VZHIDDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZHIDDevice creates a new VZHIDDevice instance.
func NewVZHIDDevice() VZHIDDevice {
	class := getVZHIDDeviceClass()
	rv := objc.SendIfResponds[VZHIDDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZHIDDevice) SendIOHIDEvents(iOHIDEvents objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendIOHIDEvents:"), iOHIDEvents)
}

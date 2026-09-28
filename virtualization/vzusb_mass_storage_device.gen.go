// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VZUSBMassStorageDevice] class.
var (
	_VZUSBMassStorageDeviceClass     VZUSBMassStorageDeviceClass
	_VZUSBMassStorageDeviceClassOnce sync.Once
)

func getVZUSBMassStorageDeviceClass() VZUSBMassStorageDeviceClass {
	_VZUSBMassStorageDeviceClassOnce.Do(func() {
		_VZUSBMassStorageDeviceClass = VZUSBMassStorageDeviceClass{class: objc.GetClass("VZUSBMassStorageDevice")}
	})
	return _VZUSBMassStorageDeviceClass
}

// GetVZUSBMassStorageDeviceClass returns the class object for VZUSBMassStorageDevice.
func GetVZUSBMassStorageDeviceClass() VZUSBMassStorageDeviceClass {
	return getVZUSBMassStorageDeviceClass()
}

type VZUSBMassStorageDeviceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VZUSBMassStorageDeviceClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VZUSBMassStorageDeviceClass) Alloc() VZUSBMassStorageDevice {
	rv := objc.Send[VZUSBMassStorageDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// A class that represents a hot-pluggable USB mass storage device.
//
// # Overview
//
// Create this device either by instantiating it directly and passing
// [VZUSBMassStorageDeviceConfiguration] to its initializer, or instantiating
// a [VZUSBMassStorageDeviceConfiguration] in a
// [VZVirtualMachineConfiguration]. Direct instantiation creates an object
// that you can pass to [VZUSBController.AttachDeviceCompletionHandler].
// Instantiation through [VZUSBMassStorageDeviceConfiguration] makes the
// device available in the [VZUSBController.UsbDevices] property.
//
// # Creating a USB mass storage device
//
//   - [VZUSBMassStorageDevice.InitWithConfiguration]: Creates a USB mass storage device with the provided configuration.
//
// See: https://developer.apple.com/documentation/Virtualization/VZUSBMassStorageDevice
type VZUSBMassStorageDevice struct {
	VZStorageDevice
}

// VZUSBMassStorageDeviceFromID constructs a [VZUSBMassStorageDevice] from an objc.ID.
//
// A class that represents a hot-pluggable USB mass storage device.
func VZUSBMassStorageDeviceFromID(id objc.ID) VZUSBMassStorageDevice {
	return VZUSBMassStorageDevice{VZStorageDevice: VZStorageDeviceFromID(id)}
}

// NOTE: VZUSBMassStorageDevice adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VZUSBMassStorageDevice] class.
//
// # Creating a USB mass storage device
//
//   - [IVZUSBMassStorageDevice.InitWithConfiguration]: Creates a USB mass storage device with the provided configuration.
//
// See: https://developer.apple.com/documentation/Virtualization/VZUSBMassStorageDevice
type IVZUSBMassStorageDevice interface {
	IVZStorageDevice

	// Topic: Creating a USB mass storage device

	// Creates a USB mass storage device with the provided configuration.
	InitWithConfiguration(configuration IVZUSBMassStorageDeviceConfiguration) VZUSBMassStorageDevice

	// The USB controller that has an attachment to the device.
	UsbController() IVZUSBController
	// The device’s unique identifier.
	Uuid() foundation.NSUUID
}

// Init initializes the instance.
func (u VZUSBMassStorageDevice) Init() VZUSBMassStorageDevice {
	rv := objc.Send[VZUSBMassStorageDevice](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u VZUSBMassStorageDevice) Autorelease() VZUSBMassStorageDevice {
	rv := objc.Send[VZUSBMassStorageDevice](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewVZUSBMassStorageDevice creates a new VZUSBMassStorageDevice instance.
func NewVZUSBMassStorageDevice() VZUSBMassStorageDevice {
	class := getVZUSBMassStorageDeviceClass()
	rv := objc.Send[VZUSBMassStorageDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVZUSBMassStorageDevice] instead.
//
//go:fix inline
func NewUSBMassStorageDevice() VZUSBMassStorageDevice {
	return NewVZUSBMassStorageDevice()
}

// Creates a USB mass storage device with the provided configuration.
//
// configuration: The USB mass storage configuration.
//
// See: https://developer.apple.com/documentation/Virtualization/VZUSBMassStorageDevice/init(configuration:)
func NewVZUSBMassStorageDeviceWithConfiguration(configuration IVZUSBMassStorageDeviceConfiguration) VZUSBMassStorageDevice {
	instance := getVZUSBMassStorageDeviceClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return VZUSBMassStorageDeviceFromID(rv)
}

// Deprecated: Use [NewVZUSBMassStorageDeviceWithConfiguration] instead.
//
//go:fix inline
func NewUSBMassStorageDeviceWithConfiguration(configuration IVZUSBMassStorageDeviceConfiguration) VZUSBMassStorageDevice {
	return NewVZUSBMassStorageDeviceWithConfiguration(configuration)
}

// Creates a USB mass storage device with the provided configuration.
//
// configuration: The USB mass storage configuration.
//
// See: https://developer.apple.com/documentation/Virtualization/VZUSBMassStorageDevice/init(configuration:)
func (u VZUSBMassStorageDevice) InitWithConfiguration(configuration IVZUSBMassStorageDeviceConfiguration) VZUSBMassStorageDevice {
	rv := objc.Send[VZUSBMassStorageDevice](u.ID, objc.Sel("initWithConfiguration:"), configuration)
	return rv
}

// The USB controller that has an attachment to the device.
//
// See: https://developer.apple.com/documentation/Virtualization/VZUSBDevice/usbController
func (u VZUSBMassStorageDevice) UsbController() IVZUSBController {
	rv := objc.Send[objc.ID](u.ID, objc.Sel("usbController"))
	return VZUSBControllerFromID(rv)
}

// The device’s unique identifier.
//
// See: https://developer.apple.com/documentation/Virtualization/VZUSBDevice/uuid
func (u VZUSBMassStorageDevice) Uuid() foundation.NSUUID {
	rv := objc.Send[objc.ID](u.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(rv)
}

// Protocol methods for VZUSBDevice

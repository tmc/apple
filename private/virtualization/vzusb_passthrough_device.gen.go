// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZUSBPassthroughDevice] class.
var (
	_VZUSBPassthroughDeviceClass     VZUSBPassthroughDeviceClass
	_VZUSBPassthroughDeviceClassOnce sync.Once
)

func getVZUSBPassthroughDeviceClass() VZUSBPassthroughDeviceClass {
	_VZUSBPassthroughDeviceClassOnce.Do(func() {
		_VZUSBPassthroughDeviceClass = VZUSBPassthroughDeviceClass{class: objc.GetClass("_VZUSBPassthroughDevice")}
		// macOS 27 promotes this USB class to the public framework.
		if _VZUSBPassthroughDeviceClass.class == 0 {
			_VZUSBPassthroughDeviceClass.class = objc.GetClass("VZUSBPassthroughDevice")
		}
	})
	return _VZUSBPassthroughDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUSBPassthroughDeviceClass returns the class object for _VZUSBPassthroughDevice.
// If the private class is absent, it returns the public macOS 27 class.
// The public class requires a designated initializer.
func GetVZUSBPassthroughDeviceClass() VZUSBPassthroughDeviceClass {
	return getVZUSBPassthroughDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBPassthroughDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUSBPassthroughDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUSBPassthroughDeviceClass) Alloc() VZUSBPassthroughDevice {
	rv := objc.SendIfResponds[VZUSBPassthroughDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZUSBPassthroughDevice.Signature]
//   - [VZUSBPassthroughDevice.InitWithConfigurationError]
//   - [VZUSBPassthroughDevice.Configuration]
//   - [VZUSBPassthroughDevice.SetConfiguration]
//   - [VZUSBPassthroughDevice.DebugDescription]
//   - [VZUSBPassthroughDevice.Description]
//   - [VZUSBPassthroughDevice.Hash]
//   - [VZUSBPassthroughDevice.IsPointingDevice]
//   - [VZUSBPassthroughDevice.Superclass]
//   - [VZUSBPassthroughDevice.UsbController]
//   - [VZUSBPassthroughDevice.SetUsbController]
//   - [VZUSBPassthroughDevice.Uuid]
//   - [VZUSBPassthroughDevice.VirtualMachine]
//   - [VZUSBPassthroughDevice.SetVirtualMachine]
type VZUSBPassthroughDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBPassthroughDeviceFromID constructs a [VZUSBPassthroughDevice] from an objc.ID.
func VZUSBPassthroughDeviceFromID(id objc.ID) VZUSBPassthroughDevice {
	return VZUSBPassthroughDevice{objectivec.Object{ID: id}}
}

// Ensure VZUSBPassthroughDevice implements IVZUSBPassthroughDevice.
var _ IVZUSBPassthroughDevice = VZUSBPassthroughDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUSBPassthroughDevice] class.
//
// # Methods
//
//   - [IVZUSBPassthroughDevice.Signature]
//   - [IVZUSBPassthroughDevice.InitWithConfigurationError]
//   - [IVZUSBPassthroughDevice.Configuration]
//   - [IVZUSBPassthroughDevice.SetConfiguration]
//   - [IVZUSBPassthroughDevice.DebugDescription]
//   - [IVZUSBPassthroughDevice.Description]
//   - [IVZUSBPassthroughDevice.Hash]
//   - [IVZUSBPassthroughDevice.IsPointingDevice]
//   - [IVZUSBPassthroughDevice.Superclass]
//   - [IVZUSBPassthroughDevice.UsbController]
//   - [IVZUSBPassthroughDevice.SetUsbController]
//   - [IVZUSBPassthroughDevice.Uuid]
//   - [IVZUSBPassthroughDevice.VirtualMachine]
//   - [IVZUSBPassthroughDevice.SetVirtualMachine]
type IVZUSBPassthroughDevice interface {
	objectivec.IObject

	// Topic: Methods

	Signature() objectivec.IObject
	InitWithConfigurationError(configuration objectivec.IObject) (VZUSBPassthroughDevice, error)
	Configuration() IVZUSBPassthroughDeviceConfiguration
	SetConfiguration(value IVZUSBPassthroughDeviceConfiguration)
	DebugDescription() string
	Description() string
	Hash() uint64
	IsPointingDevice() bool
	Superclass() objc.Class
	UsbController() publicapi.IVZUSBController
	SetUsbController(value publicapi.IVZUSBController)
	Uuid() foundation.NSUUID
	VirtualMachine() publicapi.IVZVirtualMachine
	SetVirtualMachine(value publicapi.IVZVirtualMachine)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
// It returns a zero value when the private class is absent.
func (v VZUSBPassthroughDevice) Init() VZUSBPassthroughDevice {
	// The public class declares -init unavailable.
	if objc.GetClass("_VZUSBPassthroughDevice") == 0 {
		return VZUSBPassthroughDevice{}
	}
	rv := objc.SendIfResponds[VZUSBPassthroughDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUSBPassthroughDevice) Autorelease() VZUSBPassthroughDevice {
	rv := objc.SendIfResponds[VZUSBPassthroughDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBPassthroughDevice creates a new VZUSBPassthroughDevice instance.
// It returns a zero value when the private class is absent.
func NewVZUSBPassthroughDevice() VZUSBPassthroughDevice {
	// The public class declares +new unavailable.
	if objc.GetClass("_VZUSBPassthroughDevice") == 0 {
		return VZUSBPassthroughDevice{}
	}
	class := getVZUSBPassthroughDeviceClass()
	rv := objc.SendIfResponds[VZUSBPassthroughDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZUSBPassthroughDeviceWithConfigurationError(configuration objectivec.IObject) (VZUSBPassthroughDevice, error) {
	var errorPtr objc.ID
	instance := getVZUSBPassthroughDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZUSBPassthroughDevice{}, &objc.UnrecognizedSelectorError{Selector: "initWithConfiguration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZUSBPassthroughDevice{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZUSBPassthroughDevice{}, objc.ErrInitFailed
	}
	return VZUSBPassthroughDeviceFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) Signature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("signature"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) InitWithConfigurationError(configuration objectivec.IObject) (VZUSBPassthroughDevice, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZUSBPassthroughDevice), foundation.NSErrorFrom(errorPtr)
	}
	return VZUSBPassthroughDeviceFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) Configuration() IVZUSBPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("configuration"))
	return VZUSBPassthroughDeviceConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) SetConfiguration(value IVZUSBPassthroughDeviceConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) IsPointingDevice() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isPointingDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) UsbController() publicapi.IVZUSBController {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("usbController"))
	return publicapi.VZUSBControllerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) SetUsbController(value publicapi.IVZUSBController) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUsbController:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) VirtualMachine() publicapi.IVZVirtualMachine {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("virtualMachine"))
	return publicapi.VZVirtualMachineFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBPassthroughDevice) SetVirtualMachine(value publicapi.IVZVirtualMachine) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVirtualMachine:"), value)
}

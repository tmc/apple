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

// The class instance for the [VZIOUSBHostPassthroughDevice] class.
var (
	_VZIOUSBHostPassthroughDeviceClass     VZIOUSBHostPassthroughDeviceClass
	_VZIOUSBHostPassthroughDeviceClassOnce sync.Once
)

func getVZIOUSBHostPassthroughDeviceClass() VZIOUSBHostPassthroughDeviceClass {
	_VZIOUSBHostPassthroughDeviceClassOnce.Do(func() {
		_VZIOUSBHostPassthroughDeviceClass = VZIOUSBHostPassthroughDeviceClass{class: objc.GetClass("_VZIOUSBHostPassthroughDevice")}
	})
	return _VZIOUSBHostPassthroughDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZIOUSBHostPassthroughDeviceClass returns the class object for _VZIOUSBHostPassthroughDevice.
func GetVZIOUSBHostPassthroughDeviceClass() VZIOUSBHostPassthroughDeviceClass {
	return getVZIOUSBHostPassthroughDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZIOUSBHostPassthroughDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZIOUSBHostPassthroughDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZIOUSBHostPassthroughDeviceClass) Alloc() VZIOUSBHostPassthroughDevice {
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZIOUSBHostPassthroughDevice._processIOUSBHostDeviceMessageMessageArgumentVirtualMachine]
//   - [VZIOUSBHostPassthroughDevice._releaseDevice]
//   - [VZIOUSBHostPassthroughDevice.Signature]
//   - [VZIOUSBHostPassthroughDevice.IoUSBHostDeviceConfiguration]
//   - [VZIOUSBHostPassthroughDevice.Configuration]
//   - [VZIOUSBHostPassthroughDevice.SetConfiguration]
//   - [VZIOUSBHostPassthroughDevice.IsPointingDevice]
//   - [VZIOUSBHostPassthroughDevice.UsbController]
//   - [VZIOUSBHostPassthroughDevice.SetUsbController]
//   - [VZIOUSBHostPassthroughDevice.Uuid]
//   - [VZIOUSBHostPassthroughDevice.VirtualMachine]
//   - [VZIOUSBHostPassthroughDevice.SetVirtualMachine]
//   - [VZIOUSBHostPassthroughDevice.InitWithConfigurationError]
//   - [VZIOUSBHostPassthroughDevice.DebugDescription]
//   - [VZIOUSBHostPassthroughDevice.Description]
//   - [VZIOUSBHostPassthroughDevice.Hash]
//   - [VZIOUSBHostPassthroughDevice.Superclass]
type VZIOUSBHostPassthroughDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZIOUSBHostPassthroughDeviceFromID constructs a [VZIOUSBHostPassthroughDevice] from an objc.ID.
func VZIOUSBHostPassthroughDeviceFromID(id objc.ID) VZIOUSBHostPassthroughDevice {
	return VZIOUSBHostPassthroughDevice{objectivec.Object{ID: id}}
}

// Ensure VZIOUSBHostPassthroughDevice implements IVZIOUSBHostPassthroughDevice.
var _ IVZIOUSBHostPassthroughDevice = VZIOUSBHostPassthroughDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZIOUSBHostPassthroughDevice] class.
//
// # Methods
//
//   - [IVZIOUSBHostPassthroughDevice._processIOUSBHostDeviceMessageMessageArgumentVirtualMachine]
//   - [IVZIOUSBHostPassthroughDevice._releaseDevice]
//   - [IVZIOUSBHostPassthroughDevice.Signature]
//   - [IVZIOUSBHostPassthroughDevice.IoUSBHostDeviceConfiguration]
//   - [IVZIOUSBHostPassthroughDevice.Configuration]
//   - [IVZIOUSBHostPassthroughDevice.SetConfiguration]
//   - [IVZIOUSBHostPassthroughDevice.IsPointingDevice]
//   - [IVZIOUSBHostPassthroughDevice.UsbController]
//   - [IVZIOUSBHostPassthroughDevice.SetUsbController]
//   - [IVZIOUSBHostPassthroughDevice.Uuid]
//   - [IVZIOUSBHostPassthroughDevice.VirtualMachine]
//   - [IVZIOUSBHostPassthroughDevice.SetVirtualMachine]
//   - [IVZIOUSBHostPassthroughDevice.InitWithConfigurationError]
//   - [IVZIOUSBHostPassthroughDevice.DebugDescription]
//   - [IVZIOUSBHostPassthroughDevice.Description]
//   - [IVZIOUSBHostPassthroughDevice.Hash]
//   - [IVZIOUSBHostPassthroughDevice.Superclass]
type IVZIOUSBHostPassthroughDevice interface {
	objectivec.IObject

	// Topic: Methods

	_processIOUSBHostDeviceMessageMessageArgumentVirtualMachine(message uint32, argument unsafe.Pointer, machine objectivec.IObject)
	_releaseDevice()
	Signature() objectivec.IObject
	IoUSBHostDeviceConfiguration() IVZIOUSBHostPassthroughDeviceConfiguration
	Configuration() IVZIOUSBHostPassthroughDeviceConfiguration
	SetConfiguration(value IVZIOUSBHostPassthroughDeviceConfiguration)
	IsPointingDevice() bool
	UsbController() publicapi.IVZUSBController
	SetUsbController(value publicapi.IVZUSBController)
	Uuid() foundation.NSUUID
	VirtualMachine() publicapi.IVZVirtualMachine
	SetVirtualMachine(value publicapi.IVZVirtualMachine)
	InitWithConfigurationError(configuration objectivec.IObject) (VZIOUSBHostPassthroughDevice, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZIOUSBHostPassthroughDevice) Init() VZIOUSBHostPassthroughDevice {
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZIOUSBHostPassthroughDevice) Autorelease() VZIOUSBHostPassthroughDevice {
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZIOUSBHostPassthroughDevice creates a new VZIOUSBHostPassthroughDevice instance.
func NewVZIOUSBHostPassthroughDevice() VZIOUSBHostPassthroughDevice {
	class := getVZIOUSBHostPassthroughDeviceClass()
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZIOUSBHostPassthroughDeviceWithConfigurationError(configuration objectivec.IObject) (VZIOUSBHostPassthroughDevice, error) {
	var errorPtr objc.ID
	instance := getVZIOUSBHostPassthroughDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZIOUSBHostPassthroughDevice{}, &objc.UnrecognizedSelectorError{Selector: "initWithConfiguration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZIOUSBHostPassthroughDevice{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZIOUSBHostPassthroughDevice{}, objc.ErrInitFailed
	}
	return VZIOUSBHostPassthroughDeviceFromID(rv), nil
}

func (v VZIOUSBHostPassthroughDevice) _processIOUSBHostDeviceMessageMessageArgumentVirtualMachine(message uint32, argument unsafe.Pointer, machine objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_processIOUSBHostDeviceMessage:messageArgument:virtualMachine:"), message, argument, machine)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ProcessIOUSBHostDeviceMessageMessageArgumentVirtualMachine is an exported wrapper for the private method _processIOUSBHostDeviceMessageMessageArgumentVirtualMachine.
func (v VZIOUSBHostPassthroughDevice) ProcessIOUSBHostDeviceMessageMessageArgumentVirtualMachine(message uint32, argument unsafe.Pointer, machine objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_processIOUSBHostDeviceMessage:messageArgument:virtualMachine:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processIOUSBHostDeviceMessage:messageArgument:virtualMachine:"}
		return err
	}
	v._processIOUSBHostDeviceMessageMessageArgumentVirtualMachine(message, argument, machine)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanProcessIOUSBHostDeviceMessageMessageArgumentVirtualMachine reports whether the receiver responds to the private selector _processIOUSBHostDeviceMessage:messageArgument:virtualMachine:.
func (v VZIOUSBHostPassthroughDevice) CanProcessIOUSBHostDeviceMessageMessageArgumentVirtualMachine() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_processIOUSBHostDeviceMessage:messageArgument:virtualMachine:"))
}
func (v VZIOUSBHostPassthroughDevice) _releaseDevice() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_releaseDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ReleaseDevice is an exported wrapper for the private method _releaseDevice.
func (v VZIOUSBHostPassthroughDevice) ReleaseDevice() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_releaseDevice")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_releaseDevice"}
		return err
	}
	v._releaseDevice()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanReleaseDevice reports whether the receiver responds to the private selector _releaseDevice.
func (v VZIOUSBHostPassthroughDevice) CanReleaseDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_releaseDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) Signature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("signature"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) IoUSBHostDeviceConfiguration() IVZIOUSBHostPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ioUSBHostDeviceConfiguration"))
	return VZIOUSBHostPassthroughDeviceConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) InitWithConfigurationError(configuration objectivec.IObject) (VZIOUSBHostPassthroughDevice, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZIOUSBHostPassthroughDevice), foundation.NSErrorFrom(errorPtr)
	}
	return VZIOUSBHostPassthroughDeviceFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) Configuration() IVZIOUSBHostPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("configuration"))
	return VZIOUSBHostPassthroughDeviceConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) SetConfiguration(value IVZIOUSBHostPassthroughDeviceConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) IsPointingDevice() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isPointingDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) UsbController() publicapi.IVZUSBController {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("usbController"))
	return publicapi.VZUSBControllerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) SetUsbController(value publicapi.IVZUSBController) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUsbController:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) VirtualMachine() publicapi.IVZVirtualMachine {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("virtualMachine"))
	return publicapi.VZVirtualMachineFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDevice) SetVirtualMachine(value publicapi.IVZVirtualMachine) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVirtualMachine:"), value)
}

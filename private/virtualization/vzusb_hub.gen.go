// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZUSBHub] class.
var (
	_VZUSBHubClass     VZUSBHubClass
	_VZUSBHubClassOnce sync.Once
)

func getVZUSBHubClass() VZUSBHubClass {
	_VZUSBHubClassOnce.Do(func() {
		_VZUSBHubClass = VZUSBHubClass{class: objc.GetClass("_VZUSBHub")}
	})
	return _VZUSBHubClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUSBHubClass returns the class object for _VZUSBHub.
func GetVZUSBHubClass() VZUSBHubClass {
	return getVZUSBHubClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBHubClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUSBHubClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUSBHubClass) Alloc() VZUSBHub {
	rv := objc.SendIfResponds[VZUSBHub](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZUSBHub.UsbDeviceDidConnectOnPort]
//   - [VZUSBHub.UsbDeviceDidDisconnectOnPort]
//   - [VZUSBHub.Configuration]
//   - [VZUSBHub.DebugDescription]
//   - [VZUSBHub.Description]
//   - [VZUSBHub.Hash]
//   - [VZUSBHub.IsPointingDevice]
//   - [VZUSBHub.Superclass]
//   - [VZUSBHub.UsbController]
//   - [VZUSBHub.SetUsbController]
//   - [VZUSBHub.Uuid]
//   - [VZUSBHub.VirtualMachine]
//   - [VZUSBHub.SetVirtualMachine]
type VZUSBHub struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBHubFromID constructs a [VZUSBHub] from an objc.ID.
func VZUSBHubFromID(id objc.ID) VZUSBHub {
	return VZUSBHub{objectivec.Object{ID: id}}
}

// Ensure VZUSBHub implements IVZUSBHub.
var _ IVZUSBHub = VZUSBHub{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUSBHub] class.
//
// # Methods
//
//   - [IVZUSBHub.UsbDeviceDidConnectOnPort]
//   - [IVZUSBHub.UsbDeviceDidDisconnectOnPort]
//   - [IVZUSBHub.Configuration]
//   - [IVZUSBHub.DebugDescription]
//   - [IVZUSBHub.Description]
//   - [IVZUSBHub.Hash]
//   - [IVZUSBHub.IsPointingDevice]
//   - [IVZUSBHub.Superclass]
//   - [IVZUSBHub.UsbController]
//   - [IVZUSBHub.SetUsbController]
//   - [IVZUSBHub.Uuid]
//   - [IVZUSBHub.VirtualMachine]
//   - [IVZUSBHub.SetVirtualMachine]
type IVZUSBHub interface {
	objectivec.IObject

	// Topic: Methods

	UsbDeviceDidConnectOnPort(device objectivec.IObject, port uint32)
	UsbDeviceDidDisconnectOnPort(port uint32)
	Configuration() VZUSBDeviceConfigurationInternal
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
func (v VZUSBHub) Init() VZUSBHub {
	rv := objc.SendIfResponds[VZUSBHub](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUSBHub) Autorelease() VZUSBHub {
	rv := objc.SendIfResponds[VZUSBHub](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBHub creates a new VZUSBHub instance.
func NewVZUSBHub() VZUSBHub {
	class := getVZUSBHubClass()
	rv := objc.SendIfResponds[VZUSBHub](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) UsbDeviceDidConnectOnPort(device objectivec.IObject, port uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("usbDevice:didConnectOnPort:"), device, port)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) UsbDeviceDidDisconnectOnPort(port uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("usbDeviceDidDisconnectOnPort:"), port)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) Configuration() VZUSBDeviceConfigurationInternal {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("configuration"))
	return VZUSBDeviceConfigurationInternalObjectFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) IsPointingDevice() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isPointingDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) UsbController() publicapi.IVZUSBController {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("usbController"))
	return publicapi.VZUSBControllerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) SetUsbController(value publicapi.IVZUSBController) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUsbController:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) VirtualMachine() publicapi.IVZVirtualMachine {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("virtualMachine"))
	return publicapi.VZVirtualMachineFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBHub) SetVirtualMachine(value publicapi.IVZVirtualMachine) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVirtualMachine:"), value)
}

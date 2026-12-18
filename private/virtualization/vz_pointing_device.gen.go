// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZPointingDevice] class.
var (
	_VZPointingDeviceClass     VZPointingDeviceClass
	_VZPointingDeviceClassOnce sync.Once
)

func getVZPointingDeviceClass() VZPointingDeviceClass {
	_VZPointingDeviceClassOnce.Do(func() {
		_VZPointingDeviceClass = VZPointingDeviceClass{class: objc.GetClass("_VZPointingDevice")}
	})
	return _VZPointingDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPointingDeviceClass returns the class object for _VZPointingDevice.
func GetVZPointingDeviceClass() VZPointingDeviceClass {
	return getVZPointingDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPointingDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPointingDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPointingDeviceClass) Alloc() VZPointingDevice {
	rv := objc.SendIfResponds[VZPointingDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZPointingDevice.SendMagnifyEvents]
//   - [VZPointingDevice.SendQuickLookEvents]
//   - [VZPointingDevice.SendRotationEvents]
//   - [VZPointingDevice.SendScrollWheelEvents]
//   - [VZPointingDevice.SendSmartMagnifyEvents]
//   - [VZPointingDevice.Type]
//   - [VZPointingDevice.InitWithTypeVirtualMachinePointingDeviceIndex]
type VZPointingDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPointingDeviceFromID constructs a [VZPointingDevice] from an objc.ID.
func VZPointingDeviceFromID(id objc.ID) VZPointingDevice {
	return VZPointingDevice{objectivec.Object{ID: id}}
}

// Ensure VZPointingDevice implements IVZPointingDevice.
var _ IVZPointingDevice = VZPointingDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPointingDevice] class.
//
// # Methods
//
//   - [IVZPointingDevice.SendMagnifyEvents]
//   - [IVZPointingDevice.SendQuickLookEvents]
//   - [IVZPointingDevice.SendRotationEvents]
//   - [IVZPointingDevice.SendScrollWheelEvents]
//   - [IVZPointingDevice.SendSmartMagnifyEvents]
//   - [IVZPointingDevice.Type]
//   - [IVZPointingDevice.InitWithTypeVirtualMachinePointingDeviceIndex]
type IVZPointingDevice interface {
	objectivec.IObject

	// Topic: Methods

	SendMagnifyEvents(events objectivec.IObject)
	SendQuickLookEvents(events objectivec.IObject)
	SendRotationEvents(events objectivec.IObject)
	SendScrollWheelEvents(events objectivec.IObject)
	SendSmartMagnifyEvents(events objectivec.IObject)
	Type() int64
	InitWithTypeVirtualMachinePointingDeviceIndex(type_ int64, machine objectivec.IObject, index uint64) VZPointingDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZPointingDevice) Init() VZPointingDevice {
	rv := objc.SendIfResponds[VZPointingDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPointingDevice) Autorelease() VZPointingDevice {
	rv := objc.SendIfResponds[VZPointingDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPointingDevice creates a new VZPointingDevice instance.
func NewVZPointingDevice() VZPointingDevice {
	class := getVZPointingDeviceClass()
	rv := objc.SendIfResponds[VZPointingDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZPointingDeviceWithTypeVirtualMachinePointingDeviceIndex(type_ int64, machine objectivec.IObject, index uint64) VZPointingDevice {
	instance := getVZPointingDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:virtualMachine:pointingDeviceIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZPointingDevice{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:virtualMachine:pointingDeviceIndex:"), type_, machine, index)
	return VZPointingDeviceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDevice) SendMagnifyEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMagnifyEvents:"), events)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDevice) SendQuickLookEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendQuickLookEvents:"), events)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDevice) SendRotationEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendRotationEvents:"), events)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDevice) SendScrollWheelEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendScrollWheelEvents:"), events)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDevice) SendSmartMagnifyEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendSmartMagnifyEvents:"), events)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDevice) InitWithTypeVirtualMachinePointingDeviceIndex(type_ int64, machine objectivec.IObject, index uint64) VZPointingDevice {
	rv := objc.SendIfResponds[VZPointingDevice](v.ID, objc.Sel("initWithType:virtualMachine:pointingDeviceIndex:"), type_, machine, index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZPointingDeviceClass VZPointingDeviceClass) RequiresGrabbingMouseInput() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VZPointingDeviceClass.class), objc.Sel("requiresGrabbingMouseInput"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZPointingDevice) Type() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("type"))
	return rv
}

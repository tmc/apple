// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomMMIODevice] class.
var (
	_VZCustomMMIODeviceClass     VZCustomMMIODeviceClass
	_VZCustomMMIODeviceClassOnce sync.Once
)

func getVZCustomMMIODeviceClass() VZCustomMMIODeviceClass {
	_VZCustomMMIODeviceClassOnce.Do(func() {
		_VZCustomMMIODeviceClass = VZCustomMMIODeviceClass{class: objc.GetClass("_VZCustomMMIODevice")}
	})
	return _VZCustomMMIODeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomMMIODeviceClass returns the class object for _VZCustomMMIODevice.
func GetVZCustomMMIODeviceClass() VZCustomMMIODeviceClass {
	return getVZCustomMMIODeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomMMIODeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomMMIODeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomMMIODeviceClass) Alloc() VZCustomMMIODevice {
	rv := objc.SendIfResponds[VZCustomMMIODevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomMMIODevice.Delegate]
//   - [VZCustomMMIODevice.SetDelegate]
//   - [VZCustomMMIODevice.DeviceQueue]
//   - [VZCustomMMIODevice.GuestMemoryAtPhysicalAddressLength]
//   - [VZCustomMMIODevice.GuestRAMRegions]
//   - [VZCustomMMIODevice.PulseIRQ]
//   - [VZCustomMMIODevice.SetIRQValue]
//   - [VZCustomMMIODevice.SharedInitializationWithDeviceQueueFromConfiguration]
type VZCustomMMIODevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomMMIODeviceFromID constructs a [VZCustomMMIODevice] from an objc.ID.
func VZCustomMMIODeviceFromID(id objc.ID) VZCustomMMIODevice {
	return VZCustomMMIODevice{objectivec.Object{ID: id}}
}

// Ensure VZCustomMMIODevice implements IVZCustomMMIODevice.
var _ IVZCustomMMIODevice = VZCustomMMIODevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomMMIODevice] class.
//
// # Methods
//
//   - [IVZCustomMMIODevice.Delegate]
//   - [IVZCustomMMIODevice.SetDelegate]
//   - [IVZCustomMMIODevice.DeviceQueue]
//   - [IVZCustomMMIODevice.GuestMemoryAtPhysicalAddressLength]
//   - [IVZCustomMMIODevice.GuestRAMRegions]
//   - [IVZCustomMMIODevice.PulseIRQ]
//   - [IVZCustomMMIODevice.SetIRQValue]
//   - [IVZCustomMMIODevice.SharedInitializationWithDeviceQueueFromConfiguration]
type IVZCustomMMIODevice interface {
	objectivec.IObject

	// Topic: Methods

	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DeviceQueue() objectivec.Object
	GuestMemoryAtPhysicalAddressLength(address uint64, length uint64) objectivec.IObject
	GuestRAMRegions() objectivec.IObject
	PulseIRQ(irq uint64)
	SetIRQValue(irq uint64, value bool)
	SharedInitializationWithDeviceQueueFromConfiguration(queue objectivec.IObject, configuration objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomMMIODevice) Init() VZCustomMMIODevice {
	rv := objc.SendIfResponds[VZCustomMMIODevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomMMIODevice) Autorelease() VZCustomMMIODevice {
	rv := objc.SendIfResponds[VZCustomMMIODevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomMMIODevice creates a new VZCustomMMIODevice instance.
func NewVZCustomMMIODevice() VZCustomMMIODevice {
	class := getVZCustomMMIODeviceClass()
	rv := objc.SendIfResponds[VZCustomMMIODevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) GuestMemoryAtPhysicalAddressLength(address uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("guestMemoryAtPhysicalAddress:length:"), address, length)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) GuestRAMRegions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("guestRAMRegions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) PulseIRQ(irq uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("pulseIRQ:"), irq)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) SetIRQValue(irq uint64, value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIRQ:value:"), irq, value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) SharedInitializationWithDeviceQueueFromConfiguration(queue objectivec.IObject, configuration objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sharedInitializationWithDeviceQueue:fromConfiguration:"), queue, configuration)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("delegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDelegate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevice) DeviceQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("deviceQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

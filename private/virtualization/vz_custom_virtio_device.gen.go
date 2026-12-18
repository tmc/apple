// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomVirtioDevice] class.
var (
	_VZCustomVirtioDeviceClass     VZCustomVirtioDeviceClass
	_VZCustomVirtioDeviceClassOnce sync.Once
)

func getVZCustomVirtioDeviceClass() VZCustomVirtioDeviceClass {
	_VZCustomVirtioDeviceClassOnce.Do(func() {
		_VZCustomVirtioDeviceClass = VZCustomVirtioDeviceClass{class: objc.GetClass("_VZCustomVirtioDevice")}
	})
	return _VZCustomVirtioDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomVirtioDeviceClass returns the class object for _VZCustomVirtioDevice.
func GetVZCustomVirtioDeviceClass() VZCustomVirtioDeviceClass {
	return getVZCustomVirtioDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomVirtioDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomVirtioDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomVirtioDeviceClass) Alloc() VZCustomVirtioDevice {
	rv := objc.SendIfResponds[VZCustomVirtioDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomVirtioDevice.Delegate]
//   - [VZCustomVirtioDevice.SetDelegate]
//   - [VZCustomVirtioDevice.DeviceQueue]
//   - [VZCustomVirtioDevice.DriverFeaturesAtError]
//   - [VZCustomVirtioDevice.GuestMemoryAtPhysicalAddressLength]
//   - [VZCustomVirtioDevice.QueueAtIndex]
//   - [VZCustomVirtioDevice.RequestDeviceReset]
//   - [VZCustomVirtioDevice.UpdateDeviceSpecificConfigurationCompletionHandler]
type VZCustomVirtioDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomVirtioDeviceFromID constructs a [VZCustomVirtioDevice] from an objc.ID.
func VZCustomVirtioDeviceFromID(id objc.ID) VZCustomVirtioDevice {
	return VZCustomVirtioDevice{objectivec.Object{ID: id}}
}

// Ensure VZCustomVirtioDevice implements IVZCustomVirtioDevice.
var _ IVZCustomVirtioDevice = VZCustomVirtioDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomVirtioDevice] class.
//
// # Methods
//
//   - [IVZCustomVirtioDevice.Delegate]
//   - [IVZCustomVirtioDevice.SetDelegate]
//   - [IVZCustomVirtioDevice.DeviceQueue]
//   - [IVZCustomVirtioDevice.DriverFeaturesAtError]
//   - [IVZCustomVirtioDevice.GuestMemoryAtPhysicalAddressLength]
//   - [IVZCustomVirtioDevice.QueueAtIndex]
//   - [IVZCustomVirtioDevice.RequestDeviceReset]
//   - [IVZCustomVirtioDevice.UpdateDeviceSpecificConfigurationCompletionHandler]
type IVZCustomVirtioDevice interface {
	objectivec.IObject

	// Topic: Methods

	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DeviceQueue() objectivec.Object
	DriverFeaturesAtError(at uint32) (uint32, error)
	GuestMemoryAtPhysicalAddressLength(address uint64, length uint64) objectivec.IObject
	QueueAtIndex(index uint16) objectivec.IObject
	RequestDeviceReset()
	UpdateDeviceSpecificConfigurationCompletionHandler(configuration objectivec.IObject, handler ErrorHandler)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomVirtioDevice) Init() VZCustomVirtioDevice {
	rv := objc.SendIfResponds[VZCustomVirtioDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomVirtioDevice) Autorelease() VZCustomVirtioDevice {
	rv := objc.SendIfResponds[VZCustomVirtioDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomVirtioDevice creates a new VZCustomVirtioDevice instance.
func NewVZCustomVirtioDevice() VZCustomVirtioDevice {
	class := getVZCustomVirtioDeviceClass()
	rv := objc.SendIfResponds[VZCustomVirtioDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) DriverFeaturesAtError(at uint32) (uint32, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("driverFeaturesAt:error:"), at, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) GuestMemoryAtPhysicalAddressLength(address uint64, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("guestMemoryAtPhysicalAddress:length:"), address, length)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) QueueAtIndex(index uint16) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("queueAtIndex:"), index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) RequestDeviceReset() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("requestDeviceReset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) UpdateDeviceSpecificConfigurationCompletionHandler(configuration objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("updateDeviceSpecificConfiguration:completionHandler:"), configuration, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("delegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDelegate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevice) DeviceQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("deviceQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UpdateDeviceSpecificConfiguration is a synchronous wrapper around [VZCustomVirtioDevice.UpdateDeviceSpecificConfigurationCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZCustomVirtioDevice) UpdateDeviceSpecificConfiguration(ctx context.Context, configuration objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v.UpdateDeviceSpecificConfigurationCompletionHandler(configuration, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

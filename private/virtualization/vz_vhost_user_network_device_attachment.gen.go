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

// The class instance for the [VZVhostUserNetworkDeviceAttachment] class.
var (
	_VZVhostUserNetworkDeviceAttachmentClass     VZVhostUserNetworkDeviceAttachmentClass
	_VZVhostUserNetworkDeviceAttachmentClassOnce sync.Once
)

func getVZVhostUserNetworkDeviceAttachmentClass() VZVhostUserNetworkDeviceAttachmentClass {
	_VZVhostUserNetworkDeviceAttachmentClassOnce.Do(func() {
		_VZVhostUserNetworkDeviceAttachmentClass = VZVhostUserNetworkDeviceAttachmentClass{class: objc.GetClass("_VZVhostUserNetworkDeviceAttachment")}
	})
	return _VZVhostUserNetworkDeviceAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVhostUserNetworkDeviceAttachmentClass returns the class object for _VZVhostUserNetworkDeviceAttachment.
func GetVZVhostUserNetworkDeviceAttachmentClass() VZVhostUserNetworkDeviceAttachmentClass {
	return getVZVhostUserNetworkDeviceAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVhostUserNetworkDeviceAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVhostUserNetworkDeviceAttachmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVhostUserNetworkDeviceAttachmentClass) Alloc() VZVhostUserNetworkDeviceAttachment {
	rv := objc.SendIfResponds[VZVhostUserNetworkDeviceAttachment](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVhostUserNetworkDeviceAttachment.GuestChecksumOffload]
//   - [VZVhostUserNetworkDeviceAttachment.GuestTcpSegmentationOffload]
//   - [VZVhostUserNetworkDeviceAttachment.HostChecksumOffload]
//   - [VZVhostUserNetworkDeviceAttachment.HostTcpSegmentationOffload]
//   - [VZVhostUserNetworkDeviceAttachment.Interface]
//   - [VZVhostUserNetworkDeviceAttachment.MaximumTransmissionUnit]
//   - [VZVhostUserNetworkDeviceAttachment.XpcService]
//   - [VZVhostUserNetworkDeviceAttachment.InitWithInterfaceError]
//   - [VZVhostUserNetworkDeviceAttachment.InitWithInterfaceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError]
//   - [VZVhostUserNetworkDeviceAttachment.InitWithInterfaceXpcServiceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError]
type VZVhostUserNetworkDeviceAttachment struct {
	publicapi.VZNetworkDeviceAttachment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVhostUserNetworkDeviceAttachmentFromID constructs a [VZVhostUserNetworkDeviceAttachment] from an objc.ID.
func VZVhostUserNetworkDeviceAttachmentFromID(id objc.ID) VZVhostUserNetworkDeviceAttachment {
	return VZVhostUserNetworkDeviceAttachment{VZNetworkDeviceAttachment: publicapi.VZNetworkDeviceAttachmentFromID(id)}
}

// Ensure VZVhostUserNetworkDeviceAttachment implements IVZVhostUserNetworkDeviceAttachment.
var _ IVZVhostUserNetworkDeviceAttachment = VZVhostUserNetworkDeviceAttachment{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVhostUserNetworkDeviceAttachment] class.
//
// # Methods
//
//   - [IVZVhostUserNetworkDeviceAttachment.GuestChecksumOffload]
//   - [IVZVhostUserNetworkDeviceAttachment.GuestTcpSegmentationOffload]
//   - [IVZVhostUserNetworkDeviceAttachment.HostChecksumOffload]
//   - [IVZVhostUserNetworkDeviceAttachment.HostTcpSegmentationOffload]
//   - [IVZVhostUserNetworkDeviceAttachment.Interface]
//   - [IVZVhostUserNetworkDeviceAttachment.MaximumTransmissionUnit]
//   - [IVZVhostUserNetworkDeviceAttachment.XpcService]
//   - [IVZVhostUserNetworkDeviceAttachment.InitWithInterfaceError]
//   - [IVZVhostUserNetworkDeviceAttachment.InitWithInterfaceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError]
//   - [IVZVhostUserNetworkDeviceAttachment.InitWithInterfaceXpcServiceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError]
type IVZVhostUserNetworkDeviceAttachment interface {
	publicapi.IVZNetworkDeviceAttachment

	// Topic: Methods

	GuestChecksumOffload() int64
	GuestTcpSegmentationOffload() int64
	HostChecksumOffload() int64
	HostTcpSegmentationOffload() int64
	Interface() string
	MaximumTransmissionUnit() int64
	XpcService() int64
	InitWithInterfaceError(interface_ objectivec.IObject) (VZVhostUserNetworkDeviceAttachment, error)
	InitWithInterfaceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError(interface_ objectivec.IObject, unit int64, offload int64, offload2 int64, offload3 int64, offload4 int64) (VZVhostUserNetworkDeviceAttachment, error)
	InitWithInterfaceXpcServiceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError(interface_ objectivec.IObject, service int64, unit int64, offload int64, offload2 int64, offload3 int64, offload4 int64) (VZVhostUserNetworkDeviceAttachment, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVhostUserNetworkDeviceAttachment) Init() VZVhostUserNetworkDeviceAttachment {
	rv := objc.SendIfResponds[VZVhostUserNetworkDeviceAttachment](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVhostUserNetworkDeviceAttachment) Autorelease() VZVhostUserNetworkDeviceAttachment {
	rv := objc.SendIfResponds[VZVhostUserNetworkDeviceAttachment](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVhostUserNetworkDeviceAttachment creates a new VZVhostUserNetworkDeviceAttachment instance.
func NewVZVhostUserNetworkDeviceAttachment() VZVhostUserNetworkDeviceAttachment {
	class := getVZVhostUserNetworkDeviceAttachmentClass()
	rv := objc.SendIfResponds[VZVhostUserNetworkDeviceAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVhostUserNetworkDeviceAttachmentWithInterfaceError(interface_ objectivec.IObject) (VZVhostUserNetworkDeviceAttachment, error) {
	var errorPtr objc.ID
	instance := getVZVhostUserNetworkDeviceAttachmentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterface:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVhostUserNetworkDeviceAttachment{}, &objc.UnrecognizedSelectorError{Selector: "initWithInterface:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterface:error:"), interface_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZVhostUserNetworkDeviceAttachment{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZVhostUserNetworkDeviceAttachment{}, objc.ErrInitFailed
	}
	return VZVhostUserNetworkDeviceAttachmentFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVhostUserNetworkDeviceAttachmentWithInterfaceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError(interface_ objectivec.IObject, unit int64, offload int64, offload2 int64, offload3 int64, offload4 int64) (VZVhostUserNetworkDeviceAttachment, error) {
	var errorPtr objc.ID
	instance := getVZVhostUserNetworkDeviceAttachmentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterface:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVhostUserNetworkDeviceAttachment{}, &objc.UnrecognizedSelectorError{Selector: "initWithInterface:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterface:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:"), interface_, unit, offload, offload2, offload3, offload4, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZVhostUserNetworkDeviceAttachment{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZVhostUserNetworkDeviceAttachment{}, objc.ErrInitFailed
	}
	return VZVhostUserNetworkDeviceAttachmentFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVhostUserNetworkDeviceAttachmentWithInterfaceXpcServiceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError(interface_ objectivec.IObject, service int64, unit int64, offload int64, offload2 int64, offload3 int64, offload4 int64) (VZVhostUserNetworkDeviceAttachment, error) {
	var errorPtr objc.ID
	instance := getVZVhostUserNetworkDeviceAttachmentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterface:xpcService:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVhostUserNetworkDeviceAttachment{}, &objc.UnrecognizedSelectorError{Selector: "initWithInterface:xpcService:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterface:xpcService:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:"), interface_, service, unit, offload, offload2, offload3, offload4, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZVhostUserNetworkDeviceAttachment{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZVhostUserNetworkDeviceAttachment{}, objc.ErrInitFailed
	}
	return VZVhostUserNetworkDeviceAttachmentFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) InitWithInterfaceError(interface_ objectivec.IObject) (VZVhostUserNetworkDeviceAttachment, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithInterface:error:"), interface_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZVhostUserNetworkDeviceAttachment), foundation.NSErrorFrom(errorPtr)
	}
	return VZVhostUserNetworkDeviceAttachmentFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) InitWithInterfaceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError(interface_ objectivec.IObject, unit int64, offload int64, offload2 int64, offload3 int64, offload4 int64) (VZVhostUserNetworkDeviceAttachment, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithInterface:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:"), interface_, unit, offload, offload2, offload3, offload4, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZVhostUserNetworkDeviceAttachment), foundation.NSErrorFrom(errorPtr)
	}
	return VZVhostUserNetworkDeviceAttachmentFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) InitWithInterfaceXpcServiceMaximumTransmissionUnitHostChecksumOffloadGuestChecksumOffloadHostTcpSegmentationOffloadGuestTcpSegmentationOffloadError(interface_ objectivec.IObject, service int64, unit int64, offload int64, offload2 int64, offload3 int64, offload4 int64) (VZVhostUserNetworkDeviceAttachment, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithInterface:xpcService:maximumTransmissionUnit:hostChecksumOffload:guestChecksumOffload:hostTcpSegmentationOffload:guestTcpSegmentationOffload:error:"), interface_, service, unit, offload, offload2, offload3, offload4, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZVhostUserNetworkDeviceAttachment), foundation.NSErrorFrom(errorPtr)
	}
	return VZVhostUserNetworkDeviceAttachmentFromID(rv), nil

}

func (_VZVhostUserNetworkDeviceAttachmentClass VZVhostUserNetworkDeviceAttachmentClass) _defaultMaximumTransmissionUnit() int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_VZVhostUserNetworkDeviceAttachmentClass.class), objc.Sel("_defaultMaximumTransmissionUnit"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DefaultMaximumTransmissionUnit is an exported wrapper for the private method _defaultMaximumTransmissionUnit.
func (_VZVhostUserNetworkDeviceAttachmentClass VZVhostUserNetworkDeviceAttachmentClass) DefaultMaximumTransmissionUnit() (int64, error) {
	if !objc.RespondsToSelector(objc.ID(_VZVhostUserNetworkDeviceAttachmentClass.class), objc.Sel("_defaultMaximumTransmissionUnit")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultMaximumTransmissionUnit"}
		return 0, err
	}
	return _VZVhostUserNetworkDeviceAttachmentClass._defaultMaximumTransmissionUnit(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDefaultMaximumTransmissionUnit reports whether the receiver responds to the private selector _defaultMaximumTransmissionUnit.
func (_VZVhostUserNetworkDeviceAttachmentClass VZVhostUserNetworkDeviceAttachmentClass) CanDefaultMaximumTransmissionUnit() bool {
	return objc.RespondsToSelector(objc.ID(_VZVhostUserNetworkDeviceAttachmentClass.class), objc.Sel("_defaultMaximumTransmissionUnit"))
}
func (_VZVhostUserNetworkDeviceAttachmentClass VZVhostUserNetworkDeviceAttachmentClass) _defaultOffloadMode() int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_VZVhostUserNetworkDeviceAttachmentClass.class), objc.Sel("_defaultOffloadMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DefaultOffloadMode is an exported wrapper for the private method _defaultOffloadMode.
func (_VZVhostUserNetworkDeviceAttachmentClass VZVhostUserNetworkDeviceAttachmentClass) DefaultOffloadMode() (int64, error) {
	if !objc.RespondsToSelector(objc.ID(_VZVhostUserNetworkDeviceAttachmentClass.class), objc.Sel("_defaultOffloadMode")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultOffloadMode"}
		return 0, err
	}
	return _VZVhostUserNetworkDeviceAttachmentClass._defaultOffloadMode(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDefaultOffloadMode reports whether the receiver responds to the private selector _defaultOffloadMode.
func (_VZVhostUserNetworkDeviceAttachmentClass VZVhostUserNetworkDeviceAttachmentClass) CanDefaultOffloadMode() bool {
	return objc.RespondsToSelector(objc.ID(_VZVhostUserNetworkDeviceAttachmentClass.class), objc.Sel("_defaultOffloadMode"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) GuestChecksumOffload() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("guestChecksumOffload"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) GuestTcpSegmentationOffload() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("guestTcpSegmentationOffload"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) HostChecksumOffload() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("hostChecksumOffload"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) HostTcpSegmentationOffload() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("hostTcpSegmentationOffload"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) Interface() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("interface"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) MaximumTransmissionUnit() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("maximumTransmissionUnit"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVhostUserNetworkDeviceAttachment) XpcService() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("xpcService"))
	return rv
}

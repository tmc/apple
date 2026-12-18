// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZIOUSBHostPassthroughDeviceConfiguration] class.
var (
	_VZIOUSBHostPassthroughDeviceConfigurationClass     VZIOUSBHostPassthroughDeviceConfigurationClass
	_VZIOUSBHostPassthroughDeviceConfigurationClassOnce sync.Once
)

func getVZIOUSBHostPassthroughDeviceConfigurationClass() VZIOUSBHostPassthroughDeviceConfigurationClass {
	_VZIOUSBHostPassthroughDeviceConfigurationClassOnce.Do(func() {
		_VZIOUSBHostPassthroughDeviceConfigurationClass = VZIOUSBHostPassthroughDeviceConfigurationClass{class: objc.GetClass("_VZIOUSBHostPassthroughDeviceConfiguration")}
	})
	return _VZIOUSBHostPassthroughDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZIOUSBHostPassthroughDeviceConfigurationClass returns the class object for _VZIOUSBHostPassthroughDeviceConfiguration.
func GetVZIOUSBHostPassthroughDeviceConfigurationClass() VZIOUSBHostPassthroughDeviceConfigurationClass {
	return getVZIOUSBHostPassthroughDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZIOUSBHostPassthroughDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZIOUSBHostPassthroughDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZIOUSBHostPassthroughDeviceConfigurationClass) Alloc() VZIOUSBHostPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZIOUSBHostPassthroughDeviceConfiguration.IsDuplicateConfiguration]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.MakeUSBDeviceWithVirtualMachine]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.Signature]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.Uuid]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.SetUuid]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.InitWithServiceError]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.DebugDescription]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.Description]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.Hash]
//   - [VZIOUSBHostPassthroughDeviceConfiguration.Superclass]
type VZIOUSBHostPassthroughDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZIOUSBHostPassthroughDeviceConfigurationFromID constructs a [VZIOUSBHostPassthroughDeviceConfiguration] from an objc.ID.
func VZIOUSBHostPassthroughDeviceConfigurationFromID(id objc.ID) VZIOUSBHostPassthroughDeviceConfiguration {
	return VZIOUSBHostPassthroughDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZIOUSBHostPassthroughDeviceConfiguration implements IVZIOUSBHostPassthroughDeviceConfiguration.
var _ IVZIOUSBHostPassthroughDeviceConfiguration = VZIOUSBHostPassthroughDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZIOUSBHostPassthroughDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.IsDuplicateConfiguration]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.MakeUSBDeviceWithVirtualMachine]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.Signature]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.Uuid]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.SetUuid]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.InitWithServiceError]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.DebugDescription]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.Description]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.Hash]
//   - [IVZIOUSBHostPassthroughDeviceConfiguration.Superclass]
type IVZIOUSBHostPassthroughDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	IsDuplicateConfiguration(configuration objectivec.IObject) bool
	MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject
	Signature() foundation.NSData
	Uuid() foundation.NSUUID
	SetUuid(value foundation.NSUUID)
	InitWithServiceError(service uint32) (VZIOUSBHostPassthroughDeviceConfiguration, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZIOUSBHostPassthroughDeviceConfiguration) Init() VZIOUSBHostPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZIOUSBHostPassthroughDeviceConfiguration) Autorelease() VZIOUSBHostPassthroughDeviceConfiguration {
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZIOUSBHostPassthroughDeviceConfiguration creates a new VZIOUSBHostPassthroughDeviceConfiguration instance.
func NewVZIOUSBHostPassthroughDeviceConfiguration() VZIOUSBHostPassthroughDeviceConfiguration {
	class := getVZIOUSBHostPassthroughDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZIOUSBHostPassthroughDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZIOUSBHostPassthroughDeviceConfigurationWithServiceError(service uint32) (VZIOUSBHostPassthroughDeviceConfiguration, error) {
	var errorPtr objc.ID
	instance := getVZIOUSBHostPassthroughDeviceConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithService:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZIOUSBHostPassthroughDeviceConfiguration{}, &objc.UnrecognizedSelectorError{Selector: "initWithService:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZIOUSBHostPassthroughDeviceConfiguration{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZIOUSBHostPassthroughDeviceConfiguration{}, objc.ErrInitFailed
	}
	return VZIOUSBHostPassthroughDeviceConfigurationFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) IsDuplicateConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isDuplicateConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) MakeUSBDeviceWithVirtualMachine(machine objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeUSBDeviceWithVirtualMachine:"), machine)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) InitWithServiceError(service uint32) (VZIOUSBHostPassthroughDeviceConfiguration, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZIOUSBHostPassthroughDeviceConfiguration), foundation.NSErrorFrom(errorPtr)
	}
	return VZIOUSBHostPassthroughDeviceConfigurationFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZIOUSBHostPassthroughDeviceConfigurationClass VZIOUSBHostPassthroughDeviceConfigurationClass) FromLocationIDError(id uint32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZIOUSBHostPassthroughDeviceConfigurationClass.class), objc.Sel("fromLocationID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) Signature() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("signature"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZIOUSBHostPassthroughDeviceConfiguration) SetUuid(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setUuid:"), value)
}

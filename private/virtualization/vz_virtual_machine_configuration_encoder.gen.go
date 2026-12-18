// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtualMachineConfigurationEncoder] class.
var (
	_VZVirtualMachineConfigurationEncoderClass     VZVirtualMachineConfigurationEncoderClass
	_VZVirtualMachineConfigurationEncoderClassOnce sync.Once
)

func getVZVirtualMachineConfigurationEncoderClass() VZVirtualMachineConfigurationEncoderClass {
	_VZVirtualMachineConfigurationEncoderClassOnce.Do(func() {
		_VZVirtualMachineConfigurationEncoderClass = VZVirtualMachineConfigurationEncoderClass{class: objc.GetClass("_VZVirtualMachineConfigurationEncoder")}
	})
	return _VZVirtualMachineConfigurationEncoderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtualMachineConfigurationEncoderClass returns the class object for _VZVirtualMachineConfigurationEncoder.
func GetVZVirtualMachineConfigurationEncoderClass() VZVirtualMachineConfigurationEncoderClass {
	return getVZVirtualMachineConfigurationEncoderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtualMachineConfigurationEncoderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtualMachineConfigurationEncoderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtualMachineConfigurationEncoderClass) Alloc() VZVirtualMachineConfigurationEncoder {
	rv := objc.SendIfResponds[VZVirtualMachineConfigurationEncoder](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtualMachineConfigurationEncoder.DataWithConfigurationFormatError]
//   - [VZVirtualMachineConfigurationEncoder.InitWithBaseURL]
type VZVirtualMachineConfigurationEncoder struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineConfigurationEncoderFromID constructs a [VZVirtualMachineConfigurationEncoder] from an objc.ID.
func VZVirtualMachineConfigurationEncoderFromID(id objc.ID) VZVirtualMachineConfigurationEncoder {
	return VZVirtualMachineConfigurationEncoder{objectivec.Object{ID: id}}
}

// Ensure VZVirtualMachineConfigurationEncoder implements IVZVirtualMachineConfigurationEncoder.
var _ IVZVirtualMachineConfigurationEncoder = VZVirtualMachineConfigurationEncoder{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtualMachineConfigurationEncoder] class.
//
// # Methods
//
//   - [IVZVirtualMachineConfigurationEncoder.DataWithConfigurationFormatError]
//   - [IVZVirtualMachineConfigurationEncoder.InitWithBaseURL]
type IVZVirtualMachineConfigurationEncoder interface {
	objectivec.IObject

	// Topic: Methods

	DataWithConfigurationFormatError(configuration objectivec.IObject, format uint64) (objectivec.IObject, error)
	InitWithBaseURL(url foundation.NSURL) VZVirtualMachineConfigurationEncoder
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtualMachineConfigurationEncoder) Init() VZVirtualMachineConfigurationEncoder {
	rv := objc.SendIfResponds[VZVirtualMachineConfigurationEncoder](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtualMachineConfigurationEncoder) Autorelease() VZVirtualMachineConfigurationEncoder {
	rv := objc.SendIfResponds[VZVirtualMachineConfigurationEncoder](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtualMachineConfigurationEncoder creates a new VZVirtualMachineConfigurationEncoder instance.
func NewVZVirtualMachineConfigurationEncoder() VZVirtualMachineConfigurationEncoder {
	class := getVZVirtualMachineConfigurationEncoderClass()
	rv := objc.SendIfResponds[VZVirtualMachineConfigurationEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZVirtualMachineConfigurationEncoderWithBaseURL(url foundation.NSURL) VZVirtualMachineConfigurationEncoder {
	instance := getVZVirtualMachineConfigurationEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZVirtualMachineConfigurationEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseURL:"), url)
	return VZVirtualMachineConfigurationEncoderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfigurationEncoder) DataWithConfigurationFormatError(configuration objectivec.IObject, format uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dataWithConfiguration:format:error:"), configuration, format, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfigurationEncoder) InitWithBaseURL(url foundation.NSURL) VZVirtualMachineConfigurationEncoder {
	rv := objc.SendIfResponds[VZVirtualMachineConfigurationEncoder](v.ID, objc.Sel("initWithBaseURL:"), url)
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCPUExitContext] class.
var (
	_VZCPUExitContextClass     VZCPUExitContextClass
	_VZCPUExitContextClassOnce sync.Once
)

func getVZCPUExitContextClass() VZCPUExitContextClass {
	_VZCPUExitContextClassOnce.Do(func() {
		_VZCPUExitContextClass = VZCPUExitContextClass{class: objc.GetClass("_VZCPUExitContext")}
	})
	return _VZCPUExitContextClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCPUExitContextClass returns the class object for _VZCPUExitContext.
func GetVZCPUExitContextClass() VZCPUExitContextClass {
	return getVZCPUExitContextClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCPUExitContextClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCPUExitContextClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCPUExitContextClass) Alloc() VZCPUExitContext {
	rv := objc.SendIfResponds[VZCPUExitContext](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCPUExitContext.CPUIndex]
//   - [VZCPUExitContext.GetPhysicalAddressForVirtualAddressError]
//   - [VZCPUExitContext.GetRegisterValueError]
//   - [VZCPUExitContext.GetSIMDRegisterValueError]
//   - [VZCPUExitContext.GetSystemRegisterValueError]
//   - [VZCPUExitContext.GuestMemoryAtPhysicalAddressLengthError]
//   - [VZCPUExitContext.SetRegisterValueError]
//   - [VZCPUExitContext.SetSIMDRegisterValueError]
//   - [VZCPUExitContext.SetSystemRegisterValueError]
type VZCPUExitContext struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCPUExitContextFromID constructs a [VZCPUExitContext] from an objc.ID.
func VZCPUExitContextFromID(id objc.ID) VZCPUExitContext {
	return VZCPUExitContext{objectivec.Object{ID: id}}
}

// Ensure VZCPUExitContext implements IVZCPUExitContext.
var _ IVZCPUExitContext = VZCPUExitContext{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCPUExitContext] class.
//
// # Methods
//
//   - [IVZCPUExitContext.CPUIndex]
//   - [IVZCPUExitContext.GetPhysicalAddressForVirtualAddressError]
//   - [IVZCPUExitContext.GetRegisterValueError]
//   - [IVZCPUExitContext.GetSIMDRegisterValueError]
//   - [IVZCPUExitContext.GetSystemRegisterValueError]
//   - [IVZCPUExitContext.GuestMemoryAtPhysicalAddressLengthError]
//   - [IVZCPUExitContext.SetRegisterValueError]
//   - [IVZCPUExitContext.SetSIMDRegisterValueError]
//   - [IVZCPUExitContext.SetSystemRegisterValueError]
type IVZCPUExitContext interface {
	objectivec.IObject

	// Topic: Methods

	CPUIndex() uint64
	GetPhysicalAddressForVirtualAddressError(address2 uint64) (uint64, error)
	GetRegisterValueError(register uint32) (uint64, error)
	GetSIMDRegisterValueError(sIMDRegister uint32, value *objc.ID) (bool, error)
	GetSystemRegisterValueError(register uint16) (uint64, error)
	GuestMemoryAtPhysicalAddressLengthError(address uint64, length uint64) (objectivec.IObject, error)
	SetRegisterValueError(register uint32, value uint64) (bool, error)
	SetSIMDRegisterValueError(sIMDRegister uint32, value objectivec.IObject) (bool, error)
	SetSystemRegisterValueError(register uint16, value uint64) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCPUExitContext) Init() VZCPUExitContext {
	rv := objc.SendIfResponds[VZCPUExitContext](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCPUExitContext) Autorelease() VZCPUExitContext {
	rv := objc.SendIfResponds[VZCPUExitContext](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCPUExitContext creates a new VZCPUExitContext instance.
func NewVZCPUExitContext() VZCPUExitContext {
	class := getVZCPUExitContextClass()
	rv := objc.SendIfResponds[VZCPUExitContext](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) GetPhysicalAddressForVirtualAddressError(address2 uint64) (uint64, error) {
	var address uint64
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("getPhysicalAddress:forVirtualAddress:error:"), unsafe.Pointer(&address), address2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("getPhysicalAddress:forVirtualAddress:error: returned NO with nil NSError")
	}
	return address, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) GetRegisterValueError(register uint32) (uint64, error) {
	var value uint64
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("getRegister:value:error:"), register, unsafe.Pointer(&value), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("getRegister:value:error: returned NO with nil NSError")
	}
	return value, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) GetSIMDRegisterValueError(sIMDRegister uint32, value *objc.ID) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("getSIMDRegister:value:error:"), sIMDRegister, unsafe.Pointer(value), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("getSIMDRegister:value:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) GetSystemRegisterValueError(register uint16) (uint64, error) {
	var value uint64
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("getSystemRegister:value:error:"), register, unsafe.Pointer(&value), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("getSystemRegister:value:error: returned NO with nil NSError")
	}
	return value, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) GuestMemoryAtPhysicalAddressLengthError(address uint64, length uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("guestMemoryAtPhysicalAddress:length:error:"), address, length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) SetRegisterValueError(register uint32, value uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("setRegister:value:error:"), register, value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setRegister:value:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) SetSIMDRegisterValueError(sIMDRegister uint32, value objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("setSIMDRegister:value:error:"), sIMDRegister, value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setSIMDRegister:value:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) SetSystemRegisterValueError(register uint16, value uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("setSystemRegister:value:error:"), register, value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setSystemRegister:value:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCPUExitContext) CPUIndex() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("CPUIndex"))
	return rv
}

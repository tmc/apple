// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMouse] class.
var (
	_VZMouseClass     VZMouseClass
	_VZMouseClassOnce sync.Once
)

func getVZMouseClass() VZMouseClass {
	_VZMouseClassOnce.Do(func() {
		_VZMouseClass = VZMouseClass{class: objc.GetClass("_VZMouse")}
	})
	return _VZMouseClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMouseClass returns the class object for _VZMouse.
func GetVZMouseClass() VZMouseClass {
	return getVZMouseClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMouseClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMouseClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMouseClass) Alloc() VZMouse {
	rv := objc.SendIfResponds[VZMouse](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMouse.SendMouseEvents]
type VZMouse struct {
	VZPointingDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMouseFromID constructs a [VZMouse] from an objc.ID.
func VZMouseFromID(id objc.ID) VZMouse {
	return VZMouse{VZPointingDevice: VZPointingDeviceFromID(id)}
}

// Ensure VZMouse implements IVZMouse.
var _ IVZMouse = VZMouse{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMouse] class.
//
// # Methods
//
//   - [IVZMouse.SendMouseEvents]
type IVZMouse interface {
	IVZPointingDevice

	// Topic: Methods

	SendMouseEvents(events objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMouse) Init() VZMouse {
	rv := objc.SendIfResponds[VZMouse](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMouse) Autorelease() VZMouse {
	rv := objc.SendIfResponds[VZMouse](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMouse creates a new VZMouse instance.
func NewVZMouse() VZMouse {
	class := getVZMouseClass()
	rv := objc.SendIfResponds[VZMouse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMouseWithTypeVirtualMachinePointingDeviceIndex(type_ int64, machine objectivec.IObject, index uint64) VZMouse {
	instance := getVZMouseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:virtualMachine:pointingDeviceIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMouse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:virtualMachine:pointingDeviceIndex:"), type_, machine, index)
	return VZMouseFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMouse) SendMouseEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMouseEvents:"), events)
}

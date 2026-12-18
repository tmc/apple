// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZKeyboard] class.
var (
	_VZKeyboardClass     VZKeyboardClass
	_VZKeyboardClassOnce sync.Once
)

func getVZKeyboardClass() VZKeyboardClass {
	_VZKeyboardClassOnce.Do(func() {
		_VZKeyboardClass = VZKeyboardClass{class: objc.GetClass("_VZKeyboard")}
	})
	return _VZKeyboardClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZKeyboardClass returns the class object for _VZKeyboard.
func GetVZKeyboardClass() VZKeyboardClass {
	return getVZKeyboardClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZKeyboardClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZKeyboardClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZKeyboardClass) Alloc() VZKeyboard {
	rv := objc.SendIfResponds[VZKeyboard](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZKeyboard.ActiveIndicators]
//   - [VZKeyboard.SendKeyEvents]
//   - [VZKeyboard.Type]
//   - [VZKeyboard.InitWithTypeVirtualMachineDeviceIdentifier]
type VZKeyboard struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZKeyboardFromID constructs a [VZKeyboard] from an objc.ID.
func VZKeyboardFromID(id objc.ID) VZKeyboard {
	return VZKeyboard{objectivec.Object{ID: id}}
}

// Ensure VZKeyboard implements IVZKeyboard.
var _ IVZKeyboard = VZKeyboard{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZKeyboard] class.
//
// # Methods
//
//   - [IVZKeyboard.ActiveIndicators]
//   - [IVZKeyboard.SendKeyEvents]
//   - [IVZKeyboard.Type]
//   - [IVZKeyboard.InitWithTypeVirtualMachineDeviceIdentifier]
type IVZKeyboard interface {
	objectivec.IObject

	// Topic: Methods

	ActiveIndicators() uint64
	SendKeyEvents(events objectivec.IObject)
	Type() int64
	InitWithTypeVirtualMachineDeviceIdentifier(type_ int64, machine objectivec.IObject, identifier uint32) VZKeyboard
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZKeyboard) Init() VZKeyboard {
	rv := objc.SendIfResponds[VZKeyboard](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZKeyboard) Autorelease() VZKeyboard {
	rv := objc.SendIfResponds[VZKeyboard](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZKeyboard creates a new VZKeyboard instance.
func NewVZKeyboard() VZKeyboard {
	class := getVZKeyboardClass()
	rv := objc.SendIfResponds[VZKeyboard](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZKeyboardWithTypeVirtualMachineDeviceIdentifier(type_ int64, machine objectivec.IObject, identifier uint32) VZKeyboard {
	instance := getVZKeyboardClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:virtualMachine:deviceIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZKeyboard{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:virtualMachine:deviceIdentifier:"), type_, machine, identifier)
	return VZKeyboardFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyboard) SendKeyEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendKeyEvents:"), events)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyboard) InitWithTypeVirtualMachineDeviceIdentifier(type_ int64, machine objectivec.IObject, identifier uint32) VZKeyboard {
	rv := objc.SendIfResponds[VZKeyboard](v.ID, objc.Sel("initWithType:virtualMachine:deviceIdentifier:"), type_, machine, identifier)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyboard) ActiveIndicators() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("activeIndicators"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZKeyboard) Type() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("type"))
	return rv
}

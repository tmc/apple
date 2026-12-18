// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZUSBKeyboard] class.
var (
	_VZUSBKeyboardClass     VZUSBKeyboardClass
	_VZUSBKeyboardClassOnce sync.Once
)

func getVZUSBKeyboardClass() VZUSBKeyboardClass {
	_VZUSBKeyboardClassOnce.Do(func() {
		_VZUSBKeyboardClass = VZUSBKeyboardClass{class: objc.GetClass("_VZUSBKeyboard")}
	})
	return _VZUSBKeyboardClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUSBKeyboardClass returns the class object for _VZUSBKeyboard.
func GetVZUSBKeyboardClass() VZUSBKeyboardClass {
	return getVZUSBKeyboardClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUSBKeyboardClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUSBKeyboardClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUSBKeyboardClass) Alloc() VZUSBKeyboard {
	rv := objc.SendIfResponds[VZUSBKeyboard](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZUSBKeyboard.InitWithConfiguration]
type VZUSBKeyboard struct {
	VZKeyboard
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBKeyboardFromID constructs a [VZUSBKeyboard] from an objc.ID.
func VZUSBKeyboardFromID(id objc.ID) VZUSBKeyboard {
	return VZUSBKeyboard{VZKeyboard: VZKeyboardFromID(id)}
}

// Ensure VZUSBKeyboard implements IVZUSBKeyboard.
var _ IVZUSBKeyboard = VZUSBKeyboard{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUSBKeyboard] class.
//
// # Methods
//
//   - [IVZUSBKeyboard.InitWithConfiguration]
type IVZUSBKeyboard interface {
	IVZKeyboard

	// Topic: Methods

	InitWithConfiguration(configuration objectivec.IObject) VZUSBKeyboard
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZUSBKeyboard) Init() VZUSBKeyboard {
	rv := objc.SendIfResponds[VZUSBKeyboard](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUSBKeyboard) Autorelease() VZUSBKeyboard {
	rv := objc.SendIfResponds[VZUSBKeyboard](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBKeyboard creates a new VZUSBKeyboard instance.
func NewVZUSBKeyboard() VZUSBKeyboard {
	class := getVZUSBKeyboardClass()
	rv := objc.SendIfResponds[VZUSBKeyboard](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZUSBKeyboardWithConfiguration(configuration objectivec.IObject) VZUSBKeyboard {
	instance := getVZUSBKeyboardClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZUSBKeyboard{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return VZUSBKeyboardFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZUSBKeyboardWithTypeVirtualMachineDeviceIdentifier(type_ int64, machine objectivec.IObject, identifier uint32) VZUSBKeyboard {
	instance := getVZUSBKeyboardClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:virtualMachine:deviceIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZUSBKeyboard{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:virtualMachine:deviceIdentifier:"), type_, machine, identifier)
	return VZUSBKeyboardFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBKeyboard) InitWithConfiguration(configuration objectivec.IObject) VZUSBKeyboard {
	rv := objc.SendIfResponds[VZUSBKeyboard](v.ID, objc.Sel("initWithConfiguration:"), configuration)
	return rv
}

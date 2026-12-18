// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMacSerialNumber] class.
var (
	_VZMacSerialNumberClass     VZMacSerialNumberClass
	_VZMacSerialNumberClassOnce sync.Once
)

func getVZMacSerialNumberClass() VZMacSerialNumberClass {
	_VZMacSerialNumberClassOnce.Do(func() {
		_VZMacSerialNumberClass = VZMacSerialNumberClass{class: objc.GetClass("_VZMacSerialNumber")}
	})
	return _VZMacSerialNumberClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacSerialNumberClass returns the class object for _VZMacSerialNumber.
func GetVZMacSerialNumberClass() VZMacSerialNumberClass {
	return getVZMacSerialNumberClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacSerialNumberClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacSerialNumberClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacSerialNumberClass) Alloc() VZMacSerialNumber {
	rv := objc.SendIfResponds[VZMacSerialNumber](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacSerialNumber.String]
//   - [VZMacSerialNumber.InitWithString]
type VZMacSerialNumber struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacSerialNumberFromID constructs a [VZMacSerialNumber] from an objc.ID.
func VZMacSerialNumberFromID(id objc.ID) VZMacSerialNumber {
	return VZMacSerialNumber{objectivec.Object{ID: id}}
}

// Ensure VZMacSerialNumber implements IVZMacSerialNumber.
var _ IVZMacSerialNumber = VZMacSerialNumber{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacSerialNumber] class.
//
// # Methods
//
//   - [IVZMacSerialNumber.String]
//   - [IVZMacSerialNumber.InitWithString]
type IVZMacSerialNumber interface {
	objectivec.IObject

	// Topic: Methods

	String() string
	InitWithString(string_ objectivec.IObject) VZMacSerialNumber
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacSerialNumber) Init() VZMacSerialNumber {
	rv := objc.SendIfResponds[VZMacSerialNumber](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacSerialNumber) Autorelease() VZMacSerialNumber {
	rv := objc.SendIfResponds[VZMacSerialNumber](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacSerialNumber creates a new VZMacSerialNumber instance.
func NewVZMacSerialNumber() VZMacSerialNumber {
	class := getVZMacSerialNumberClass()
	rv := objc.SendIfResponds[VZMacSerialNumber](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMacSerialNumberWithString(string_ objectivec.IObject) VZMacSerialNumber {
	instance := getVZMacSerialNumberClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithString:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMacSerialNumber{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithString:"), string_)
	return VZMacSerialNumberFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacSerialNumber) InitWithString(string_ objectivec.IObject) VZMacSerialNumber {
	rv := objc.SendIfResponds[VZMacSerialNumber](v.ID, objc.Sel("initWithString:"), string_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacSerialNumber) String() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("string"))
	return foundation.NSStringFromID(rv).String()
}

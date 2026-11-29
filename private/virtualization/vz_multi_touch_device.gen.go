// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMultiTouchDevice] class.
var (
	_VZMultiTouchDeviceClass     VZMultiTouchDeviceClass
	_VZMultiTouchDeviceClassOnce sync.Once
)

func getVZMultiTouchDeviceClass() VZMultiTouchDeviceClass {
	_VZMultiTouchDeviceClassOnce.Do(func() {
		_VZMultiTouchDeviceClass = VZMultiTouchDeviceClass{class: objc.GetClass("_VZMultiTouchDevice")}
	})
	return _VZMultiTouchDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMultiTouchDeviceClass returns the class object for _VZMultiTouchDevice.
func GetVZMultiTouchDeviceClass() VZMultiTouchDeviceClass {
	return getVZMultiTouchDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMultiTouchDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMultiTouchDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMultiTouchDeviceClass) Alloc() VZMultiTouchDevice {
	rv := objc.SendIfResponds[VZMultiTouchDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMultiTouchDevice.AssociationIdentifier]
//   - [VZMultiTouchDevice.SendMultiTouchEvents]
type VZMultiTouchDevice struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMultiTouchDeviceFromID constructs a [VZMultiTouchDevice] from an objc.ID.
func VZMultiTouchDeviceFromID(id objc.ID) VZMultiTouchDevice {
	return VZMultiTouchDevice{objectivec.Object{ID: id}}
}

// Ensure VZMultiTouchDevice implements IVZMultiTouchDevice.
var _ IVZMultiTouchDevice = VZMultiTouchDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMultiTouchDevice] class.
//
// # Methods
//
//   - [IVZMultiTouchDevice.AssociationIdentifier]
//   - [IVZMultiTouchDevice.SendMultiTouchEvents]
type IVZMultiTouchDevice interface {
	objectivec.IObject

	// Topic: Methods

	AssociationIdentifier() foundation.NSUUID
	SendMultiTouchEvents(events objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMultiTouchDevice) Init() VZMultiTouchDevice {
	rv := objc.SendIfResponds[VZMultiTouchDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMultiTouchDevice) Autorelease() VZMultiTouchDevice {
	rv := objc.SendIfResponds[VZMultiTouchDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMultiTouchDevice creates a new VZMultiTouchDevice instance.
func NewVZMultiTouchDevice() VZMultiTouchDevice {
	class := getVZMultiTouchDeviceClass()
	rv := objc.SendIfResponds[VZMultiTouchDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDevice) SendMultiTouchEvents(events objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMultiTouchEvents:"), events)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMultiTouchDevice) AssociationIdentifier() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("associationIdentifier"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

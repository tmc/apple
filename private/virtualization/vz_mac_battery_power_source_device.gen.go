// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMacBatteryPowerSourceDevice] class.
var (
	_VZMacBatteryPowerSourceDeviceClass     VZMacBatteryPowerSourceDeviceClass
	_VZMacBatteryPowerSourceDeviceClassOnce sync.Once
)

func getVZMacBatteryPowerSourceDeviceClass() VZMacBatteryPowerSourceDeviceClass {
	_VZMacBatteryPowerSourceDeviceClassOnce.Do(func() {
		_VZMacBatteryPowerSourceDeviceClass = VZMacBatteryPowerSourceDeviceClass{class: objc.GetClass("_VZMacBatteryPowerSourceDevice")}
	})
	return _VZMacBatteryPowerSourceDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacBatteryPowerSourceDeviceClass returns the class object for _VZMacBatteryPowerSourceDevice.
func GetVZMacBatteryPowerSourceDeviceClass() VZMacBatteryPowerSourceDeviceClass {
	return getVZMacBatteryPowerSourceDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacBatteryPowerSourceDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacBatteryPowerSourceDeviceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacBatteryPowerSourceDeviceClass) Alloc() VZMacBatteryPowerSourceDevice {
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDevice](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacBatteryPowerSourceDevice.BatterySourceDidUpdateCharge]
//   - [VZMacBatteryPowerSourceDevice.BatterySourceDidUpdateConnectivity]
//   - [VZMacBatteryPowerSourceDevice.Source]
//   - [VZMacBatteryPowerSourceDevice.SetSource]
//   - [VZMacBatteryPowerSourceDevice.DebugDescription]
//   - [VZMacBatteryPowerSourceDevice.Description]
//   - [VZMacBatteryPowerSourceDevice.Hash]
//   - [VZMacBatteryPowerSourceDevice.Superclass]
type VZMacBatteryPowerSourceDevice struct {
	VZPowerSourceDevice
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacBatteryPowerSourceDeviceFromID constructs a [VZMacBatteryPowerSourceDevice] from an objc.ID.
func VZMacBatteryPowerSourceDeviceFromID(id objc.ID) VZMacBatteryPowerSourceDevice {
	return VZMacBatteryPowerSourceDevice{VZPowerSourceDevice: VZPowerSourceDeviceFromID(id)}
}

// Ensure VZMacBatteryPowerSourceDevice implements IVZMacBatteryPowerSourceDevice.
var _ IVZMacBatteryPowerSourceDevice = VZMacBatteryPowerSourceDevice{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacBatteryPowerSourceDevice] class.
//
// # Methods
//
//   - [IVZMacBatteryPowerSourceDevice.BatterySourceDidUpdateCharge]
//   - [IVZMacBatteryPowerSourceDevice.BatterySourceDidUpdateConnectivity]
//   - [IVZMacBatteryPowerSourceDevice.Source]
//   - [IVZMacBatteryPowerSourceDevice.SetSource]
//   - [IVZMacBatteryPowerSourceDevice.DebugDescription]
//   - [IVZMacBatteryPowerSourceDevice.Description]
//   - [IVZMacBatteryPowerSourceDevice.Hash]
//   - [IVZMacBatteryPowerSourceDevice.Superclass]
type IVZMacBatteryPowerSourceDevice interface {
	IVZPowerSourceDevice

	// Topic: Methods

	BatterySourceDidUpdateCharge(source objectivec.IObject, charge float64)
	BatterySourceDidUpdateConnectivity(source objectivec.IObject, connectivity int64)
	Source() IVZMacBatterySource
	SetSource(value IVZMacBatterySource)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacBatteryPowerSourceDevice) Init() VZMacBatteryPowerSourceDevice {
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDevice](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacBatteryPowerSourceDevice) Autorelease() VZMacBatteryPowerSourceDevice {
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDevice](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacBatteryPowerSourceDevice creates a new VZMacBatteryPowerSourceDevice instance.
func NewVZMacBatteryPowerSourceDevice() VZMacBatteryPowerSourceDevice {
	class := getVZMacBatteryPowerSourceDeviceClass()
	rv := objc.SendIfResponds[VZMacBatteryPowerSourceDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) BatterySourceDidUpdateCharge(source objectivec.IObject, charge float64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("batterySource:didUpdateCharge:"), source, charge)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) BatterySourceDidUpdateConnectivity(source objectivec.IObject, connectivity int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("batterySource:didUpdateConnectivity:"), source, connectivity)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) Source() IVZMacBatterySource {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("source"))
	return VZMacBatterySourceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) SetSource(value IVZMacBatterySource) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSource:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatteryPowerSourceDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

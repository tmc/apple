// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacSyntheticBatterySource] class.
var (
	_VZMacSyntheticBatterySourceClass     VZMacSyntheticBatterySourceClass
	_VZMacSyntheticBatterySourceClassOnce sync.Once
)

func getVZMacSyntheticBatterySourceClass() VZMacSyntheticBatterySourceClass {
	_VZMacSyntheticBatterySourceClassOnce.Do(func() {
		_VZMacSyntheticBatterySourceClass = VZMacSyntheticBatterySourceClass{class: objc.GetClass("_VZMacSyntheticBatterySource")}
	})
	return _VZMacSyntheticBatterySourceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacSyntheticBatterySourceClass returns the class object for _VZMacSyntheticBatterySource.
func GetVZMacSyntheticBatterySourceClass() VZMacSyntheticBatterySourceClass {
	return getVZMacSyntheticBatterySourceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacSyntheticBatterySourceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacSyntheticBatterySourceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacSyntheticBatterySourceClass) Alloc() VZMacSyntheticBatterySource {
	rv := objc.SendIfResponds[VZMacSyntheticBatterySource](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacSyntheticBatterySource.Charge]
//   - [VZMacSyntheticBatterySource.SetCharge]
//   - [VZMacSyntheticBatterySource.Connectivity]
//   - [VZMacSyntheticBatterySource.SetConnectivity]
type VZMacSyntheticBatterySource struct {
	VZMacBatterySource
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacSyntheticBatterySourceFromID constructs a [VZMacSyntheticBatterySource] from an objc.ID.
func VZMacSyntheticBatterySourceFromID(id objc.ID) VZMacSyntheticBatterySource {
	return VZMacSyntheticBatterySource{VZMacBatterySource: VZMacBatterySourceFromID(id)}
}

// Ensure VZMacSyntheticBatterySource implements IVZMacSyntheticBatterySource.
var _ IVZMacSyntheticBatterySource = VZMacSyntheticBatterySource{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacSyntheticBatterySource] class.
//
// # Methods
//
//   - [IVZMacSyntheticBatterySource.Charge]
//   - [IVZMacSyntheticBatterySource.SetCharge]
//   - [IVZMacSyntheticBatterySource.Connectivity]
//   - [IVZMacSyntheticBatterySource.SetConnectivity]
type IVZMacSyntheticBatterySource interface {
	IVZMacBatterySource

	// Topic: Methods

	Charge() float64
	SetCharge(value float64)
	Connectivity() int64
	SetConnectivity(value int64)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacSyntheticBatterySource) Init() VZMacSyntheticBatterySource {
	rv := objc.SendIfResponds[VZMacSyntheticBatterySource](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacSyntheticBatterySource) Autorelease() VZMacSyntheticBatterySource {
	rv := objc.SendIfResponds[VZMacSyntheticBatterySource](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacSyntheticBatterySource creates a new VZMacSyntheticBatterySource instance.
func NewVZMacSyntheticBatterySource() VZMacSyntheticBatterySource {
	class := getVZMacSyntheticBatterySourceClass()
	rv := objc.SendIfResponds[VZMacSyntheticBatterySource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacSyntheticBatterySource) Charge() float64 {
	rv := objc.SendIfResponds[float64](v.ID, objc.Sel("charge"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacSyntheticBatterySource) SetCharge(value float64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCharge:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacSyntheticBatterySource) Connectivity() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("connectivity"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacSyntheticBatterySource) SetConnectivity(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setConnectivity:"), value)
}

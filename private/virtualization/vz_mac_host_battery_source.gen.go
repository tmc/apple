// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacHostBatterySource] class.
var (
	_VZMacHostBatterySourceClass     VZMacHostBatterySourceClass
	_VZMacHostBatterySourceClassOnce sync.Once
)

func getVZMacHostBatterySourceClass() VZMacHostBatterySourceClass {
	_VZMacHostBatterySourceClassOnce.Do(func() {
		_VZMacHostBatterySourceClass = VZMacHostBatterySourceClass{class: objc.GetClass("_VZMacHostBatterySource")}
	})
	return _VZMacHostBatterySourceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacHostBatterySourceClass returns the class object for _VZMacHostBatterySource.
func GetVZMacHostBatterySourceClass() VZMacHostBatterySourceClass {
	return getVZMacHostBatterySourceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacHostBatterySourceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacHostBatterySourceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacHostBatterySourceClass) Alloc() VZMacHostBatterySource {
	rv := objc.SendIfResponds[VZMacHostBatterySource](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacHostBatterySource struct {
	VZMacBatterySource
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacHostBatterySourceFromID constructs a [VZMacHostBatterySource] from an objc.ID.
func VZMacHostBatterySourceFromID(id objc.ID) VZMacHostBatterySource {
	return VZMacHostBatterySource{VZMacBatterySource: VZMacBatterySourceFromID(id)}
}

// Ensure VZMacHostBatterySource implements IVZMacHostBatterySource.
var _ IVZMacHostBatterySource = VZMacHostBatterySource{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacHostBatterySource] class.
type IVZMacHostBatterySource interface {
	IVZMacBatterySource
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacHostBatterySource) Init() VZMacHostBatterySource {
	rv := objc.SendIfResponds[VZMacHostBatterySource](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacHostBatterySource) Autorelease() VZMacHostBatterySource {
	rv := objc.SendIfResponds[VZMacHostBatterySource](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacHostBatterySource creates a new VZMacHostBatterySource instance.
func NewVZMacHostBatterySource() VZMacHostBatterySource {
	class := getVZMacHostBatterySourceClass()
	rv := objc.SendIfResponds[VZMacHostBatterySource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZMacBatterySourceObserver protocol.
type VZMacBatterySourceObserver interface {
	objectivec.IObject

	// BatterySourceDidUpdateCharge protocol.
	BatterySourceDidUpdateCharge(source objectivec.IObject, charge float64)

	// BatterySourceDidUpdateConnectivity protocol.
	BatterySourceDidUpdateConnectivity(source objectivec.IObject, connectivity int64)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacBatterySourceObserverObject wraps an existing Objective-C object that conforms to the VZMacBatterySourceObserver protocol.
type VZMacBatterySourceObserverObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZMacBatterySourceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacBatterySourceObserverObjectFromID constructs a [VZMacBatterySourceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZMacBatterySourceObserverObjectFromID(id objc.ID) VZMacBatterySourceObserverObject {
	return VZMacBatterySourceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZMacBatterySourceObserverObject) BatterySourceDidUpdateCharge(source objectivec.IObject, charge float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("batterySource:didUpdateCharge:"), source, charge)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZMacBatterySourceObserverObject) BatterySourceDidUpdateConnectivity(source objectivec.IObject, connectivity int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("batterySource:didUpdateConnectivity:"), source, connectivity)
}

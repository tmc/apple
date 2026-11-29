// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacGraphicsDevice extends [publicapi.VZMacGraphicsDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacGraphicsDevice{VZMacGraphicsDevice: x}
//
// # Methods
//
//   - [VZMacGraphicsDevice._deviceFeatureLevel]
//   - [VZMacGraphicsDevice.DeviceFeatureLevel]
//   - [VZMacGraphicsDevice.CanDeviceFeatureLevel]
//   - [VZMacGraphicsDevice._prefersLowPower]
//   - [VZMacGraphicsDevice.PrefersLowPower]
//   - [VZMacGraphicsDevice.CanPrefersLowPower]
type VZMacGraphicsDevice struct {
	publicapi.VZMacGraphicsDevice
}

var _ publicapi.IVZMacGraphicsDevice = VZMacGraphicsDevice{}

func (v VZMacGraphicsDevice) _deviceFeatureLevel() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_deviceFeatureLevel"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DeviceFeatureLevel is an exported wrapper for the private method _deviceFeatureLevel.
func (v VZMacGraphicsDevice) DeviceFeatureLevel() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_deviceFeatureLevel")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deviceFeatureLevel"}
		return 0, err
	}
	return v._deviceFeatureLevel(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDeviceFeatureLevel reports whether the receiver responds to the private selector _deviceFeatureLevel.
func (v VZMacGraphicsDevice) CanDeviceFeatureLevel() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_deviceFeatureLevel"))
}
func (v VZMacGraphicsDevice) _prefersLowPower() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_prefersLowPower"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PrefersLowPower is an exported wrapper for the private method _prefersLowPower.
func (v VZMacGraphicsDevice) PrefersLowPower() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_prefersLowPower")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_prefersLowPower"}
		return false, err
	}
	return v._prefersLowPower(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPrefersLowPower reports whether the receiver responds to the private selector _prefersLowPower.
func (v VZMacGraphicsDevice) CanPrefersLowPower() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_prefersLowPower"))
}

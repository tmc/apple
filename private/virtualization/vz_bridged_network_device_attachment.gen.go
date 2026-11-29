// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZBridgedNetworkDeviceAttachment extends [publicapi.VZBridgedNetworkDeviceAttachment] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZBridgedNetworkDeviceAttachment{VZBridgedNetworkDeviceAttachment: x}
//
// # Methods
//
//   - [VZBridgedNetworkDeviceAttachment._setMacNatEnabled]
//   - [VZBridgedNetworkDeviceAttachment.SetMacNatEnabled]
//   - [VZBridgedNetworkDeviceAttachment.CanSetMacNatEnabled]
//   - [VZBridgedNetworkDeviceAttachment._macNatEnabled]
//   - [VZBridgedNetworkDeviceAttachment.CanMacNatEnabled]
//   - [VZBridgedNetworkDeviceAttachment.MacNatEnabled]
//   - [VZBridgedNetworkDeviceAttachment.Set_macNatEnabled]
type VZBridgedNetworkDeviceAttachment struct {
	publicapi.VZBridgedNetworkDeviceAttachment
}

var _ publicapi.IVZBridgedNetworkDeviceAttachment = VZBridgedNetworkDeviceAttachment{}

func (v VZBridgedNetworkDeviceAttachment) _setMacNatEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMacNatEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetMacNatEnabled is an exported wrapper for the private method _setMacNatEnabled.
func (v VZBridgedNetworkDeviceAttachment) SetMacNatEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setMacNatEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setMacNatEnabled:"}
		return err
	}
	v._setMacNatEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetMacNatEnabled reports whether the receiver responds to the private selector _setMacNatEnabled:.
func (v VZBridgedNetworkDeviceAttachment) CanSetMacNatEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setMacNatEnabled:"))
}

func (v VZBridgedNetworkDeviceAttachment) _macNatEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_macNatEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMacNatEnabled reports whether the receiver responds to the private selector _macNatEnabled.
func (v VZBridgedNetworkDeviceAttachment) CanMacNatEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_macNatEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MacNatEnabled is an exported wrapper for the private property _macNatEnabled.
func (v VZBridgedNetworkDeviceAttachment) MacNatEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_macNatEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_macNatEnabled"}
	}
	return v._macNatEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBridgedNetworkDeviceAttachment) Set_macNatEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMacNatEnabled:"), value)
}

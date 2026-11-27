// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZNATNetworkDeviceAttachment extends [publicapi.VZNATNetworkDeviceAttachment] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZNATNetworkDeviceAttachment{VZNATNetworkDeviceAttachment: x}
//
// # Methods
//
//   - [VZNATNetworkDeviceAttachment._setInterfaceIsolationEnabled]
//   - [VZNATNetworkDeviceAttachment.SetInterfaceIsolationEnabled]
//   - [VZNATNetworkDeviceAttachment.CanSetInterfaceIsolationEnabled]
//   - [VZNATNetworkDeviceAttachment._interfaceIsolationEnabled]
//   - [VZNATNetworkDeviceAttachment.CanInterfaceIsolationEnabled]
//   - [VZNATNetworkDeviceAttachment.InterfaceIsolationEnabled]
//   - [VZNATNetworkDeviceAttachment.Set_interfaceIsolationEnabled]
type VZNATNetworkDeviceAttachment struct {
	publicapi.VZNATNetworkDeviceAttachment
}

var _ publicapi.IVZNATNetworkDeviceAttachment = VZNATNetworkDeviceAttachment{}

func (v VZNATNetworkDeviceAttachment) _setInterfaceIsolationEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setInterfaceIsolationEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetInterfaceIsolationEnabled is an exported wrapper for the private method _setInterfaceIsolationEnabled.
func (v VZNATNetworkDeviceAttachment) SetInterfaceIsolationEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setInterfaceIsolationEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setInterfaceIsolationEnabled:"}
		return err
	}
	v._setInterfaceIsolationEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetInterfaceIsolationEnabled reports whether the receiver responds to the private selector _setInterfaceIsolationEnabled:.
func (v VZNATNetworkDeviceAttachment) CanSetInterfaceIsolationEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setInterfaceIsolationEnabled:"))
}

func (v VZNATNetworkDeviceAttachment) _interfaceIsolationEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_interfaceIsolationEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInterfaceIsolationEnabled reports whether the receiver responds to the private selector _interfaceIsolationEnabled.
func (v VZNATNetworkDeviceAttachment) CanInterfaceIsolationEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_interfaceIsolationEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InterfaceIsolationEnabled is an exported wrapper for the private property _interfaceIsolationEnabled.
func (v VZNATNetworkDeviceAttachment) InterfaceIsolationEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_interfaceIsolationEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_interfaceIsolationEnabled"}
	}
	return v._interfaceIsolationEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZNATNetworkDeviceAttachment) Set_interfaceIsolationEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setInterfaceIsolationEnabled:"), value)
}

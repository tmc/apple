// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacOSInstaller extends [publicapi.VZMacOSInstaller] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacOSInstaller{VZMacOSInstaller: x}
//
// # Methods
//
//   - [VZMacOSInstaller._disableMobileDeviceUpdate]
//   - [VZMacOSInstaller.DisableMobileDeviceUpdate]
//   - [VZMacOSInstaller.CanDisableMobileDeviceUpdate]
type VZMacOSInstaller struct {
	publicapi.VZMacOSInstaller
}

var _ publicapi.IVZMacOSInstaller = VZMacOSInstaller{}

func (v VZMacOSInstaller) _disableMobileDeviceUpdate() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_disableMobileDeviceUpdate"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DisableMobileDeviceUpdate is an exported wrapper for the private method _disableMobileDeviceUpdate.
func (v VZMacOSInstaller) DisableMobileDeviceUpdate() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_disableMobileDeviceUpdate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_disableMobileDeviceUpdate"}
		return err
	}
	v._disableMobileDeviceUpdate()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDisableMobileDeviceUpdate reports whether the receiver responds to the private selector _disableMobileDeviceUpdate.
func (v VZMacOSInstaller) CanDisableMobileDeviceUpdate() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_disableMobileDeviceUpdate"))
}

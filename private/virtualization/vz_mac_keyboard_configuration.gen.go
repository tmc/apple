// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacKeyboardConfiguration extends [publicapi.VZMacKeyboardConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacKeyboardConfiguration{VZMacKeyboardConfiguration: x}
//
// # Methods
//
//   - [VZMacKeyboardConfiguration._setSoftwareKeyboard]
//   - [VZMacKeyboardConfiguration.SetSoftwareKeyboard]
//   - [VZMacKeyboardConfiguration.CanSetSoftwareKeyboard]
//   - [VZMacKeyboardConfiguration._setSupportsGlobeKey]
//   - [VZMacKeyboardConfiguration.SetSupportsGlobeKey]
//   - [VZMacKeyboardConfiguration.CanSetSupportsGlobeKey]
//   - [VZMacKeyboardConfiguration._softwareKeyboard]
//   - [VZMacKeyboardConfiguration.CanSoftwareKeyboard]
//   - [VZMacKeyboardConfiguration.SoftwareKeyboard]
//   - [VZMacKeyboardConfiguration.Set_softwareKeyboard]
//   - [VZMacKeyboardConfiguration._supportsGlobeKey]
//   - [VZMacKeyboardConfiguration.CanSupportsGlobeKey]
//   - [VZMacKeyboardConfiguration.SupportsGlobeKey]
//   - [VZMacKeyboardConfiguration.Set_supportsGlobeKey]
type VZMacKeyboardConfiguration struct {
	publicapi.VZMacKeyboardConfiguration
}

var _ publicapi.IVZMacKeyboardConfiguration = VZMacKeyboardConfiguration{}

func (v VZMacKeyboardConfiguration) _setSoftwareKeyboard(keyboard bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSoftwareKeyboard:"), keyboard)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSoftwareKeyboard is an exported wrapper for the private method _setSoftwareKeyboard.
func (v VZMacKeyboardConfiguration) SetSoftwareKeyboard(keyboard bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setSoftwareKeyboard:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSoftwareKeyboard:"}
		return err
	}
	v._setSoftwareKeyboard(keyboard)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetSoftwareKeyboard reports whether the receiver responds to the private selector _setSoftwareKeyboard:.
func (v VZMacKeyboardConfiguration) CanSetSoftwareKeyboard() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setSoftwareKeyboard:"))
}
func (v VZMacKeyboardConfiguration) _setSupportsGlobeKey(key bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSupportsGlobeKey:"), key)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSupportsGlobeKey is an exported wrapper for the private method _setSupportsGlobeKey.
func (v VZMacKeyboardConfiguration) SetSupportsGlobeKey(key bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setSupportsGlobeKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSupportsGlobeKey:"}
		return err
	}
	v._setSupportsGlobeKey(key)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetSupportsGlobeKey reports whether the receiver responds to the private selector _setSupportsGlobeKey:.
func (v VZMacKeyboardConfiguration) CanSetSupportsGlobeKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setSupportsGlobeKey:"))
}

func (v VZMacKeyboardConfiguration) _softwareKeyboard() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_softwareKeyboard"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSoftwareKeyboard reports whether the receiver responds to the private selector _softwareKeyboard.
func (v VZMacKeyboardConfiguration) CanSoftwareKeyboard() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_softwareKeyboard"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SoftwareKeyboard is an exported wrapper for the private property _softwareKeyboard.
func (v VZMacKeyboardConfiguration) SoftwareKeyboard() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_softwareKeyboard")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_softwareKeyboard"}
	}
	return v._softwareKeyboard(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacKeyboardConfiguration) Set_softwareKeyboard(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSoftwareKeyboard:"), value)
}
func (v VZMacKeyboardConfiguration) _supportsGlobeKey() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_supportsGlobeKey"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSupportsGlobeKey reports whether the receiver responds to the private selector _supportsGlobeKey.
func (v VZMacKeyboardConfiguration) CanSupportsGlobeKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_supportsGlobeKey"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SupportsGlobeKey is an exported wrapper for the private property _supportsGlobeKey.
func (v VZMacKeyboardConfiguration) SupportsGlobeKey() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_supportsGlobeKey")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_supportsGlobeKey"}
	}
	return v._supportsGlobeKey(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacKeyboardConfiguration) Set_supportsGlobeKey(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSupportsGlobeKey:"), value)
}

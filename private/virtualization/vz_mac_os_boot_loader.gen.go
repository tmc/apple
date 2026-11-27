// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacOSBootLoader extends [publicapi.VZMacOSBootLoader] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacOSBootLoader{VZMacOSBootLoader: x}
//
// # Methods
//
//   - [VZMacOSBootLoader._setROMURL]
//   - [VZMacOSBootLoader.SetROMURL]
//   - [VZMacOSBootLoader.CanSetROMURL]
//   - [VZMacOSBootLoader._romURL]
//   - [VZMacOSBootLoader.CanRomURL]
//   - [VZMacOSBootLoader.RomURL]
//   - [VZMacOSBootLoader.Set_romURL]
//   - [VZMacOSBootLoader.CanSetRomURL]
//   - [VZMacOSBootLoader.SetRomURL]
type VZMacOSBootLoader struct {
	publicapi.VZMacOSBootLoader
}

var _ publicapi.IVZMacOSBootLoader = VZMacOSBootLoader{}

func (v VZMacOSBootLoader) _setROMURL(romurl foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setROMURL:"), romurl)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetROMURL is an exported wrapper for the private method _setROMURL.
func (v VZMacOSBootLoader) SetROMURL(romurl foundation.NSURL) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setROMURL:"}
		return err
	}
	v._setROMURL(romurl)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetROMURL reports whether the receiver responds to the private selector _setROMURL:.
func (v VZMacOSBootLoader) CanSetROMURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:"))
}

func (v VZMacOSBootLoader) _romURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_romURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanRomURL reports whether the receiver responds to the private selector _romURL.
func (v VZMacOSBootLoader) CanRomURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_romURL"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// RomURL is an exported wrapper for the private property _romURL.
func (v VZMacOSBootLoader) RomURL() (foundation.NSURL, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_romURL")) {
		return foundation.NSURL{}, &objc.UnrecognizedSelectorError{Selector: "_romURL"}
	}
	return v._romURL(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSBootLoader) Set_romURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setROMURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetRomURL reports whether the receiver responds to the private selector _setROMURL:.
func (v VZMacOSBootLoader) CanSetRomURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetRomURL is an exported wrapper for the private property setter Set_romURL.
func (v VZMacOSBootLoader) SetRomURL(value foundation.NSURL) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setROMURL:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setROMURL:"}
	}
	v.Set_romURL(value)
	return nil
}

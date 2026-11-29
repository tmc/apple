// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZEFIBootLoader extends [publicapi.VZEFIBootLoader] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZEFIBootLoader{VZEFIBootLoader: x}
//
// # Methods
//
//   - [VZEFIBootLoader._setROMImageURL]
//   - [VZEFIBootLoader.SetROMImageURL]
//   - [VZEFIBootLoader.CanSetROMImageURL]
//   - [VZEFIBootLoader._ROMImageURL]
//   - [VZEFIBootLoader.CanROMImageURL]
//   - [VZEFIBootLoader.ROMImageURL]
//   - [VZEFIBootLoader.Set_ROMImageURL]
type VZEFIBootLoader struct {
	publicapi.VZEFIBootLoader
}

var _ publicapi.IVZEFIBootLoader = VZEFIBootLoader{}

func (v VZEFIBootLoader) _setROMImageURL(url foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setROMImageURL:"), url)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetROMImageURL is an exported wrapper for the private method _setROMImageURL.
func (v VZEFIBootLoader) SetROMImageURL(url foundation.NSURL) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setROMImageURL:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setROMImageURL:"}
		return err
	}
	v._setROMImageURL(url)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetROMImageURL reports whether the receiver responds to the private selector _setROMImageURL:.
func (v VZEFIBootLoader) CanSetROMImageURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setROMImageURL:"))
}

func (v VZEFIBootLoader) _ROMImageURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_ROMImageURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanROMImageURL reports whether the receiver responds to the private selector _ROMImageURL.
func (v VZEFIBootLoader) CanROMImageURL() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_ROMImageURL"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ROMImageURL is an exported wrapper for the private property _ROMImageURL.
func (v VZEFIBootLoader) ROMImageURL() (foundation.NSURL, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_ROMImageURL")) {
		return foundation.NSURL{}, &objc.UnrecognizedSelectorError{Selector: "_ROMImageURL"}
	}
	return v._ROMImageURL(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZEFIBootLoader) Set_ROMImageURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setROMImageURL:"), value)
}

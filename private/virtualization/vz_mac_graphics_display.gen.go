// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacGraphicsDisplay extends [publicapi.VZMacGraphicsDisplay] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacGraphicsDisplay{VZMacGraphicsDisplay: x}
//
// # Methods
//
//   - [VZMacGraphicsDisplay._isHDREnabled]
//   - [VZMacGraphicsDisplay.IsHDREnabled]
//   - [VZMacGraphicsDisplay.CanIsHDREnabled]
//   - [VZMacGraphicsDisplay._connectionType]
//   - [VZMacGraphicsDisplay.ConnectionType]
//   - [VZMacGraphicsDisplay.CanConnectionType]
//   - [VZMacGraphicsDisplay._displayIdentifier]
//   - [VZMacGraphicsDisplay.DisplayIdentifier]
//   - [VZMacGraphicsDisplay.CanDisplayIdentifier]
//   - [VZMacGraphicsDisplay._displayMode]
//   - [VZMacGraphicsDisplay.DisplayMode]
//   - [VZMacGraphicsDisplay.CanDisplayMode]
//   - [VZMacGraphicsDisplay.InitWithConfigurationError]
type VZMacGraphicsDisplay struct {
	publicapi.VZMacGraphicsDisplay
}

var _ publicapi.IVZMacGraphicsDisplay = VZMacGraphicsDisplay{}

func (v VZMacGraphicsDisplay) _isHDREnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isHDREnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IsHDREnabled is an exported wrapper for the private method _isHDREnabled.
func (v VZMacGraphicsDisplay) IsHDREnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isHDREnabled")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isHDREnabled"}
		return false, err
	}
	return v._isHDREnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanIsHDREnabled reports whether the receiver responds to the private selector _isHDREnabled.
func (v VZMacGraphicsDisplay) CanIsHDREnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isHDREnabled"))
}
func (v VZMacGraphicsDisplay) _connectionType() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_connectionType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConnectionType is an exported wrapper for the private method _connectionType.
func (v VZMacGraphicsDisplay) ConnectionType() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_connectionType")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_connectionType"}
		return 0, err
	}
	return v._connectionType(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConnectionType reports whether the receiver responds to the private selector _connectionType.
func (v VZMacGraphicsDisplay) CanConnectionType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_connectionType"))
}
func (v VZMacGraphicsDisplay) _displayIdentifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_displayIdentifier"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DisplayIdentifier is an exported wrapper for the private method _displayIdentifier.
func (v VZMacGraphicsDisplay) DisplayIdentifier() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_displayIdentifier")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_displayIdentifier"}
		return nil, err
	}
	return v._displayIdentifier(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDisplayIdentifier reports whether the receiver responds to the private selector _displayIdentifier.
func (v VZMacGraphicsDisplay) CanDisplayIdentifier() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_displayIdentifier"))
}
func (v VZMacGraphicsDisplay) _displayMode() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_displayMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DisplayMode is an exported wrapper for the private method _displayMode.
func (v VZMacGraphicsDisplay) DisplayMode() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_displayMode")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_displayMode"}
		return 0, err
	}
	return v._displayMode(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDisplayMode reports whether the receiver responds to the private selector _displayMode.
func (v VZMacGraphicsDisplay) CanDisplayMode() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_displayMode"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDisplay) InitWithConfigurationError(configuration objectivec.IObject) (publicapi.VZMacGraphicsDisplay, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return publicapi.VZMacGraphicsDisplay{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.VZMacGraphicsDisplayFromID(rv), nil

}

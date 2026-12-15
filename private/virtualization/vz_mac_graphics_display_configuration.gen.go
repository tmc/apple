// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacGraphicsDisplayConfiguration extends [publicapi.VZMacGraphicsDisplayConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacGraphicsDisplayConfiguration{VZMacGraphicsDisplayConfiguration: x}
//
// # Methods
//
//   - [VZMacGraphicsDisplayConfiguration._enableHDR]
//   - [VZMacGraphicsDisplayConfiguration.EnableHDR]
//   - [VZMacGraphicsDisplayConfiguration.CanEnableHDR]
//   - [VZMacGraphicsDisplayConfiguration._setEnableHDR]
//   - [VZMacGraphicsDisplayConfiguration.SetEnableHDR]
//   - [VZMacGraphicsDisplayConfiguration.CanSetEnableHDR]
//   - [VZMacGraphicsDisplayConfiguration._setConnectionType]
//   - [VZMacGraphicsDisplayConfiguration.SetConnectionType]
//   - [VZMacGraphicsDisplayConfiguration.CanSetConnectionType]
//   - [VZMacGraphicsDisplayConfiguration._setDisplayIdentifier]
//   - [VZMacGraphicsDisplayConfiguration.SetDisplayIdentifier]
//   - [VZMacGraphicsDisplayConfiguration.CanSetDisplayIdentifier]
//   - [VZMacGraphicsDisplayConfiguration._setDisplayMode]
//   - [VZMacGraphicsDisplayConfiguration.SetDisplayMode]
//   - [VZMacGraphicsDisplayConfiguration.CanSetDisplayMode]
//   - [VZMacGraphicsDisplayConfiguration._connectionType]
//   - [VZMacGraphicsDisplayConfiguration.CanConnectionType]
//   - [VZMacGraphicsDisplayConfiguration.ConnectionType]
//   - [VZMacGraphicsDisplayConfiguration.Set_connectionType]
//   - [VZMacGraphicsDisplayConfiguration._displayIdentifier]
//   - [VZMacGraphicsDisplayConfiguration.CanDisplayIdentifier]
//   - [VZMacGraphicsDisplayConfiguration.DisplayIdentifier]
//   - [VZMacGraphicsDisplayConfiguration.Set_displayIdentifier]
//   - [VZMacGraphicsDisplayConfiguration._displayMode]
//   - [VZMacGraphicsDisplayConfiguration.CanDisplayMode]
//   - [VZMacGraphicsDisplayConfiguration.DisplayMode]
//   - [VZMacGraphicsDisplayConfiguration.Set_displayMode]
type VZMacGraphicsDisplayConfiguration struct {
	publicapi.VZMacGraphicsDisplayConfiguration
}

var _ publicapi.IVZMacGraphicsDisplayConfiguration = VZMacGraphicsDisplayConfiguration{}

func (v VZMacGraphicsDisplayConfiguration) _enableHDR() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_enableHDR"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnableHDR is an exported wrapper for the private method _enableHDR.
func (v VZMacGraphicsDisplayConfiguration) EnableHDR() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_enableHDR")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enableHDR"}
		return false, err
	}
	return v._enableHDR(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanEnableHDR reports whether the receiver responds to the private selector _enableHDR.
func (v VZMacGraphicsDisplayConfiguration) CanEnableHDR() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_enableHDR"))
}
func (v VZMacGraphicsDisplayConfiguration) _setEnableHDR(hdr bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setEnableHDR:"), hdr)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetEnableHDR is an exported wrapper for the private method _setEnableHDR.
func (v VZMacGraphicsDisplayConfiguration) SetEnableHDR(hdr bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setEnableHDR:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setEnableHDR:"}
		return err
	}
	v._setEnableHDR(hdr)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetEnableHDR reports whether the receiver responds to the private selector _setEnableHDR:.
func (v VZMacGraphicsDisplayConfiguration) CanSetEnableHDR() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setEnableHDR:"))
}
func (v VZMacGraphicsDisplayConfiguration) _setConnectionType(type_ int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setConnectionType:"), type_)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetConnectionType is an exported wrapper for the private method _setConnectionType.
func (v VZMacGraphicsDisplayConfiguration) SetConnectionType(type_ int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setConnectionType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setConnectionType:"}
		return err
	}
	v._setConnectionType(type_)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetConnectionType reports whether the receiver responds to the private selector _setConnectionType:.
func (v VZMacGraphicsDisplayConfiguration) CanSetConnectionType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setConnectionType:"))
}
func (v VZMacGraphicsDisplayConfiguration) _setDisplayIdentifier(identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDisplayIdentifier:"), identifier)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDisplayIdentifier is an exported wrapper for the private method _setDisplayIdentifier.
func (v VZMacGraphicsDisplayConfiguration) SetDisplayIdentifier(identifier objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDisplayIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDisplayIdentifier:"}
		return err
	}
	v._setDisplayIdentifier(identifier)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDisplayIdentifier reports whether the receiver responds to the private selector _setDisplayIdentifier:.
func (v VZMacGraphicsDisplayConfiguration) CanSetDisplayIdentifier() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDisplayIdentifier:"))
}
func (v VZMacGraphicsDisplayConfiguration) _setDisplayMode(mode int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDisplayMode:"), mode)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDisplayMode is an exported wrapper for the private method _setDisplayMode.
func (v VZMacGraphicsDisplayConfiguration) SetDisplayMode(mode int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDisplayMode:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDisplayMode:"}
		return err
	}
	v._setDisplayMode(mode)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDisplayMode reports whether the receiver responds to the private selector _setDisplayMode:.
func (v VZMacGraphicsDisplayConfiguration) CanSetDisplayMode() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDisplayMode:"))
}

func (v VZMacGraphicsDisplayConfiguration) _connectionType() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_connectionType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConnectionType reports whether the receiver responds to the private selector _connectionType.
func (v VZMacGraphicsDisplayConfiguration) CanConnectionType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_connectionType"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConnectionType is an exported wrapper for the private property _connectionType.
func (v VZMacGraphicsDisplayConfiguration) ConnectionType() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_connectionType")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_connectionType"}
	}
	return v._connectionType(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDisplayConfiguration) Set_connectionType(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setConnectionType:"), value)
}
func (v VZMacGraphicsDisplayConfiguration) _displayIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_displayIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDisplayIdentifier reports whether the receiver responds to the private selector _displayIdentifier.
func (v VZMacGraphicsDisplayConfiguration) CanDisplayIdentifier() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_displayIdentifier"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DisplayIdentifier is an exported wrapper for the private property _displayIdentifier.
func (v VZMacGraphicsDisplayConfiguration) DisplayIdentifier() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_displayIdentifier")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_displayIdentifier"}
	}
	return v._displayIdentifier(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDisplayConfiguration) Set_displayIdentifier(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDisplayIdentifier:"), objc.String(value))
}
func (v VZMacGraphicsDisplayConfiguration) _displayMode() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_displayMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDisplayMode reports whether the receiver responds to the private selector _displayMode.
func (v VZMacGraphicsDisplayConfiguration) CanDisplayMode() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_displayMode"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DisplayMode is an exported wrapper for the private property _displayMode.
func (v VZMacGraphicsDisplayConfiguration) DisplayMode() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_displayMode")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_displayMode"}
	}
	return v._displayMode(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDisplayConfiguration) Set_displayMode(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDisplayMode:"), value)
}

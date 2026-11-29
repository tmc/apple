// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioSocketDevice extends [publicapi.VZVirtioSocketDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtioSocketDevice{VZVirtioSocketDevice: x}
//
// # Methods
//
//   - [VZVirtioSocketDevice._configurationOptions]
//   - [VZVirtioSocketDevice.ConfigurationOptions]
//   - [VZVirtioSocketDevice.CanConfigurationOptions]
//   - [VZVirtioSocketDevice._setDelegate]
//   - [VZVirtioSocketDevice.SetDelegate]
//   - [VZVirtioSocketDevice.CanSetDelegate]
type VZVirtioSocketDevice struct {
	publicapi.VZVirtioSocketDevice
}

var _ publicapi.IVZVirtioSocketDevice = VZVirtioSocketDevice{}

func (v VZVirtioSocketDevice) _configurationOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_configurationOptions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConfigurationOptions is an exported wrapper for the private method _configurationOptions.
func (v VZVirtioSocketDevice) ConfigurationOptions() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_configurationOptions")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configurationOptions"}
		return nil, err
	}
	return v._configurationOptions(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConfigurationOptions reports whether the receiver responds to the private selector _configurationOptions.
func (v VZVirtioSocketDevice) CanConfigurationOptions() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_configurationOptions"))
}
func (v VZVirtioSocketDevice) _setDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDelegate:"), delegate)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDelegate is an exported wrapper for the private method _setDelegate.
func (v VZVirtioSocketDevice) SetDelegate(delegate objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDelegate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDelegate:"}
		return err
	}
	v._setDelegate(delegate)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDelegate reports whether the receiver responds to the private selector _setDelegate:.
func (v VZVirtioSocketDevice) CanSetDelegate() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDelegate:"))
}

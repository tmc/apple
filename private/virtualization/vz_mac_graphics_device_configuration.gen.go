// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZMacGraphicsDeviceConfiguration] class.
var (
	_VZMacGraphicsDeviceConfigurationClass     VZMacGraphicsDeviceConfigurationClass
	_VZMacGraphicsDeviceConfigurationClassOnce sync.Once
)

func getVZMacGraphicsDeviceConfigurationClass() VZMacGraphicsDeviceConfigurationClass {
	_VZMacGraphicsDeviceConfigurationClassOnce.Do(func() {
		_VZMacGraphicsDeviceConfigurationClass = VZMacGraphicsDeviceConfigurationClass{class: objc.GetClass("VZMacGraphicsDeviceConfiguration")}
	})
	return _VZMacGraphicsDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacGraphicsDeviceConfigurationClass returns the class object for VZMacGraphicsDeviceConfiguration.
func GetVZMacGraphicsDeviceConfigurationClass() VZMacGraphicsDeviceConfigurationClass {
	return getVZMacGraphicsDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacGraphicsDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacGraphicsDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacGraphicsDeviceConfiguration extends [publicapi.VZMacGraphicsDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacGraphicsDeviceConfiguration{VZMacGraphicsDeviceConfiguration: x}
//
// # Methods
//
//   - [VZMacGraphicsDeviceConfiguration._setDeviceFeatureLevel]
//   - [VZMacGraphicsDeviceConfiguration.SetDeviceFeatureLevel]
//   - [VZMacGraphicsDeviceConfiguration.CanSetDeviceFeatureLevel]
//   - [VZMacGraphicsDeviceConfiguration._setDisplayPortCount]
//   - [VZMacGraphicsDeviceConfiguration.SetDisplayPortCount]
//   - [VZMacGraphicsDeviceConfiguration.CanSetDisplayPortCount]
//   - [VZMacGraphicsDeviceConfiguration._setEnableProcessIsolation]
//   - [VZMacGraphicsDeviceConfiguration.SetEnableProcessIsolation]
//   - [VZMacGraphicsDeviceConfiguration.CanSetEnableProcessIsolation]
//   - [VZMacGraphicsDeviceConfiguration._setImplicitlyAddsVideoToolboxDevice]
//   - [VZMacGraphicsDeviceConfiguration.SetImplicitlyAddsVideoToolboxDevice]
//   - [VZMacGraphicsDeviceConfiguration.CanSetImplicitlyAddsVideoToolboxDevice]
//   - [VZMacGraphicsDeviceConfiguration._setPrefersLowPower]
//   - [VZMacGraphicsDeviceConfiguration.SetPrefersLowPower]
//   - [VZMacGraphicsDeviceConfiguration.CanSetPrefersLowPower]
//   - [VZMacGraphicsDeviceConfiguration._deviceFeatureLevel]
//   - [VZMacGraphicsDeviceConfiguration.CanDeviceFeatureLevel]
//   - [VZMacGraphicsDeviceConfiguration.DeviceFeatureLevel]
//   - [VZMacGraphicsDeviceConfiguration.Set_deviceFeatureLevel]
//   - [VZMacGraphicsDeviceConfiguration._displayPortCount]
//   - [VZMacGraphicsDeviceConfiguration.CanDisplayPortCount]
//   - [VZMacGraphicsDeviceConfiguration.DisplayPortCount]
//   - [VZMacGraphicsDeviceConfiguration.Set_displayPortCount]
//   - [VZMacGraphicsDeviceConfiguration._enableProcessIsolation]
//   - [VZMacGraphicsDeviceConfiguration.CanEnableProcessIsolation]
//   - [VZMacGraphicsDeviceConfiguration.EnableProcessIsolation]
//   - [VZMacGraphicsDeviceConfiguration.Set_enableProcessIsolation]
//   - [VZMacGraphicsDeviceConfiguration._implicitlyAddsVideoToolboxDevice]
//   - [VZMacGraphicsDeviceConfiguration.CanImplicitlyAddsVideoToolboxDevice]
//   - [VZMacGraphicsDeviceConfiguration.ImplicitlyAddsVideoToolboxDevice]
//   - [VZMacGraphicsDeviceConfiguration.Set_implicitlyAddsVideoToolboxDevice]
//   - [VZMacGraphicsDeviceConfiguration._prefersLowPower]
//   - [VZMacGraphicsDeviceConfiguration.CanPrefersLowPower]
//   - [VZMacGraphicsDeviceConfiguration.PrefersLowPower]
//   - [VZMacGraphicsDeviceConfiguration.Set_prefersLowPower]
type VZMacGraphicsDeviceConfiguration struct {
	publicapi.VZMacGraphicsDeviceConfiguration
}

var _ publicapi.IVZMacGraphicsDeviceConfiguration = VZMacGraphicsDeviceConfiguration{}

func (v VZMacGraphicsDeviceConfiguration) _setDeviceFeatureLevel(level int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDeviceFeatureLevel:"), level)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDeviceFeatureLevel is an exported wrapper for the private method _setDeviceFeatureLevel.
func (v VZMacGraphicsDeviceConfiguration) SetDeviceFeatureLevel(level int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDeviceFeatureLevel:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDeviceFeatureLevel:"}
		return err
	}
	v._setDeviceFeatureLevel(level)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDeviceFeatureLevel reports whether the receiver responds to the private selector _setDeviceFeatureLevel:.
func (v VZMacGraphicsDeviceConfiguration) CanSetDeviceFeatureLevel() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDeviceFeatureLevel:"))
}
func (v VZMacGraphicsDeviceConfiguration) _setDisplayPortCount(count uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDisplayPortCount:"), count)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDisplayPortCount is an exported wrapper for the private method _setDisplayPortCount.
func (v VZMacGraphicsDeviceConfiguration) SetDisplayPortCount(count uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDisplayPortCount:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDisplayPortCount:"}
		return err
	}
	v._setDisplayPortCount(count)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDisplayPortCount reports whether the receiver responds to the private selector _setDisplayPortCount:.
func (v VZMacGraphicsDeviceConfiguration) CanSetDisplayPortCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDisplayPortCount:"))
}
func (v VZMacGraphicsDeviceConfiguration) _setEnableProcessIsolation(isolation bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setEnableProcessIsolation:"), isolation)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetEnableProcessIsolation is an exported wrapper for the private method _setEnableProcessIsolation.
func (v VZMacGraphicsDeviceConfiguration) SetEnableProcessIsolation(isolation bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setEnableProcessIsolation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setEnableProcessIsolation:"}
		return err
	}
	v._setEnableProcessIsolation(isolation)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetEnableProcessIsolation reports whether the receiver responds to the private selector _setEnableProcessIsolation:.
func (v VZMacGraphicsDeviceConfiguration) CanSetEnableProcessIsolation() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setEnableProcessIsolation:"))
}
func (v VZMacGraphicsDeviceConfiguration) _setImplicitlyAddsVideoToolboxDevice(device bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setImplicitlyAddsVideoToolboxDevice:"), device)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetImplicitlyAddsVideoToolboxDevice is an exported wrapper for the private method _setImplicitlyAddsVideoToolboxDevice.
func (v VZMacGraphicsDeviceConfiguration) SetImplicitlyAddsVideoToolboxDevice(device bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setImplicitlyAddsVideoToolboxDevice:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setImplicitlyAddsVideoToolboxDevice:"}
		return err
	}
	v._setImplicitlyAddsVideoToolboxDevice(device)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetImplicitlyAddsVideoToolboxDevice reports whether the receiver responds to the private selector _setImplicitlyAddsVideoToolboxDevice:.
func (v VZMacGraphicsDeviceConfiguration) CanSetImplicitlyAddsVideoToolboxDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setImplicitlyAddsVideoToolboxDevice:"))
}
func (v VZMacGraphicsDeviceConfiguration) _setPrefersLowPower(power bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPrefersLowPower:"), power)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPrefersLowPower is an exported wrapper for the private method _setPrefersLowPower.
func (v VZMacGraphicsDeviceConfiguration) SetPrefersLowPower(power bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPrefersLowPower:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPrefersLowPower:"}
		return err
	}
	v._setPrefersLowPower(power)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPrefersLowPower reports whether the receiver responds to the private selector _setPrefersLowPower:.
func (v VZMacGraphicsDeviceConfiguration) CanSetPrefersLowPower() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPrefersLowPower:"))
}

func (_VZMacGraphicsDeviceConfigurationClass VZMacGraphicsDeviceConfigurationClass) _maximumAllowedDisplayCount() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_VZMacGraphicsDeviceConfigurationClass.class), objc.Sel("_maximumAllowedDisplayCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MaximumAllowedDisplayCount is an exported wrapper for the private method _maximumAllowedDisplayCount.
func (_VZMacGraphicsDeviceConfigurationClass VZMacGraphicsDeviceConfigurationClass) MaximumAllowedDisplayCount() (uint64, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacGraphicsDeviceConfigurationClass.class), objc.Sel("_maximumAllowedDisplayCount")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_maximumAllowedDisplayCount"}
		return 0, err
	}
	return _VZMacGraphicsDeviceConfigurationClass._maximumAllowedDisplayCount(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMaximumAllowedDisplayCount reports whether the receiver responds to the private selector _maximumAllowedDisplayCount.
func (_VZMacGraphicsDeviceConfigurationClass VZMacGraphicsDeviceConfigurationClass) CanMaximumAllowedDisplayCount() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacGraphicsDeviceConfigurationClass.class), objc.Sel("_maximumAllowedDisplayCount"))
}

func (v VZMacGraphicsDeviceConfiguration) _deviceFeatureLevel() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_deviceFeatureLevel"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDeviceFeatureLevel reports whether the receiver responds to the private selector _deviceFeatureLevel.
func (v VZMacGraphicsDeviceConfiguration) CanDeviceFeatureLevel() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_deviceFeatureLevel"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DeviceFeatureLevel is an exported wrapper for the private property _deviceFeatureLevel.
func (v VZMacGraphicsDeviceConfiguration) DeviceFeatureLevel() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_deviceFeatureLevel")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_deviceFeatureLevel"}
	}
	return v._deviceFeatureLevel(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDeviceConfiguration) Set_deviceFeatureLevel(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDeviceFeatureLevel:"), value)
}
func (v VZMacGraphicsDeviceConfiguration) _displayPortCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_displayPortCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDisplayPortCount reports whether the receiver responds to the private selector _displayPortCount.
func (v VZMacGraphicsDeviceConfiguration) CanDisplayPortCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_displayPortCount"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DisplayPortCount is an exported wrapper for the private property _displayPortCount.
func (v VZMacGraphicsDeviceConfiguration) DisplayPortCount() (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_displayPortCount")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_displayPortCount"}
	}
	return v._displayPortCount(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDeviceConfiguration) Set_displayPortCount(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDisplayPortCount:"), value)
}
func (v VZMacGraphicsDeviceConfiguration) _enableProcessIsolation() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_enableProcessIsolation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanEnableProcessIsolation reports whether the receiver responds to the private selector _enableProcessIsolation.
func (v VZMacGraphicsDeviceConfiguration) CanEnableProcessIsolation() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_enableProcessIsolation"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnableProcessIsolation is an exported wrapper for the private property _enableProcessIsolation.
func (v VZMacGraphicsDeviceConfiguration) EnableProcessIsolation() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_enableProcessIsolation")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_enableProcessIsolation"}
	}
	return v._enableProcessIsolation(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDeviceConfiguration) Set_enableProcessIsolation(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setEnableProcessIsolation:"), value)
}
func (v VZMacGraphicsDeviceConfiguration) _implicitlyAddsVideoToolboxDevice() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_implicitlyAddsVideoToolboxDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanImplicitlyAddsVideoToolboxDevice reports whether the receiver responds to the private selector _implicitlyAddsVideoToolboxDevice.
func (v VZMacGraphicsDeviceConfiguration) CanImplicitlyAddsVideoToolboxDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_implicitlyAddsVideoToolboxDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ImplicitlyAddsVideoToolboxDevice is an exported wrapper for the private property _implicitlyAddsVideoToolboxDevice.
func (v VZMacGraphicsDeviceConfiguration) ImplicitlyAddsVideoToolboxDevice() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_implicitlyAddsVideoToolboxDevice")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_implicitlyAddsVideoToolboxDevice"}
	}
	return v._implicitlyAddsVideoToolboxDevice(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDeviceConfiguration) Set_implicitlyAddsVideoToolboxDevice(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setImplicitlyAddsVideoToolboxDevice:"), value)
}
func (v VZMacGraphicsDeviceConfiguration) _prefersLowPower() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_prefersLowPower"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPrefersLowPower reports whether the receiver responds to the private selector _prefersLowPower.
func (v VZMacGraphicsDeviceConfiguration) CanPrefersLowPower() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_prefersLowPower"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PrefersLowPower is an exported wrapper for the private property _prefersLowPower.
func (v VZMacGraphicsDeviceConfiguration) PrefersLowPower() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_prefersLowPower")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_prefersLowPower"}
	}
	return v._prefersLowPower(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacGraphicsDeviceConfiguration) Set_prefersLowPower(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPrefersLowPower:"), value)
}

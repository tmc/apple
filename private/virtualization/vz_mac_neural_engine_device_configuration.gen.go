// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZMacNeuralEngineDeviceConfiguration] class.
var (
	_VZMacNeuralEngineDeviceConfigurationClass     VZMacNeuralEngineDeviceConfigurationClass
	_VZMacNeuralEngineDeviceConfigurationClassOnce sync.Once
)

func getVZMacNeuralEngineDeviceConfigurationClass() VZMacNeuralEngineDeviceConfigurationClass {
	_VZMacNeuralEngineDeviceConfigurationClassOnce.Do(func() {
		_VZMacNeuralEngineDeviceConfigurationClass = VZMacNeuralEngineDeviceConfigurationClass{class: objc.GetClass("_VZMacNeuralEngineDeviceConfiguration")}
	})
	return _VZMacNeuralEngineDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacNeuralEngineDeviceConfigurationClass returns the class object for _VZMacNeuralEngineDeviceConfiguration.
func GetVZMacNeuralEngineDeviceConfigurationClass() VZMacNeuralEngineDeviceConfigurationClass {
	return getVZMacNeuralEngineDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacNeuralEngineDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacNeuralEngineDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacNeuralEngineDeviceConfigurationClass) Alloc() VZMacNeuralEngineDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacNeuralEngineDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacNeuralEngineDeviceConfiguration._setSignatureMismatchAllowed]
//   - [VZMacNeuralEngineDeviceConfiguration._signatureMismatchAllowed]
//   - [VZMacNeuralEngineDeviceConfiguration.Set_signatureMismatchAllowed]
type VZMacNeuralEngineDeviceConfiguration struct {
	VZAcceleratorDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacNeuralEngineDeviceConfigurationFromID constructs a [VZMacNeuralEngineDeviceConfiguration] from an objc.ID.
func VZMacNeuralEngineDeviceConfigurationFromID(id objc.ID) VZMacNeuralEngineDeviceConfiguration {
	return VZMacNeuralEngineDeviceConfiguration{VZAcceleratorDeviceConfiguration: VZAcceleratorDeviceConfigurationFromID(id)}
}

// Ensure VZMacNeuralEngineDeviceConfiguration implements IVZMacNeuralEngineDeviceConfiguration.
var _ IVZMacNeuralEngineDeviceConfiguration = VZMacNeuralEngineDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacNeuralEngineDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZMacNeuralEngineDeviceConfiguration._setSignatureMismatchAllowed]
//   - [IVZMacNeuralEngineDeviceConfiguration._signatureMismatchAllowed]
//   - [IVZMacNeuralEngineDeviceConfiguration.Set_signatureMismatchAllowed]
type IVZMacNeuralEngineDeviceConfiguration interface {
	IVZAcceleratorDeviceConfiguration

	// Topic: Methods

	_setSignatureMismatchAllowed(allowed bool)
	_signatureMismatchAllowed() bool
	Set_signatureMismatchAllowed(value bool)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacNeuralEngineDeviceConfiguration) Init() VZMacNeuralEngineDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacNeuralEngineDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacNeuralEngineDeviceConfiguration) Autorelease() VZMacNeuralEngineDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacNeuralEngineDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacNeuralEngineDeviceConfiguration creates a new VZMacNeuralEngineDeviceConfiguration instance.
func NewVZMacNeuralEngineDeviceConfiguration() VZMacNeuralEngineDeviceConfiguration {
	class := getVZMacNeuralEngineDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMacNeuralEngineDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZMacNeuralEngineDeviceConfiguration) _setSignatureMismatchAllowed(allowed bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSignatureMismatchAllowed:"), allowed)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSignatureMismatchAllowed is an exported wrapper for the private method _setSignatureMismatchAllowed.
func (v VZMacNeuralEngineDeviceConfiguration) SetSignatureMismatchAllowed(allowed bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setSignatureMismatchAllowed:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSignatureMismatchAllowed:"}
		return err
	}
	v._setSignatureMismatchAllowed(allowed)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetSignatureMismatchAllowed reports whether the receiver responds to the private selector _setSignatureMismatchAllowed:.
func (v VZMacNeuralEngineDeviceConfiguration) CanSetSignatureMismatchAllowed() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setSignatureMismatchAllowed:"))
}

func (v VZMacNeuralEngineDeviceConfiguration) _signatureMismatchAllowed() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isSignatureMismatchAllowed"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSignatureMismatchAllowed reports whether the receiver responds to the private selector _isSignatureMismatchAllowed.
func (v VZMacNeuralEngineDeviceConfiguration) CanSignatureMismatchAllowed() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isSignatureMismatchAllowed"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SignatureMismatchAllowed is an exported wrapper for the private property _signatureMismatchAllowed.
func (v VZMacNeuralEngineDeviceConfiguration) SignatureMismatchAllowed() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isSignatureMismatchAllowed")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_isSignatureMismatchAllowed"}
	}
	return v._signatureMismatchAllowed(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacNeuralEngineDeviceConfiguration) Set_signatureMismatchAllowed(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSignatureMismatchAllowed:"), value)
}

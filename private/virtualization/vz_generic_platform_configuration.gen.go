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
// VZGenericPlatformConfiguration extends [publicapi.VZGenericPlatformConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZGenericPlatformConfiguration{VZGenericPlatformConfiguration: x}
//
// # Methods
//
//   - [VZGenericPlatformConfiguration._setVirtualizationHostExtensionEnabled]
//   - [VZGenericPlatformConfiguration.SetVirtualizationHostExtensionEnabled]
//   - [VZGenericPlatformConfiguration.CanSetVirtualizationHostExtensionEnabled]
//   - [VZGenericPlatformConfiguration._virtualizationHostExtensionEnabled]
//   - [VZGenericPlatformConfiguration.VirtualizationHostExtensionEnabled]
//   - [VZGenericPlatformConfiguration.CanVirtualizationHostExtensionEnabled]
//   - [VZGenericPlatformConfiguration._setFineGrainedTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration.SetFineGrainedTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration.CanSetFineGrainedTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration._setGuestType]
//   - [VZGenericPlatformConfiguration.SetGuestType]
//   - [VZGenericPlatformConfiguration.CanSetGuestType]
//   - [VZGenericPlatformConfiguration._setPerformanceMonitoringUnitEmulationEnabled]
//   - [VZGenericPlatformConfiguration.SetPerformanceMonitoringUnitEmulationEnabled]
//   - [VZGenericPlatformConfiguration.CanSetPerformanceMonitoringUnitEmulationEnabled]
//   - [VZGenericPlatformConfiguration._fineGrainTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration.CanFineGrainTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration.FineGrainTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration.Set_fineGrainTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration.CanSetFineGrainTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration.SetFineGrainTrapsEmulationEnabled]
//   - [VZGenericPlatformConfiguration._guestType]
//   - [VZGenericPlatformConfiguration.CanGuestType]
//   - [VZGenericPlatformConfiguration.GuestType]
//   - [VZGenericPlatformConfiguration.Set_guestType]
//   - [VZGenericPlatformConfiguration._performanceMonitoringUnitEmulationEnabled]
//   - [VZGenericPlatformConfiguration.CanPerformanceMonitoringUnitEmulationEnabled]
//   - [VZGenericPlatformConfiguration.PerformanceMonitoringUnitEmulationEnabled]
//   - [VZGenericPlatformConfiguration.Set_performanceMonitoringUnitEmulationEnabled]
type VZGenericPlatformConfiguration struct {
	publicapi.VZGenericPlatformConfiguration
}

var _ publicapi.IVZGenericPlatformConfiguration = VZGenericPlatformConfiguration{}

func (v VZGenericPlatformConfiguration) _setVirtualizationHostExtensionEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setVirtualizationHostExtensionEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetVirtualizationHostExtensionEnabled is an exported wrapper for the private method _setVirtualizationHostExtensionEnabled.
func (v VZGenericPlatformConfiguration) SetVirtualizationHostExtensionEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setVirtualizationHostExtensionEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setVirtualizationHostExtensionEnabled:"}
		return err
	}
	v._setVirtualizationHostExtensionEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetVirtualizationHostExtensionEnabled reports whether the receiver responds to the private selector _setVirtualizationHostExtensionEnabled:.
func (v VZGenericPlatformConfiguration) CanSetVirtualizationHostExtensionEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setVirtualizationHostExtensionEnabled:"))
}
func (v VZGenericPlatformConfiguration) _virtualizationHostExtensionEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_virtualizationHostExtensionEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VirtualizationHostExtensionEnabled is an exported wrapper for the private method _virtualizationHostExtensionEnabled.
func (v VZGenericPlatformConfiguration) VirtualizationHostExtensionEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_virtualizationHostExtensionEnabled")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_virtualizationHostExtensionEnabled"}
		return false, err
	}
	return v._virtualizationHostExtensionEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVirtualizationHostExtensionEnabled reports whether the receiver responds to the private selector _virtualizationHostExtensionEnabled.
func (v VZGenericPlatformConfiguration) CanVirtualizationHostExtensionEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_virtualizationHostExtensionEnabled"))
}
func (v VZGenericPlatformConfiguration) _setFineGrainedTrapsEmulationEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFineGrainedTrapsEmulationEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetFineGrainedTrapsEmulationEnabled is an exported wrapper for the private method _setFineGrainedTrapsEmulationEnabled.
func (v VZGenericPlatformConfiguration) SetFineGrainedTrapsEmulationEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setFineGrainedTrapsEmulationEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFineGrainedTrapsEmulationEnabled:"}
		return err
	}
	v._setFineGrainedTrapsEmulationEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetFineGrainedTrapsEmulationEnabled reports whether the receiver responds to the private selector _setFineGrainedTrapsEmulationEnabled:.
func (v VZGenericPlatformConfiguration) CanSetFineGrainedTrapsEmulationEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setFineGrainedTrapsEmulationEnabled:"))
}
func (v VZGenericPlatformConfiguration) _setGuestType(type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setGuestType:"), type_)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetGuestType is an exported wrapper for the private method _setGuestType.
func (v VZGenericPlatformConfiguration) SetGuestType(type_ objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setGuestType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setGuestType:"}
		return err
	}
	v._setGuestType(type_)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetGuestType reports whether the receiver responds to the private selector _setGuestType:.
func (v VZGenericPlatformConfiguration) CanSetGuestType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setGuestType:"))
}
func (v VZGenericPlatformConfiguration) _setPerformanceMonitoringUnitEmulationEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPerformanceMonitoringUnitEmulationEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPerformanceMonitoringUnitEmulationEnabled is an exported wrapper for the private method _setPerformanceMonitoringUnitEmulationEnabled.
func (v VZGenericPlatformConfiguration) SetPerformanceMonitoringUnitEmulationEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPerformanceMonitoringUnitEmulationEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPerformanceMonitoringUnitEmulationEnabled:"}
		return err
	}
	v._setPerformanceMonitoringUnitEmulationEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPerformanceMonitoringUnitEmulationEnabled reports whether the receiver responds to the private selector _setPerformanceMonitoringUnitEmulationEnabled:.
func (v VZGenericPlatformConfiguration) CanSetPerformanceMonitoringUnitEmulationEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPerformanceMonitoringUnitEmulationEnabled:"))
}

func (v VZGenericPlatformConfiguration) _fineGrainTrapsEmulationEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_fineGrainTrapsEmulationEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFineGrainTrapsEmulationEnabled reports whether the receiver responds to the private selector _fineGrainTrapsEmulationEnabled.
func (v VZGenericPlatformConfiguration) CanFineGrainTrapsEmulationEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fineGrainTrapsEmulationEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FineGrainTrapsEmulationEnabled is an exported wrapper for the private property _fineGrainTrapsEmulationEnabled.
func (v VZGenericPlatformConfiguration) FineGrainTrapsEmulationEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fineGrainTrapsEmulationEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_fineGrainTrapsEmulationEnabled"}
	}
	return v._fineGrainTrapsEmulationEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGenericPlatformConfiguration) Set_fineGrainTrapsEmulationEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFineGrainedTrapsEmulationEnabled:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetFineGrainTrapsEmulationEnabled reports whether the receiver responds to the private selector _setFineGrainedTrapsEmulationEnabled:.
func (v VZGenericPlatformConfiguration) CanSetFineGrainTrapsEmulationEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setFineGrainedTrapsEmulationEnabled:"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetFineGrainTrapsEmulationEnabled is an exported wrapper for the private property setter Set_fineGrainTrapsEmulationEnabled.
func (v VZGenericPlatformConfiguration) SetFineGrainTrapsEmulationEnabled(value bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setFineGrainedTrapsEmulationEnabled:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setFineGrainedTrapsEmulationEnabled:"}
	}
	v.Set_fineGrainTrapsEmulationEnabled(value)
	return nil
}
func (v VZGenericPlatformConfiguration) _guestType() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_guestType"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGuestType reports whether the receiver responds to the private selector _guestType.
func (v VZGenericPlatformConfiguration) CanGuestType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_guestType"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GuestType is an exported wrapper for the private property _guestType.
func (v VZGenericPlatformConfiguration) GuestType() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_guestType")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_guestType"}
	}
	return v._guestType(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGenericPlatformConfiguration) Set_guestType(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setGuestType:"), objc.String(value))
}
func (v VZGenericPlatformConfiguration) _performanceMonitoringUnitEmulationEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_performanceMonitoringUnitEmulationEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPerformanceMonitoringUnitEmulationEnabled reports whether the receiver responds to the private selector _performanceMonitoringUnitEmulationEnabled.
func (v VZGenericPlatformConfiguration) CanPerformanceMonitoringUnitEmulationEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_performanceMonitoringUnitEmulationEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PerformanceMonitoringUnitEmulationEnabled is an exported wrapper for the private property _performanceMonitoringUnitEmulationEnabled.
func (v VZGenericPlatformConfiguration) PerformanceMonitoringUnitEmulationEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_performanceMonitoringUnitEmulationEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_performanceMonitoringUnitEmulationEnabled"}
	}
	return v._performanceMonitoringUnitEmulationEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGenericPlatformConfiguration) Set_performanceMonitoringUnitEmulationEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPerformanceMonitoringUnitEmulationEnabled:"), value)
}

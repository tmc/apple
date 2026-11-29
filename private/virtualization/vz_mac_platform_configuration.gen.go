// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacPlatformConfiguration extends [publicapi.VZMacPlatformConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacPlatformConfiguration{VZMacPlatformConfiguration: x}
//
// # Methods
//
//   - [VZMacPlatformConfiguration._setFairPlayEnabled]
//   - [VZMacPlatformConfiguration.SetFairPlayEnabled]
//   - [VZMacPlatformConfiguration.CanSetFairPlayEnabled]
//   - [VZMacPlatformConfiguration._setFakeEncryptionEnabled]
//   - [VZMacPlatformConfiguration.SetFakeEncryptionEnabled]
//   - [VZMacPlatformConfiguration.CanSetFakeEncryptionEnabled]
//   - [VZMacPlatformConfiguration._setGuestEncryptionWrappingKey]
//   - [VZMacPlatformConfiguration.SetGuestEncryptionWrappingKey]
//   - [VZMacPlatformConfiguration.CanSetGuestEncryptionWrappingKey]
//   - [VZMacPlatformConfiguration._setHostAttributeShareOptions]
//   - [VZMacPlatformConfiguration.SetHostAttributeShareOptions]
//   - [VZMacPlatformConfiguration.CanSetHostAttributeShareOptions]
//   - [VZMacPlatformConfiguration._setProductionModeEnabled]
//   - [VZMacPlatformConfiguration.SetProductionModeEnabled]
//   - [VZMacPlatformConfiguration.CanSetProductionModeEnabled]
//   - [VZMacPlatformConfiguration._setRemoteServiceDiscoveryConfiguration]
//   - [VZMacPlatformConfiguration.SetRemoteServiceDiscoveryConfiguration]
//   - [VZMacPlatformConfiguration.CanSetRemoteServiceDiscoveryConfiguration]
//   - [VZMacPlatformConfiguration._setSIODescramblerEnabled]
//   - [VZMacPlatformConfiguration.SetSIODescramblerEnabled]
//   - [VZMacPlatformConfiguration.CanSetSIODescramblerEnabled]
//   - [VZMacPlatformConfiguration._setStrongIdentityEnabled]
//   - [VZMacPlatformConfiguration.SetStrongIdentityEnabled]
//   - [VZMacPlatformConfiguration.CanSetStrongIdentityEnabled]
//   - [VZMacPlatformConfiguration._fairPlayEnabled]
//   - [VZMacPlatformConfiguration.CanFairPlayEnabled]
//   - [VZMacPlatformConfiguration.FairPlayEnabled]
//   - [VZMacPlatformConfiguration.Set_fairPlayEnabled]
//   - [VZMacPlatformConfiguration._fakeEncryptionEnabled]
//   - [VZMacPlatformConfiguration.CanFakeEncryptionEnabled]
//   - [VZMacPlatformConfiguration.FakeEncryptionEnabled]
//   - [VZMacPlatformConfiguration.Set_fakeEncryptionEnabled]
//   - [VZMacPlatformConfiguration._guestEncryptionWrappingKey]
//   - [VZMacPlatformConfiguration.CanGuestEncryptionWrappingKey]
//   - [VZMacPlatformConfiguration.GuestEncryptionWrappingKey]
//   - [VZMacPlatformConfiguration.Set_guestEncryptionWrappingKey]
//   - [VZMacPlatformConfiguration._hostAttributeShareOptions]
//   - [VZMacPlatformConfiguration.CanHostAttributeShareOptions]
//   - [VZMacPlatformConfiguration.HostAttributeShareOptions]
//   - [VZMacPlatformConfiguration.Set_hostAttributeShareOptions]
//   - [VZMacPlatformConfiguration._productionModeEnabled]
//   - [VZMacPlatformConfiguration.CanProductionModeEnabled]
//   - [VZMacPlatformConfiguration.ProductionModeEnabled]
//   - [VZMacPlatformConfiguration.Set_productionModeEnabled]
//   - [VZMacPlatformConfiguration._remoteServiceDiscoveryConfiguration]
//   - [VZMacPlatformConfiguration.CanRemoteServiceDiscoveryConfiguration]
//   - [VZMacPlatformConfiguration.RemoteServiceDiscoveryConfiguration]
//   - [VZMacPlatformConfiguration.Set_remoteServiceDiscoveryConfiguration]
//   - [VZMacPlatformConfiguration._sioDescramblerEnabled]
//   - [VZMacPlatformConfiguration.CanSioDescramblerEnabled]
//   - [VZMacPlatformConfiguration.SioDescramblerEnabled]
//   - [VZMacPlatformConfiguration.Set_sioDescramblerEnabled]
//   - [VZMacPlatformConfiguration.CanSetSioDescramblerEnabled]
//   - [VZMacPlatformConfiguration.SetSioDescramblerEnabled]
//   - [VZMacPlatformConfiguration._strongIdentityEnabled]
//   - [VZMacPlatformConfiguration.CanStrongIdentityEnabled]
//   - [VZMacPlatformConfiguration.StrongIdentityEnabled]
//   - [VZMacPlatformConfiguration.Set_strongIdentityEnabled]
type VZMacPlatformConfiguration struct {
	publicapi.VZMacPlatformConfiguration
}

var _ publicapi.IVZMacPlatformConfiguration = VZMacPlatformConfiguration{}

func (v VZMacPlatformConfiguration) _setFairPlayEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFairPlayEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetFairPlayEnabled is an exported wrapper for the private method _setFairPlayEnabled.
func (v VZMacPlatformConfiguration) SetFairPlayEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setFairPlayEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFairPlayEnabled:"}
		return err
	}
	v._setFairPlayEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetFairPlayEnabled reports whether the receiver responds to the private selector _setFairPlayEnabled:.
func (v VZMacPlatformConfiguration) CanSetFairPlayEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setFairPlayEnabled:"))
}
func (v VZMacPlatformConfiguration) _setFakeEncryptionEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFakeEncryptionEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetFakeEncryptionEnabled is an exported wrapper for the private method _setFakeEncryptionEnabled.
func (v VZMacPlatformConfiguration) SetFakeEncryptionEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setFakeEncryptionEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFakeEncryptionEnabled:"}
		return err
	}
	v._setFakeEncryptionEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetFakeEncryptionEnabled reports whether the receiver responds to the private selector _setFakeEncryptionEnabled:.
func (v VZMacPlatformConfiguration) CanSetFakeEncryptionEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setFakeEncryptionEnabled:"))
}
func (v VZMacPlatformConfiguration) _setGuestEncryptionWrappingKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setGuestEncryptionWrappingKey:"), key)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetGuestEncryptionWrappingKey is an exported wrapper for the private method _setGuestEncryptionWrappingKey.
func (v VZMacPlatformConfiguration) SetGuestEncryptionWrappingKey(key objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setGuestEncryptionWrappingKey:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setGuestEncryptionWrappingKey:"}
		return err
	}
	v._setGuestEncryptionWrappingKey(key)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetGuestEncryptionWrappingKey reports whether the receiver responds to the private selector _setGuestEncryptionWrappingKey:.
func (v VZMacPlatformConfiguration) CanSetGuestEncryptionWrappingKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setGuestEncryptionWrappingKey:"))
}
func (v VZMacPlatformConfiguration) _setHostAttributeShareOptions(options uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setHostAttributeShareOptions:"), options)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetHostAttributeShareOptions is an exported wrapper for the private method _setHostAttributeShareOptions.
func (v VZMacPlatformConfiguration) SetHostAttributeShareOptions(options uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setHostAttributeShareOptions:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setHostAttributeShareOptions:"}
		return err
	}
	v._setHostAttributeShareOptions(options)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetHostAttributeShareOptions reports whether the receiver responds to the private selector _setHostAttributeShareOptions:.
func (v VZMacPlatformConfiguration) CanSetHostAttributeShareOptions() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setHostAttributeShareOptions:"))
}
func (v VZMacPlatformConfiguration) _setProductionModeEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setProductionModeEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetProductionModeEnabled is an exported wrapper for the private method _setProductionModeEnabled.
func (v VZMacPlatformConfiguration) SetProductionModeEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setProductionModeEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setProductionModeEnabled:"}
		return err
	}
	v._setProductionModeEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetProductionModeEnabled reports whether the receiver responds to the private selector _setProductionModeEnabled:.
func (v VZMacPlatformConfiguration) CanSetProductionModeEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setProductionModeEnabled:"))
}
func (v VZMacPlatformConfiguration) _setRemoteServiceDiscoveryConfiguration(configuration objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setRemoteServiceDiscoveryConfiguration:"), configuration)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetRemoteServiceDiscoveryConfiguration is an exported wrapper for the private method _setRemoteServiceDiscoveryConfiguration.
func (v VZMacPlatformConfiguration) SetRemoteServiceDiscoveryConfiguration(configuration objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setRemoteServiceDiscoveryConfiguration:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setRemoteServiceDiscoveryConfiguration:"}
		return err
	}
	v._setRemoteServiceDiscoveryConfiguration(configuration)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetRemoteServiceDiscoveryConfiguration reports whether the receiver responds to the private selector _setRemoteServiceDiscoveryConfiguration:.
func (v VZMacPlatformConfiguration) CanSetRemoteServiceDiscoveryConfiguration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setRemoteServiceDiscoveryConfiguration:"))
}
func (v VZMacPlatformConfiguration) _setSIODescramblerEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSIODescramblerEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSIODescramblerEnabled is an exported wrapper for the private method _setSIODescramblerEnabled.
func (v VZMacPlatformConfiguration) SetSIODescramblerEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setSIODescramblerEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSIODescramblerEnabled:"}
		return err
	}
	v._setSIODescramblerEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetSIODescramblerEnabled reports whether the receiver responds to the private selector _setSIODescramblerEnabled:.
func (v VZMacPlatformConfiguration) CanSetSIODescramblerEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setSIODescramblerEnabled:"))
}
func (v VZMacPlatformConfiguration) _setStrongIdentityEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setStrongIdentityEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetStrongIdentityEnabled is an exported wrapper for the private method _setStrongIdentityEnabled.
func (v VZMacPlatformConfiguration) SetStrongIdentityEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setStrongIdentityEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setStrongIdentityEnabled:"}
		return err
	}
	v._setStrongIdentityEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetStrongIdentityEnabled reports whether the receiver responds to the private selector _setStrongIdentityEnabled:.
func (v VZMacPlatformConfiguration) CanSetStrongIdentityEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setStrongIdentityEnabled:"))
}

func (v VZMacPlatformConfiguration) _fairPlayEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isFairPlayEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFairPlayEnabled reports whether the receiver responds to the private selector _isFairPlayEnabled.
func (v VZMacPlatformConfiguration) CanFairPlayEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isFairPlayEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FairPlayEnabled is an exported wrapper for the private property _fairPlayEnabled.
func (v VZMacPlatformConfiguration) FairPlayEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isFairPlayEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_isFairPlayEnabled"}
	}
	return v._fairPlayEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_fairPlayEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFairPlayEnabled:"), value)
}
func (v VZMacPlatformConfiguration) _fakeEncryptionEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isFakeEncryptionEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFakeEncryptionEnabled reports whether the receiver responds to the private selector _isFakeEncryptionEnabled.
func (v VZMacPlatformConfiguration) CanFakeEncryptionEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isFakeEncryptionEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FakeEncryptionEnabled is an exported wrapper for the private property _fakeEncryptionEnabled.
func (v VZMacPlatformConfiguration) FakeEncryptionEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isFakeEncryptionEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_isFakeEncryptionEnabled"}
	}
	return v._fakeEncryptionEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_fakeEncryptionEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFakeEncryptionEnabled:"), value)
}
func (v VZMacPlatformConfiguration) _guestEncryptionWrappingKey() IVZWrappingKey {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_guestEncryptionWrappingKey"))
	return VZWrappingKeyFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGuestEncryptionWrappingKey reports whether the receiver responds to the private selector _guestEncryptionWrappingKey.
func (v VZMacPlatformConfiguration) CanGuestEncryptionWrappingKey() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_guestEncryptionWrappingKey"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GuestEncryptionWrappingKey is an exported wrapper for the private property _guestEncryptionWrappingKey.
func (v VZMacPlatformConfiguration) GuestEncryptionWrappingKey() (IVZWrappingKey, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_guestEncryptionWrappingKey")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_guestEncryptionWrappingKey"}
	}
	return v._guestEncryptionWrappingKey(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_guestEncryptionWrappingKey(value IVZWrappingKey) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setGuestEncryptionWrappingKey:"), value)
}
func (v VZMacPlatformConfiguration) _hostAttributeShareOptions() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_hostAttributeShareOptions"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHostAttributeShareOptions reports whether the receiver responds to the private selector _hostAttributeShareOptions.
func (v VZMacPlatformConfiguration) CanHostAttributeShareOptions() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_hostAttributeShareOptions"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HostAttributeShareOptions is an exported wrapper for the private property _hostAttributeShareOptions.
func (v VZMacPlatformConfiguration) HostAttributeShareOptions() (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_hostAttributeShareOptions")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_hostAttributeShareOptions"}
	}
	return v._hostAttributeShareOptions(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_hostAttributeShareOptions(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setHostAttributeShareOptions:"), value)
}
func (v VZMacPlatformConfiguration) _productionModeEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isProductionModeEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanProductionModeEnabled reports whether the receiver responds to the private selector _isProductionModeEnabled.
func (v VZMacPlatformConfiguration) CanProductionModeEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isProductionModeEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ProductionModeEnabled is an exported wrapper for the private property _productionModeEnabled.
func (v VZMacPlatformConfiguration) ProductionModeEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isProductionModeEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_isProductionModeEnabled"}
	}
	return v._productionModeEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_productionModeEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setProductionModeEnabled:"), value)
}
func (v VZMacPlatformConfiguration) _remoteServiceDiscoveryConfiguration() IVZMacRemoteServiceDiscoveryConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_remoteServiceDiscoveryConfiguration"))
	return VZMacRemoteServiceDiscoveryConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanRemoteServiceDiscoveryConfiguration reports whether the receiver responds to the private selector _remoteServiceDiscoveryConfiguration.
func (v VZMacPlatformConfiguration) CanRemoteServiceDiscoveryConfiguration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_remoteServiceDiscoveryConfiguration"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// RemoteServiceDiscoveryConfiguration is an exported wrapper for the private property _remoteServiceDiscoveryConfiguration.
func (v VZMacPlatformConfiguration) RemoteServiceDiscoveryConfiguration() (IVZMacRemoteServiceDiscoveryConfiguration, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_remoteServiceDiscoveryConfiguration")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_remoteServiceDiscoveryConfiguration"}
	}
	return v._remoteServiceDiscoveryConfiguration(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_remoteServiceDiscoveryConfiguration(value IVZMacRemoteServiceDiscoveryConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setRemoteServiceDiscoveryConfiguration:"), value)
}
func (v VZMacPlatformConfiguration) _sioDescramblerEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isSIODescramblerEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSioDescramblerEnabled reports whether the receiver responds to the private selector _isSIODescramblerEnabled.
func (v VZMacPlatformConfiguration) CanSioDescramblerEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isSIODescramblerEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SioDescramblerEnabled is an exported wrapper for the private property _sioDescramblerEnabled.
func (v VZMacPlatformConfiguration) SioDescramblerEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isSIODescramblerEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_isSIODescramblerEnabled"}
	}
	return v._sioDescramblerEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_sioDescramblerEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSIODescramblerEnabled:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetSioDescramblerEnabled reports whether the receiver responds to the private selector _setSIODescramblerEnabled:.
func (v VZMacPlatformConfiguration) CanSetSioDescramblerEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setSIODescramblerEnabled:"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSioDescramblerEnabled is an exported wrapper for the private property setter Set_sioDescramblerEnabled.
func (v VZMacPlatformConfiguration) SetSioDescramblerEnabled(value bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setSIODescramblerEnabled:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setSIODescramblerEnabled:"}
	}
	v.Set_sioDescramblerEnabled(value)
	return nil
}
func (v VZMacPlatformConfiguration) _strongIdentityEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isStrongIdentityEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanStrongIdentityEnabled reports whether the receiver responds to the private selector _isStrongIdentityEnabled.
func (v VZMacPlatformConfiguration) CanStrongIdentityEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isStrongIdentityEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StrongIdentityEnabled is an exported wrapper for the private property _strongIdentityEnabled.
func (v VZMacPlatformConfiguration) StrongIdentityEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isStrongIdentityEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_isStrongIdentityEnabled"}
	}
	return v._strongIdentityEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacPlatformConfiguration) Set_strongIdentityEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setStrongIdentityEnabled:"), value)
}

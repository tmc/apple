// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomVirtioDeviceConfiguration] class.
var (
	_VZCustomVirtioDeviceConfigurationClass     VZCustomVirtioDeviceConfigurationClass
	_VZCustomVirtioDeviceConfigurationClassOnce sync.Once
)

func getVZCustomVirtioDeviceConfigurationClass() VZCustomVirtioDeviceConfigurationClass {
	_VZCustomVirtioDeviceConfigurationClassOnce.Do(func() {
		_VZCustomVirtioDeviceConfigurationClass = VZCustomVirtioDeviceConfigurationClass{class: objc.GetClass("_VZCustomVirtioDeviceConfiguration")}
	})
	return _VZCustomVirtioDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomVirtioDeviceConfigurationClass returns the class object for _VZCustomVirtioDeviceConfiguration.
func GetVZCustomVirtioDeviceConfigurationClass() VZCustomVirtioDeviceConfigurationClass {
	return getVZCustomVirtioDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomVirtioDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomVirtioDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomVirtioDeviceConfigurationClass) Alloc() VZCustomVirtioDeviceConfiguration {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomVirtioDeviceConfiguration.PCIClassID]
//   - [VZCustomVirtioDeviceConfiguration.SetPCIClassID]
//   - [VZCustomVirtioDeviceConfiguration.PCISubclassID]
//   - [VZCustomVirtioDeviceConfiguration.SetPCISubclassID]
//   - [VZCustomVirtioDeviceConfiguration._PCIDeviceID]
//   - [VZCustomVirtioDeviceConfiguration._PCISubsystemID]
//   - [VZCustomVirtioDeviceConfiguration._PCISubsystemVendorID]
//   - [VZCustomVirtioDeviceConfiguration._PCIVendorID]
//   - [VZCustomVirtioDeviceConfiguration._pluginName]
//   - [VZCustomVirtioDeviceConfiguration.Set_pluginName]
//   - [VZCustomVirtioDeviceConfiguration._pluginPersonality]
//   - [VZCustomVirtioDeviceConfiguration.Set_pluginPersonality]
//   - [VZCustomVirtioDeviceConfiguration._setPCIDeviceID]
//   - [VZCustomVirtioDeviceConfiguration._setPCISubsystemID]
//   - [VZCustomVirtioDeviceConfiguration._setPCISubsystemVendorID]
//   - [VZCustomVirtioDeviceConfiguration._setPCIVendorID]
//   - [VZCustomVirtioDeviceConfiguration._setPluginName]
//   - [VZCustomVirtioDeviceConfiguration._setPluginPersonality]
//   - [VZCustomVirtioDeviceConfiguration._setSupportsSaveRestore]
//   - [VZCustomVirtioDeviceConfiguration._supportsSaveRestore]
//   - [VZCustomVirtioDeviceConfiguration.DeviceID]
//   - [VZCustomVirtioDeviceConfiguration.SetDeviceID]
//   - [VZCustomVirtioDeviceConfiguration.DeviceSpecificConfiguration]
//   - [VZCustomVirtioDeviceConfiguration.SetDeviceSpecificConfiguration]
//   - [VZCustomVirtioDeviceConfiguration.MandatoryFeaturesAtIndex]
//   - [VZCustomVirtioDeviceConfiguration.OptionalFeaturesAtIndex]
//   - [VZCustomVirtioDeviceConfiguration.Provider]
//   - [VZCustomVirtioDeviceConfiguration.SetProvider]
//   - [VZCustomVirtioDeviceConfiguration.SetMandatoryFeaturesAtIndex]
//   - [VZCustomVirtioDeviceConfiguration.SetOptionalFeaturesAtIndex]
//   - [VZCustomVirtioDeviceConfiguration.VirtioQueueCount]
//   - [VZCustomVirtioDeviceConfiguration.SetVirtioQueueCount]
type VZCustomVirtioDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomVirtioDeviceConfigurationFromID constructs a [VZCustomVirtioDeviceConfiguration] from an objc.ID.
func VZCustomVirtioDeviceConfigurationFromID(id objc.ID) VZCustomVirtioDeviceConfiguration {
	return VZCustomVirtioDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZCustomVirtioDeviceConfiguration implements IVZCustomVirtioDeviceConfiguration.
var _ IVZCustomVirtioDeviceConfiguration = VZCustomVirtioDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomVirtioDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZCustomVirtioDeviceConfiguration.PCIClassID]
//   - [IVZCustomVirtioDeviceConfiguration.SetPCIClassID]
//   - [IVZCustomVirtioDeviceConfiguration.PCISubclassID]
//   - [IVZCustomVirtioDeviceConfiguration.SetPCISubclassID]
//   - [IVZCustomVirtioDeviceConfiguration._PCIDeviceID]
//   - [IVZCustomVirtioDeviceConfiguration._PCISubsystemID]
//   - [IVZCustomVirtioDeviceConfiguration._PCISubsystemVendorID]
//   - [IVZCustomVirtioDeviceConfiguration._PCIVendorID]
//   - [IVZCustomVirtioDeviceConfiguration._pluginName]
//   - [IVZCustomVirtioDeviceConfiguration.Set_pluginName]
//   - [IVZCustomVirtioDeviceConfiguration._pluginPersonality]
//   - [IVZCustomVirtioDeviceConfiguration.Set_pluginPersonality]
//   - [IVZCustomVirtioDeviceConfiguration._setPCIDeviceID]
//   - [IVZCustomVirtioDeviceConfiguration._setPCISubsystemID]
//   - [IVZCustomVirtioDeviceConfiguration._setPCISubsystemVendorID]
//   - [IVZCustomVirtioDeviceConfiguration._setPCIVendorID]
//   - [IVZCustomVirtioDeviceConfiguration._setPluginName]
//   - [IVZCustomVirtioDeviceConfiguration._setPluginPersonality]
//   - [IVZCustomVirtioDeviceConfiguration._setSupportsSaveRestore]
//   - [IVZCustomVirtioDeviceConfiguration._supportsSaveRestore]
//   - [IVZCustomVirtioDeviceConfiguration.DeviceID]
//   - [IVZCustomVirtioDeviceConfiguration.SetDeviceID]
//   - [IVZCustomVirtioDeviceConfiguration.DeviceSpecificConfiguration]
//   - [IVZCustomVirtioDeviceConfiguration.SetDeviceSpecificConfiguration]
//   - [IVZCustomVirtioDeviceConfiguration.MandatoryFeaturesAtIndex]
//   - [IVZCustomVirtioDeviceConfiguration.OptionalFeaturesAtIndex]
//   - [IVZCustomVirtioDeviceConfiguration.Provider]
//   - [IVZCustomVirtioDeviceConfiguration.SetProvider]
//   - [IVZCustomVirtioDeviceConfiguration.SetMandatoryFeaturesAtIndex]
//   - [IVZCustomVirtioDeviceConfiguration.SetOptionalFeaturesAtIndex]
//   - [IVZCustomVirtioDeviceConfiguration.VirtioQueueCount]
//   - [IVZCustomVirtioDeviceConfiguration.SetVirtioQueueCount]
type IVZCustomVirtioDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	PCIClassID() byte
	SetPCIClassID(value byte)
	PCISubclassID() byte
	SetPCISubclassID(value byte)
	_PCIDeviceID() uint16
	_PCISubsystemID() uint16
	_PCISubsystemVendorID() uint16
	_PCIVendorID() uint16
	_pluginName() string
	Set_pluginName(value string)
	_pluginPersonality() string
	Set_pluginPersonality(value string)
	_setPCIDeviceID(id uint16)
	_setPCISubsystemID(id uint16)
	_setPCISubsystemVendorID(id uint16)
	_setPCIVendorID(id uint16)
	_setPluginName(name objectivec.IObject)
	_setPluginPersonality(personality objectivec.IObject)
	_setSupportsSaveRestore(restore bool)
	_supportsSaveRestore() bool
	DeviceID() uint16
	SetDeviceID(value uint16)
	DeviceSpecificConfiguration() IVZVirtioDeviceSpecificConfiguration
	SetDeviceSpecificConfiguration(value IVZVirtioDeviceSpecificConfiguration)
	MandatoryFeaturesAtIndex(index uint64) uint32
	OptionalFeaturesAtIndex(index uint64) uint32
	Provider() IVZCustomVirtioDeviceProvider
	SetProvider(value IVZCustomVirtioDeviceProvider)
	SetMandatoryFeaturesAtIndex(features uint32, index uint64)
	SetOptionalFeaturesAtIndex(features uint32, index uint64)
	VirtioQueueCount() uint16
	SetVirtioQueueCount(value uint16)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomVirtioDeviceConfiguration) Init() VZCustomVirtioDeviceConfiguration {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomVirtioDeviceConfiguration) Autorelease() VZCustomVirtioDeviceConfiguration {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomVirtioDeviceConfiguration creates a new VZCustomVirtioDeviceConfiguration instance.
func NewVZCustomVirtioDeviceConfiguration() VZCustomVirtioDeviceConfiguration {
	class := getVZCustomVirtioDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZCustomVirtioDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZCustomVirtioDeviceConfiguration) _PCIDeviceID() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("_PCIDeviceID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PCIDeviceID is an exported wrapper for the private method _PCIDeviceID.
func (v VZCustomVirtioDeviceConfiguration) PCIDeviceID() (uint16, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_PCIDeviceID")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_PCIDeviceID"}
		return 0, err
	}
	return v._PCIDeviceID(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPCIDeviceID reports whether the receiver responds to the private selector _PCIDeviceID.
func (v VZCustomVirtioDeviceConfiguration) CanPCIDeviceID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_PCIDeviceID"))
}
func (v VZCustomVirtioDeviceConfiguration) _PCISubsystemID() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("_PCISubsystemID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PCISubsystemID is an exported wrapper for the private method _PCISubsystemID.
func (v VZCustomVirtioDeviceConfiguration) PCISubsystemID() (uint16, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_PCISubsystemID")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_PCISubsystemID"}
		return 0, err
	}
	return v._PCISubsystemID(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPCISubsystemID reports whether the receiver responds to the private selector _PCISubsystemID.
func (v VZCustomVirtioDeviceConfiguration) CanPCISubsystemID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_PCISubsystemID"))
}
func (v VZCustomVirtioDeviceConfiguration) _PCISubsystemVendorID() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("_PCISubsystemVendorID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PCISubsystemVendorID is an exported wrapper for the private method _PCISubsystemVendorID.
func (v VZCustomVirtioDeviceConfiguration) PCISubsystemVendorID() (uint16, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_PCISubsystemVendorID")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_PCISubsystemVendorID"}
		return 0, err
	}
	return v._PCISubsystemVendorID(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPCISubsystemVendorID reports whether the receiver responds to the private selector _PCISubsystemVendorID.
func (v VZCustomVirtioDeviceConfiguration) CanPCISubsystemVendorID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_PCISubsystemVendorID"))
}
func (v VZCustomVirtioDeviceConfiguration) _PCIVendorID() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("_PCIVendorID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PCIVendorID is an exported wrapper for the private method _PCIVendorID.
func (v VZCustomVirtioDeviceConfiguration) PCIVendorID() (uint16, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_PCIVendorID")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_PCIVendorID"}
		return 0, err
	}
	return v._PCIVendorID(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPCIVendorID reports whether the receiver responds to the private selector _PCIVendorID.
func (v VZCustomVirtioDeviceConfiguration) CanPCIVendorID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_PCIVendorID"))
}
func (v VZCustomVirtioDeviceConfiguration) _setPCIDeviceID(id uint16) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPCIDeviceID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPCIDeviceID is an exported wrapper for the private method _setPCIDeviceID.
func (v VZCustomVirtioDeviceConfiguration) SetPCIDeviceID(id uint16) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPCIDeviceID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPCIDeviceID:"}
		return err
	}
	v._setPCIDeviceID(id)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPCIDeviceID reports whether the receiver responds to the private selector _setPCIDeviceID:.
func (v VZCustomVirtioDeviceConfiguration) CanSetPCIDeviceID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPCIDeviceID:"))
}
func (v VZCustomVirtioDeviceConfiguration) _setPCISubsystemID(id uint16) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPCISubsystemID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPCISubsystemID is an exported wrapper for the private method _setPCISubsystemID.
func (v VZCustomVirtioDeviceConfiguration) SetPCISubsystemID(id uint16) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPCISubsystemID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPCISubsystemID:"}
		return err
	}
	v._setPCISubsystemID(id)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPCISubsystemID reports whether the receiver responds to the private selector _setPCISubsystemID:.
func (v VZCustomVirtioDeviceConfiguration) CanSetPCISubsystemID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPCISubsystemID:"))
}
func (v VZCustomVirtioDeviceConfiguration) _setPCISubsystemVendorID(id uint16) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPCISubsystemVendorID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPCISubsystemVendorID is an exported wrapper for the private method _setPCISubsystemVendorID.
func (v VZCustomVirtioDeviceConfiguration) SetPCISubsystemVendorID(id uint16) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPCISubsystemVendorID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPCISubsystemVendorID:"}
		return err
	}
	v._setPCISubsystemVendorID(id)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPCISubsystemVendorID reports whether the receiver responds to the private selector _setPCISubsystemVendorID:.
func (v VZCustomVirtioDeviceConfiguration) CanSetPCISubsystemVendorID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPCISubsystemVendorID:"))
}
func (v VZCustomVirtioDeviceConfiguration) _setPCIVendorID(id uint16) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPCIVendorID:"), id)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPCIVendorID is an exported wrapper for the private method _setPCIVendorID.
func (v VZCustomVirtioDeviceConfiguration) SetPCIVendorID(id uint16) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPCIVendorID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPCIVendorID:"}
		return err
	}
	v._setPCIVendorID(id)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPCIVendorID reports whether the receiver responds to the private selector _setPCIVendorID:.
func (v VZCustomVirtioDeviceConfiguration) CanSetPCIVendorID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPCIVendorID:"))
}
func (v VZCustomVirtioDeviceConfiguration) _setPluginName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPluginName:"), name)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPluginName is an exported wrapper for the private method _setPluginName.
func (v VZCustomVirtioDeviceConfiguration) SetPluginName(name objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPluginName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPluginName:"}
		return err
	}
	v._setPluginName(name)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPluginName reports whether the receiver responds to the private selector _setPluginName:.
func (v VZCustomVirtioDeviceConfiguration) CanSetPluginName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPluginName:"))
}
func (v VZCustomVirtioDeviceConfiguration) _setPluginPersonality(personality objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPluginPersonality:"), personality)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPluginPersonality is an exported wrapper for the private method _setPluginPersonality.
func (v VZCustomVirtioDeviceConfiguration) SetPluginPersonality(personality objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPluginPersonality:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPluginPersonality:"}
		return err
	}
	v._setPluginPersonality(personality)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPluginPersonality reports whether the receiver responds to the private selector _setPluginPersonality:.
func (v VZCustomVirtioDeviceConfiguration) CanSetPluginPersonality() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPluginPersonality:"))
}
func (v VZCustomVirtioDeviceConfiguration) _setSupportsSaveRestore(restore bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setSupportsSaveRestore:"), restore)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetSupportsSaveRestore is an exported wrapper for the private method _setSupportsSaveRestore.
func (v VZCustomVirtioDeviceConfiguration) SetSupportsSaveRestore(restore bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setSupportsSaveRestore:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setSupportsSaveRestore:"}
		return err
	}
	v._setSupportsSaveRestore(restore)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetSupportsSaveRestore reports whether the receiver responds to the private selector _setSupportsSaveRestore:.
func (v VZCustomVirtioDeviceConfiguration) CanSetSupportsSaveRestore() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setSupportsSaveRestore:"))
}
func (v VZCustomVirtioDeviceConfiguration) _supportsSaveRestore() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_supportsSaveRestore"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SupportsSaveRestore is an exported wrapper for the private method _supportsSaveRestore.
func (v VZCustomVirtioDeviceConfiguration) SupportsSaveRestore() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_supportsSaveRestore")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_supportsSaveRestore"}
		return false, err
	}
	return v._supportsSaveRestore(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSupportsSaveRestore reports whether the receiver responds to the private selector _supportsSaveRestore.
func (v VZCustomVirtioDeviceConfiguration) CanSupportsSaveRestore() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_supportsSaveRestore"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) MandatoryFeaturesAtIndex(index uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("mandatoryFeaturesAtIndex:"), index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) OptionalFeaturesAtIndex(index uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("optionalFeaturesAtIndex:"), index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetMandatoryFeaturesAtIndex(features uint32, index uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMandatoryFeatures:atIndex:"), features, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetOptionalFeaturesAtIndex(features uint32, index uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setOptionalFeatures:atIndex:"), features, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) PCIClassID() byte {
	rv := objc.SendIfResponds[byte](v.ID, objc.Sel("PCIClassID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetPCIClassID(value byte) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setPCIClassID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) PCISubclassID() byte {
	rv := objc.SendIfResponds[byte](v.ID, objc.Sel("PCISubclassID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetPCISubclassID(value byte) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setPCISubclassID:"), value)
}
func (v VZCustomVirtioDeviceConfiguration) _pluginName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_pluginName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPluginName reports whether the receiver responds to the private selector _pluginName.
func (v VZCustomVirtioDeviceConfiguration) CanPluginName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_pluginName"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PluginName is an exported wrapper for the private property _pluginName.
func (v VZCustomVirtioDeviceConfiguration) PluginName() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_pluginName")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_pluginName"}
	}
	return v._pluginName(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) Set_pluginName(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPluginName:"), objc.String(value))
}
func (v VZCustomVirtioDeviceConfiguration) _pluginPersonality() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_pluginPersonality"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPluginPersonality reports whether the receiver responds to the private selector _pluginPersonality.
func (v VZCustomVirtioDeviceConfiguration) CanPluginPersonality() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_pluginPersonality"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PluginPersonality is an exported wrapper for the private property _pluginPersonality.
func (v VZCustomVirtioDeviceConfiguration) PluginPersonality() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_pluginPersonality")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_pluginPersonality"}
	}
	return v._pluginPersonality(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) Set_pluginPersonality(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPluginPersonality:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) DeviceID() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("deviceID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetDeviceID(value uint16) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDeviceID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) DeviceSpecificConfiguration() IVZVirtioDeviceSpecificConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("deviceSpecificConfiguration"))
	return VZVirtioDeviceSpecificConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetDeviceSpecificConfiguration(value IVZVirtioDeviceSpecificConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDeviceSpecificConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) Provider() IVZCustomVirtioDeviceProvider {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("provider"))
	return VZCustomVirtioDeviceProviderFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetProvider(value IVZCustomVirtioDeviceProvider) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setProvider:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) VirtioQueueCount() uint16 {
	rv := objc.SendIfResponds[uint16](v.ID, objc.Sel("virtioQueueCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceConfiguration) SetVirtioQueueCount(value uint16) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setVirtioQueueCount:"), value)
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomMMIODeviceConfiguration] class.
var (
	_VZCustomMMIODeviceConfigurationClass     VZCustomMMIODeviceConfigurationClass
	_VZCustomMMIODeviceConfigurationClassOnce sync.Once
)

func getVZCustomMMIODeviceConfigurationClass() VZCustomMMIODeviceConfigurationClass {
	_VZCustomMMIODeviceConfigurationClassOnce.Do(func() {
		_VZCustomMMIODeviceConfigurationClass = VZCustomMMIODeviceConfigurationClass{class: objc.GetClass("_VZCustomMMIODeviceConfiguration")}
	})
	return _VZCustomMMIODeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomMMIODeviceConfigurationClass returns the class object for _VZCustomMMIODeviceConfiguration.
func GetVZCustomMMIODeviceConfigurationClass() VZCustomMMIODeviceConfigurationClass {
	return getVZCustomMMIODeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomMMIODeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomMMIODeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomMMIODeviceConfigurationClass) Alloc() VZCustomMMIODeviceConfiguration {
	rv := objc.SendIfResponds[VZCustomMMIODeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomMMIODeviceConfiguration.MMIORegions]
//   - [VZCustomMMIODeviceConfiguration.SetMMIORegions]
//   - [VZCustomMMIODeviceConfiguration.AdditionalProperties]
//   - [VZCustomMMIODeviceConfiguration.SetAdditionalProperties]
//   - [VZCustomMMIODeviceConfiguration.AdditionalXPCProperties]
//   - [VZCustomMMIODeviceConfiguration.SetAdditionalXPCProperties]
//   - [VZCustomMMIODeviceConfiguration.Irqs]
//   - [VZCustomMMIODeviceConfiguration.SetIrqs]
//   - [VZCustomMMIODeviceConfiguration.Provider]
//   - [VZCustomMMIODeviceConfiguration.SetProvider]
//   - [VZCustomMMIODeviceConfiguration.SupportsSaveRestore]
//   - [VZCustomMMIODeviceConfiguration.SetSupportsSaveRestore]
//   - [VZCustomMMIODeviceConfiguration.DebugDescription]
//   - [VZCustomMMIODeviceConfiguration.Description]
//   - [VZCustomMMIODeviceConfiguration.Hash]
//   - [VZCustomMMIODeviceConfiguration.Superclass]
type VZCustomMMIODeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomMMIODeviceConfigurationFromID constructs a [VZCustomMMIODeviceConfiguration] from an objc.ID.
func VZCustomMMIODeviceConfigurationFromID(id objc.ID) VZCustomMMIODeviceConfiguration {
	return VZCustomMMIODeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZCustomMMIODeviceConfiguration implements IVZCustomMMIODeviceConfiguration.
var _ IVZCustomMMIODeviceConfiguration = VZCustomMMIODeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomMMIODeviceConfiguration] class.
//
// # Methods
//
//   - [IVZCustomMMIODeviceConfiguration.MMIORegions]
//   - [IVZCustomMMIODeviceConfiguration.SetMMIORegions]
//   - [IVZCustomMMIODeviceConfiguration.AdditionalProperties]
//   - [IVZCustomMMIODeviceConfiguration.SetAdditionalProperties]
//   - [IVZCustomMMIODeviceConfiguration.AdditionalXPCProperties]
//   - [IVZCustomMMIODeviceConfiguration.SetAdditionalXPCProperties]
//   - [IVZCustomMMIODeviceConfiguration.Irqs]
//   - [IVZCustomMMIODeviceConfiguration.SetIrqs]
//   - [IVZCustomMMIODeviceConfiguration.Provider]
//   - [IVZCustomMMIODeviceConfiguration.SetProvider]
//   - [IVZCustomMMIODeviceConfiguration.SupportsSaveRestore]
//   - [IVZCustomMMIODeviceConfiguration.SetSupportsSaveRestore]
//   - [IVZCustomMMIODeviceConfiguration.DebugDescription]
//   - [IVZCustomMMIODeviceConfiguration.Description]
//   - [IVZCustomMMIODeviceConfiguration.Hash]
//   - [IVZCustomMMIODeviceConfiguration.Superclass]
type IVZCustomMMIODeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	MMIORegions() foundation.INSArray
	SetMMIORegions(value foundation.INSArray)
	AdditionalProperties() foundation.INSDictionary
	SetAdditionalProperties(value foundation.INSDictionary)
	AdditionalXPCProperties() objectivec.Object
	SetAdditionalXPCProperties(value objectivec.Object)
	Irqs() foundation.INSArray
	SetIrqs(value foundation.INSArray)
	Provider() IVZCustomMMIODeviceProvider
	SetProvider(value IVZCustomMMIODeviceProvider)
	SupportsSaveRestore() bool
	SetSupportsSaveRestore(value bool)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomMMIODeviceConfiguration) Init() VZCustomMMIODeviceConfiguration {
	rv := objc.SendIfResponds[VZCustomMMIODeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomMMIODeviceConfiguration) Autorelease() VZCustomMMIODeviceConfiguration {
	rv := objc.SendIfResponds[VZCustomMMIODeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomMMIODeviceConfiguration creates a new VZCustomMMIODeviceConfiguration instance.
func NewVZCustomMMIODeviceConfiguration() VZCustomMMIODeviceConfiguration {
	class := getVZCustomMMIODeviceConfigurationClass()
	rv := objc.SendIfResponds[VZCustomMMIODeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) MMIORegions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("MMIORegions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) SetMMIORegions(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMMIORegions:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) AdditionalProperties() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("additionalProperties"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) SetAdditionalProperties(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAdditionalProperties:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) AdditionalXPCProperties() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("additionalXPCProperties"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) SetAdditionalXPCProperties(value objectivec.Object) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAdditionalXPCProperties:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) Irqs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("irqs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) SetIrqs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setIrqs:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) Provider() IVZCustomMMIODeviceProvider {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("provider"))
	return VZCustomMMIODeviceProviderFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) SetProvider(value IVZCustomMMIODeviceProvider) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setProvider:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) SupportsSaveRestore() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("supportsSaveRestore"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceConfiguration) SetSupportsSaveRestore(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSupportsSaveRestore:"), value)
}

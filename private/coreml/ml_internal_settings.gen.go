// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLInternalSettings] class.
var (
	_MLInternalSettingsClass     MLInternalSettingsClass
	_MLInternalSettingsClassOnce sync.Once
)

func getMLInternalSettingsClass() MLInternalSettingsClass {
	_MLInternalSettingsClassOnce.Do(func() {
		_MLInternalSettingsClass = MLInternalSettingsClass{class: objc.GetClass("MLInternalSettings")}
	})
	return _MLInternalSettingsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLInternalSettingsClass returns the class object for MLInternalSettings.
func GetMLInternalSettingsClass() MLInternalSettingsClass {
	return getMLInternalSettingsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLInternalSettingsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLInternalSettingsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLInternalSettingsClass) Alloc() MLInternalSettings {
	rv := objc.SendIfResponds[MLInternalSettings](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLInternalSettings.EncodeWithCoder]
//   - [MLInternalSettings.IsNeuralNetworkGPUPathForbidden]
//   - [MLInternalSettings.RestrictNeuralNetworksFromUsingANE]
//   - [MLInternalSettings.SetRestrictNeuralNetworksFromUsingANE]
//   - [MLInternalSettings.RestrictNeuralNetworksToUseCPUOnly]
//   - [MLInternalSettings.SetRestrictNeuralNetworksToUseCPUOnly]
//   - [MLInternalSettings.InitWithCoder]
type MLInternalSettings struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLInternalSettingsFromID constructs a [MLInternalSettings] from an objc.ID.
func MLInternalSettingsFromID(id objc.ID) MLInternalSettings {
	return MLInternalSettings{objectivec.Object{ID: id}}
}

// Ensure MLInternalSettings implements IMLInternalSettings.
var _ IMLInternalSettings = MLInternalSettings{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLInternalSettings] class.
//
// # Methods
//
//   - [IMLInternalSettings.EncodeWithCoder]
//   - [IMLInternalSettings.IsNeuralNetworkGPUPathForbidden]
//   - [IMLInternalSettings.RestrictNeuralNetworksFromUsingANE]
//   - [IMLInternalSettings.SetRestrictNeuralNetworksFromUsingANE]
//   - [IMLInternalSettings.RestrictNeuralNetworksToUseCPUOnly]
//   - [IMLInternalSettings.SetRestrictNeuralNetworksToUseCPUOnly]
//   - [IMLInternalSettings.InitWithCoder]
type IMLInternalSettings interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	IsNeuralNetworkGPUPathForbidden() bool
	RestrictNeuralNetworksFromUsingANE() bool
	SetRestrictNeuralNetworksFromUsingANE(value bool)
	RestrictNeuralNetworksToUseCPUOnly() bool
	SetRestrictNeuralNetworksToUseCPUOnly(value bool)
	InitWithCoder(coder foundation.INSCoder) MLInternalSettings
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLInternalSettings) Init() MLInternalSettings {
	rv := objc.SendIfResponds[MLInternalSettings](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLInternalSettings) Autorelease() MLInternalSettings {
	rv := objc.SendIfResponds[MLInternalSettings](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLInternalSettings creates a new MLInternalSettings instance.
func NewMLInternalSettings() MLInternalSettings {
	class := getMLInternalSettingsClass()
	rv := objc.SendIfResponds[MLInternalSettings](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLInternalSettingsWithCoder(coder objectivec.IObject) MLInternalSettings {
	instance := getMLInternalSettingsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLInternalSettings{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLInternalSettingsFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInternalSettings) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInternalSettings) InitWithCoder(coder foundation.INSCoder) MLInternalSettings {
	rv := objc.SendIfResponds[MLInternalSettings](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalSettingsClass MLInternalSettingsClass) DeviceHasANE() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLInternalSettingsClass.class), objc.Sel("deviceHasANE"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalSettingsClass MLInternalSettingsClass) GlobalSettings() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLInternalSettingsClass.class), objc.Sel("globalSettings"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalSettingsClass MLInternalSettingsClass) GlobalSettingsFromSettings(settings objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLInternalSettingsClass.class), objc.Sel("globalSettingsFromSettings:"), settings)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLInternalSettingsClass MLInternalSettingsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLInternalSettingsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInternalSettings) IsNeuralNetworkGPUPathForbidden() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isNeuralNetworkGPUPathForbidden"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInternalSettings) RestrictNeuralNetworksFromUsingANE() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("restrictNeuralNetworksFromUsingANE"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInternalSettings) SetRestrictNeuralNetworksFromUsingANE(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRestrictNeuralNetworksFromUsingANE:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInternalSettings) RestrictNeuralNetworksToUseCPUOnly() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("restrictNeuralNetworksToUseCPUOnly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInternalSettings) SetRestrictNeuralNetworksToUseCPUOnly(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRestrictNeuralNetworksToUseCPUOnly:"), value)
}

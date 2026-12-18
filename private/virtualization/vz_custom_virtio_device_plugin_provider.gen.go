// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomVirtioDevicePluginProvider] class.
var (
	_VZCustomVirtioDevicePluginProviderClass     VZCustomVirtioDevicePluginProviderClass
	_VZCustomVirtioDevicePluginProviderClassOnce sync.Once
)

func getVZCustomVirtioDevicePluginProviderClass() VZCustomVirtioDevicePluginProviderClass {
	_VZCustomVirtioDevicePluginProviderClassOnce.Do(func() {
		_VZCustomVirtioDevicePluginProviderClass = VZCustomVirtioDevicePluginProviderClass{class: objc.GetClass("_VZCustomVirtioDevicePluginProvider")}
	})
	return _VZCustomVirtioDevicePluginProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomVirtioDevicePluginProviderClass returns the class object for _VZCustomVirtioDevicePluginProvider.
func GetVZCustomVirtioDevicePluginProviderClass() VZCustomVirtioDevicePluginProviderClass {
	return getVZCustomVirtioDevicePluginProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomVirtioDevicePluginProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomVirtioDevicePluginProviderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomVirtioDevicePluginProviderClass) Alloc() VZCustomVirtioDevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginProvider](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomVirtioDevicePluginProvider.PluginName]
//   - [VZCustomVirtioDevicePluginProvider.PluginPersonality]
//   - [VZCustomVirtioDevicePluginProvider.InitWithPluginNamePluginPersonality]
type VZCustomVirtioDevicePluginProvider struct {
	VZCustomVirtioDeviceProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomVirtioDevicePluginProviderFromID constructs a [VZCustomVirtioDevicePluginProvider] from an objc.ID.
func VZCustomVirtioDevicePluginProviderFromID(id objc.ID) VZCustomVirtioDevicePluginProvider {
	return VZCustomVirtioDevicePluginProvider{VZCustomVirtioDeviceProvider: VZCustomVirtioDeviceProviderFromID(id)}
}

// Ensure VZCustomVirtioDevicePluginProvider implements IVZCustomVirtioDevicePluginProvider.
var _ IVZCustomVirtioDevicePluginProvider = VZCustomVirtioDevicePluginProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomVirtioDevicePluginProvider] class.
//
// # Methods
//
//   - [IVZCustomVirtioDevicePluginProvider.PluginName]
//   - [IVZCustomVirtioDevicePluginProvider.PluginPersonality]
//   - [IVZCustomVirtioDevicePluginProvider.InitWithPluginNamePluginPersonality]
type IVZCustomVirtioDevicePluginProvider interface {
	IVZCustomVirtioDeviceProvider

	// Topic: Methods

	PluginName() string
	PluginPersonality() string
	InitWithPluginNamePluginPersonality(name objectivec.IObject, personality objectivec.IObject) VZCustomVirtioDevicePluginProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomVirtioDevicePluginProvider) Init() VZCustomVirtioDevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginProvider](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomVirtioDevicePluginProvider) Autorelease() VZCustomVirtioDevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginProvider](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomVirtioDevicePluginProvider creates a new VZCustomVirtioDevicePluginProvider instance.
func NewVZCustomVirtioDevicePluginProvider() VZCustomVirtioDevicePluginProvider {
	class := getVZCustomVirtioDevicePluginProviderClass()
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZCustomVirtioDevicePluginProviderWithPluginNamePluginPersonality(name objectivec.IObject, personality objectivec.IObject) VZCustomVirtioDevicePluginProvider {
	instance := getVZCustomVirtioDevicePluginProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPluginName:pluginPersonality:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZCustomVirtioDevicePluginProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPluginName:pluginPersonality:"), name, personality)
	return VZCustomVirtioDevicePluginProviderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevicePluginProvider) InitWithPluginNamePluginPersonality(name objectivec.IObject, personality objectivec.IObject) VZCustomVirtioDevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginProvider](v.ID, objc.Sel("initWithPluginName:pluginPersonality:"), name, personality)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevicePluginProvider) PluginName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pluginName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevicePluginProvider) PluginPersonality() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pluginPersonality"))
	return foundation.NSStringFromID(rv).String()
}

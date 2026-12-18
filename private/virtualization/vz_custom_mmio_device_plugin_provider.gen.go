// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomMMIODevicePluginProvider] class.
var (
	_VZCustomMMIODevicePluginProviderClass     VZCustomMMIODevicePluginProviderClass
	_VZCustomMMIODevicePluginProviderClassOnce sync.Once
)

func getVZCustomMMIODevicePluginProviderClass() VZCustomMMIODevicePluginProviderClass {
	_VZCustomMMIODevicePluginProviderClassOnce.Do(func() {
		_VZCustomMMIODevicePluginProviderClass = VZCustomMMIODevicePluginProviderClass{class: objc.GetClass("_VZCustomMMIODevicePluginProvider")}
	})
	return _VZCustomMMIODevicePluginProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomMMIODevicePluginProviderClass returns the class object for _VZCustomMMIODevicePluginProvider.
func GetVZCustomMMIODevicePluginProviderClass() VZCustomMMIODevicePluginProviderClass {
	return getVZCustomMMIODevicePluginProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomMMIODevicePluginProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomMMIODevicePluginProviderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomMMIODevicePluginProviderClass) Alloc() VZCustomMMIODevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginProvider](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomMMIODevicePluginProvider.PluginName]
//   - [VZCustomMMIODevicePluginProvider.PluginPersonality]
//   - [VZCustomMMIODevicePluginProvider.InitWithPluginNamePluginPersonality]
type VZCustomMMIODevicePluginProvider struct {
	VZCustomMMIODeviceProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomMMIODevicePluginProviderFromID constructs a [VZCustomMMIODevicePluginProvider] from an objc.ID.
func VZCustomMMIODevicePluginProviderFromID(id objc.ID) VZCustomMMIODevicePluginProvider {
	return VZCustomMMIODevicePluginProvider{VZCustomMMIODeviceProvider: VZCustomMMIODeviceProviderFromID(id)}
}

// Ensure VZCustomMMIODevicePluginProvider implements IVZCustomMMIODevicePluginProvider.
var _ IVZCustomMMIODevicePluginProvider = VZCustomMMIODevicePluginProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomMMIODevicePluginProvider] class.
//
// # Methods
//
//   - [IVZCustomMMIODevicePluginProvider.PluginName]
//   - [IVZCustomMMIODevicePluginProvider.PluginPersonality]
//   - [IVZCustomMMIODevicePluginProvider.InitWithPluginNamePluginPersonality]
type IVZCustomMMIODevicePluginProvider interface {
	IVZCustomMMIODeviceProvider

	// Topic: Methods

	PluginName() string
	PluginPersonality() string
	InitWithPluginNamePluginPersonality(name objectivec.IObject, personality objectivec.IObject) VZCustomMMIODevicePluginProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomMMIODevicePluginProvider) Init() VZCustomMMIODevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginProvider](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomMMIODevicePluginProvider) Autorelease() VZCustomMMIODevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginProvider](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomMMIODevicePluginProvider creates a new VZCustomMMIODevicePluginProvider instance.
func NewVZCustomMMIODevicePluginProvider() VZCustomMMIODevicePluginProvider {
	class := getVZCustomMMIODevicePluginProviderClass()
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZCustomMMIODevicePluginProviderWithPluginNamePluginPersonality(name objectivec.IObject, personality objectivec.IObject) VZCustomMMIODevicePluginProvider {
	instance := getVZCustomMMIODevicePluginProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPluginName:pluginPersonality:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZCustomMMIODevicePluginProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPluginName:pluginPersonality:"), name, personality)
	return VZCustomMMIODevicePluginProviderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevicePluginProvider) InitWithPluginNamePluginPersonality(name objectivec.IObject, personality objectivec.IObject) VZCustomMMIODevicePluginProvider {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginProvider](v.ID, objc.Sel("initWithPluginName:pluginPersonality:"), name, personality)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevicePluginProvider) PluginName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pluginName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevicePluginProvider) PluginPersonality() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pluginPersonality"))
	return foundation.NSStringFromID(rv).String()
}

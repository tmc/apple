// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomVirtioDevicePluginBridge] class.
var (
	_VZCustomVirtioDevicePluginBridgeClass     VZCustomVirtioDevicePluginBridgeClass
	_VZCustomVirtioDevicePluginBridgeClassOnce sync.Once
)

func getVZCustomVirtioDevicePluginBridgeClass() VZCustomVirtioDevicePluginBridgeClass {
	_VZCustomVirtioDevicePluginBridgeClassOnce.Do(func() {
		_VZCustomVirtioDevicePluginBridgeClass = VZCustomVirtioDevicePluginBridgeClass{class: objc.GetClass("_VZCustomVirtioDevicePluginBridge")}
	})
	return _VZCustomVirtioDevicePluginBridgeClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomVirtioDevicePluginBridgeClass returns the class object for _VZCustomVirtioDevicePluginBridge.
func GetVZCustomVirtioDevicePluginBridgeClass() VZCustomVirtioDevicePluginBridgeClass {
	return getVZCustomVirtioDevicePluginBridgeClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomVirtioDevicePluginBridgeClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomVirtioDevicePluginBridgeClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomVirtioDevicePluginBridgeClass) Alloc() VZCustomVirtioDevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginBridge](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomVirtioDevicePluginBridge.InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions]
type VZCustomVirtioDevicePluginBridge struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomVirtioDevicePluginBridgeFromID constructs a [VZCustomVirtioDevicePluginBridge] from an objc.ID.
func VZCustomVirtioDevicePluginBridgeFromID(id objc.ID) VZCustomVirtioDevicePluginBridge {
	return VZCustomVirtioDevicePluginBridge{objectivec.Object{ID: id}}
}

// Ensure VZCustomVirtioDevicePluginBridge implements IVZCustomVirtioDevicePluginBridge.
var _ IVZCustomVirtioDevicePluginBridge = VZCustomVirtioDevicePluginBridge{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomVirtioDevicePluginBridge] class.
//
// # Methods
//
//   - [IVZCustomVirtioDevicePluginBridge.InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions]
type IVZCustomVirtioDevicePluginBridge interface {
	objectivec.IObject

	// Topic: Methods

	InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions(xPCConnection objectivec.IObject, dictionary objectivec.IObject, class objc.Class, delegate objectivec.IObject, options objectivec.IObject) VZCustomVirtioDevicePluginBridge
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomVirtioDevicePluginBridge) Init() VZCustomVirtioDevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginBridge](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomVirtioDevicePluginBridge) Autorelease() VZCustomVirtioDevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginBridge](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomVirtioDevicePluginBridge creates a new VZCustomVirtioDevicePluginBridge instance.
func NewVZCustomVirtioDevicePluginBridge() VZCustomVirtioDevicePluginBridge {
	class := getVZCustomVirtioDevicePluginBridgeClass()
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginBridge](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZCustomVirtioDevicePluginBridgeWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions(xPCConnection objectivec.IObject, dictionary objectivec.IObject, class objc.Class, delegate objectivec.IObject, options objectivec.IObject) VZCustomVirtioDevicePluginBridge {
	instance := getVZCustomVirtioDevicePluginBridgeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithXPCConnection:personalityDictionary:personalityClass:connectionDelegate:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZCustomVirtioDevicePluginBridge{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithXPCConnection:personalityDictionary:personalityClass:connectionDelegate:options:"), xPCConnection, dictionary, class, delegate, options)
	return VZCustomVirtioDevicePluginBridgeFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDevicePluginBridge) InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions(xPCConnection objectivec.IObject, dictionary objectivec.IObject, class objc.Class, delegate objectivec.IObject, options objectivec.IObject) VZCustomVirtioDevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomVirtioDevicePluginBridge](v.ID, objc.Sel("initWithXPCConnection:personalityDictionary:personalityClass:connectionDelegate:options:"), xPCConnection, dictionary, class, delegate, options)
	return rv
}

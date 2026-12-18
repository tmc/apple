// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomMMIODevicePluginBridge] class.
var (
	_VZCustomMMIODevicePluginBridgeClass     VZCustomMMIODevicePluginBridgeClass
	_VZCustomMMIODevicePluginBridgeClassOnce sync.Once
)

func getVZCustomMMIODevicePluginBridgeClass() VZCustomMMIODevicePluginBridgeClass {
	_VZCustomMMIODevicePluginBridgeClassOnce.Do(func() {
		_VZCustomMMIODevicePluginBridgeClass = VZCustomMMIODevicePluginBridgeClass{class: objc.GetClass("_VZCustomMMIODevicePluginBridge")}
	})
	return _VZCustomMMIODevicePluginBridgeClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomMMIODevicePluginBridgeClass returns the class object for _VZCustomMMIODevicePluginBridge.
func GetVZCustomMMIODevicePluginBridgeClass() VZCustomMMIODevicePluginBridgeClass {
	return getVZCustomMMIODevicePluginBridgeClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomMMIODevicePluginBridgeClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomMMIODevicePluginBridgeClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomMMIODevicePluginBridgeClass) Alloc() VZCustomMMIODevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginBridge](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomMMIODevicePluginBridge.InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions]
type VZCustomMMIODevicePluginBridge struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomMMIODevicePluginBridgeFromID constructs a [VZCustomMMIODevicePluginBridge] from an objc.ID.
func VZCustomMMIODevicePluginBridgeFromID(id objc.ID) VZCustomMMIODevicePluginBridge {
	return VZCustomMMIODevicePluginBridge{objectivec.Object{ID: id}}
}

// Ensure VZCustomMMIODevicePluginBridge implements IVZCustomMMIODevicePluginBridge.
var _ IVZCustomMMIODevicePluginBridge = VZCustomMMIODevicePluginBridge{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomMMIODevicePluginBridge] class.
//
// # Methods
//
//   - [IVZCustomMMIODevicePluginBridge.InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions]
type IVZCustomMMIODevicePluginBridge interface {
	objectivec.IObject

	// Topic: Methods

	InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions(xPCConnection objectivec.IObject, dictionary objectivec.IObject, class objc.Class, delegate objectivec.IObject, options objectivec.IObject) VZCustomMMIODevicePluginBridge
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomMMIODevicePluginBridge) Init() VZCustomMMIODevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginBridge](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomMMIODevicePluginBridge) Autorelease() VZCustomMMIODevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginBridge](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomMMIODevicePluginBridge creates a new VZCustomMMIODevicePluginBridge instance.
func NewVZCustomMMIODevicePluginBridge() VZCustomMMIODevicePluginBridge {
	class := getVZCustomMMIODevicePluginBridgeClass()
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginBridge](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZCustomMMIODevicePluginBridgeWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions(xPCConnection objectivec.IObject, dictionary objectivec.IObject, class objc.Class, delegate objectivec.IObject, options objectivec.IObject) VZCustomMMIODevicePluginBridge {
	instance := getVZCustomMMIODevicePluginBridgeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithXPCConnection:personalityDictionary:personalityClass:connectionDelegate:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZCustomMMIODevicePluginBridge{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithXPCConnection:personalityDictionary:personalityClass:connectionDelegate:options:"), xPCConnection, dictionary, class, delegate, options)
	return VZCustomMMIODevicePluginBridgeFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODevicePluginBridge) InitWithXPCConnectionPersonalityDictionaryPersonalityClassConnectionDelegateOptions(xPCConnection objectivec.IObject, dictionary objectivec.IObject, class objc.Class, delegate objectivec.IObject, options objectivec.IObject) VZCustomMMIODevicePluginBridge {
	rv := objc.SendIfResponds[VZCustomMMIODevicePluginBridge](v.ID, objc.Sel("initWithXPCConnection:personalityDictionary:personalityClass:connectionDelegate:options:"), xPCConnection, dictionary, class, delegate, options)
	return rv
}

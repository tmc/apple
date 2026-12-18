// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAllComputeDeviceRegistry] class.
var (
	_MLAllComputeDeviceRegistryClass     MLAllComputeDeviceRegistryClass
	_MLAllComputeDeviceRegistryClassOnce sync.Once
)

func getMLAllComputeDeviceRegistryClass() MLAllComputeDeviceRegistryClass {
	_MLAllComputeDeviceRegistryClassOnce.Do(func() {
		_MLAllComputeDeviceRegistryClass = MLAllComputeDeviceRegistryClass{class: objc.GetClass("MLAllComputeDeviceRegistry")}
	})
	return _MLAllComputeDeviceRegistryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAllComputeDeviceRegistryClass returns the class object for MLAllComputeDeviceRegistry.
func GetMLAllComputeDeviceRegistryClass() MLAllComputeDeviceRegistryClass {
	return getMLAllComputeDeviceRegistryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAllComputeDeviceRegistryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAllComputeDeviceRegistryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAllComputeDeviceRegistryClass) Alloc() MLAllComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLAllComputeDeviceRegistry](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAllComputeDeviceRegistry.DeviceRegistries]
//   - [MLAllComputeDeviceRegistry.RegisteredComputeDevices]
//   - [MLAllComputeDeviceRegistry.InitWithDeviceRegistries]
//   - [MLAllComputeDeviceRegistry.DebugDescription]
//   - [MLAllComputeDeviceRegistry.Description]
//   - [MLAllComputeDeviceRegistry.Hash]
//   - [MLAllComputeDeviceRegistry.Superclass]
type MLAllComputeDeviceRegistry struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAllComputeDeviceRegistryFromID constructs a [MLAllComputeDeviceRegistry] from an objc.ID.
func MLAllComputeDeviceRegistryFromID(id objc.ID) MLAllComputeDeviceRegistry {
	return MLAllComputeDeviceRegistry{objectivec.Object{ID: id}}
}

// Ensure MLAllComputeDeviceRegistry implements IMLAllComputeDeviceRegistry.
var _ IMLAllComputeDeviceRegistry = MLAllComputeDeviceRegistry{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAllComputeDeviceRegistry] class.
//
// # Methods
//
//   - [IMLAllComputeDeviceRegistry.DeviceRegistries]
//   - [IMLAllComputeDeviceRegistry.RegisteredComputeDevices]
//   - [IMLAllComputeDeviceRegistry.InitWithDeviceRegistries]
//   - [IMLAllComputeDeviceRegistry.DebugDescription]
//   - [IMLAllComputeDeviceRegistry.Description]
//   - [IMLAllComputeDeviceRegistry.Hash]
//   - [IMLAllComputeDeviceRegistry.Superclass]
type IMLAllComputeDeviceRegistry interface {
	objectivec.IObject

	// Topic: Methods

	DeviceRegistries() foundation.INSArray
	RegisteredComputeDevices() foundation.INSArray
	InitWithDeviceRegistries(registries objectivec.IObject) MLAllComputeDeviceRegistry
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAllComputeDeviceRegistry) Init() MLAllComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLAllComputeDeviceRegistry](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAllComputeDeviceRegistry) Autorelease() MLAllComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLAllComputeDeviceRegistry](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAllComputeDeviceRegistry creates a new MLAllComputeDeviceRegistry instance.
func NewMLAllComputeDeviceRegistry() MLAllComputeDeviceRegistry {
	class := getMLAllComputeDeviceRegistryClass()
	rv := objc.SendIfResponds[MLAllComputeDeviceRegistry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAllComputeDeviceRegistryWithDeviceRegistries(registries objectivec.IObject) MLAllComputeDeviceRegistry {
	instance := getMLAllComputeDeviceRegistryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDeviceRegistries:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAllComputeDeviceRegistry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeviceRegistries:"), registries)
	return MLAllComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAllComputeDeviceRegistry) InitWithDeviceRegistries(registries objectivec.IObject) MLAllComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLAllComputeDeviceRegistry](m.ID, objc.Sel("initWithDeviceRegistries:"), registries)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAllComputeDeviceRegistryClass MLAllComputeDeviceRegistryClass) RegistryWithDeviceRegistries(registries objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAllComputeDeviceRegistryClass.class), objc.Sel("registryWithDeviceRegistries:"), registries)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAllComputeDeviceRegistryClass MLAllComputeDeviceRegistryClass) SharedRegistry() MLAllComputeDeviceRegistry {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAllComputeDeviceRegistryClass.class), objc.Sel("sharedRegistry"))
	return MLAllComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAllComputeDeviceRegistry) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAllComputeDeviceRegistry) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAllComputeDeviceRegistry) DeviceRegistries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deviceRegistries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAllComputeDeviceRegistry) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAllComputeDeviceRegistry) RegisteredComputeDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("registeredComputeDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAllComputeDeviceRegistry) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

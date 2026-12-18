// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLGPUComputeDeviceRegistry] class.
var (
	_MLGPUComputeDeviceRegistryClass     MLGPUComputeDeviceRegistryClass
	_MLGPUComputeDeviceRegistryClassOnce sync.Once
)

func getMLGPUComputeDeviceRegistryClass() MLGPUComputeDeviceRegistryClass {
	_MLGPUComputeDeviceRegistryClassOnce.Do(func() {
		_MLGPUComputeDeviceRegistryClass = MLGPUComputeDeviceRegistryClass{class: objc.GetClass("MLGPUComputeDeviceRegistry")}
	})
	return _MLGPUComputeDeviceRegistryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLGPUComputeDeviceRegistryClass returns the class object for MLGPUComputeDeviceRegistry.
func GetMLGPUComputeDeviceRegistryClass() MLGPUComputeDeviceRegistryClass {
	return getMLGPUComputeDeviceRegistryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLGPUComputeDeviceRegistryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLGPUComputeDeviceRegistryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLGPUComputeDeviceRegistryClass) Alloc() MLGPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLGPUComputeDeviceRegistry](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLGPUComputeDeviceRegistry.AvailableGPUDevices]
//   - [MLGPUComputeDeviceRegistry.MetalDeviceObserver]
//   - [MLGPUComputeDeviceRegistry.ObservationToken]
//   - [MLGPUComputeDeviceRegistry.SetObservationToken]
//   - [MLGPUComputeDeviceRegistry.PendingChanges]
//   - [MLGPUComputeDeviceRegistry.RegisterGPUDevices]
//   - [MLGPUComputeDeviceRegistry.RegisteredComputeDevices]
//   - [MLGPUComputeDeviceRegistry.InitWithMetalDeviceObserver]
//   - [MLGPUComputeDeviceRegistry.DebugDescription]
//   - [MLGPUComputeDeviceRegistry.Description]
//   - [MLGPUComputeDeviceRegistry.Hash]
//   - [MLGPUComputeDeviceRegistry.Superclass]
type MLGPUComputeDeviceRegistry struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLGPUComputeDeviceRegistryFromID constructs a [MLGPUComputeDeviceRegistry] from an objc.ID.
func MLGPUComputeDeviceRegistryFromID(id objc.ID) MLGPUComputeDeviceRegistry {
	return MLGPUComputeDeviceRegistry{objectivec.Object{ID: id}}
}

// Ensure MLGPUComputeDeviceRegistry implements IMLGPUComputeDeviceRegistry.
var _ IMLGPUComputeDeviceRegistry = MLGPUComputeDeviceRegistry{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLGPUComputeDeviceRegistry] class.
//
// # Methods
//
//   - [IMLGPUComputeDeviceRegistry.AvailableGPUDevices]
//   - [IMLGPUComputeDeviceRegistry.MetalDeviceObserver]
//   - [IMLGPUComputeDeviceRegistry.ObservationToken]
//   - [IMLGPUComputeDeviceRegistry.SetObservationToken]
//   - [IMLGPUComputeDeviceRegistry.PendingChanges]
//   - [IMLGPUComputeDeviceRegistry.RegisterGPUDevices]
//   - [IMLGPUComputeDeviceRegistry.RegisteredComputeDevices]
//   - [IMLGPUComputeDeviceRegistry.InitWithMetalDeviceObserver]
//   - [IMLGPUComputeDeviceRegistry.DebugDescription]
//   - [IMLGPUComputeDeviceRegistry.Description]
//   - [IMLGPUComputeDeviceRegistry.Hash]
//   - [IMLGPUComputeDeviceRegistry.Superclass]
type IMLGPUComputeDeviceRegistry interface {
	objectivec.IObject

	// Topic: Methods

	AvailableGPUDevices() foundation.INSDictionary
	MetalDeviceObserver() IMLMetalDeviceObserver
	ObservationToken() unsafe.Pointer
	SetObservationToken(value unsafe.Pointer)
	PendingChanges() foundation.INSArray
	RegisterGPUDevices()
	RegisteredComputeDevices() foundation.INSArray
	InitWithMetalDeviceObserver(observer objectivec.IObject) MLGPUComputeDeviceRegistry
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLGPUComputeDeviceRegistry) Init() MLGPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLGPUComputeDeviceRegistry](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLGPUComputeDeviceRegistry) Autorelease() MLGPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLGPUComputeDeviceRegistry](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLGPUComputeDeviceRegistry creates a new MLGPUComputeDeviceRegistry instance.
func NewMLGPUComputeDeviceRegistry() MLGPUComputeDeviceRegistry {
	class := getMLGPUComputeDeviceRegistryClass()
	rv := objc.SendIfResponds[MLGPUComputeDeviceRegistry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLGPUComputeDeviceRegistryWithMetalDeviceObserver(observer objectivec.IObject) MLGPUComputeDeviceRegistry {
	instance := getMLGPUComputeDeviceRegistryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMetalDeviceObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLGPUComputeDeviceRegistry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMetalDeviceObserver:"), observer)
	return MLGPUComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) RegisterGPUDevices() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("registerGPUDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) InitWithMetalDeviceObserver(observer objectivec.IObject) MLGPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLGPUComputeDeviceRegistry](m.ID, objc.Sel("initWithMetalDeviceObserver:"), observer)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLGPUComputeDeviceRegistryClass MLGPUComputeDeviceRegistryClass) RegistryWithMetalDeviceObserver(observer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLGPUComputeDeviceRegistryClass.class), objc.Sel("registryWithMetalDeviceObserver:"), observer)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLGPUComputeDeviceRegistryClass MLGPUComputeDeviceRegistryClass) SharedRegistry() MLGPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLGPUComputeDeviceRegistryClass.class), objc.Sel("sharedRegistry"))
	return MLGPUComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) AvailableGPUDevices() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("availableGPUDevices"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) MetalDeviceObserver() IMLMetalDeviceObserver {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("metalDeviceObserver"))
	return MLMetalDeviceObserverFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) ObservationToken() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("observationToken"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) SetObservationToken(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObservationToken:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) PendingChanges() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pendingChanges"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) RegisteredComputeDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("registeredComputeDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDeviceRegistry) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNeuralEngineComputeDeviceRegistry] class.
var (
	_MLNeuralEngineComputeDeviceRegistryClass     MLNeuralEngineComputeDeviceRegistryClass
	_MLNeuralEngineComputeDeviceRegistryClassOnce sync.Once
)

func getMLNeuralEngineComputeDeviceRegistryClass() MLNeuralEngineComputeDeviceRegistryClass {
	_MLNeuralEngineComputeDeviceRegistryClassOnce.Do(func() {
		_MLNeuralEngineComputeDeviceRegistryClass = MLNeuralEngineComputeDeviceRegistryClass{class: objc.GetClass("MLNeuralEngineComputeDeviceRegistry")}
	})
	return _MLNeuralEngineComputeDeviceRegistryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralEngineComputeDeviceRegistryClass returns the class object for MLNeuralEngineComputeDeviceRegistry.
func GetMLNeuralEngineComputeDeviceRegistryClass() MLNeuralEngineComputeDeviceRegistryClass {
	return getMLNeuralEngineComputeDeviceRegistryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralEngineComputeDeviceRegistryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralEngineComputeDeviceRegistryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralEngineComputeDeviceRegistryClass) Alloc() MLNeuralEngineComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLNeuralEngineComputeDeviceRegistry](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNeuralEngineComputeDeviceRegistry.NeuralEngineDevice]
//   - [MLNeuralEngineComputeDeviceRegistry.RegisteredComputeDevices]
//   - [MLNeuralEngineComputeDeviceRegistry.InitWithNeuralEngineDevice]
//   - [MLNeuralEngineComputeDeviceRegistry.DebugDescription]
//   - [MLNeuralEngineComputeDeviceRegistry.Description]
//   - [MLNeuralEngineComputeDeviceRegistry.Hash]
//   - [MLNeuralEngineComputeDeviceRegistry.Superclass]
type MLNeuralEngineComputeDeviceRegistry struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralEngineComputeDeviceRegistryFromID constructs a [MLNeuralEngineComputeDeviceRegistry] from an objc.ID.
func MLNeuralEngineComputeDeviceRegistryFromID(id objc.ID) MLNeuralEngineComputeDeviceRegistry {
	return MLNeuralEngineComputeDeviceRegistry{objectivec.Object{ID: id}}
}

// Ensure MLNeuralEngineComputeDeviceRegistry implements IMLNeuralEngineComputeDeviceRegistry.
var _ IMLNeuralEngineComputeDeviceRegistry = MLNeuralEngineComputeDeviceRegistry{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralEngineComputeDeviceRegistry] class.
//
// # Methods
//
//   - [IMLNeuralEngineComputeDeviceRegistry.NeuralEngineDevice]
//   - [IMLNeuralEngineComputeDeviceRegistry.RegisteredComputeDevices]
//   - [IMLNeuralEngineComputeDeviceRegistry.InitWithNeuralEngineDevice]
//   - [IMLNeuralEngineComputeDeviceRegistry.DebugDescription]
//   - [IMLNeuralEngineComputeDeviceRegistry.Description]
//   - [IMLNeuralEngineComputeDeviceRegistry.Hash]
//   - [IMLNeuralEngineComputeDeviceRegistry.Superclass]
type IMLNeuralEngineComputeDeviceRegistry interface {
	objectivec.IObject

	// Topic: Methods

	NeuralEngineDevice() publicapi.IMLNeuralEngineComputeDevice
	RegisteredComputeDevices() foundation.INSArray
	InitWithNeuralEngineDevice(device objectivec.IObject) MLNeuralEngineComputeDeviceRegistry
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralEngineComputeDeviceRegistry) Init() MLNeuralEngineComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLNeuralEngineComputeDeviceRegistry](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralEngineComputeDeviceRegistry) Autorelease() MLNeuralEngineComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLNeuralEngineComputeDeviceRegistry](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralEngineComputeDeviceRegistry creates a new MLNeuralEngineComputeDeviceRegistry instance.
func NewMLNeuralEngineComputeDeviceRegistry() MLNeuralEngineComputeDeviceRegistry {
	class := getMLNeuralEngineComputeDeviceRegistryClass()
	rv := objc.SendIfResponds[MLNeuralEngineComputeDeviceRegistry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralEngineComputeDeviceRegistryWithNeuralEngineDevice(device objectivec.IObject) MLNeuralEngineComputeDeviceRegistry {
	instance := getMLNeuralEngineComputeDeviceRegistryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithNeuralEngineDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralEngineComputeDeviceRegistry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNeuralEngineDevice:"), device)
	return MLNeuralEngineComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDeviceRegistry) InitWithNeuralEngineDevice(device objectivec.IObject) MLNeuralEngineComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLNeuralEngineComputeDeviceRegistry](m.ID, objc.Sel("initWithNeuralEngineDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralEngineComputeDeviceRegistryClass MLNeuralEngineComputeDeviceRegistryClass) SharedRegistry() MLNeuralEngineComputeDeviceRegistry {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralEngineComputeDeviceRegistryClass.class), objc.Sel("sharedRegistry"))
	return MLNeuralEngineComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDeviceRegistry) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDeviceRegistry) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDeviceRegistry) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDeviceRegistry) NeuralEngineDevice() publicapi.IMLNeuralEngineComputeDevice {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("neuralEngineDevice"))
	return publicapi.MLNeuralEngineComputeDeviceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDeviceRegistry) RegisteredComputeDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("registeredComputeDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDeviceRegistry) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

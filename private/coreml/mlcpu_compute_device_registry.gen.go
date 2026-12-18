// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCPUComputeDeviceRegistry] class.
var (
	_MLCPUComputeDeviceRegistryClass     MLCPUComputeDeviceRegistryClass
	_MLCPUComputeDeviceRegistryClassOnce sync.Once
)

func getMLCPUComputeDeviceRegistryClass() MLCPUComputeDeviceRegistryClass {
	_MLCPUComputeDeviceRegistryClassOnce.Do(func() {
		_MLCPUComputeDeviceRegistryClass = MLCPUComputeDeviceRegistryClass{class: objc.GetClass("MLCPUComputeDeviceRegistry")}
	})
	return _MLCPUComputeDeviceRegistryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCPUComputeDeviceRegistryClass returns the class object for MLCPUComputeDeviceRegistry.
func GetMLCPUComputeDeviceRegistryClass() MLCPUComputeDeviceRegistryClass {
	return getMLCPUComputeDeviceRegistryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCPUComputeDeviceRegistryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCPUComputeDeviceRegistryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCPUComputeDeviceRegistryClass) Alloc() MLCPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLCPUComputeDeviceRegistry](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLCPUComputeDeviceRegistry.CpuDevice]
//   - [MLCPUComputeDeviceRegistry.RegisteredComputeDevices]
//   - [MLCPUComputeDeviceRegistry.InitWithCpuDevice]
//   - [MLCPUComputeDeviceRegistry.DebugDescription]
//   - [MLCPUComputeDeviceRegistry.Description]
//   - [MLCPUComputeDeviceRegistry.Hash]
//   - [MLCPUComputeDeviceRegistry.Superclass]
type MLCPUComputeDeviceRegistry struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCPUComputeDeviceRegistryFromID constructs a [MLCPUComputeDeviceRegistry] from an objc.ID.
func MLCPUComputeDeviceRegistryFromID(id objc.ID) MLCPUComputeDeviceRegistry {
	return MLCPUComputeDeviceRegistry{objectivec.Object{ID: id}}
}

// Ensure MLCPUComputeDeviceRegistry implements IMLCPUComputeDeviceRegistry.
var _ IMLCPUComputeDeviceRegistry = MLCPUComputeDeviceRegistry{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCPUComputeDeviceRegistry] class.
//
// # Methods
//
//   - [IMLCPUComputeDeviceRegistry.CpuDevice]
//   - [IMLCPUComputeDeviceRegistry.RegisteredComputeDevices]
//   - [IMLCPUComputeDeviceRegistry.InitWithCpuDevice]
//   - [IMLCPUComputeDeviceRegistry.DebugDescription]
//   - [IMLCPUComputeDeviceRegistry.Description]
//   - [IMLCPUComputeDeviceRegistry.Hash]
//   - [IMLCPUComputeDeviceRegistry.Superclass]
type IMLCPUComputeDeviceRegistry interface {
	objectivec.IObject

	// Topic: Methods

	CpuDevice() publicapi.IMLCPUComputeDevice
	RegisteredComputeDevices() foundation.INSArray
	InitWithCpuDevice(device objectivec.IObject) MLCPUComputeDeviceRegistry
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCPUComputeDeviceRegistry) Init() MLCPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLCPUComputeDeviceRegistry](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCPUComputeDeviceRegistry) Autorelease() MLCPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLCPUComputeDeviceRegistry](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCPUComputeDeviceRegistry creates a new MLCPUComputeDeviceRegistry instance.
func NewMLCPUComputeDeviceRegistry() MLCPUComputeDeviceRegistry {
	class := getMLCPUComputeDeviceRegistryClass()
	rv := objc.SendIfResponds[MLCPUComputeDeviceRegistry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCPUComputeDeviceRegistryWithCpuDevice(device objectivec.IObject) MLCPUComputeDeviceRegistry {
	instance := getMLCPUComputeDeviceRegistryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCpuDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCPUComputeDeviceRegistry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCpuDevice:"), device)
	return MLCPUComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDeviceRegistry) InitWithCpuDevice(device objectivec.IObject) MLCPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[MLCPUComputeDeviceRegistry](m.ID, objc.Sel("initWithCpuDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCPUComputeDeviceRegistryClass MLCPUComputeDeviceRegistryClass) SharedRegistry() MLCPUComputeDeviceRegistry {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCPUComputeDeviceRegistryClass.class), objc.Sel("sharedRegistry"))
	return MLCPUComputeDeviceRegistryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDeviceRegistry) CpuDevice() publicapi.IMLCPUComputeDevice {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("cpuDevice"))
	return publicapi.MLCPUComputeDeviceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDeviceRegistry) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDeviceRegistry) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDeviceRegistry) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDeviceRegistry) RegisteredComputeDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("registeredComputeDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDeviceRegistry) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

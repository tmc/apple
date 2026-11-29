// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLGPUComputeDevice] class.
var (
	_MLGPUComputeDeviceClass     MLGPUComputeDeviceClass
	_MLGPUComputeDeviceClassOnce sync.Once
)

func getMLGPUComputeDeviceClass() MLGPUComputeDeviceClass {
	_MLGPUComputeDeviceClassOnce.Do(func() {
		_MLGPUComputeDeviceClass = MLGPUComputeDeviceClass{class: objc.GetClass("MLGPUComputeDevice")}
	})
	return _MLGPUComputeDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLGPUComputeDeviceClass returns the class object for MLGPUComputeDevice.
func GetMLGPUComputeDeviceClass() MLGPUComputeDeviceClass {
	return getMLGPUComputeDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLGPUComputeDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLGPUComputeDeviceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLGPUComputeDevice extends [publicapi.MLGPUComputeDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLGPUComputeDevice{MLGPUComputeDevice: x}
//
// # Methods
//
//   - [MLGPUComputeDevice.InitWithMetalDevice]
//   - [MLGPUComputeDevice.Hash]
//   - [MLGPUComputeDevice.Superclass]
type MLGPUComputeDevice struct {
	publicapi.MLGPUComputeDevice
}

var _ publicapi.IMLGPUComputeDevice = MLGPUComputeDevice{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDevice) InitWithMetalDevice(device objectivec.IObject) publicapi.MLGPUComputeDevice {
	rv := objc.SendIfResponds[publicapi.MLGPUComputeDevice](m.ID, objc.Sel("initWithMetalDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLGPUComputeDeviceClass MLGPUComputeDeviceClass) DeviceWithMetalDevice(device objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLGPUComputeDeviceClass.class), objc.Sel("deviceWithMetalDevice:"), device)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGPUComputeDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

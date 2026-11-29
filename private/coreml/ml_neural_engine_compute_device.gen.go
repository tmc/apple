// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNeuralEngineComputeDevice] class.
var (
	_MLNeuralEngineComputeDeviceClass     MLNeuralEngineComputeDeviceClass
	_MLNeuralEngineComputeDeviceClassOnce sync.Once
)

func getMLNeuralEngineComputeDeviceClass() MLNeuralEngineComputeDeviceClass {
	_MLNeuralEngineComputeDeviceClassOnce.Do(func() {
		_MLNeuralEngineComputeDeviceClass = MLNeuralEngineComputeDeviceClass{class: objc.GetClass("MLNeuralEngineComputeDevice")}
	})
	return _MLNeuralEngineComputeDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralEngineComputeDeviceClass returns the class object for MLNeuralEngineComputeDevice.
func GetMLNeuralEngineComputeDeviceClass() MLNeuralEngineComputeDeviceClass {
	return getMLNeuralEngineComputeDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralEngineComputeDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralEngineComputeDeviceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralEngineComputeDevice extends [publicapi.MLNeuralEngineComputeDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLNeuralEngineComputeDevice{MLNeuralEngineComputeDevice: x}
//
// # Methods
//
//   - [MLNeuralEngineComputeDevice.InitWithTotalCoreCount]
//   - [MLNeuralEngineComputeDevice.Hash]
//   - [MLNeuralEngineComputeDevice.Superclass]
type MLNeuralEngineComputeDevice struct {
	publicapi.MLNeuralEngineComputeDevice
}

var _ publicapi.IMLNeuralEngineComputeDevice = MLNeuralEngineComputeDevice{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDevice) InitWithTotalCoreCount(count int64) publicapi.MLNeuralEngineComputeDevice {
	rv := objc.SendIfResponds[publicapi.MLNeuralEngineComputeDevice](m.ID, objc.Sel("initWithTotalCoreCount:"), count)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralEngineComputeDeviceClass MLNeuralEngineComputeDeviceClass) PhysicalDevice() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralEngineComputeDeviceClass.class), objc.Sel("physicalDevice"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralEngineComputeDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

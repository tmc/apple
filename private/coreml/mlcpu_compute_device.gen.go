// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCPUComputeDevice] class.
var (
	_MLCPUComputeDeviceClass     MLCPUComputeDeviceClass
	_MLCPUComputeDeviceClassOnce sync.Once
)

func getMLCPUComputeDeviceClass() MLCPUComputeDeviceClass {
	_MLCPUComputeDeviceClassOnce.Do(func() {
		_MLCPUComputeDeviceClass = MLCPUComputeDeviceClass{class: objc.GetClass("MLCPUComputeDevice")}
	})
	return _MLCPUComputeDeviceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCPUComputeDeviceClass returns the class object for MLCPUComputeDevice.
func GetMLCPUComputeDeviceClass() MLCPUComputeDeviceClass {
	return getMLCPUComputeDeviceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCPUComputeDeviceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCPUComputeDeviceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCPUComputeDevice extends [publicapi.MLCPUComputeDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLCPUComputeDevice{MLCPUComputeDevice: x}
//
// # Methods
//
//   - [MLCPUComputeDevice.Hash]
//   - [MLCPUComputeDevice.Superclass]
type MLCPUComputeDevice struct {
	publicapi.MLCPUComputeDevice
}

var _ publicapi.IMLCPUComputeDevice = MLCPUComputeDevice{}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCPUComputeDeviceClass MLCPUComputeDeviceClass) PhysicalDevice() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCPUComputeDeviceClass.class), objc.Sel("physicalDevice"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCPUComputeDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

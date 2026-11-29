// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLComputePlanDeviceUsage extends [publicapi.MLComputePlanDeviceUsage] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLComputePlanDeviceUsage{MLComputePlanDeviceUsage: x}
//
// # Methods
//
//   - [MLComputePlanDeviceUsage.SupportInfoForComputeDevice]
//   - [MLComputePlanDeviceUsage.InitWithSupportedComputeDevicesPreferredComputeDeviceDeviceSupportInfoArray]
//   - [MLComputePlanDeviceUsage.DeviceSupportInfoArray]
type MLComputePlanDeviceUsage struct {
	publicapi.MLComputePlanDeviceUsage
}

var _ publicapi.IMLComputePlanDeviceUsage = MLComputePlanDeviceUsage{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsage) SupportInfoForComputeDevice(device objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("supportInfoForComputeDevice:"), device)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsage) InitWithSupportedComputeDevicesPreferredComputeDeviceDeviceSupportInfoArray(devices objectivec.IObject, device objectivec.IObject, array objectivec.IObject) publicapi.MLComputePlanDeviceUsage {
	rv := objc.SendIfResponds[publicapi.MLComputePlanDeviceUsage](m.ID, objc.Sel("initWithSupportedComputeDevices:preferredComputeDevice:deviceSupportInfoArray:"), devices, device, array)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsage) DeviceSupportInfoArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deviceSupportInfoArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMemoryBalloonDeviceConfiguration extends [publicapi.VZMemoryBalloonDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMemoryBalloonDeviceConfiguration{VZMemoryBalloonDeviceConfiguration: x}
//
// # Methods
//
//   - [VZMemoryBalloonDeviceConfiguration._init]
//   - [VZMemoryBalloonDeviceConfiguration.MakeMemoryBalloonDeviceForVirtualMachineMemoryBalloonDeviceIndexMaxTargetMemorySize]
//   - [VZMemoryBalloonDeviceConfiguration.Hash]
//   - [VZMemoryBalloonDeviceConfiguration.Superclass]
type VZMemoryBalloonDeviceConfiguration struct {
	publicapi.VZMemoryBalloonDeviceConfiguration
}

var _ publicapi.IVZMemoryBalloonDeviceConfiguration = VZMemoryBalloonDeviceConfiguration{}

func (v VZMemoryBalloonDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMemoryBalloonDeviceConfiguration) MakeMemoryBalloonDeviceForVirtualMachineMemoryBalloonDeviceIndexMaxTargetMemorySize(machine objectivec.IObject, index uint64, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeMemoryBalloonDeviceForVirtualMachine:memoryBalloonDeviceIndex:maxTargetMemorySize:"), machine, index, size)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMemoryBalloonDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMemoryBalloonDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

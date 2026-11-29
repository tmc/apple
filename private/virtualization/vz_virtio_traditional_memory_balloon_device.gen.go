// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioTraditionalMemoryBalloonDevice extends [publicapi.VZVirtioTraditionalMemoryBalloonDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtioTraditionalMemoryBalloonDevice{VZVirtioTraditionalMemoryBalloonDevice: x}
//
// # Methods
//
//   - [VZVirtioTraditionalMemoryBalloonDevice._maxTargetVirtualMachineMemorySize]
//   - [VZVirtioTraditionalMemoryBalloonDevice.CanMaxTargetVirtualMachineMemorySize]
//   - [VZVirtioTraditionalMemoryBalloonDevice.MaxTargetVirtualMachineMemorySize]
type VZVirtioTraditionalMemoryBalloonDevice struct {
	publicapi.VZVirtioTraditionalMemoryBalloonDevice
}

var _ publicapi.IVZVirtioTraditionalMemoryBalloonDevice = VZVirtioTraditionalMemoryBalloonDevice{}

func (v VZVirtioTraditionalMemoryBalloonDevice) _maxTargetVirtualMachineMemorySize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_maxTargetVirtualMachineMemorySize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMaxTargetVirtualMachineMemorySize reports whether the receiver responds to the private selector _maxTargetVirtualMachineMemorySize.
func (v VZVirtioTraditionalMemoryBalloonDevice) CanMaxTargetVirtualMachineMemorySize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_maxTargetVirtualMachineMemorySize"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MaxTargetVirtualMachineMemorySize is an exported wrapper for the private property _maxTargetVirtualMachineMemorySize.
func (v VZVirtioTraditionalMemoryBalloonDevice) MaxTargetVirtualMachineMemorySize() (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_maxTargetVirtualMachineMemorySize")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_maxTargetVirtualMachineMemorySize"}
	}
	return v._maxTargetVirtualMachineMemorySize(), nil
}

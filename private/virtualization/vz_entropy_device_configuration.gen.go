// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZEntropyDeviceConfiguration extends [publicapi.VZEntropyDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZEntropyDeviceConfiguration{VZEntropyDeviceConfiguration: x}
//
// # Methods
//
//   - [VZEntropyDeviceConfiguration._init]
//   - [VZEntropyDeviceConfiguration._entropyDevice]
//   - [VZEntropyDeviceConfiguration.CanEntropyDevice]
//   - [VZEntropyDeviceConfiguration.EntropyDevice]
//   - [VZEntropyDeviceConfiguration.Hash]
//   - [VZEntropyDeviceConfiguration.Superclass]
type VZEntropyDeviceConfiguration struct {
	publicapi.VZEntropyDeviceConfiguration
}

var _ publicapi.IVZEntropyDeviceConfiguration = VZEntropyDeviceConfiguration{}

func (v VZEntropyDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

func (v VZEntropyDeviceConfiguration) _entropyDevice() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("_entropyDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanEntropyDevice reports whether the receiver responds to the private selector _entropyDevice.
func (v VZEntropyDeviceConfiguration) CanEntropyDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_entropyDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EntropyDevice is an exported wrapper for the private property _entropyDevice.
func (v VZEntropyDeviceConfiguration) EntropyDevice() (int32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_entropyDevice")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_entropyDevice"}
	}
	return v._entropyDevice(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZEntropyDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZEntropyDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

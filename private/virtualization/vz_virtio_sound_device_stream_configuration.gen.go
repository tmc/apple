// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioSoundDeviceStreamConfiguration extends [publicapi.VZVirtioSoundDeviceStreamConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtioSoundDeviceStreamConfiguration{VZVirtioSoundDeviceStreamConfiguration: x}
//
// # Methods
//
//   - [VZVirtioSoundDeviceStreamConfiguration._init]
//   - [VZVirtioSoundDeviceStreamConfiguration.Hash]
//   - [VZVirtioSoundDeviceStreamConfiguration.Superclass]
type VZVirtioSoundDeviceStreamConfiguration struct {
	publicapi.VZVirtioSoundDeviceStreamConfiguration
}

var _ publicapi.IVZVirtioSoundDeviceStreamConfiguration = VZVirtioSoundDeviceStreamConfiguration{}

func (v VZVirtioSoundDeviceStreamConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioSoundDeviceStreamConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioSoundDeviceStreamConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZAudioDeviceConfiguration extends [publicapi.VZAudioDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZAudioDeviceConfiguration{VZAudioDeviceConfiguration: x}
//
// # Methods
//
//   - [VZAudioDeviceConfiguration._init]
//   - [VZAudioDeviceConfiguration._makeAudioDeviceForVirtualMachineAudioDeviceIndex]
//   - [VZAudioDeviceConfiguration.MakeAudioDeviceForVirtualMachineAudioDeviceIndex]
//   - [VZAudioDeviceConfiguration.CanMakeAudioDeviceForVirtualMachineAudioDeviceIndex]
//   - [VZAudioDeviceConfiguration._setRole]
//   - [VZAudioDeviceConfiguration.SetRole]
//   - [VZAudioDeviceConfiguration.CanSetRole]
//   - [VZAudioDeviceConfiguration._role]
//   - [VZAudioDeviceConfiguration.CanRole]
//   - [VZAudioDeviceConfiguration.Role]
//   - [VZAudioDeviceConfiguration.Set_role]
//   - [VZAudioDeviceConfiguration.Hash]
//   - [VZAudioDeviceConfiguration.Superclass]
type VZAudioDeviceConfiguration struct {
	publicapi.VZAudioDeviceConfiguration
}

var _ publicapi.IVZAudioDeviceConfiguration = VZAudioDeviceConfiguration{}

func (v VZAudioDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (v VZAudioDeviceConfiguration) _makeAudioDeviceForVirtualMachineAudioDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_makeAudioDeviceForVirtualMachine:audioDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MakeAudioDeviceForVirtualMachineAudioDeviceIndex is an exported wrapper for the private method _makeAudioDeviceForVirtualMachineAudioDeviceIndex.
func (v VZAudioDeviceConfiguration) MakeAudioDeviceForVirtualMachineAudioDeviceIndex(machine objectivec.IObject, index uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_makeAudioDeviceForVirtualMachine:audioDeviceIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_makeAudioDeviceForVirtualMachine:audioDeviceIndex:"}
		return nil, err
	}
	return v._makeAudioDeviceForVirtualMachineAudioDeviceIndex(machine, index), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMakeAudioDeviceForVirtualMachineAudioDeviceIndex reports whether the receiver responds to the private selector _makeAudioDeviceForVirtualMachine:audioDeviceIndex:.
func (v VZAudioDeviceConfiguration) CanMakeAudioDeviceForVirtualMachineAudioDeviceIndex() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_makeAudioDeviceForVirtualMachine:audioDeviceIndex:"))
}
func (v VZAudioDeviceConfiguration) _setRole(role int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setRole:"), role)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetRole is an exported wrapper for the private method _setRole.
func (v VZAudioDeviceConfiguration) SetRole(role int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setRole:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setRole:"}
		return err
	}
	v._setRole(role)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetRole reports whether the receiver responds to the private selector _setRole:.
func (v VZAudioDeviceConfiguration) CanSetRole() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setRole:"))
}

func (v VZAudioDeviceConfiguration) _role() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_role"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanRole reports whether the receiver responds to the private selector _role.
func (v VZAudioDeviceConfiguration) CanRole() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_role"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Role is an exported wrapper for the private property _role.
func (v VZAudioDeviceConfiguration) Role() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_role")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_role"}
	}
	return v._role(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAudioDeviceConfiguration) Set_role(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setRole:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAudioDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZAudioDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

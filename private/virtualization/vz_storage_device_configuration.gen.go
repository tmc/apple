// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZStorageDeviceConfiguration extends [publicapi.VZStorageDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZStorageDeviceConfiguration{VZStorageDeviceConfiguration: x}
//
// # Methods
//
//   - [VZStorageDeviceConfiguration._initWithAttachment]
//   - [VZStorageDeviceConfiguration.InitWithAttachment]
//   - [VZStorageDeviceConfiguration.CanInitWithAttachment]
//   - [VZStorageDeviceConfiguration._setAttachment]
//   - [VZStorageDeviceConfiguration.SetAttachment]
//   - [VZStorageDeviceConfiguration.CanSetAttachment]
//   - [VZStorageDeviceConfiguration.MakeStorageDeviceForVirtualMachineStorageDeviceIndex]
//   - [VZStorageDeviceConfiguration.Hash]
//   - [VZStorageDeviceConfiguration.Superclass]
type VZStorageDeviceConfiguration struct {
	publicapi.VZStorageDeviceConfiguration
}

var _ publicapi.IVZStorageDeviceConfiguration = VZStorageDeviceConfiguration{}

func (v VZStorageDeviceConfiguration) _initWithAttachment(attachment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithAttachment:"), attachment)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithAttachment is an exported wrapper for the private method _initWithAttachment.
func (v VZStorageDeviceConfiguration) InitWithAttachment(attachment objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithAttachment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithAttachment:"}
		return nil, err
	}
	return v._initWithAttachment(attachment), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithAttachment reports whether the receiver responds to the private selector _initWithAttachment:.
func (v VZStorageDeviceConfiguration) CanInitWithAttachment() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithAttachment:"))
}
func (v VZStorageDeviceConfiguration) _setAttachment(attachment objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setAttachment:"), attachment)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAttachment is an exported wrapper for the private method _setAttachment.
func (v VZStorageDeviceConfiguration) SetAttachment(attachment objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setAttachment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setAttachment:"}
		return err
	}
	v._setAttachment(attachment)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetAttachment reports whether the receiver responds to the private selector _setAttachment:.
func (v VZStorageDeviceConfiguration) CanSetAttachment() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setAttachment:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZStorageDeviceConfiguration) MakeStorageDeviceForVirtualMachineStorageDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeStorageDeviceForVirtualMachine:storageDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZStorageDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZStorageDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

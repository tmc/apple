// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZStorageDeviceAttachment extends [publicapi.VZStorageDeviceAttachment] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZStorageDeviceAttachment{VZStorageDeviceAttachment: x}
//
// # Methods
//
//   - [VZStorageDeviceAttachment._init]
//   - [VZStorageDeviceAttachment.Hash]
//   - [VZStorageDeviceAttachment.Superclass]
type VZStorageDeviceAttachment struct {
	publicapi.VZStorageDeviceAttachment
}

var _ publicapi.IVZStorageDeviceAttachment = VZStorageDeviceAttachment{}

func (v VZStorageDeviceAttachment) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZStorageDeviceAttachment) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZStorageDeviceAttachment) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

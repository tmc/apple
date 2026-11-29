// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZGenericMachineIdentifier extends [publicapi.VZGenericMachineIdentifier] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZGenericMachineIdentifier{VZGenericMachineIdentifier: x}
//
// # Methods
//
//   - [VZGenericMachineIdentifier.Hash]
//   - [VZGenericMachineIdentifier.Superclass]
type VZGenericMachineIdentifier struct {
	publicapi.VZGenericMachineIdentifier
}

var _ publicapi.IVZGenericMachineIdentifier = VZGenericMachineIdentifier{}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGenericMachineIdentifier) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGenericMachineIdentifier) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

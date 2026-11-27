// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacOSConfigurationRequirements extends [publicapi.VZMacOSConfigurationRequirements] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacOSConfigurationRequirements{VZMacOSConfigurationRequirements: x}
//
// # Methods
//
//   - [VZMacOSConfigurationRequirements._variants]
//   - [VZMacOSConfigurationRequirements.Variants]
//   - [VZMacOSConfigurationRequirements.CanVariants]
type VZMacOSConfigurationRequirements struct {
	publicapi.VZMacOSConfigurationRequirements
}

var _ publicapi.IVZMacOSConfigurationRequirements = VZMacOSConfigurationRequirements{}

func (v VZMacOSConfigurationRequirements) _variants() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_variants"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Variants is an exported wrapper for the private method _variants.
func (v VZMacOSConfigurationRequirements) Variants() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_variants")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_variants"}
		return nil, err
	}
	return v._variants(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVariants reports whether the receiver responds to the private selector _variants.
func (v VZMacOSConfigurationRequirements) CanVariants() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_variants"))
}

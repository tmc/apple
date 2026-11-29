// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZNetworkDevice extends [publicapi.VZNetworkDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZNetworkDevice{VZNetworkDevice: x}
//
// # Methods
//
//   - [VZNetworkDevice._type]
//   - [VZNetworkDevice.CanType]
//   - [VZNetworkDevice.Type]
type VZNetworkDevice struct {
	publicapi.VZNetworkDevice
}

var _ publicapi.IVZNetworkDevice = VZNetworkDevice{}

func (v VZNetworkDevice) _type() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_type"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanType reports whether the receiver responds to the private selector _type.
func (v VZNetworkDevice) CanType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_type"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Type is an exported wrapper for the private property _type.
func (v VZNetworkDevice) Type() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_type")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_type"}
	}
	return v._type(), nil
}

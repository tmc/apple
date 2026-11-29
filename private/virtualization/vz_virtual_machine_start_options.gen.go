// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineStartOptions extends [publicapi.VZVirtualMachineStartOptions] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtualMachineStartOptions{VZVirtualMachineStartOptions: x}
//
// # Methods
//
//   - [VZVirtualMachineStartOptions._setDelegatedExceptionClasses]
//   - [VZVirtualMachineStartOptions.SetDelegatedExceptionClasses]
//   - [VZVirtualMachineStartOptions.CanSetDelegatedExceptionClasses]
//   - [VZVirtualMachineStartOptions._delegatedExceptionClasses]
//   - [VZVirtualMachineStartOptions.CanDelegatedExceptionClasses]
//   - [VZVirtualMachineStartOptions.DelegatedExceptionClasses]
//   - [VZVirtualMachineStartOptions.Set_delegatedExceptionClasses]
type VZVirtualMachineStartOptions struct {
	publicapi.VZVirtualMachineStartOptions
}

var _ publicapi.IVZVirtualMachineStartOptions = VZVirtualMachineStartOptions{}

func (v VZVirtualMachineStartOptions) _setDelegatedExceptionClasses(classes objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDelegatedExceptionClasses:"), classes)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDelegatedExceptionClasses is an exported wrapper for the private method _setDelegatedExceptionClasses.
func (v VZVirtualMachineStartOptions) SetDelegatedExceptionClasses(classes objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDelegatedExceptionClasses:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDelegatedExceptionClasses:"}
		return err
	}
	v._setDelegatedExceptionClasses(classes)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDelegatedExceptionClasses reports whether the receiver responds to the private selector _setDelegatedExceptionClasses:.
func (v VZVirtualMachineStartOptions) CanSetDelegatedExceptionClasses() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDelegatedExceptionClasses:"))
}

func (v VZVirtualMachineStartOptions) _delegatedExceptionClasses() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_delegatedExceptionClasses"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDelegatedExceptionClasses reports whether the receiver responds to the private selector _delegatedExceptionClasses.
func (v VZVirtualMachineStartOptions) CanDelegatedExceptionClasses() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_delegatedExceptionClasses"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DelegatedExceptionClasses is an exported wrapper for the private property _delegatedExceptionClasses.
func (v VZVirtualMachineStartOptions) DelegatedExceptionClasses() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_delegatedExceptionClasses")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_delegatedExceptionClasses"}
	}
	return v._delegatedExceptionClasses(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineStartOptions) Set_delegatedExceptionClasses(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDelegatedExceptionClasses:"), value)
}

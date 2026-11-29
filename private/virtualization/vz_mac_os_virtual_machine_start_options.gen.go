// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacOSVirtualMachineStartOptions extends [publicapi.VZMacOSVirtualMachineStartOptions] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacOSVirtualMachineStartOptions{VZMacOSVirtualMachineStartOptions: x}
//
// # Methods
//
//   - [VZMacOSVirtualMachineStartOptions._setForceDFU]
//   - [VZMacOSVirtualMachineStartOptions.SetForceDFU]
//   - [VZMacOSVirtualMachineStartOptions.CanSetForceDFU]
//   - [VZMacOSVirtualMachineStartOptions._setStopInIBootStage1]
//   - [VZMacOSVirtualMachineStartOptions.SetStopInIBootStage1]
//   - [VZMacOSVirtualMachineStartOptions.CanSetStopInIBootStage1]
//   - [VZMacOSVirtualMachineStartOptions._setStopInIBootStage2]
//   - [VZMacOSVirtualMachineStartOptions.SetStopInIBootStage2]
//   - [VZMacOSVirtualMachineStartOptions.CanSetStopInIBootStage2]
//   - [VZMacOSVirtualMachineStartOptions._forceDFU]
//   - [VZMacOSVirtualMachineStartOptions.CanForceDFU]
//   - [VZMacOSVirtualMachineStartOptions.ForceDFU]
//   - [VZMacOSVirtualMachineStartOptions.Set_forceDFU]
//   - [VZMacOSVirtualMachineStartOptions._stopInIBootStage1]
//   - [VZMacOSVirtualMachineStartOptions.CanStopInIBootStage1]
//   - [VZMacOSVirtualMachineStartOptions.StopInIBootStage1]
//   - [VZMacOSVirtualMachineStartOptions.Set_stopInIBootStage1]
//   - [VZMacOSVirtualMachineStartOptions._stopInIBootStage2]
//   - [VZMacOSVirtualMachineStartOptions.CanStopInIBootStage2]
//   - [VZMacOSVirtualMachineStartOptions.StopInIBootStage2]
//   - [VZMacOSVirtualMachineStartOptions.Set_stopInIBootStage2]
type VZMacOSVirtualMachineStartOptions struct {
	publicapi.VZMacOSVirtualMachineStartOptions
}

var _ publicapi.IVZMacOSVirtualMachineStartOptions = VZMacOSVirtualMachineStartOptions{}

func (v VZMacOSVirtualMachineStartOptions) _setForceDFU(dfu bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setForceDFU:"), dfu)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetForceDFU is an exported wrapper for the private method _setForceDFU.
func (v VZMacOSVirtualMachineStartOptions) SetForceDFU(dfu bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setForceDFU:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setForceDFU:"}
		return err
	}
	v._setForceDFU(dfu)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetForceDFU reports whether the receiver responds to the private selector _setForceDFU:.
func (v VZMacOSVirtualMachineStartOptions) CanSetForceDFU() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setForceDFU:"))
}
func (v VZMacOSVirtualMachineStartOptions) _setStopInIBootStage1(stage1 bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setStopInIBootStage1:"), stage1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetStopInIBootStage1 is an exported wrapper for the private method _setStopInIBootStage1.
func (v VZMacOSVirtualMachineStartOptions) SetStopInIBootStage1(stage1 bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setStopInIBootStage1:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setStopInIBootStage1:"}
		return err
	}
	v._setStopInIBootStage1(stage1)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetStopInIBootStage1 reports whether the receiver responds to the private selector _setStopInIBootStage1:.
func (v VZMacOSVirtualMachineStartOptions) CanSetStopInIBootStage1() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setStopInIBootStage1:"))
}
func (v VZMacOSVirtualMachineStartOptions) _setStopInIBootStage2(stage2 bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setStopInIBootStage2:"), stage2)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetStopInIBootStage2 is an exported wrapper for the private method _setStopInIBootStage2.
func (v VZMacOSVirtualMachineStartOptions) SetStopInIBootStage2(stage2 bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setStopInIBootStage2:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setStopInIBootStage2:"}
		return err
	}
	v._setStopInIBootStage2(stage2)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetStopInIBootStage2 reports whether the receiver responds to the private selector _setStopInIBootStage2:.
func (v VZMacOSVirtualMachineStartOptions) CanSetStopInIBootStage2() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setStopInIBootStage2:"))
}

func (v VZMacOSVirtualMachineStartOptions) _forceDFU() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_forceDFU"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanForceDFU reports whether the receiver responds to the private selector _forceDFU.
func (v VZMacOSVirtualMachineStartOptions) CanForceDFU() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_forceDFU"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ForceDFU is an exported wrapper for the private property _forceDFU.
func (v VZMacOSVirtualMachineStartOptions) ForceDFU() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_forceDFU")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_forceDFU"}
	}
	return v._forceDFU(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSVirtualMachineStartOptions) Set_forceDFU(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setForceDFU:"), value)
}
func (v VZMacOSVirtualMachineStartOptions) _stopInIBootStage1() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_stopInIBootStage1"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanStopInIBootStage1 reports whether the receiver responds to the private selector _stopInIBootStage1.
func (v VZMacOSVirtualMachineStartOptions) CanStopInIBootStage1() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_stopInIBootStage1"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StopInIBootStage1 is an exported wrapper for the private property _stopInIBootStage1.
func (v VZMacOSVirtualMachineStartOptions) StopInIBootStage1() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_stopInIBootStage1")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_stopInIBootStage1"}
	}
	return v._stopInIBootStage1(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSVirtualMachineStartOptions) Set_stopInIBootStage1(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setStopInIBootStage1:"), value)
}
func (v VZMacOSVirtualMachineStartOptions) _stopInIBootStage2() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_stopInIBootStage2"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanStopInIBootStage2 reports whether the receiver responds to the private selector _stopInIBootStage2.
func (v VZMacOSVirtualMachineStartOptions) CanStopInIBootStage2() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_stopInIBootStage2"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StopInIBootStage2 is an exported wrapper for the private property _stopInIBootStage2.
func (v VZMacOSVirtualMachineStartOptions) StopInIBootStage2() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_stopInIBootStage2")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_stopInIBootStage2"}
	}
	return v._stopInIBootStage2(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacOSVirtualMachineStartOptions) Set_stopInIBootStage2(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setStopInIBootStage2:"), value)
}

// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZVirtualMachineConfiguration] class.
var (
	_VZVirtualMachineConfigurationClass     VZVirtualMachineConfigurationClass
	_VZVirtualMachineConfigurationClassOnce sync.Once
)

func getVZVirtualMachineConfigurationClass() VZVirtualMachineConfigurationClass {
	_VZVirtualMachineConfigurationClassOnce.Do(func() {
		_VZVirtualMachineConfigurationClass = VZVirtualMachineConfigurationClass{class: objc.GetClass("VZVirtualMachineConfiguration")}
	})
	return _VZVirtualMachineConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtualMachineConfigurationClass returns the class object for VZVirtualMachineConfiguration.
func GetVZVirtualMachineConfigurationClass() VZVirtualMachineConfigurationClass {
	return getVZVirtualMachineConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtualMachineConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtualMachineConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineConfiguration extends [publicapi.VZVirtualMachineConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtualMachineConfiguration{VZVirtualMachineConfiguration: x}
//
// # Methods
//
//   - [VZVirtualMachineConfiguration._isDuplicateUSBDeviceConfigurationAtUsbDeviceIndex]
//   - [VZVirtualMachineConfiguration.IsDuplicateUSBDeviceConfigurationAtUsbDeviceIndex]
//   - [VZVirtualMachineConfiguration.CanIsDuplicateUSBDeviceConfigurationAtUsbDeviceIndex]
//   - [VZVirtualMachineConfiguration._setAcceleratorDevices]
//   - [VZVirtualMachineConfiguration.SetAcceleratorDevices]
//   - [VZVirtualMachineConfiguration.CanSetAcceleratorDevices]
//   - [VZVirtualMachineConfiguration._setBifrostDevices]
//   - [VZVirtualMachineConfiguration.SetBifrostDevices]
//   - [VZVirtualMachineConfiguration.CanSetBifrostDevices]
//   - [VZVirtualMachineConfiguration._setBiometricDevices]
//   - [VZVirtualMachineConfiguration.SetBiometricDevices]
//   - [VZVirtualMachineConfiguration.CanSetBiometricDevices]
//   - [VZVirtualMachineConfiguration._setCPUEmulator]
//   - [VZVirtualMachineConfiguration.SetCPUEmulator]
//   - [VZVirtualMachineConfiguration.CanSetCPUEmulator]
//   - [VZVirtualMachineConfiguration._setCoprocessors]
//   - [VZVirtualMachineConfiguration.SetCoprocessors]
//   - [VZVirtualMachineConfiguration.CanSetCoprocessors]
//   - [VZVirtualMachineConfiguration._setCustomMMIODevices]
//   - [VZVirtualMachineConfiguration.SetCustomMMIODevices]
//   - [VZVirtualMachineConfiguration.CanSetCustomMMIODevices]
//   - [VZVirtualMachineConfiguration._setCustomVirtioDevices]
//   - [VZVirtualMachineConfiguration.SetCustomVirtioDevices]
//   - [VZVirtualMachineConfiguration.CanSetCustomVirtioDevices]
//   - [VZVirtualMachineConfiguration._setDebugStub]
//   - [VZVirtualMachineConfiguration.SetDebugStub]
//   - [VZVirtualMachineConfiguration.CanSetDebugStub]
//   - [VZVirtualMachineConfiguration._setFatalErrorAction]
//   - [VZVirtualMachineConfiguration.SetFatalErrorAction]
//   - [VZVirtualMachineConfiguration.CanSetFatalErrorAction]
//   - [VZVirtualMachineConfiguration._setHIDDevices]
//   - [VZVirtualMachineConfiguration.SetHIDDevices]
//   - [VZVirtualMachineConfiguration.CanSetHIDDevices]
//   - [VZVirtualMachineConfiguration._setMailboxDevices]
//   - [VZVirtualMachineConfiguration.SetMailboxDevices]
//   - [VZVirtualMachineConfiguration.CanSetMailboxDevices]
//   - [VZVirtualMachineConfiguration._setMemoryOvercommitmentAllowed]
//   - [VZVirtualMachineConfiguration.SetMemoryOvercommitmentAllowed]
//   - [VZVirtualMachineConfiguration.CanSetMemoryOvercommitmentAllowed]
//   - [VZVirtualMachineConfiguration._setMultiTouchDevices]
//   - [VZVirtualMachineConfiguration.SetMultiTouchDevices]
//   - [VZVirtualMachineConfiguration.CanSetMultiTouchDevices]
//   - [VZVirtualMachineConfiguration._setPCIPassthroughDevices]
//   - [VZVirtualMachineConfiguration.SetPCIPassthroughDevices]
//   - [VZVirtualMachineConfiguration.CanSetPCIPassthroughDevices]
//   - [VZVirtualMachineConfiguration._setPanicAction]
//   - [VZVirtualMachineConfiguration.SetPanicAction]
//   - [VZVirtualMachineConfiguration.CanSetPanicAction]
//   - [VZVirtualMachineConfiguration._setPanicDevice]
//   - [VZVirtualMachineConfiguration.SetPanicDevice]
//   - [VZVirtualMachineConfiguration.CanSetPanicDevice]
//   - [VZVirtualMachineConfiguration._setPowerSourceDevices]
//   - [VZVirtualMachineConfiguration.SetPowerSourceDevices]
//   - [VZVirtualMachineConfiguration.CanSetPowerSourceDevices]
//   - [VZVirtualMachineConfiguration._setRestartAction]
//   - [VZVirtualMachineConfiguration.SetRestartAction]
//   - [VZVirtualMachineConfiguration.CanSetRestartAction]
//   - [VZVirtualMachineConfiguration._setTerminationUnderMemoryPressureEnabled]
//   - [VZVirtualMachineConfiguration.SetTerminationUnderMemoryPressureEnabled]
//   - [VZVirtualMachineConfiguration.CanSetTerminationUnderMemoryPressureEnabled]
//   - [VZVirtualMachineConfiguration._setTestIgnoreEntitlementChecks]
//   - [VZVirtualMachineConfiguration.SetTestIgnoreEntitlementChecks]
//   - [VZVirtualMachineConfiguration.CanSetTestIgnoreEntitlementChecks]
//   - [VZVirtualMachineConfiguration._acceleratorDevices]
//   - [VZVirtualMachineConfiguration.CanAcceleratorDevices]
//   - [VZVirtualMachineConfiguration.AcceleratorDevices]
//   - [VZVirtualMachineConfiguration.Set_acceleratorDevices]
//   - [VZVirtualMachineConfiguration._bifrostDevices]
//   - [VZVirtualMachineConfiguration.CanBifrostDevices]
//   - [VZVirtualMachineConfiguration.BifrostDevices]
//   - [VZVirtualMachineConfiguration.Set_bifrostDevices]
//   - [VZVirtualMachineConfiguration._biometricDevices]
//   - [VZVirtualMachineConfiguration.CanBiometricDevices]
//   - [VZVirtualMachineConfiguration.BiometricDevices]
//   - [VZVirtualMachineConfiguration.Set_biometricDevices]
//   - [VZVirtualMachineConfiguration._coprocessors]
//   - [VZVirtualMachineConfiguration.CanCoprocessors]
//   - [VZVirtualMachineConfiguration.Coprocessors]
//   - [VZVirtualMachineConfiguration.Set_coprocessors]
//   - [VZVirtualMachineConfiguration._cpuEmulator]
//   - [VZVirtualMachineConfiguration.CanCpuEmulator]
//   - [VZVirtualMachineConfiguration.CpuEmulator]
//   - [VZVirtualMachineConfiguration.Set_cpuEmulator]
//   - [VZVirtualMachineConfiguration.CanSetCpuEmulator]
//   - [VZVirtualMachineConfiguration.SetCpuEmulator]
//   - [VZVirtualMachineConfiguration._customMMIODevices]
//   - [VZVirtualMachineConfiguration.CanCustomMMIODevices]
//   - [VZVirtualMachineConfiguration.CustomMMIODevices]
//   - [VZVirtualMachineConfiguration.Set_customMMIODevices]
//   - [VZVirtualMachineConfiguration._customVirtioDevices]
//   - [VZVirtualMachineConfiguration.CanCustomVirtioDevices]
//   - [VZVirtualMachineConfiguration.CustomVirtioDevices]
//   - [VZVirtualMachineConfiguration.Set_customVirtioDevices]
//   - [VZVirtualMachineConfiguration._debugStub]
//   - [VZVirtualMachineConfiguration.CanDebugStub]
//   - [VZVirtualMachineConfiguration.DebugStub]
//   - [VZVirtualMachineConfiguration.Set_debugStub]
//   - [VZVirtualMachineConfiguration._fatalErrorAction]
//   - [VZVirtualMachineConfiguration.CanFatalErrorAction]
//   - [VZVirtualMachineConfiguration.FatalErrorAction]
//   - [VZVirtualMachineConfiguration.Set_fatalErrorAction]
//   - [VZVirtualMachineConfiguration._hidDevices]
//   - [VZVirtualMachineConfiguration.CanHidDevices]
//   - [VZVirtualMachineConfiguration.HidDevices]
//   - [VZVirtualMachineConfiguration.Set_hidDevices]
//   - [VZVirtualMachineConfiguration.CanSetHidDevices]
//   - [VZVirtualMachineConfiguration.SetHidDevices]
//   - [VZVirtualMachineConfiguration._mailboxDevices]
//   - [VZVirtualMachineConfiguration.CanMailboxDevices]
//   - [VZVirtualMachineConfiguration.MailboxDevices]
//   - [VZVirtualMachineConfiguration.Set_mailboxDevices]
//   - [VZVirtualMachineConfiguration._memoryOvercommitmentAllowed]
//   - [VZVirtualMachineConfiguration.CanMemoryOvercommitmentAllowed]
//   - [VZVirtualMachineConfiguration.MemoryOvercommitmentAllowed]
//   - [VZVirtualMachineConfiguration.Set_memoryOvercommitmentAllowed]
//   - [VZVirtualMachineConfiguration._multiTouchDevices]
//   - [VZVirtualMachineConfiguration.CanMultiTouchDevices]
//   - [VZVirtualMachineConfiguration.MultiTouchDevices]
//   - [VZVirtualMachineConfiguration.Set_multiTouchDevices]
//   - [VZVirtualMachineConfiguration._panicAction]
//   - [VZVirtualMachineConfiguration.CanPanicAction]
//   - [VZVirtualMachineConfiguration.PanicAction]
//   - [VZVirtualMachineConfiguration.Set_panicAction]
//   - [VZVirtualMachineConfiguration._panicDevice]
//   - [VZVirtualMachineConfiguration.CanPanicDevice]
//   - [VZVirtualMachineConfiguration.PanicDevice]
//   - [VZVirtualMachineConfiguration.Set_panicDevice]
//   - [VZVirtualMachineConfiguration._pciPassthroughDevices]
//   - [VZVirtualMachineConfiguration.CanPciPassthroughDevices]
//   - [VZVirtualMachineConfiguration.PciPassthroughDevices]
//   - [VZVirtualMachineConfiguration.Set_pciPassthroughDevices]
//   - [VZVirtualMachineConfiguration.CanSetPciPassthroughDevices]
//   - [VZVirtualMachineConfiguration.SetPciPassthroughDevices]
//   - [VZVirtualMachineConfiguration._powerSourceDevices]
//   - [VZVirtualMachineConfiguration.CanPowerSourceDevices]
//   - [VZVirtualMachineConfiguration.PowerSourceDevices]
//   - [VZVirtualMachineConfiguration.Set_powerSourceDevices]
//   - [VZVirtualMachineConfiguration._restartAction]
//   - [VZVirtualMachineConfiguration.CanRestartAction]
//   - [VZVirtualMachineConfiguration.RestartAction]
//   - [VZVirtualMachineConfiguration.Set_restartAction]
//   - [VZVirtualMachineConfiguration._terminationUnderMemoryPressureEnabled]
//   - [VZVirtualMachineConfiguration.CanTerminationUnderMemoryPressureEnabled]
//   - [VZVirtualMachineConfiguration.TerminationUnderMemoryPressureEnabled]
//   - [VZVirtualMachineConfiguration.Set_terminationUnderMemoryPressureEnabled]
//   - [VZVirtualMachineConfiguration._testIgnoreEntitlementChecks]
//   - [VZVirtualMachineConfiguration.CanTestIgnoreEntitlementChecks]
//   - [VZVirtualMachineConfiguration.TestIgnoreEntitlementChecks]
//   - [VZVirtualMachineConfiguration.Set_testIgnoreEntitlementChecks]
type VZVirtualMachineConfiguration struct {
	publicapi.VZVirtualMachineConfiguration
}

var _ publicapi.IVZVirtualMachineConfiguration = VZVirtualMachineConfiguration{}

func (v VZVirtualMachineConfiguration) _isDuplicateUSBDeviceConfigurationAtUsbDeviceIndex(at uint64, index uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isDuplicateUSBDeviceConfigurationAt:usbDeviceIndex:"), at, index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IsDuplicateUSBDeviceConfigurationAtUsbDeviceIndex is an exported wrapper for the private method _isDuplicateUSBDeviceConfigurationAtUsbDeviceIndex.
func (v VZVirtualMachineConfiguration) IsDuplicateUSBDeviceConfigurationAtUsbDeviceIndex(at uint64, index uint64) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isDuplicateUSBDeviceConfigurationAt:usbDeviceIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isDuplicateUSBDeviceConfigurationAt:usbDeviceIndex:"}
		return false, err
	}
	return v._isDuplicateUSBDeviceConfigurationAtUsbDeviceIndex(at, index), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanIsDuplicateUSBDeviceConfigurationAtUsbDeviceIndex reports whether the receiver responds to the private selector _isDuplicateUSBDeviceConfigurationAt:usbDeviceIndex:.
func (v VZVirtualMachineConfiguration) CanIsDuplicateUSBDeviceConfigurationAtUsbDeviceIndex() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isDuplicateUSBDeviceConfigurationAt:usbDeviceIndex:"))
}
func (v VZVirtualMachineConfiguration) _setAcceleratorDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setAcceleratorDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAcceleratorDevices is an exported wrapper for the private method _setAcceleratorDevices.
func (v VZVirtualMachineConfiguration) SetAcceleratorDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setAcceleratorDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setAcceleratorDevices:"}
		return err
	}
	v._setAcceleratorDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetAcceleratorDevices reports whether the receiver responds to the private selector _setAcceleratorDevices:.
func (v VZVirtualMachineConfiguration) CanSetAcceleratorDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setAcceleratorDevices:"))
}
func (v VZVirtualMachineConfiguration) _setBifrostDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setBifrostDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetBifrostDevices is an exported wrapper for the private method _setBifrostDevices.
func (v VZVirtualMachineConfiguration) SetBifrostDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setBifrostDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setBifrostDevices:"}
		return err
	}
	v._setBifrostDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetBifrostDevices reports whether the receiver responds to the private selector _setBifrostDevices:.
func (v VZVirtualMachineConfiguration) CanSetBifrostDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setBifrostDevices:"))
}
func (v VZVirtualMachineConfiguration) _setBiometricDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setBiometricDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetBiometricDevices is an exported wrapper for the private method _setBiometricDevices.
func (v VZVirtualMachineConfiguration) SetBiometricDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setBiometricDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setBiometricDevices:"}
		return err
	}
	v._setBiometricDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetBiometricDevices reports whether the receiver responds to the private selector _setBiometricDevices:.
func (v VZVirtualMachineConfiguration) CanSetBiometricDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setBiometricDevices:"))
}
func (v VZVirtualMachineConfiguration) _setCPUEmulator(cPUEmulator objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCPUEmulator:"), cPUEmulator)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetCPUEmulator is an exported wrapper for the private method _setCPUEmulator.
func (v VZVirtualMachineConfiguration) SetCPUEmulator(cPUEmulator objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setCPUEmulator:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setCPUEmulator:"}
		return err
	}
	v._setCPUEmulator(cPUEmulator)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetCPUEmulator reports whether the receiver responds to the private selector _setCPUEmulator:.
func (v VZVirtualMachineConfiguration) CanSetCPUEmulator() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setCPUEmulator:"))
}
func (v VZVirtualMachineConfiguration) _setCoprocessors(coprocessors objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCoprocessors:"), coprocessors)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetCoprocessors is an exported wrapper for the private method _setCoprocessors.
func (v VZVirtualMachineConfiguration) SetCoprocessors(coprocessors objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setCoprocessors:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setCoprocessors:"}
		return err
	}
	v._setCoprocessors(coprocessors)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetCoprocessors reports whether the receiver responds to the private selector _setCoprocessors:.
func (v VZVirtualMachineConfiguration) CanSetCoprocessors() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setCoprocessors:"))
}
func (v VZVirtualMachineConfiguration) _setCustomMMIODevices(mMIODevices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCustomMMIODevices:"), mMIODevices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetCustomMMIODevices is an exported wrapper for the private method _setCustomMMIODevices.
func (v VZVirtualMachineConfiguration) SetCustomMMIODevices(mMIODevices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setCustomMMIODevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setCustomMMIODevices:"}
		return err
	}
	v._setCustomMMIODevices(mMIODevices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetCustomMMIODevices reports whether the receiver responds to the private selector _setCustomMMIODevices:.
func (v VZVirtualMachineConfiguration) CanSetCustomMMIODevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setCustomMMIODevices:"))
}
func (v VZVirtualMachineConfiguration) _setCustomVirtioDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCustomVirtioDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetCustomVirtioDevices is an exported wrapper for the private method _setCustomVirtioDevices.
func (v VZVirtualMachineConfiguration) SetCustomVirtioDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setCustomVirtioDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setCustomVirtioDevices:"}
		return err
	}
	v._setCustomVirtioDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetCustomVirtioDevices reports whether the receiver responds to the private selector _setCustomVirtioDevices:.
func (v VZVirtualMachineConfiguration) CanSetCustomVirtioDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setCustomVirtioDevices:"))
}
func (v VZVirtualMachineConfiguration) _setDebugStub(stub objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDebugStub:"), stub)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDebugStub is an exported wrapper for the private method _setDebugStub.
func (v VZVirtualMachineConfiguration) SetDebugStub(stub objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDebugStub:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDebugStub:"}
		return err
	}
	v._setDebugStub(stub)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDebugStub reports whether the receiver responds to the private selector _setDebugStub:.
func (v VZVirtualMachineConfiguration) CanSetDebugStub() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDebugStub:"))
}
func (v VZVirtualMachineConfiguration) _setFatalErrorAction(action int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFatalErrorAction:"), action)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetFatalErrorAction is an exported wrapper for the private method _setFatalErrorAction.
func (v VZVirtualMachineConfiguration) SetFatalErrorAction(action int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setFatalErrorAction:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setFatalErrorAction:"}
		return err
	}
	v._setFatalErrorAction(action)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetFatalErrorAction reports whether the receiver responds to the private selector _setFatalErrorAction:.
func (v VZVirtualMachineConfiguration) CanSetFatalErrorAction() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setFatalErrorAction:"))
}
func (v VZVirtualMachineConfiguration) _setHIDDevices(hIDDevices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setHIDDevices:"), hIDDevices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetHIDDevices is an exported wrapper for the private method _setHIDDevices.
func (v VZVirtualMachineConfiguration) SetHIDDevices(hIDDevices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setHIDDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setHIDDevices:"}
		return err
	}
	v._setHIDDevices(hIDDevices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetHIDDevices reports whether the receiver responds to the private selector _setHIDDevices:.
func (v VZVirtualMachineConfiguration) CanSetHIDDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setHIDDevices:"))
}
func (v VZVirtualMachineConfiguration) _setMailboxDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMailboxDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetMailboxDevices is an exported wrapper for the private method _setMailboxDevices.
func (v VZVirtualMachineConfiguration) SetMailboxDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setMailboxDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setMailboxDevices:"}
		return err
	}
	v._setMailboxDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetMailboxDevices reports whether the receiver responds to the private selector _setMailboxDevices:.
func (v VZVirtualMachineConfiguration) CanSetMailboxDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setMailboxDevices:"))
}
func (v VZVirtualMachineConfiguration) _setMemoryOvercommitmentAllowed(allowed bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMemoryOvercommitmentAllowed:"), allowed)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetMemoryOvercommitmentAllowed is an exported wrapper for the private method _setMemoryOvercommitmentAllowed.
func (v VZVirtualMachineConfiguration) SetMemoryOvercommitmentAllowed(allowed bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setMemoryOvercommitmentAllowed:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setMemoryOvercommitmentAllowed:"}
		return err
	}
	v._setMemoryOvercommitmentAllowed(allowed)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetMemoryOvercommitmentAllowed reports whether the receiver responds to the private selector _setMemoryOvercommitmentAllowed:.
func (v VZVirtualMachineConfiguration) CanSetMemoryOvercommitmentAllowed() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setMemoryOvercommitmentAllowed:"))
}
func (v VZVirtualMachineConfiguration) _setMultiTouchDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMultiTouchDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetMultiTouchDevices is an exported wrapper for the private method _setMultiTouchDevices.
func (v VZVirtualMachineConfiguration) SetMultiTouchDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setMultiTouchDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setMultiTouchDevices:"}
		return err
	}
	v._setMultiTouchDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetMultiTouchDevices reports whether the receiver responds to the private selector _setMultiTouchDevices:.
func (v VZVirtualMachineConfiguration) CanSetMultiTouchDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setMultiTouchDevices:"))
}
func (v VZVirtualMachineConfiguration) _setPCIPassthroughDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPCIPassthroughDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPCIPassthroughDevices is an exported wrapper for the private method _setPCIPassthroughDevices.
func (v VZVirtualMachineConfiguration) SetPCIPassthroughDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPCIPassthroughDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPCIPassthroughDevices:"}
		return err
	}
	v._setPCIPassthroughDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPCIPassthroughDevices reports whether the receiver responds to the private selector _setPCIPassthroughDevices:.
func (v VZVirtualMachineConfiguration) CanSetPCIPassthroughDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPCIPassthroughDevices:"))
}
func (v VZVirtualMachineConfiguration) _setPanicAction(action int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPanicAction:"), action)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPanicAction is an exported wrapper for the private method _setPanicAction.
func (v VZVirtualMachineConfiguration) SetPanicAction(action int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPanicAction:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPanicAction:"}
		return err
	}
	v._setPanicAction(action)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPanicAction reports whether the receiver responds to the private selector _setPanicAction:.
func (v VZVirtualMachineConfiguration) CanSetPanicAction() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPanicAction:"))
}
func (v VZVirtualMachineConfiguration) _setPanicDevice(device objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPanicDevice:"), device)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPanicDevice is an exported wrapper for the private method _setPanicDevice.
func (v VZVirtualMachineConfiguration) SetPanicDevice(device objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPanicDevice:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPanicDevice:"}
		return err
	}
	v._setPanicDevice(device)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPanicDevice reports whether the receiver responds to the private selector _setPanicDevice:.
func (v VZVirtualMachineConfiguration) CanSetPanicDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPanicDevice:"))
}
func (v VZVirtualMachineConfiguration) _setPowerSourceDevices(devices objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPowerSourceDevices:"), devices)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPowerSourceDevices is an exported wrapper for the private method _setPowerSourceDevices.
func (v VZVirtualMachineConfiguration) SetPowerSourceDevices(devices objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPowerSourceDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setPowerSourceDevices:"}
		return err
	}
	v._setPowerSourceDevices(devices)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPowerSourceDevices reports whether the receiver responds to the private selector _setPowerSourceDevices:.
func (v VZVirtualMachineConfiguration) CanSetPowerSourceDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPowerSourceDevices:"))
}
func (v VZVirtualMachineConfiguration) _setRestartAction(action int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setRestartAction:"), action)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetRestartAction is an exported wrapper for the private method _setRestartAction.
func (v VZVirtualMachineConfiguration) SetRestartAction(action int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setRestartAction:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setRestartAction:"}
		return err
	}
	v._setRestartAction(action)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetRestartAction reports whether the receiver responds to the private selector _setRestartAction:.
func (v VZVirtualMachineConfiguration) CanSetRestartAction() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setRestartAction:"))
}
func (v VZVirtualMachineConfiguration) _setTerminationUnderMemoryPressureEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setTerminationUnderMemoryPressureEnabled:"), enabled)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetTerminationUnderMemoryPressureEnabled is an exported wrapper for the private method _setTerminationUnderMemoryPressureEnabled.
func (v VZVirtualMachineConfiguration) SetTerminationUnderMemoryPressureEnabled(enabled bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setTerminationUnderMemoryPressureEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setTerminationUnderMemoryPressureEnabled:"}
		return err
	}
	v._setTerminationUnderMemoryPressureEnabled(enabled)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetTerminationUnderMemoryPressureEnabled reports whether the receiver responds to the private selector _setTerminationUnderMemoryPressureEnabled:.
func (v VZVirtualMachineConfiguration) CanSetTerminationUnderMemoryPressureEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setTerminationUnderMemoryPressureEnabled:"))
}
func (v VZVirtualMachineConfiguration) _setTestIgnoreEntitlementChecks(checks bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setTestIgnoreEntitlementChecks:"), checks)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetTestIgnoreEntitlementChecks is an exported wrapper for the private method _setTestIgnoreEntitlementChecks.
func (v VZVirtualMachineConfiguration) SetTestIgnoreEntitlementChecks(checks bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setTestIgnoreEntitlementChecks:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setTestIgnoreEntitlementChecks:"}
		return err
	}
	v._setTestIgnoreEntitlementChecks(checks)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetTestIgnoreEntitlementChecks reports whether the receiver responds to the private selector _setTestIgnoreEntitlementChecks:.
func (v VZVirtualMachineConfiguration) CanSetTestIgnoreEntitlementChecks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setTestIgnoreEntitlementChecks:"))
}

func (_VZVirtualMachineConfigurationClass VZVirtualMachineConfigurationClass) _maximumAllowedOvercommittedMemorySize() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_VZVirtualMachineConfigurationClass.class), objc.Sel("_maximumAllowedOvercommittedMemorySize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MaximumAllowedOvercommittedMemorySize is an exported wrapper for the private method _maximumAllowedOvercommittedMemorySize.
func (_VZVirtualMachineConfigurationClass VZVirtualMachineConfigurationClass) MaximumAllowedOvercommittedMemorySize() (uint64, error) {
	if !objc.RespondsToSelector(objc.ID(_VZVirtualMachineConfigurationClass.class), objc.Sel("_maximumAllowedOvercommittedMemorySize")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_maximumAllowedOvercommittedMemorySize"}
		return 0, err
	}
	return _VZVirtualMachineConfigurationClass._maximumAllowedOvercommittedMemorySize(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMaximumAllowedOvercommittedMemorySize reports whether the receiver responds to the private selector _maximumAllowedOvercommittedMemorySize.
func (_VZVirtualMachineConfigurationClass VZVirtualMachineConfigurationClass) CanMaximumAllowedOvercommittedMemorySize() bool {
	return objc.RespondsToSelector(objc.ID(_VZVirtualMachineConfigurationClass.class), objc.Sel("_maximumAllowedOvercommittedMemorySize"))
}

func (v VZVirtualMachineConfiguration) _acceleratorDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_acceleratorDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAcceleratorDevices reports whether the receiver responds to the private selector _acceleratorDevices.
func (v VZVirtualMachineConfiguration) CanAcceleratorDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_acceleratorDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AcceleratorDevices is an exported wrapper for the private property _acceleratorDevices.
func (v VZVirtualMachineConfiguration) AcceleratorDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_acceleratorDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_acceleratorDevices"}
	}
	return v._acceleratorDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_acceleratorDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setAcceleratorDevices:"), value)
}
func (v VZVirtualMachineConfiguration) _bifrostDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_bifrostDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanBifrostDevices reports whether the receiver responds to the private selector _bifrostDevices.
func (v VZVirtualMachineConfiguration) CanBifrostDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_bifrostDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BifrostDevices is an exported wrapper for the private property _bifrostDevices.
func (v VZVirtualMachineConfiguration) BifrostDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_bifrostDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_bifrostDevices"}
	}
	return v._bifrostDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_bifrostDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setBifrostDevices:"), value)
}
func (v VZVirtualMachineConfiguration) _biometricDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_biometricDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanBiometricDevices reports whether the receiver responds to the private selector _biometricDevices.
func (v VZVirtualMachineConfiguration) CanBiometricDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_biometricDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BiometricDevices is an exported wrapper for the private property _biometricDevices.
func (v VZVirtualMachineConfiguration) BiometricDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_biometricDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_biometricDevices"}
	}
	return v._biometricDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_biometricDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setBiometricDevices:"), value)
}
func (v VZVirtualMachineConfiguration) _coprocessors() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_coprocessors"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCoprocessors reports whether the receiver responds to the private selector _coprocessors.
func (v VZVirtualMachineConfiguration) CanCoprocessors() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_coprocessors"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Coprocessors is an exported wrapper for the private property _coprocessors.
func (v VZVirtualMachineConfiguration) Coprocessors() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_coprocessors")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_coprocessors"}
	}
	return v._coprocessors(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_coprocessors(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCoprocessors:"), value)
}
func (v VZVirtualMachineConfiguration) _cpuEmulator() IVZCPUEmulatorConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_cpuEmulator"))
	return VZCPUEmulatorConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCpuEmulator reports whether the receiver responds to the private selector _cpuEmulator.
func (v VZVirtualMachineConfiguration) CanCpuEmulator() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_cpuEmulator"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CpuEmulator is an exported wrapper for the private property _cpuEmulator.
func (v VZVirtualMachineConfiguration) CpuEmulator() (IVZCPUEmulatorConfiguration, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_cpuEmulator")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_cpuEmulator"}
	}
	return v._cpuEmulator(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_cpuEmulator(value IVZCPUEmulatorConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCPUEmulator:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetCpuEmulator reports whether the receiver responds to the private selector _setCPUEmulator:.
func (v VZVirtualMachineConfiguration) CanSetCpuEmulator() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setCPUEmulator:"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetCpuEmulator is an exported wrapper for the private property setter Set_cpuEmulator.
func (v VZVirtualMachineConfiguration) SetCpuEmulator(value IVZCPUEmulatorConfiguration) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setCPUEmulator:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setCPUEmulator:"}
	}
	v.Set_cpuEmulator(value)
	return nil
}
func (v VZVirtualMachineConfiguration) _customMMIODevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_customMMIODevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCustomMMIODevices reports whether the receiver responds to the private selector _customMMIODevices.
func (v VZVirtualMachineConfiguration) CanCustomMMIODevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_customMMIODevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CustomMMIODevices is an exported wrapper for the private property _customMMIODevices.
func (v VZVirtualMachineConfiguration) CustomMMIODevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_customMMIODevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_customMMIODevices"}
	}
	return v._customMMIODevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_customMMIODevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCustomMMIODevices:"), value)
}
func (v VZVirtualMachineConfiguration) _customVirtioDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_customVirtioDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCustomVirtioDevices reports whether the receiver responds to the private selector _customVirtioDevices.
func (v VZVirtualMachineConfiguration) CanCustomVirtioDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_customVirtioDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CustomVirtioDevices is an exported wrapper for the private property _customVirtioDevices.
func (v VZVirtualMachineConfiguration) CustomVirtioDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_customVirtioDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_customVirtioDevices"}
	}
	return v._customVirtioDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_customVirtioDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCustomVirtioDevices:"), value)
}
func (v VZVirtualMachineConfiguration) _debugStub() IVZDebugStubConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_debugStub"))
	return VZDebugStubConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDebugStub reports whether the receiver responds to the private selector _debugStub.
func (v VZVirtualMachineConfiguration) CanDebugStub() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_debugStub"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DebugStub is an exported wrapper for the private property _debugStub.
func (v VZVirtualMachineConfiguration) DebugStub() (IVZDebugStubConfiguration, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_debugStub")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_debugStub"}
	}
	return v._debugStub(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_debugStub(value IVZDebugStubConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDebugStub:"), value)
}
func (v VZVirtualMachineConfiguration) _fatalErrorAction() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_fatalErrorAction"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFatalErrorAction reports whether the receiver responds to the private selector _fatalErrorAction.
func (v VZVirtualMachineConfiguration) CanFatalErrorAction() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_fatalErrorAction"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FatalErrorAction is an exported wrapper for the private property _fatalErrorAction.
func (v VZVirtualMachineConfiguration) FatalErrorAction() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_fatalErrorAction")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_fatalErrorAction"}
	}
	return v._fatalErrorAction(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_fatalErrorAction(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setFatalErrorAction:"), value)
}
func (v VZVirtualMachineConfiguration) _hidDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_hidDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHidDevices reports whether the receiver responds to the private selector _hidDevices.
func (v VZVirtualMachineConfiguration) CanHidDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_hidDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HidDevices is an exported wrapper for the private property _hidDevices.
func (v VZVirtualMachineConfiguration) HidDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_hidDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_hidDevices"}
	}
	return v._hidDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_hidDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setHIDDevices:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetHidDevices reports whether the receiver responds to the private selector _setHIDDevices:.
func (v VZVirtualMachineConfiguration) CanSetHidDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setHIDDevices:"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetHidDevices is an exported wrapper for the private property setter Set_hidDevices.
func (v VZVirtualMachineConfiguration) SetHidDevices(value foundation.INSArray) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setHIDDevices:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setHIDDevices:"}
	}
	v.Set_hidDevices(value)
	return nil
}
func (v VZVirtualMachineConfiguration) _mailboxDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_mailboxDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMailboxDevices reports whether the receiver responds to the private selector _mailboxDevices.
func (v VZVirtualMachineConfiguration) CanMailboxDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_mailboxDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MailboxDevices is an exported wrapper for the private property _mailboxDevices.
func (v VZVirtualMachineConfiguration) MailboxDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_mailboxDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mailboxDevices"}
	}
	return v._mailboxDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_mailboxDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMailboxDevices:"), value)
}
func (v VZVirtualMachineConfiguration) _memoryOvercommitmentAllowed() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_memoryOvercommitmentAllowed"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMemoryOvercommitmentAllowed reports whether the receiver responds to the private selector _memoryOvercommitmentAllowed.
func (v VZVirtualMachineConfiguration) CanMemoryOvercommitmentAllowed() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_memoryOvercommitmentAllowed"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MemoryOvercommitmentAllowed is an exported wrapper for the private property _memoryOvercommitmentAllowed.
func (v VZVirtualMachineConfiguration) MemoryOvercommitmentAllowed() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_memoryOvercommitmentAllowed")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_memoryOvercommitmentAllowed"}
	}
	return v._memoryOvercommitmentAllowed(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_memoryOvercommitmentAllowed(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMemoryOvercommitmentAllowed:"), value)
}
func (v VZVirtualMachineConfiguration) _multiTouchDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_multiTouchDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMultiTouchDevices reports whether the receiver responds to the private selector _multiTouchDevices.
func (v VZVirtualMachineConfiguration) CanMultiTouchDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_multiTouchDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MultiTouchDevices is an exported wrapper for the private property _multiTouchDevices.
func (v VZVirtualMachineConfiguration) MultiTouchDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_multiTouchDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_multiTouchDevices"}
	}
	return v._multiTouchDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_multiTouchDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setMultiTouchDevices:"), value)
}
func (v VZVirtualMachineConfiguration) _panicAction() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_panicAction"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPanicAction reports whether the receiver responds to the private selector _panicAction.
func (v VZVirtualMachineConfiguration) CanPanicAction() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_panicAction"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PanicAction is an exported wrapper for the private property _panicAction.
func (v VZVirtualMachineConfiguration) PanicAction() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_panicAction")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_panicAction"}
	}
	return v._panicAction(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_panicAction(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPanicAction:"), value)
}
func (v VZVirtualMachineConfiguration) _panicDevice() IVZPanicDeviceConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_panicDevice"))
	return VZPanicDeviceConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPanicDevice reports whether the receiver responds to the private selector _panicDevice.
func (v VZVirtualMachineConfiguration) CanPanicDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_panicDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PanicDevice is an exported wrapper for the private property _panicDevice.
func (v VZVirtualMachineConfiguration) PanicDevice() (IVZPanicDeviceConfiguration, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_panicDevice")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_panicDevice"}
	}
	return v._panicDevice(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_panicDevice(value IVZPanicDeviceConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPanicDevice:"), value)
}
func (v VZVirtualMachineConfiguration) _pciPassthroughDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_pciPassthroughDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPciPassthroughDevices reports whether the receiver responds to the private selector _pciPassthroughDevices.
func (v VZVirtualMachineConfiguration) CanPciPassthroughDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_pciPassthroughDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PciPassthroughDevices is an exported wrapper for the private property _pciPassthroughDevices.
func (v VZVirtualMachineConfiguration) PciPassthroughDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_pciPassthroughDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_pciPassthroughDevices"}
	}
	return v._pciPassthroughDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_pciPassthroughDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPCIPassthroughDevices:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetPciPassthroughDevices reports whether the receiver responds to the private selector _setPCIPassthroughDevices:.
func (v VZVirtualMachineConfiguration) CanSetPciPassthroughDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setPCIPassthroughDevices:"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetPciPassthroughDevices is an exported wrapper for the private property setter Set_pciPassthroughDevices.
func (v VZVirtualMachineConfiguration) SetPciPassthroughDevices(value foundation.INSArray) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setPCIPassthroughDevices:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setPCIPassthroughDevices:"}
	}
	v.Set_pciPassthroughDevices(value)
	return nil
}
func (v VZVirtualMachineConfiguration) _powerSourceDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_powerSourceDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPowerSourceDevices reports whether the receiver responds to the private selector _powerSourceDevices.
func (v VZVirtualMachineConfiguration) CanPowerSourceDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_powerSourceDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PowerSourceDevices is an exported wrapper for the private property _powerSourceDevices.
func (v VZVirtualMachineConfiguration) PowerSourceDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_powerSourceDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_powerSourceDevices"}
	}
	return v._powerSourceDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_powerSourceDevices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setPowerSourceDevices:"), value)
}
func (v VZVirtualMachineConfiguration) _restartAction() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_restartAction"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanRestartAction reports whether the receiver responds to the private selector _restartAction.
func (v VZVirtualMachineConfiguration) CanRestartAction() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_restartAction"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// RestartAction is an exported wrapper for the private property _restartAction.
func (v VZVirtualMachineConfiguration) RestartAction() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_restartAction")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_restartAction"}
	}
	return v._restartAction(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_restartAction(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setRestartAction:"), value)
}
func (v VZVirtualMachineConfiguration) _terminationUnderMemoryPressureEnabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_terminationUnderMemoryPressureEnabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanTerminationUnderMemoryPressureEnabled reports whether the receiver responds to the private selector _terminationUnderMemoryPressureEnabled.
func (v VZVirtualMachineConfiguration) CanTerminationUnderMemoryPressureEnabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_terminationUnderMemoryPressureEnabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// TerminationUnderMemoryPressureEnabled is an exported wrapper for the private property _terminationUnderMemoryPressureEnabled.
func (v VZVirtualMachineConfiguration) TerminationUnderMemoryPressureEnabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_terminationUnderMemoryPressureEnabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_terminationUnderMemoryPressureEnabled"}
	}
	return v._terminationUnderMemoryPressureEnabled(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_terminationUnderMemoryPressureEnabled(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setTerminationUnderMemoryPressureEnabled:"), value)
}
func (v VZVirtualMachineConfiguration) _testIgnoreEntitlementChecks() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_testIgnoreEntitlementChecks"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanTestIgnoreEntitlementChecks reports whether the receiver responds to the private selector _testIgnoreEntitlementChecks.
func (v VZVirtualMachineConfiguration) CanTestIgnoreEntitlementChecks() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_testIgnoreEntitlementChecks"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// TestIgnoreEntitlementChecks is an exported wrapper for the private property _testIgnoreEntitlementChecks.
func (v VZVirtualMachineConfiguration) TestIgnoreEntitlementChecks() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_testIgnoreEntitlementChecks")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_testIgnoreEntitlementChecks"}
	}
	return v._testIgnoreEntitlementChecks(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineConfiguration) Set_testIgnoreEntitlementChecks(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setTestIgnoreEntitlementChecks:"), value)
}

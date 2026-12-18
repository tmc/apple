// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"context"
	"errors"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachine extends [publicapi.VZVirtualMachine] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtualMachine{VZVirtualMachine: x}
//
// # Methods
//
//   - [VZVirtualMachine._createViewEndpointWithOptions]
//   - [VZVirtualMachine.CreateViewEndpointWithOptions]
//   - [VZVirtualMachine.CanCreateViewEndpointWithOptions]
//   - [VZVirtualMachine._overrideConnectionForTesting]
//   - [VZVirtualMachine.OverrideConnectionForTesting]
//   - [VZVirtualMachine.CanOverrideConnectionForTesting]
//   - [VZVirtualMachine._bootIdentifier]
//   - [VZVirtualMachine.BootIdentifier]
//   - [VZVirtualMachine.CanBootIdentifier]
//   - [VZVirtualMachine._createCoreWithCompletionHandler]
//   - [VZVirtualMachine.CreateCoreWithCompletionHandler]
//   - [VZVirtualMachine.CanCreateCoreWithCompletionHandler]
//   - [VZVirtualMachine._createCoresWithCompletionHandler]
//   - [VZVirtualMachine.CreateCoresWithCompletionHandler]
//   - [VZVirtualMachine.CanCreateCoresWithCompletionHandler]
//   - [VZVirtualMachine._createSharedMemoryCoresWithOptionsCompletionHandler]
//   - [VZVirtualMachine.CreateSharedMemoryCoresWithOptionsCompletionHandler]
//   - [VZVirtualMachine.CanCreateSharedMemoryCoresWithOptionsCompletionHandler]
//   - [VZVirtualMachine._enterRestrictedModeWithCompletionHandler]
//   - [VZVirtualMachine.EnterRestrictedModeWithCompletionHandler]
//   - [VZVirtualMachine.CanEnterRestrictedModeWithCompletionHandler]
//   - [VZVirtualMachine._getUSBControllerLocationIDWithCompletionHandler]
//   - [VZVirtualMachine.GetUSBControllerLocationIDWithCompletionHandler]
//   - [VZVirtualMachine.CanGetUSBControllerLocationIDWithCompletionHandler]
//   - [VZVirtualMachine._processHIDReportsForDeviceDeviceType]
//   - [VZVirtualMachine.ProcessHIDReportsForDeviceDeviceType]
//   - [VZVirtualMachine.CanProcessHIDReportsForDeviceDeviceType]
//   - [VZVirtualMachine._resetWithTypeCompletionHandler]
//   - [VZVirtualMachine.ResetWithTypeCompletionHandler]
//   - [VZVirtualMachine.CanResetWithTypeCompletionHandler]
//   - [VZVirtualMachine._saveMachineStateToURLOptionsCompletionHandler]
//   - [VZVirtualMachine.SaveMachineStateToURLOptionsCompletionHandler]
//   - [VZVirtualMachine.CanSaveMachineStateToURLOptionsCompletionHandler]
//   - [VZVirtualMachine._setCrashContextMessage]
//   - [VZVirtualMachine.SetCrashContextMessage]
//   - [VZVirtualMachine.CanSetCrashContextMessage]
//   - [VZVirtualMachine._setName]
//   - [VZVirtualMachine.SetName]
//   - [VZVirtualMachine.CanSetName]
//   - [VZVirtualMachine._shouldSendHIDReports]
//   - [VZVirtualMachine.ShouldSendHIDReports]
//   - [VZVirtualMachine.CanShouldSendHIDReports]
//   - [VZVirtualMachine._validateRestrictedModeSupportWithError]
//   - [VZVirtualMachine.ValidateRestrictedModeSupportWithError]
//   - [VZVirtualMachine.CanValidateRestrictedModeSupportWithError]
//   - [VZVirtualMachine.SendDigitizerEventsPointingDeviceIndex]
//   - [VZVirtualMachine.SendIOHIDEventsHidDeviceIndex]
//   - [VZVirtualMachine.SendKeyboardEventsKeyboardID]
//   - [VZVirtualMachine.SendMagnifyEventsPointingDeviceIndex]
//   - [VZVirtualMachine.SendMouseEventsPointingDeviceIndex]
//   - [VZVirtualMachine.SendMultiTouchEventsMultiTouchDeviceIndex]
//   - [VZVirtualMachine.SendPointerNSEventPointingDeviceIndex]
//   - [VZVirtualMachine.SendQuickLookEventsPointingDeviceIndex]
//   - [VZVirtualMachine.SendRotationEventsPointingDeviceIndex]
//   - [VZVirtualMachine.SendScrollWheelEventsPointingDeviceIndex]
//   - [VZVirtualMachine.SendSmartMagnifyEventsPointingDeviceIndex]
//   - [VZVirtualMachine._audioDevices]
//   - [VZVirtualMachine.CanAudioDevices]
//   - [VZVirtualMachine.AudioDevices]
//   - [VZVirtualMachine._canCreateCore]
//   - [VZVirtualMachine.CanCanCreateCore]
//   - [VZVirtualMachine.CanCreateCore]
//   - [VZVirtualMachine._coprocessors]
//   - [VZVirtualMachine.CanCoprocessors]
//   - [VZVirtualMachine.Coprocessors]
//   - [VZVirtualMachine._crashContextMessage]
//   - [VZVirtualMachine.CanCrashContextMessage]
//   - [VZVirtualMachine.CrashContextMessage]
//   - [VZVirtualMachine.Set_crashContextMessage]
//   - [VZVirtualMachine._currentConfiguration]
//   - [VZVirtualMachine.CanCurrentConfiguration]
//   - [VZVirtualMachine.CurrentConfiguration]
//   - [VZVirtualMachine._debugStub]
//   - [VZVirtualMachine.CanDebugStub]
//   - [VZVirtualMachine.DebugStub]
//   - [VZVirtualMachine._hidDevices]
//   - [VZVirtualMachine.CanHidDevices]
//   - [VZVirtualMachine.HidDevices]
//   - [VZVirtualMachine._hidEventMonitor]
//   - [VZVirtualMachine.CanHidEventMonitor]
//   - [VZVirtualMachine.HidEventMonitor]
//   - [VZVirtualMachine._keyboards]
//   - [VZVirtualMachine.CanKeyboards]
//   - [VZVirtualMachine.Keyboards]
//   - [VZVirtualMachine._multiTouchDevices]
//   - [VZVirtualMachine.CanMultiTouchDevices]
//   - [VZVirtualMachine.MultiTouchDevices]
//   - [VZVirtualMachine._name]
//   - [VZVirtualMachine.CanName]
//   - [VZVirtualMachine.Name]
//   - [VZVirtualMachine.Set_name]
//   - [VZVirtualMachine._pointingDevices]
//   - [VZVirtualMachine.CanPointingDevices]
//   - [VZVirtualMachine.PointingDevices]
//   - [VZVirtualMachine._powerSourceDevices]
//   - [VZVirtualMachine.CanPowerSourceDevices]
//   - [VZVirtualMachine.PowerSourceDevices]
//   - [VZVirtualMachine._serialPorts]
//   - [VZVirtualMachine.CanSerialPorts]
//   - [VZVirtualMachine.SerialPorts]
//   - [VZVirtualMachine._serviceProcessIdentifier]
//   - [VZVirtualMachine.CanServiceProcessIdentifier]
//   - [VZVirtualMachine.ServiceProcessIdentifier]
//   - [VZVirtualMachine._stateDescription]
//   - [VZVirtualMachine.CanStateDescription]
//   - [VZVirtualMachine.StateDescription]
//   - [VZVirtualMachine._storageDevices]
//   - [VZVirtualMachine.CanStorageDevices]
//   - [VZVirtualMachine.StorageDevices]
//   - [VZVirtualMachine.SetState]
//   - [VZVirtualMachine._createCore]
//   - [VZVirtualMachine._createCores]
//   - [VZVirtualMachine._createSharedMemoryCoresWithOptions]
//   - [VZVirtualMachine._enterRestrictedMode]
//   - [VZVirtualMachine._getUSBControllerLocationID]
//   - [VZVirtualMachine._resetWithType]
//   - [VZVirtualMachine._saveMachineStateToURLOptions]
type VZVirtualMachine struct {
	publicapi.VZVirtualMachine
}

var _ publicapi.IVZVirtualMachine = VZVirtualMachine{}

func (v VZVirtualMachine) _createViewEndpointWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_createViewEndpointWithOptions:"), options)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CreateViewEndpointWithOptions is an exported wrapper for the private method _createViewEndpointWithOptions.
func (v VZVirtualMachine) CreateViewEndpointWithOptions(options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createViewEndpointWithOptions:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createViewEndpointWithOptions:"}
		return nil, err
	}
	return v._createViewEndpointWithOptions(options), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCreateViewEndpointWithOptions reports whether the receiver responds to the private selector _createViewEndpointWithOptions:.
func (v VZVirtualMachine) CanCreateViewEndpointWithOptions() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createViewEndpointWithOptions:"))
}
func (v VZVirtualMachine) _overrideConnectionForTesting(testing objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_overrideConnectionForTesting:"), testing)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// OverrideConnectionForTesting is an exported wrapper for the private method _overrideConnectionForTesting.
func (v VZVirtualMachine) OverrideConnectionForTesting(testing objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_overrideConnectionForTesting:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_overrideConnectionForTesting:"}
		return err
	}
	v._overrideConnectionForTesting(testing)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanOverrideConnectionForTesting reports whether the receiver responds to the private selector _overrideConnectionForTesting:.
func (v VZVirtualMachine) CanOverrideConnectionForTesting() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_overrideConnectionForTesting:"))
}
func (v VZVirtualMachine) _bootIdentifier() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_bootIdentifier"))
	return foundation.NSUUIDFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BootIdentifier is an exported wrapper for the private method _bootIdentifier.
func (v VZVirtualMachine) BootIdentifier() (foundation.NSUUID, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_bootIdentifier")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bootIdentifier"}
		return foundation.NSUUID{}, err
	}
	return v._bootIdentifier(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanBootIdentifier reports whether the receiver responds to the private selector _bootIdentifier.
func (v VZVirtualMachine) CanBootIdentifier() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_bootIdentifier"))
}
func (v VZVirtualMachine) _createCoreWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_createCoreWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CreateCoreWithCompletionHandler is an exported wrapper for the private method _createCoreWithCompletionHandler.
func (v VZVirtualMachine) CreateCoreWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createCoreWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createCoreWithCompletionHandler:"}
		return err
	}
	v._createCoreWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCreateCoreWithCompletionHandler reports whether the receiver responds to the private selector _createCoreWithCompletionHandler:.
func (v VZVirtualMachine) CanCreateCoreWithCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createCoreWithCompletionHandler:"))
}
func (v VZVirtualMachine) _createCoresWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_createCoresWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CreateCoresWithCompletionHandler is an exported wrapper for the private method _createCoresWithCompletionHandler.
func (v VZVirtualMachine) CreateCoresWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createCoresWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createCoresWithCompletionHandler:"}
		return err
	}
	v._createCoresWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCreateCoresWithCompletionHandler reports whether the receiver responds to the private selector _createCoresWithCompletionHandler:.
func (v VZVirtualMachine) CanCreateCoresWithCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createCoresWithCompletionHandler:"))
}
func (v VZVirtualMachine) _createSharedMemoryCoresWithOptionsCompletionHandler(options unsafe.Pointer, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_createSharedMemoryCoresWithOptions:completionHandler:"), options, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CreateSharedMemoryCoresWithOptionsCompletionHandler is an exported wrapper for the private method _createSharedMemoryCoresWithOptionsCompletionHandler.
func (v VZVirtualMachine) CreateSharedMemoryCoresWithOptionsCompletionHandler(options unsafe.Pointer, handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_createSharedMemoryCoresWithOptions:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createSharedMemoryCoresWithOptions:completionHandler:"}
		return err
	}
	v._createSharedMemoryCoresWithOptionsCompletionHandler(options, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCreateSharedMemoryCoresWithOptionsCompletionHandler reports whether the receiver responds to the private selector _createSharedMemoryCoresWithOptions:completionHandler:.
func (v VZVirtualMachine) CanCreateSharedMemoryCoresWithOptionsCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_createSharedMemoryCoresWithOptions:completionHandler:"))
}
func (v VZVirtualMachine) _enterRestrictedModeWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_enterRestrictedModeWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnterRestrictedModeWithCompletionHandler is an exported wrapper for the private method _enterRestrictedModeWithCompletionHandler.
func (v VZVirtualMachine) EnterRestrictedModeWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_enterRestrictedModeWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enterRestrictedModeWithCompletionHandler:"}
		return err
	}
	v._enterRestrictedModeWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanEnterRestrictedModeWithCompletionHandler reports whether the receiver responds to the private selector _enterRestrictedModeWithCompletionHandler:.
func (v VZVirtualMachine) CanEnterRestrictedModeWithCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_enterRestrictedModeWithCompletionHandler:"))
}
func (v VZVirtualMachine) _getUSBControllerLocationIDWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_getUSBControllerLocationIDWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetUSBControllerLocationIDWithCompletionHandler is an exported wrapper for the private method _getUSBControllerLocationIDWithCompletionHandler.
func (v VZVirtualMachine) GetUSBControllerLocationIDWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_getUSBControllerLocationIDWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getUSBControllerLocationIDWithCompletionHandler:"}
		return err
	}
	v._getUSBControllerLocationIDWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGetUSBControllerLocationIDWithCompletionHandler reports whether the receiver responds to the private selector _getUSBControllerLocationIDWithCompletionHandler:.
func (v VZVirtualMachine) CanGetUSBControllerLocationIDWithCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_getUSBControllerLocationIDWithCompletionHandler:"))
}
func (v VZVirtualMachine) _processHIDReportsForDeviceDeviceType(hIDReports VZOpaqueHIDReports, device uint32, type_ int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_processHIDReports:forDevice:deviceType:"), hIDReports.UnsafePointer(), device, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ProcessHIDReportsForDeviceDeviceType is an exported wrapper for the private method _processHIDReportsForDeviceDeviceType.
func (v VZVirtualMachine) ProcessHIDReportsForDeviceDeviceType(hIDReports VZOpaqueHIDReports, device uint32, type_ int32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_processHIDReports:forDevice:deviceType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processHIDReports:forDevice:deviceType:"}
		return err
	}
	v._processHIDReportsForDeviceDeviceType(hIDReports, device, type_)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanProcessHIDReportsForDeviceDeviceType reports whether the receiver responds to the private selector _processHIDReports:forDevice:deviceType:.
func (v VZVirtualMachine) CanProcessHIDReportsForDeviceDeviceType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_processHIDReports:forDevice:deviceType:"))
}
func (v VZVirtualMachine) _resetWithTypeCompletionHandler(type_ int64, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_resetWithType:completionHandler:"), type_, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ResetWithTypeCompletionHandler is an exported wrapper for the private method _resetWithTypeCompletionHandler.
func (v VZVirtualMachine) ResetWithTypeCompletionHandler(type_ int64, handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_resetWithType:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_resetWithType:completionHandler:"}
		return err
	}
	v._resetWithTypeCompletionHandler(type_, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanResetWithTypeCompletionHandler reports whether the receiver responds to the private selector _resetWithType:completionHandler:.
func (v VZVirtualMachine) CanResetWithTypeCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_resetWithType:completionHandler:"))
}
func (v VZVirtualMachine) _saveMachineStateToURLOptionsCompletionHandler(url foundation.NSURL, options objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_saveMachineStateToURL:options:completionHandler:"), url, options, _block2)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SaveMachineStateToURLOptionsCompletionHandler is an exported wrapper for the private method _saveMachineStateToURLOptionsCompletionHandler.
func (v VZVirtualMachine) SaveMachineStateToURLOptionsCompletionHandler(url foundation.NSURL, options objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_saveMachineStateToURL:options:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_saveMachineStateToURL:options:completionHandler:"}
		return err
	}
	v._saveMachineStateToURLOptionsCompletionHandler(url, options, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSaveMachineStateToURLOptionsCompletionHandler reports whether the receiver responds to the private selector _saveMachineStateToURL:options:completionHandler:.
func (v VZVirtualMachine) CanSaveMachineStateToURLOptionsCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_saveMachineStateToURL:options:completionHandler:"))
}
func (v VZVirtualMachine) _setCrashContextMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCrashContextMessage:"), message)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetCrashContextMessage is an exported wrapper for the private method _setCrashContextMessage.
func (v VZVirtualMachine) SetCrashContextMessage(message objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setCrashContextMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setCrashContextMessage:"}
		return err
	}
	v._setCrashContextMessage(message)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetCrashContextMessage reports whether the receiver responds to the private selector _setCrashContextMessage:.
func (v VZVirtualMachine) CanSetCrashContextMessage() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setCrashContextMessage:"))
}
func (v VZVirtualMachine) _setName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setName:"), name)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetName is an exported wrapper for the private method _setName.
func (v VZVirtualMachine) SetName(name objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setName:"}
		return err
	}
	v._setName(name)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetName reports whether the receiver responds to the private selector _setName:.
func (v VZVirtualMachine) CanSetName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setName:"))
}
func (v VZVirtualMachine) _shouldSendHIDReports() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_shouldSendHIDReports"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ShouldSendHIDReports is an exported wrapper for the private method _shouldSendHIDReports.
func (v VZVirtualMachine) ShouldSendHIDReports() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_shouldSendHIDReports")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shouldSendHIDReports"}
		return false, err
	}
	return v._shouldSendHIDReports(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanShouldSendHIDReports reports whether the receiver responds to the private selector _shouldSendHIDReports.
func (v VZVirtualMachine) CanShouldSendHIDReports() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_shouldSendHIDReports"))
}
func (v VZVirtualMachine) _validateRestrictedModeSupportWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_validateRestrictedModeSupportWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_validateRestrictedModeSupportWithError: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// ValidateRestrictedModeSupportWithError is an exported wrapper for the private method _validateRestrictedModeSupportWithError.
func (v VZVirtualMachine) ValidateRestrictedModeSupportWithError() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_validateRestrictedModeSupportWithError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_validateRestrictedModeSupportWithError:"}
		return false, err
	}
	return v._validateRestrictedModeSupportWithError()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanValidateRestrictedModeSupportWithError reports whether the receiver responds to the private selector _validateRestrictedModeSupportWithError:.
func (v VZVirtualMachine) CanValidateRestrictedModeSupportWithError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_validateRestrictedModeSupportWithError:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendDigitizerEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendDigitizerEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendIOHIDEventsHidDeviceIndex(iOHIDEvents VZOpaqueIOHIDEvents, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendIOHIDEvents:hidDeviceIndex:"), iOHIDEvents.UnsafePointer(), index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendKeyboardEventsKeyboardID(events VZOpaqueKeyboardEvents, id uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendKeyboardEvents:keyboardID:"), events.UnsafePointer(), id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMagnifyEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendMouseEventsPointingDeviceIndex(events VZOpaqueMouseEvents, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMouseEvents:pointingDeviceIndex:"), events.UnsafePointer(), index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendMultiTouchEventsMultiTouchDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMultiTouchEvents:multiTouchDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendPointerNSEventPointingDeviceIndex(nSEvent objectivec.IObject, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendPointerNSEvent:pointingDeviceIndex:"), nSEvent, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendQuickLookEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendQuickLookEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendRotationEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendRotationEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendScrollWheelEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendScrollWheelEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SendSmartMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendSmartMagnifyEvents:pointingDeviceIndex:"), events, index)
}

func (v VZVirtualMachine) _audioDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_audioDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAudioDevices reports whether the receiver responds to the private selector _audioDevices.
func (v VZVirtualMachine) CanAudioDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_audioDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AudioDevices is an exported wrapper for the private property _audioDevices.
func (v VZVirtualMachine) AudioDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_audioDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_audioDevices"}
	}
	return v._audioDevices(), nil
}
func (v VZVirtualMachine) _canCreateCore() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_canCreateCore"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCanCreateCore reports whether the receiver responds to the private selector _canCreateCore.
func (v VZVirtualMachine) CanCanCreateCore() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_canCreateCore"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCreateCore is an exported wrapper for the private property _canCreateCore.
func (v VZVirtualMachine) CanCreateCore() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_canCreateCore")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_canCreateCore"}
	}
	return v._canCreateCore(), nil
}
func (v VZVirtualMachine) _coprocessors() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_coprocessors"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCoprocessors reports whether the receiver responds to the private selector _coprocessors.
func (v VZVirtualMachine) CanCoprocessors() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_coprocessors"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Coprocessors is an exported wrapper for the private property _coprocessors.
func (v VZVirtualMachine) Coprocessors() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_coprocessors")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_coprocessors"}
	}
	return v._coprocessors(), nil
}
func (v VZVirtualMachine) _crashContextMessage() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_crashContextMessage"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCrashContextMessage reports whether the receiver responds to the private selector _crashContextMessage.
func (v VZVirtualMachine) CanCrashContextMessage() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_crashContextMessage"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CrashContextMessage is an exported wrapper for the private property _crashContextMessage.
func (v VZVirtualMachine) CrashContextMessage() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_crashContextMessage")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_crashContextMessage"}
	}
	return v._crashContextMessage(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) Set_crashContextMessage(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setCrashContextMessage:"), objc.String(value))
}
func (v VZVirtualMachine) _currentConfiguration() publicapi.IVZVirtualMachineConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_currentConfiguration"))
	return publicapi.VZVirtualMachineConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCurrentConfiguration reports whether the receiver responds to the private selector _currentConfiguration.
func (v VZVirtualMachine) CanCurrentConfiguration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_currentConfiguration"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CurrentConfiguration is an exported wrapper for the private property _currentConfiguration.
func (v VZVirtualMachine) CurrentConfiguration() (publicapi.IVZVirtualMachineConfiguration, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_currentConfiguration")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_currentConfiguration"}
	}
	return v._currentConfiguration(), nil
}
func (v VZVirtualMachine) _debugStub() IVZDebugStub {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_debugStub"))
	return VZDebugStubFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDebugStub reports whether the receiver responds to the private selector _debugStub.
func (v VZVirtualMachine) CanDebugStub() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_debugStub"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DebugStub is an exported wrapper for the private property _debugStub.
func (v VZVirtualMachine) DebugStub() (IVZDebugStub, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_debugStub")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_debugStub"}
	}
	return v._debugStub(), nil
}
func (v VZVirtualMachine) _hidDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_hidDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHidDevices reports whether the receiver responds to the private selector _hidDevices.
func (v VZVirtualMachine) CanHidDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_hidDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HidDevices is an exported wrapper for the private property _hidDevices.
func (v VZVirtualMachine) HidDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_hidDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_hidDevices"}
	}
	return v._hidDevices(), nil
}
func (v VZVirtualMachine) _hidEventMonitor() IVZHIDEventMonitor {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_hidEventMonitor"))
	return VZHIDEventMonitorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHidEventMonitor reports whether the receiver responds to the private selector _hidEventMonitor.
func (v VZVirtualMachine) CanHidEventMonitor() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_hidEventMonitor"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HidEventMonitor is an exported wrapper for the private property _hidEventMonitor.
func (v VZVirtualMachine) HidEventMonitor() (IVZHIDEventMonitor, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_hidEventMonitor")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_hidEventMonitor"}
	}
	return v._hidEventMonitor(), nil
}
func (v VZVirtualMachine) _keyboards() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_keyboards"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanKeyboards reports whether the receiver responds to the private selector _keyboards.
func (v VZVirtualMachine) CanKeyboards() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_keyboards"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Keyboards is an exported wrapper for the private property _keyboards.
func (v VZVirtualMachine) Keyboards() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_keyboards")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_keyboards"}
	}
	return v._keyboards(), nil
}
func (v VZVirtualMachine) _multiTouchDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_multiTouchDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMultiTouchDevices reports whether the receiver responds to the private selector _multiTouchDevices.
func (v VZVirtualMachine) CanMultiTouchDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_multiTouchDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MultiTouchDevices is an exported wrapper for the private property _multiTouchDevices.
func (v VZVirtualMachine) MultiTouchDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_multiTouchDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_multiTouchDevices"}
	}
	return v._multiTouchDevices(), nil
}
func (v VZVirtualMachine) _name() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_name"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanName reports whether the receiver responds to the private selector _name.
func (v VZVirtualMachine) CanName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_name"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Name is an exported wrapper for the private property _name.
func (v VZVirtualMachine) Name() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_name")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_name"}
	}
	return v._name(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) Set_name(value string) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setName:"), objc.String(value))
}
func (v VZVirtualMachine) _pointingDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_pointingDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPointingDevices reports whether the receiver responds to the private selector _pointingDevices.
func (v VZVirtualMachine) CanPointingDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_pointingDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PointingDevices is an exported wrapper for the private property _pointingDevices.
func (v VZVirtualMachine) PointingDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_pointingDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_pointingDevices"}
	}
	return v._pointingDevices(), nil
}
func (v VZVirtualMachine) _powerSourceDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_powerSourceDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanPowerSourceDevices reports whether the receiver responds to the private selector _powerSourceDevices.
func (v VZVirtualMachine) CanPowerSourceDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_powerSourceDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PowerSourceDevices is an exported wrapper for the private property _powerSourceDevices.
func (v VZVirtualMachine) PowerSourceDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_powerSourceDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_powerSourceDevices"}
	}
	return v._powerSourceDevices(), nil
}
func (v VZVirtualMachine) _serialPorts() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_serialPorts"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSerialPorts reports whether the receiver responds to the private selector _serialPorts.
func (v VZVirtualMachine) CanSerialPorts() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_serialPorts"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SerialPorts is an exported wrapper for the private property _serialPorts.
func (v VZVirtualMachine) SerialPorts() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_serialPorts")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_serialPorts"}
	}
	return v._serialPorts(), nil
}
func (v VZVirtualMachine) _serviceProcessIdentifier() int32 {
	rv := objc.SendIfResponds[int32](v.ID, objc.Sel("_serviceProcessIdentifier"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanServiceProcessIdentifier reports whether the receiver responds to the private selector _serviceProcessIdentifier.
func (v VZVirtualMachine) CanServiceProcessIdentifier() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_serviceProcessIdentifier"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ServiceProcessIdentifier is an exported wrapper for the private property _serviceProcessIdentifier.
func (v VZVirtualMachine) ServiceProcessIdentifier() (int32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_serviceProcessIdentifier")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_serviceProcessIdentifier"}
	}
	return v._serviceProcessIdentifier(), nil
}
func (v VZVirtualMachine) _stateDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_stateDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanStateDescription reports whether the receiver responds to the private selector _stateDescription.
func (v VZVirtualMachine) CanStateDescription() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_stateDescription"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StateDescription is an exported wrapper for the private property _stateDescription.
func (v VZVirtualMachine) StateDescription() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_stateDescription")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_stateDescription"}
	}
	return v._stateDescription(), nil
}
func (v VZVirtualMachine) _storageDevices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_storageDevices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanStorageDevices reports whether the receiver responds to the private selector _storageDevices.
func (v VZVirtualMachine) CanStorageDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_storageDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StorageDevices is an exported wrapper for the private property _storageDevices.
func (v VZVirtualMachine) StorageDevices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_storageDevices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_storageDevices"}
	}
	return v._storageDevices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachine) SetState(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setState:"), value)
}

// _createCore is a synchronous wrapper around [VZVirtualMachine._createCoreWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZVirtualMachine) _createCore(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._createCoreWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _createCores is a synchronous wrapper around [VZVirtualMachine._createCoresWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZVirtualMachine) _createCores(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._createCoresWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _createSharedMemoryCoresWithOptions is a synchronous wrapper around [VZVirtualMachine._createSharedMemoryCoresWithOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZVirtualMachine) _createSharedMemoryCoresWithOptions(ctx context.Context, options unsafe.Pointer) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._createSharedMemoryCoresWithOptionsCompletionHandler(options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _enterRestrictedMode is a synchronous wrapper around [VZVirtualMachine._enterRestrictedModeWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZVirtualMachine) _enterRestrictedMode(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._enterRestrictedModeWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _getUSBControllerLocationID is a synchronous wrapper around [VZVirtualMachine._getUSBControllerLocationIDWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZVirtualMachine) _getUSBControllerLocationID(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._getUSBControllerLocationIDWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _resetWithType is a synchronous wrapper around [VZVirtualMachine._resetWithTypeCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZVirtualMachine) _resetWithType(ctx context.Context, type_ int64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._resetWithTypeCompletionHandler(type_, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _saveMachineStateToURLOptions is a synchronous wrapper around [VZVirtualMachine._saveMachineStateToURLOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZVirtualMachine) _saveMachineStateToURLOptions(ctx context.Context, url foundation.NSURL, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._saveMachineStateToURLOptionsCompletionHandler(url, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

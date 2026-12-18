// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// CLPCPolicyAccess protocol.
type CLPCPolicyAccess interface {
	objectivec.IObject

	// GetDeviceOrientationMode protocol.
	GetDeviceOrientationMode(mode *objc.ID) uint64

	// GetDeviceThermalMode protocol.
	GetDeviceThermalMode(mode *objc.ID) uint64

	// IsInAssistantMode protocol.
	IsInAssistantMode(mode *objc.ID) uint64

	// IsInCameraMode protocol.
	IsInCameraMode(mode *objc.ID) uint64

	// IsInContextualPowerMode protocol.
	IsInContextualPowerMode(mode *objc.ID) uint64

	// IsInDockMode protocol.
	IsInDockMode(mode *objc.ID) uint64

	// IsInGameMode protocol.
	IsInGameMode(mode *objc.ID) uint64

	// IsInHotInPocketMode protocol.
	IsInHotInPocketMode(mode *objc.ID) uint64

	// IsInIntelligentBatteryLifeMode protocol.
	IsInIntelligentBatteryLifeMode(mode *objc.ID) uint64

	// IsInLowPowerMode protocol.
	IsInLowPowerMode(mode *objc.ID) uint64

	// IsInSustainableMode protocol.
	IsInSustainableMode(mode *objc.ID) uint64

	// IsInTaskingMode protocol.
	IsInTaskingMode(mode *objc.ID) uint64

	// IsLowPowerModeCandidateError protocol.
	IsLowPowerModeCandidateError(candidate uint64) (bool, error)

	// SetAssistantModeOptionsError protocol.
	SetAssistantModeOptionsError(mode bool, options uint64) (bool, error)

	// SetCLPCTrialIDError protocol.
	SetCLPCTrialIDError(id uint64) (bool, error)

	// SetCameraModeOptionsError protocol.
	SetCameraModeOptionsError(mode bool, options uint64) (bool, error)

	// SetContextualPowerModeOptionsError protocol.
	SetContextualPowerModeOptionsError(mode bool, options uint64) (bool, error)

	// SetDeviceOrientationModeError protocol.
	SetDeviceOrientationModeError(mode uint64) (bool, error)

	// SetDeviceThermalModeError protocol.
	SetDeviceThermalModeError(mode uint64) (bool, error)

	// SetDockModeOptionsError protocol.
	SetDockModeOptionsError(mode bool, options uint64) (bool, error)

	// SetGameModeOptionsError protocol.
	SetGameModeOptionsError(mode bool, options uint64) (bool, error)

	// SetGameModeOnProcessTargetProcessOptionsError protocol.
	SetGameModeOnProcessTargetProcessOptionsError(process bool, process2 int32, options uint64) (bool, error)

	// SetHotInPocketModeOptionsError protocol.
	SetHotInPocketModeOptionsError(mode bool, options uint64) (bool, error)

	// SetIntelligentBatteryLifeModeOptionsError protocol.
	SetIntelligentBatteryLifeModeOptionsError(mode bool, options uint64) (bool, error)

	// SetLowPowerModeOptionsError protocol.
	SetLowPowerModeOptionsError(mode bool, options uint64) (bool, error)

	// SetPowerTargetToTargetWattsWithReasonCodeError protocol.
	SetPowerTargetToTargetWattsWithReasonCodeError(target uint64, watts float32, code int32) (bool, error)

	// SetSustainableModeOptionsError protocol.
	SetSustainableModeOptionsError(mode bool, options uint64) (bool, error)

	// SetTaskingModeOptionsError protocol.
	SetTaskingModeOptionsError(mode bool, options uint64) (bool, error)

	// SetWorkloadPowerBudgetOptionsError protocol.
	SetWorkloadPowerBudgetOptionsError(budget float32, options uint64) (bool, error)
}

// CLPCPolicyAccessObject wraps an existing Objective-C object that conforms to the CLPCPolicyAccess protocol.
type CLPCPolicyAccessObject struct {
	objectivec.Object
}

func (o CLPCPolicyAccessObject) BaseObject() objectivec.Object {
	return o.Object
}

// CLPCPolicyAccessObjectFromID constructs a [CLPCPolicyAccessObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CLPCPolicyAccessObjectFromID(id objc.ID) CLPCPolicyAccessObject {
	return CLPCPolicyAccessObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o CLPCPolicyAccessObject) GetDeviceOrientationMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getDeviceOrientationMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) GetDeviceThermalMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getDeviceThermalMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInAssistantMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInAssistantMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInCameraMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInCameraMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInContextualPowerMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInContextualPowerMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInDockMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInDockMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInGameMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInGameMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInHotInPocketMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInHotInPocketMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInIntelligentBatteryLifeMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInIntelligentBatteryLifeMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInLowPowerMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInLowPowerMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInSustainableMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInSustainableMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsInTaskingMode(mode *objc.ID) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("isInTaskingMode:"), unsafe.Pointer(mode))
	return rv
}
func (o CLPCPolicyAccessObject) IsLowPowerModeCandidateError(candidate uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("isLowPowerModeCandidate:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "isLowPowerModeCandidate:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("isLowPowerModeCandidate:error:"), candidate)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetAssistantModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setAssistantMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setAssistantMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setAssistantMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetCLPCTrialIDError(id uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setCLPCTrialID:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setCLPCTrialID:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setCLPCTrialID:error:"), id)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetCameraModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setCameraMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setCameraMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setCameraMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetContextualPowerModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setContextualPowerMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setContextualPowerMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setContextualPowerMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetDeviceOrientationModeError(mode uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setDeviceOrientationMode:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setDeviceOrientationMode:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setDeviceOrientationMode:error:"), mode)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetDeviceThermalModeError(mode uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setDeviceThermalMode:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setDeviceThermalMode:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setDeviceThermalMode:error:"), mode)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetDockModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setDockMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setDockMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setDockMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetGameModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setGameMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setGameMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setGameMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetGameModeOnProcessTargetProcessOptionsError(process bool, process2 int32, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setGameModeOnProcess:targetProcess:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setGameModeOnProcess:targetProcess:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setGameModeOnProcess:targetProcess:options:error:"), process, process2, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetHotInPocketModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setHotInPocketMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setHotInPocketMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setHotInPocketMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetIntelligentBatteryLifeModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setIntelligentBatteryLifeMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setIntelligentBatteryLifeMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setIntelligentBatteryLifeMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetLowPowerModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setLowPowerMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setLowPowerMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setLowPowerMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetPowerTargetToTargetWattsWithReasonCodeError(target uint64, watts float32, code int32) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setPowerTarget:toTargetWatts:withReasonCode:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setPowerTarget:toTargetWatts:withReasonCode:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setPowerTarget:toTargetWatts:withReasonCode:error:"), target, watts, code)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetSustainableModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setSustainableMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setSustainableMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setSustainableMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetTaskingModeOptionsError(mode bool, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setTaskingMode:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setTaskingMode:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setTaskingMode:options:error:"), mode, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o CLPCPolicyAccessObject) SetWorkloadPowerBudgetOptionsError(budget float32, options uint64) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setWorkloadPowerBudget:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setWorkloadPowerBudget:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setWorkloadPowerBudget:options:error:"), budget, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}

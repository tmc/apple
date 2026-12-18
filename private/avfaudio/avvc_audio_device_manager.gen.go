// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCAudioDeviceManager] class.
var (
	_AVVCAudioDeviceManagerClass     AVVCAudioDeviceManagerClass
	_AVVCAudioDeviceManagerClassOnce sync.Once
)

func getAVVCAudioDeviceManagerClass() AVVCAudioDeviceManagerClass {
	_AVVCAudioDeviceManagerClassOnce.Do(func() {
		_AVVCAudioDeviceManagerClass = AVVCAudioDeviceManagerClass{class: objc.GetClass("AVVCAudioDeviceManager")}
	})
	return _AVVCAudioDeviceManagerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCAudioDeviceManagerClass returns the class object for AVVCAudioDeviceManager.
func GetAVVCAudioDeviceManagerClass() AVVCAudioDeviceManagerClass {
	return getAVVCAudioDeviceManagerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCAudioDeviceManagerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCAudioDeviceManagerClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCAudioDeviceManagerClass) Alloc() AVVCAudioDeviceManager {
	rv := objc.SendIfResponds[AVVCAudioDeviceManager](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCAudioDeviceManager.InputDeviceID]
//   - [AVVCAudioDeviceManager.OutputDeviceID]
//   - [AVVCAudioDeviceManager.SelectDeviceForActivationMode]
//   - [AVVCAudioDeviceManager.InitWithActivationContextWithError]
//   - [AVVCAudioDeviceManager.InitWithError]
type AVVCAudioDeviceManager struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCAudioDeviceManagerFromID constructs a [AVVCAudioDeviceManager] from an objc.ID.
func AVVCAudioDeviceManagerFromID(id objc.ID) AVVCAudioDeviceManager {
	return AVVCAudioDeviceManager{objectivec.Object{ID: id}}
}

// Ensure AVVCAudioDeviceManager implements IAVVCAudioDeviceManager.
var _ IAVVCAudioDeviceManager = AVVCAudioDeviceManager{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCAudioDeviceManager] class.
//
// # Methods
//
//   - [IAVVCAudioDeviceManager.InputDeviceID]
//   - [IAVVCAudioDeviceManager.OutputDeviceID]
//   - [IAVVCAudioDeviceManager.SelectDeviceForActivationMode]
//   - [IAVVCAudioDeviceManager.InitWithActivationContextWithError]
//   - [IAVVCAudioDeviceManager.InitWithError]
type IAVVCAudioDeviceManager interface {
	objectivec.IObject

	// Topic: Methods

	InputDeviceID() uint32
	OutputDeviceID() uint32
	SelectDeviceForActivationMode(mode objectivec.IObject)
	InitWithActivationContextWithError(context objectivec.IObject) (AVVCAudioDeviceManager, error)
	InitWithError() (AVVCAudioDeviceManager, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCAudioDeviceManager) Init() AVVCAudioDeviceManager {
	rv := objc.SendIfResponds[AVVCAudioDeviceManager](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCAudioDeviceManager) Autorelease() AVVCAudioDeviceManager {
	rv := objc.SendIfResponds[AVVCAudioDeviceManager](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCAudioDeviceManager creates a new AVVCAudioDeviceManager instance.
func NewAVVCAudioDeviceManager() AVVCAudioDeviceManager {
	class := getAVVCAudioDeviceManagerClass()
	rv := objc.SendIfResponds[AVVCAudioDeviceManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVCAudioDeviceManagerWithActivationContextWithError(context objectivec.IObject) (AVVCAudioDeviceManager, error) {
	var errorPtr objc.ID
	instance := getAVVCAudioDeviceManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithActivationContext:withError:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVCAudioDeviceManager{}, &objc.UnrecognizedSelectorError{Selector: "initWithActivationContext:withError:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithActivationContext:withError:"), context, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVCAudioDeviceManager{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AVVCAudioDeviceManager{}, objc.ErrInitFailed
	}
	return AVVCAudioDeviceManagerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVCAudioDeviceManagerWithError() (AVVCAudioDeviceManager, error) {
	var errorPtr objc.ID
	instance := getAVVCAudioDeviceManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithError:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVCAudioDeviceManager{}, &objc.UnrecognizedSelectorError{Selector: "initWithError:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVCAudioDeviceManager{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AVVCAudioDeviceManager{}, objc.ErrInitFailed
	}
	return AVVCAudioDeviceManagerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCAudioDeviceManager) SelectDeviceForActivationMode(mode objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("selectDeviceForActivationMode:"), mode)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCAudioDeviceManager) InitWithActivationContextWithError(context objectivec.IObject) (AVVCAudioDeviceManager, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("initWithActivationContext:withError:"), context, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVCAudioDeviceManager{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVVCAudioDeviceManagerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCAudioDeviceManager) InitWithError() (AVVCAudioDeviceManager, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("initWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVCAudioDeviceManager{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVVCAudioDeviceManagerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) BuildAOPAggregateDevice() {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("BuildAOPAggregateDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) DestroyAOPAggregateDevice() {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("DestroyAOPAggregateDevice"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetAOPDeviceAggregateID() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetAOPDeviceAggregateID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetAOPDeviceAggregateUID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetAOPDeviceAggregateUID"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetAOPDeviceID() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetAOPDeviceID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetAudioDeviceBuiltInMicrophone() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetAudioDeviceBuiltInMicrophone"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetAudioDeviceWithWiredHeadset(headset bool) uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetAudioDeviceWithWiredHeadset:"), headset)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetBuiltInAudioSpeakerDevice() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetBuiltInAudioSpeakerDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetDefaultAudioDevice(device bool) uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetDefaultAudioDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetDevicesForActivationModeOutRecordDeviceOutPlaybackDevice(mode int64, device *uint32, device2 *uint32) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetDevicesForActivationMode:outRecordDevice:outPlaybackDevice:"), mode, unsafe.Pointer(device), unsafe.Pointer(device2))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetHALDeviceForBuiltInDeviceOutHALDeviceIDOutHALDeviceUID(device objectivec.IObject, id *uint32, uid *objc.ID) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetHALDeviceForBuiltInDevice:outHALDeviceID:outHALDeviceUID:"), device, unsafe.Pointer(id), unsafe.Pointer(uid))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetHALDeviceIdentifiersForDeviceUIDOutHALDeviceUIDOutPluginDeviceUUID(uid objectivec.IObject, uid2 *objc.ID, uuid *objc.ID) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetHALDeviceIdentifiersForDeviceUID:outHALDeviceUID:outPluginDeviceUUID:"), uid, unsafe.Pointer(uid2), unsafe.Pointer(uuid))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetNonAppleBluetoothSpeakerDevice() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetNonAppleBluetoothSpeakerDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetNumberOfInputChannels() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetNumberOfInputChannels"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetSiriSupportedExternalDevice() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("GetSiriSupportedExternalDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsAOPDevicePresent() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsAOPDevicePresent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsAppleDisplayDevice(device objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsAppleDisplayDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsDeviceBuiltIn(in objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsDeviceBuiltIn:"), in)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsDeviceRunningSomewhere(somewhere objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsDeviceRunningSomewhere:"), somewhere)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsDeviceRunningSomewhereElse(else_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsDeviceRunningSomewhereElse:"), else_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsDoAPSupportedDevice(device objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsDoAPSupportedDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsHALDevice(hALDevice objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsHALDevice:"), hALDevice)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsSiriSupportedAppleDisplay(display objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsSiriSupportedAppleDisplay:"), display)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsSiriSupportedExternalDevice(device objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("IsSiriSupportedExternalDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) UpdateAOPDeviceID() {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("UpdateAOPDeviceID"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) AddReporterIDToDevice(id int64, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("addReporterID:toDevice:"), id, device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) FindHALDeviceUIDFromUUID(uuid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("findHALDeviceUIDFromUUID:"), uuid)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GainOnDevice(device uint32) float32 {
	rv := objc.SendIfResponds[float32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("gainOnDevice:"), device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetAuditTokenFromProcessObjectID(id uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getAuditTokenFromProcessObjectID:"), id)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetBundleIDFromProcessObjectID(id uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getBundleIDFromProcessObjectID:"), id)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetDeviceName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getDeviceName:"), name)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetPIDFromProcessObjectID(id uint32) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getPIDFromProcessObjectID:"), id)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetRecordingAuditTokenList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getRecordingAuditTokenList"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetRecordingBundleIDList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getRecordingBundleIDList"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetRecordingPIDList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getRecordingPIDList"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) GetUUIDFromBTHALDevice(bTHALDevice objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("getUUIDFromBTHALDevice:"), bTHALDevice)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsDeviceAlive(alive uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("isDeviceAlive:"), alive)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsDeviceMutedIsInputDevice(muted uint32, device bool) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("isDeviceMuted:isInputDevice:"), muted, device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IsProcessDeviceInputRunning(running uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("isProcessDeviceInputRunning:"), running)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) IterateOverProcessObjectList(list VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(list)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("iterateOverProcessObjectList:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) RemoveReporterIDFromDevice(id int64, device objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("removeReporterID:fromDevice:"), id, device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) SetBufferSizeOnDevice(size int32, device objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("setBufferSize:onDevice:"), size, device)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) SetClientDescriptionKindOnDevice(kind uint32, device uint32) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("setClientDescriptionKind:onDevice:"), kind, device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) SetGainOnDevice(gain float32, device uint32) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("setGain:onDevice:"), gain, device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) SetMuteOnDeviceIsInputDevice(mute bool, device uint32, device2 bool) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("setMute:onDevice:isInputDevice:"), mute, device, device2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCAudioDeviceManagerClass AVVCAudioDeviceManagerClass) SuppressRecordingIndicator(indicator uint32) {
	objc.SendIfResponds[struct{}](objc.ID(_AVVCAudioDeviceManagerClass.class), objc.Sel("suppressRecordingIndicator:"), indicator)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCAudioDeviceManager) InputDeviceID() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("inputDeviceID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCAudioDeviceManager) OutputDeviceID() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("outputDeviceID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IterateOverProcessObjectListSync is a synchronous wrapper around [AVVCAudioDeviceManager.IterateOverProcessObjectList].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVVCAudioDeviceManagerClass) IterateOverProcessObjectListSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	ac.IterateOverProcessObjectList(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVoiceController] class.
var (
	_AVVoiceControllerClass     AVVoiceControllerClass
	_AVVoiceControllerClassOnce sync.Once
)

func getAVVoiceControllerClass() AVVoiceControllerClass {
	_AVVoiceControllerClassOnce.Do(func() {
		_AVVoiceControllerClass = AVVoiceControllerClass{class: objc.GetClass("AVVoiceController")}
	})
	return _AVVoiceControllerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVoiceControllerClass returns the class object for AVVoiceController.
func GetAVVoiceControllerClass() AVVoiceControllerClass {
	return getAVVoiceControllerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVoiceControllerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVoiceControllerClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVoiceControllerClass) Alloc() AVVoiceController {
	rv := objc.SendIfResponds[AVVoiceController](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVoiceController.IsDeviceAvailableInLocalRouteError]
//   - [AVVoiceController._bringUpWithError]
//   - [AVVoiceController._teardownWithError]
//   - [AVVoiceController.ActivateAudioSessionForStreamIsPrewarmError]
//   - [AVVoiceController.ActivateAudioSessionForStreamIsPrewarmRecordModeError]
//   - [AVVoiceController.AlertPlaybackFinishedWithSettings]
//   - [AVVoiceController.AlertVolume]
//   - [AVVoiceController.SetAlertVolume]
//   - [AVVoiceController.BeganRecordingStatus]
//   - [AVVoiceController.CleanSlateWithError]
//   - [AVVoiceController.ConfigureAlertBehaviorForStreamCompletion]
//   - [AVVoiceController.ConfigureAlertBehaviorForStreamError]
//   - [AVVoiceController.ConfigureVoiceTriggerClientCompletionBlocks]
//   - [AVVoiceController.DeactivateAudioSessionForStreamWithOptionsCompletion]
//   - [AVVoiceController.DeactivateAudioSessionForStreamWithOptionsError]
//   - [AVVoiceController.DeactivateAudioSessionWithOptions]
//   - [AVVoiceController.EnableSmartRoutingConsiderationForStreamEnableError]
//   - [AVVoiceController.EnableTriangleModeForStreamEnableWithCompletion]
//   - [AVVoiceController.EncodeError]
//   - [AVVoiceController.EndpointDetectedAtTime]
//   - [AVVoiceController.EndpointerDelegate]
//   - [AVVoiceController.SetEndpointerDelegate]
//   - [AVVoiceController.FinishedRecordingStatus]
//   - [AVVoiceController.GetAveragePowerForStreamForChannel]
//   - [AVVoiceController.GetCurrentSessionState]
//   - [AVVoiceController.GetCurrentSessionStateForStream]
//   - [AVVoiceController.GetCurrentStreamState]
//   - [AVVoiceController.GetDeviceLatenciesForStreamWithCompletion]
//   - [AVVoiceController.GetInputChannelInfoForStreamCompletion]
//   - [AVVoiceController.GetPeakPowerForStreamForChannel]
//   - [AVVoiceController.GetPlaybackRouteForStreamWithCompletion]
//   - [AVVoiceController.GetPlaybackRouteForStreamWithError]
//   - [AVVoiceController.GetRecordBufferDurationForStream]
//   - [AVVoiceController.GetRecordDeviceInfoForStream]
//   - [AVVoiceController.GetRecordModeForStream]
//   - [AVVoiceController.GetRecordSettingsForStream]
//   - [AVVoiceController.HandleAudioHALDeviceWentAway]
//   - [AVVoiceController.HandlePluginDidPublishDeviceWithDevice]
//   - [AVVoiceController.HandlePluginDidUnpublishDeviceWithDevice]
//   - [AVVoiceController.InterspeechPointDetectedAtTime]
//   - [AVVoiceController.IsDuckingSupportedOnPickedRouteForStreamError]
//   - [AVVoiceController.IsMeteringEnabledForStream]
//   - [AVVoiceController.Metrics]
//   - [AVVoiceController.MockPluginEndpoint]
//   - [AVVoiceController.NotifyEventOccuredError]
//   - [AVVoiceController.NotifyStreamInvalidated]
//   - [AVVoiceController.PlayAlertWithOverrideCompletion]
//   - [AVVoiceController.PlayAlertSoundForTypeOverrideMode]
//   - [AVVoiceController.PrepareRecordForStreamCompletion]
//   - [AVVoiceController.PrepareRecordForStreamError]
//   - [AVVoiceController.RecordDelegate]
//   - [AVVoiceController.SetRecordDelegate]
//   - [AVVoiceController.RecordEndWaitTime]
//   - [AVVoiceController.SetRecordEndWaitTime]
//   - [AVVoiceController.RecordEndpointMode]
//   - [AVVoiceController.SetRecordEndpointMode]
//   - [AVVoiceController.RecordInterspeechWaitTime]
//   - [AVVoiceController.SetRecordInterspeechWaitTime]
//   - [AVVoiceController.RecordStartWaitTime]
//   - [AVVoiceController.SetRecordStartWaitTime]
//   - [AVVoiceController.RemoveStreamCompletion]
//   - [AVVoiceController.SetAlertSoundFromURLForType]
//   - [AVVoiceController.SetAnnounceCallsEnabledForStreamEnable]
//   - [AVVoiceController.SetContextCompletion]
//   - [AVVoiceController.SetContextError]
//   - [AVVoiceController.SetContextStreamTypeError]
//   - [AVVoiceController.SetContextForStreamForStreamError]
//   - [AVVoiceController.SetDuckOthersForStreamWithSettingsError]
//   - [AVVoiceController.SetEnableInterruptionByRecordingClientsForStreamEnableError]
//   - [AVVoiceController.SetRecordModeForStreamRecordModeError]
//   - [AVVoiceController.SetRecordStatusChangeBlock]
//   - [AVVoiceController.StartKeepAliveQueueForStreamCompletion]
//   - [AVVoiceController.StartRecordForStreamCompletion]
//   - [AVVoiceController.StartRecordForStreamError]
//   - [AVVoiceController.StartRecordWithSettingsCompletionAlertCompletionAudioCallback]
//   - [AVVoiceController.StartpointDetected]
//   - [AVVoiceController.StopKeepAliveQueueForStreamCompletion]
//   - [AVVoiceController.StopRecordForStreamCompletion]
//   - [AVVoiceController.StopRecordForStreamError]
//   - [AVVoiceController.TeardownWithError]
//   - [AVVoiceController.UpdateMeterForStream]
//   - [AVVoiceController.InitVoiceControllerForClientWithError]
//   - [AVVoiceController.InitWithError]
//   - [AVVoiceController.DebugDescription]
//   - [AVVoiceController.Description]
//   - [AVVoiceController.Hash]
//   - [AVVoiceController.Superclass]
type AVVoiceController struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVoiceControllerFromID constructs a [AVVoiceController] from an objc.ID.
func AVVoiceControllerFromID(id objc.ID) AVVoiceController {
	return AVVoiceController{objectivec.Object{ID: id}}
}

// Ensure AVVoiceController implements IAVVoiceController.
var _ IAVVoiceController = AVVoiceController{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVoiceController] class.
//
// # Methods
//
//   - [IAVVoiceController.IsDeviceAvailableInLocalRouteError]
//   - [IAVVoiceController._bringUpWithError]
//   - [IAVVoiceController._teardownWithError]
//   - [IAVVoiceController.ActivateAudioSessionForStreamIsPrewarmError]
//   - [IAVVoiceController.ActivateAudioSessionForStreamIsPrewarmRecordModeError]
//   - [IAVVoiceController.AlertPlaybackFinishedWithSettings]
//   - [IAVVoiceController.AlertVolume]
//   - [IAVVoiceController.SetAlertVolume]
//   - [IAVVoiceController.BeganRecordingStatus]
//   - [IAVVoiceController.CleanSlateWithError]
//   - [IAVVoiceController.ConfigureAlertBehaviorForStreamCompletion]
//   - [IAVVoiceController.ConfigureAlertBehaviorForStreamError]
//   - [IAVVoiceController.ConfigureVoiceTriggerClientCompletionBlocks]
//   - [IAVVoiceController.DeactivateAudioSessionForStreamWithOptionsCompletion]
//   - [IAVVoiceController.DeactivateAudioSessionForStreamWithOptionsError]
//   - [IAVVoiceController.DeactivateAudioSessionWithOptions]
//   - [IAVVoiceController.EnableSmartRoutingConsiderationForStreamEnableError]
//   - [IAVVoiceController.EnableTriangleModeForStreamEnableWithCompletion]
//   - [IAVVoiceController.EncodeError]
//   - [IAVVoiceController.EndpointDetectedAtTime]
//   - [IAVVoiceController.EndpointerDelegate]
//   - [IAVVoiceController.SetEndpointerDelegate]
//   - [IAVVoiceController.FinishedRecordingStatus]
//   - [IAVVoiceController.GetAveragePowerForStreamForChannel]
//   - [IAVVoiceController.GetCurrentSessionState]
//   - [IAVVoiceController.GetCurrentSessionStateForStream]
//   - [IAVVoiceController.GetCurrentStreamState]
//   - [IAVVoiceController.GetDeviceLatenciesForStreamWithCompletion]
//   - [IAVVoiceController.GetInputChannelInfoForStreamCompletion]
//   - [IAVVoiceController.GetPeakPowerForStreamForChannel]
//   - [IAVVoiceController.GetPlaybackRouteForStreamWithCompletion]
//   - [IAVVoiceController.GetPlaybackRouteForStreamWithError]
//   - [IAVVoiceController.GetRecordBufferDurationForStream]
//   - [IAVVoiceController.GetRecordDeviceInfoForStream]
//   - [IAVVoiceController.GetRecordModeForStream]
//   - [IAVVoiceController.GetRecordSettingsForStream]
//   - [IAVVoiceController.HandleAudioHALDeviceWentAway]
//   - [IAVVoiceController.HandlePluginDidPublishDeviceWithDevice]
//   - [IAVVoiceController.HandlePluginDidUnpublishDeviceWithDevice]
//   - [IAVVoiceController.InterspeechPointDetectedAtTime]
//   - [IAVVoiceController.IsDuckingSupportedOnPickedRouteForStreamError]
//   - [IAVVoiceController.IsMeteringEnabledForStream]
//   - [IAVVoiceController.Metrics]
//   - [IAVVoiceController.MockPluginEndpoint]
//   - [IAVVoiceController.NotifyEventOccuredError]
//   - [IAVVoiceController.NotifyStreamInvalidated]
//   - [IAVVoiceController.PlayAlertWithOverrideCompletion]
//   - [IAVVoiceController.PlayAlertSoundForTypeOverrideMode]
//   - [IAVVoiceController.PrepareRecordForStreamCompletion]
//   - [IAVVoiceController.PrepareRecordForStreamError]
//   - [IAVVoiceController.RecordDelegate]
//   - [IAVVoiceController.SetRecordDelegate]
//   - [IAVVoiceController.RecordEndWaitTime]
//   - [IAVVoiceController.SetRecordEndWaitTime]
//   - [IAVVoiceController.RecordEndpointMode]
//   - [IAVVoiceController.SetRecordEndpointMode]
//   - [IAVVoiceController.RecordInterspeechWaitTime]
//   - [IAVVoiceController.SetRecordInterspeechWaitTime]
//   - [IAVVoiceController.RecordStartWaitTime]
//   - [IAVVoiceController.SetRecordStartWaitTime]
//   - [IAVVoiceController.RemoveStreamCompletion]
//   - [IAVVoiceController.SetAlertSoundFromURLForType]
//   - [IAVVoiceController.SetAnnounceCallsEnabledForStreamEnable]
//   - [IAVVoiceController.SetContextCompletion]
//   - [IAVVoiceController.SetContextError]
//   - [IAVVoiceController.SetContextStreamTypeError]
//   - [IAVVoiceController.SetContextForStreamForStreamError]
//   - [IAVVoiceController.SetDuckOthersForStreamWithSettingsError]
//   - [IAVVoiceController.SetEnableInterruptionByRecordingClientsForStreamEnableError]
//   - [IAVVoiceController.SetRecordModeForStreamRecordModeError]
//   - [IAVVoiceController.SetRecordStatusChangeBlock]
//   - [IAVVoiceController.StartKeepAliveQueueForStreamCompletion]
//   - [IAVVoiceController.StartRecordForStreamCompletion]
//   - [IAVVoiceController.StartRecordForStreamError]
//   - [IAVVoiceController.StartRecordWithSettingsCompletionAlertCompletionAudioCallback]
//   - [IAVVoiceController.StartpointDetected]
//   - [IAVVoiceController.StopKeepAliveQueueForStreamCompletion]
//   - [IAVVoiceController.StopRecordForStreamCompletion]
//   - [IAVVoiceController.StopRecordForStreamError]
//   - [IAVVoiceController.TeardownWithError]
//   - [IAVVoiceController.UpdateMeterForStream]
//   - [IAVVoiceController.InitVoiceControllerForClientWithError]
//   - [IAVVoiceController.InitWithError]
//   - [IAVVoiceController.DebugDescription]
//   - [IAVVoiceController.Description]
//   - [IAVVoiceController.Hash]
//   - [IAVVoiceController.Superclass]
type IAVVoiceController interface {
	objectivec.IObject

	// Topic: Methods

	IsDeviceAvailableInLocalRouteError(route objectivec.IObject) (bool, error)
	_bringUpWithError(up int64) (int64, error)
	_teardownWithError() error
	ActivateAudioSessionForStreamIsPrewarmError(stream uint64, prewarm bool) (bool, error)
	ActivateAudioSessionForStreamIsPrewarmRecordModeError(stream uint64, prewarm bool, mode bool) (bool, error)
	AlertPlaybackFinishedWithSettings(settings objectivec.IObject)
	AlertVolume() float32
	SetAlertVolume(value float32)
	BeganRecordingStatus(recording uint64, status int32)
	CleanSlateWithError() error
	ConfigureAlertBehaviorForStreamCompletion(stream objectivec.IObject, completion VoidHandler)
	ConfigureAlertBehaviorForStreamError(stream objectivec.IObject) (bool, error)
	ConfigureVoiceTriggerClientCompletionBlocks()
	DeactivateAudioSessionForStreamWithOptionsCompletion(stream uint64, options uint64, completion VoidHandler)
	DeactivateAudioSessionForStreamWithOptionsError(stream uint64, options uint64) error
	DeactivateAudioSessionWithOptions(options uint64)
	EnableSmartRoutingConsiderationForStreamEnableError(stream uint64, enable bool) (bool, error)
	EnableTriangleModeForStreamEnableWithCompletion(stream uint64, enable bool, completion VoidHandler)
	EncodeError(error_ int32)
	EndpointDetectedAtTime(time float64)
	EndpointerDelegate() unsafe.Pointer
	SetEndpointerDelegate(value unsafe.Pointer)
	FinishedRecordingStatus(recording uint64, status int32)
	GetAveragePowerForStreamForChannel(stream uint64, channel uint64) float32
	GetCurrentSessionState() int64
	GetCurrentSessionStateForStream(stream uint64) int64
	GetCurrentStreamState(state uint64) int64
	GetDeviceLatenciesForStreamWithCompletion(stream uint64, completion VoidHandler)
	GetInputChannelInfoForStreamCompletion(stream uint64, completion VoidHandler)
	GetPeakPowerForStreamForChannel(stream uint64, channel uint64) float32
	GetPlaybackRouteForStreamWithCompletion(stream uint64, completion VoidHandler)
	GetPlaybackRouteForStreamWithError(stream uint64) (objectivec.IObject, error)
	GetRecordBufferDurationForStream(stream uint64) float64
	GetRecordDeviceInfoForStream(stream uint64) objectivec.IObject
	GetRecordModeForStream(stream uint64) int64
	GetRecordSettingsForStream(stream uint64) objectivec.IObject
	HandleAudioHALDeviceWentAway(away uint64)
	HandlePluginDidPublishDeviceWithDevice(device objectivec.IObject, device2 objectivec.IObject)
	HandlePluginDidUnpublishDeviceWithDevice(device objectivec.IObject, device2 objectivec.IObject)
	InterspeechPointDetectedAtTime(time float64)
	IsDuckingSupportedOnPickedRouteForStreamError(stream uint64) (bool, error)
	IsMeteringEnabledForStream(stream uint64) bool
	Metrics() foundation.INSDictionary
	MockPluginEndpoint() objectivec.IObject
	NotifyEventOccuredError(occured uint64, error_ objectivec.IObject)
	NotifyStreamInvalidated(invalidated uint64)
	PlayAlertWithOverrideCompletion(alert int32, override int64, completion VoidHandler)
	PlayAlertSoundForTypeOverrideMode(type_ int32, mode int64) bool
	PrepareRecordForStreamCompletion(stream objectivec.IObject, completion VoidHandler)
	PrepareRecordForStreamError(stream objectivec.IObject) (bool, error)
	RecordDelegate() unsafe.Pointer
	SetRecordDelegate(value unsafe.Pointer)
	RecordEndWaitTime() float64
	SetRecordEndWaitTime(value float64)
	RecordEndpointMode() int32
	SetRecordEndpointMode(value int32)
	RecordInterspeechWaitTime() float64
	SetRecordInterspeechWaitTime(value float64)
	RecordStartWaitTime() float64
	SetRecordStartWaitTime(value float64)
	RemoveStreamCompletion(stream uint64, completion VoidHandler)
	SetAlertSoundFromURLForType(url foundation.NSURL, type_ int32) bool
	SetAnnounceCallsEnabledForStreamEnable(stream uint64, enable bool) bool
	SetContextCompletion(context objectivec.IObject, completion VoidHandler)
	SetContextError(context objectivec.IObject) (uint64, error)
	SetContextStreamTypeError(context objectivec.IObject, type_ *int64) (uint64, error)
	SetContextForStreamForStreamError(stream objectivec.IObject, stream2 uint64) (bool, error)
	SetDuckOthersForStreamWithSettingsError(stream uint64, settings objectivec.IObject) (bool, error)
	SetEnableInterruptionByRecordingClientsForStreamEnableError(stream uint64, enable bool) (bool, error)
	SetRecordModeForStreamRecordModeError(stream uint64, mode int64) (bool, error)
	SetRecordStatusChangeBlock(block VoidHandler)
	StartKeepAliveQueueForStreamCompletion(stream uint64, completion VoidHandler)
	StartRecordForStreamCompletion(stream objectivec.IObject, completion VoidHandler)
	StartRecordForStreamError(stream objectivec.IObject) (bool, error)
	StartRecordWithSettingsCompletionAlertCompletionAudioCallback(settings objectivec.IObject, completion VoidHandler, completion2 VoidHandler, callback VoidHandler)
	StartpointDetected()
	StopKeepAliveQueueForStreamCompletion(stream uint64, completion VoidHandler)
	StopRecordForStreamCompletion(stream uint64, completion VoidHandler)
	StopRecordForStreamError(stream uint64) (bool, error)
	TeardownWithError() error
	UpdateMeterForStream(stream uint64) bool
	InitVoiceControllerForClientWithError(client int64) (AVVoiceController, error)
	InitWithError() (AVVoiceController, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVoiceController) Init() AVVoiceController {
	rv := objc.SendIfResponds[AVVoiceController](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVoiceController) Autorelease() AVVoiceController {
	rv := objc.SendIfResponds[AVVoiceController](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVoiceController creates a new AVVoiceController instance.
func NewAVVoiceController() AVVoiceController {
	class := getAVVoiceControllerClass()
	rv := objc.SendIfResponds[AVVoiceController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVoiceControllerVoiceControllerForClientWithError(client int64) (AVVoiceController, error) {
	var errorPtr objc.ID
	instance := getAVVoiceControllerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initVoiceControllerForClient:withError:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVoiceController{}, &objc.UnrecognizedSelectorError{Selector: "initVoiceControllerForClient:withError:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initVoiceControllerForClient:withError:"), client, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVoiceController{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AVVoiceController{}, objc.ErrInitFailed
	}
	return AVVoiceControllerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVoiceControllerWithError() (AVVoiceController, error) {
	var errorPtr objc.ID
	instance := getAVVoiceControllerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithError:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVoiceController{}, &objc.UnrecognizedSelectorError{Selector: "initWithError:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVoiceController{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AVVoiceController{}, objc.ErrInitFailed
	}
	return AVVoiceControllerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) IsDeviceAvailableInLocalRouteError(route objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("IsDeviceAvailableInLocalRoute:error:"), route, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("IsDeviceAvailableInLocalRoute:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (a AVVoiceController) _bringUpWithError(up int64) (int64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("_bringUp:withError:"), up, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// BringUpWithError is an exported wrapper for the private method _bringUpWithError.
func (a AVVoiceController) BringUpWithError(up int64) (int64, error) {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_bringUp:withError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bringUp:withError:"}
		return 0, err
	}
	return a._bringUpWithError(up)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanBringUpWithError reports whether the receiver responds to the private selector _bringUp:withError:.
func (a AVVoiceController) CanBringUpWithError() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_bringUp:withError:"))
}
func (a AVVoiceController) _teardownWithError() error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("_teardownWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) ActivateAudioSessionForStreamIsPrewarmError(stream uint64, prewarm bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("activateAudioSessionForStream:isPrewarm:error:"), stream, prewarm, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("activateAudioSessionForStream:isPrewarm:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) ActivateAudioSessionForStreamIsPrewarmRecordModeError(stream uint64, prewarm bool, mode bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("activateAudioSessionForStream:isPrewarm:recordMode:error:"), stream, prewarm, mode, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("activateAudioSessionForStream:isPrewarm:recordMode:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) AlertPlaybackFinishedWithSettings(settings objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("alertPlaybackFinishedWithSettings:"), settings)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) BeganRecordingStatus(recording uint64, status int32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("beganRecording:status:"), recording, status)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) CleanSlateWithError() error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("cleanSlateWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) ConfigureAlertBehaviorForStreamCompletion(stream objectivec.IObject, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("configureAlertBehaviorForStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) ConfigureAlertBehaviorForStreamError(stream objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("configureAlertBehaviorForStream:error:"), stream, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("configureAlertBehaviorForStream:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) ConfigureVoiceTriggerClientCompletionBlocks() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("configureVoiceTriggerClientCompletionBlocks"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) DeactivateAudioSessionForStreamWithOptionsCompletion(stream uint64, options uint64, completion VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completion)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("deactivateAudioSessionForStream:withOptions:completion:"), stream, options, _block2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) DeactivateAudioSessionForStreamWithOptionsError(stream uint64, options uint64) error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("deactivateAudioSessionForStream:withOptions:error:"), stream, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) DeactivateAudioSessionWithOptions(options uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("deactivateAudioSessionWithOptions:"), options)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) EnableSmartRoutingConsiderationForStreamEnableError(stream uint64, enable bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("enableSmartRoutingConsiderationForStream:enable:error:"), stream, enable, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("enableSmartRoutingConsiderationForStream:enable:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) EnableTriangleModeForStreamEnableWithCompletion(stream uint64, enable bool, completion VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completion)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("enableTriangleModeForStream:enable:withCompletion:"), stream, enable, _block2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) EncodeError(error_ int32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("encodeError:"), error_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) EndpointDetectedAtTime(time float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("endpointDetectedAtTime:"), time)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) FinishedRecordingStatus(recording uint64, status int32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("finishedRecording:status:"), recording, status)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetAveragePowerForStreamForChannel(stream uint64, channel uint64) float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("getAveragePowerForStream:forChannel:"), stream, channel)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetCurrentSessionState() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("getCurrentSessionState"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetCurrentSessionStateForStream(stream uint64) int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("getCurrentSessionStateForStream:"), stream)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetCurrentStreamState(state uint64) int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("getCurrentStreamState:"), state)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetDeviceLatenciesForStreamWithCompletion(stream uint64, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("getDeviceLatenciesForStream:withCompletion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetInputChannelInfoForStreamCompletion(stream uint64, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("getInputChannelInfoForStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetPeakPowerForStreamForChannel(stream uint64, channel uint64) float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("getPeakPowerForStream:forChannel:"), stream, channel)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetPlaybackRouteForStreamWithCompletion(stream uint64, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("getPlaybackRouteForStream:withCompletion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetPlaybackRouteForStreamWithError(stream uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("getPlaybackRouteForStream:withError:"), stream, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetRecordBufferDurationForStream(stream uint64) float64 {
	rv := objc.SendIfResponds[float64](a.ID, objc.Sel("getRecordBufferDurationForStream:"), stream)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetRecordDeviceInfoForStream(stream uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("getRecordDeviceInfoForStream:"), stream)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetRecordModeForStream(stream uint64) int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("getRecordModeForStream:"), stream)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) GetRecordSettingsForStream(stream uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("getRecordSettingsForStream:"), stream)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) HandleAudioHALDeviceWentAway(away uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("handleAudioHALDeviceWentAway:"), away)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) HandlePluginDidPublishDeviceWithDevice(device objectivec.IObject, device2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("handlePluginDidPublishDevice:withDevice:"), device, device2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) HandlePluginDidUnpublishDeviceWithDevice(device objectivec.IObject, device2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("handlePluginDidUnpublishDevice:withDevice:"), device, device2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) InterspeechPointDetectedAtTime(time float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("interspeechPointDetectedAtTime:"), time)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) IsDuckingSupportedOnPickedRouteForStreamError(stream uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isDuckingSupportedOnPickedRouteForStream:error:"), stream, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isDuckingSupportedOnPickedRouteForStream:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) IsMeteringEnabledForStream(stream uint64) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isMeteringEnabledForStream:"), stream)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) MockPluginEndpoint() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("mockPluginEndpoint"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) NotifyEventOccuredError(occured uint64, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("notifyEventOccured:error:"), occured, error_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) NotifyStreamInvalidated(invalidated uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("notifyStreamInvalidated:"), invalidated)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) PlayAlertWithOverrideCompletion(alert int32, override int64, completion VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(completion)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("playAlert:withOverride:completion:"), alert, override, _block2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) PlayAlertSoundForTypeOverrideMode(type_ int32, mode int64) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("playAlertSoundForType:overrideMode:"), type_, mode)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) PrepareRecordForStreamCompletion(stream objectivec.IObject, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("prepareRecordForStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) PrepareRecordForStreamError(stream objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("prepareRecordForStream:error:"), stream, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("prepareRecordForStream:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) RemoveStreamCompletion(stream uint64, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("removeStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetAlertSoundFromURLForType(url foundation.NSURL, type_ int32) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setAlertSoundFromURL:forType:"), url, type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetAnnounceCallsEnabledForStreamEnable(stream uint64, enable bool) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setAnnounceCallsEnabledForStream:enable:"), stream, enable)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetContextCompletion(context objectivec.IObject, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setContext:completion:"), context, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetContextError(context objectivec.IObject) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("setContext:error:"), context, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetContextStreamTypeError(context objectivec.IObject, type_ *int64) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("setContext:streamType:error:"), context, type_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetContextForStreamForStreamError(stream objectivec.IObject, stream2 uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setContextForStream:forStream:error:"), stream, stream2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setContextForStream:forStream:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetDuckOthersForStreamWithSettingsError(stream uint64, settings objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setDuckOthersForStream:withSettings:error:"), stream, settings, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setDuckOthersForStream:withSettings:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetEnableInterruptionByRecordingClientsForStreamEnableError(stream uint64, enable bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setEnableInterruptionByRecordingClientsForStream:enable:error:"), stream, enable, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setEnableInterruptionByRecordingClientsForStream:enable:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetRecordModeForStreamRecordModeError(stream uint64, mode int64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setRecordModeForStream:recordMode:error:"), stream, mode, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setRecordModeForStream:recordMode:error: returned NO with nil NSError")
	}
	return rv, nil

}

var _avvoicecontroller_setrecordstatuschangeblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetRecordStatusChangeBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRecordStatusChangeBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StartKeepAliveQueueForStreamCompletion(stream uint64, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("startKeepAliveQueueForStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StartRecordForStreamCompletion(stream objectivec.IObject, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("startRecordForStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StartRecordForStreamError(stream objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("startRecordForStream:error:"), stream, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startRecordForStream:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StartRecordWithSettingsCompletionAlertCompletionAudioCallback(settings objectivec.IObject, completion VoidHandler, completion2 VoidHandler, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	_block2, _cleanup2 := NewVoidBlock(completion2)
	defer _cleanup2()
	_block3, _cleanup3 := NewVoidBlock(callback)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("startRecordWithSettings:completion:alertCompletion:audioCallback:"), settings, _block1, _block2, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StartpointDetected() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("startpointDetected"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StopKeepAliveQueueForStreamCompletion(stream uint64, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("stopKeepAliveQueueForStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StopRecordForStreamCompletion(stream uint64, completion VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(completion)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("stopRecordForStream:completion:"), stream, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) StopRecordForStreamError(stream uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("stopRecordForStream:error:"), stream, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopRecordForStream:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) TeardownWithError() error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("teardownWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) UpdateMeterForStream(stream uint64) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("updateMeterForStream:"), stream)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) InitVoiceControllerForClientWithError(client int64) (AVVoiceController, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("initVoiceControllerForClient:withError:"), client, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVoiceController{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVVoiceControllerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) InitWithError() (AVVoiceController, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("initWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVVoiceController{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVVoiceControllerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) AlertVolume() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("alertVolume"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetAlertVolume(value float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAlertVolume:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) Description() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) EndpointerDelegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("endpointerDelegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetEndpointerDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setEndpointerDelegate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) Metrics() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("metrics"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) RecordDelegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("recordDelegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetRecordDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRecordDelegate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) RecordEndWaitTime() float64 {
	rv := objc.SendIfResponds[float64](a.ID, objc.Sel("recordEndWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetRecordEndWaitTime(value float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRecordEndWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) RecordEndpointMode() int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("recordEndpointMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetRecordEndpointMode(value int32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRecordEndpointMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) RecordInterspeechWaitTime() float64 {
	rv := objc.SendIfResponds[float64](a.ID, objc.Sel("recordInterspeechWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetRecordInterspeechWaitTime(value float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRecordInterspeechWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) RecordStartWaitTime() float64 {
	rv := objc.SendIfResponds[float64](a.ID, objc.Sel("recordStartWaitTime"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) SetRecordStartWaitTime(value float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRecordStartWaitTime:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVoiceController) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConfigureAlertBehaviorForStreamCompletionSync is a synchronous wrapper around [AVVoiceController.ConfigureAlertBehaviorForStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) ConfigureAlertBehaviorForStreamCompletionSync(ctx context.Context, stream objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.ConfigureAlertBehaviorForStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DeactivateAudioSessionForStreamWithOptionsCompletionSync is a synchronous wrapper around [AVVoiceController.DeactivateAudioSessionForStreamWithOptionsCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) DeactivateAudioSessionForStreamWithOptionsCompletionSync(ctx context.Context, stream uint64, options uint64) error {
	done := make(chan struct{}, 1)
	a.DeactivateAudioSessionForStreamWithOptionsCompletion(stream, options, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnableTriangleModeForStreamEnable is a synchronous wrapper around [AVVoiceController.EnableTriangleModeForStreamEnableWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) EnableTriangleModeForStreamEnable(ctx context.Context, stream uint64, enable bool) error {
	done := make(chan struct{}, 1)
	a.EnableTriangleModeForStreamEnableWithCompletion(stream, enable, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetDeviceLatenciesForStream is a synchronous wrapper around [AVVoiceController.GetDeviceLatenciesForStreamWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) GetDeviceLatenciesForStream(ctx context.Context, stream uint64) error {
	done := make(chan struct{}, 1)
	a.GetDeviceLatenciesForStreamWithCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetInputChannelInfoForStreamCompletionSync is a synchronous wrapper around [AVVoiceController.GetInputChannelInfoForStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) GetInputChannelInfoForStreamCompletionSync(ctx context.Context, stream uint64) error {
	done := make(chan struct{}, 1)
	a.GetInputChannelInfoForStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetPlaybackRouteForStream is a synchronous wrapper around [AVVoiceController.GetPlaybackRouteForStreamWithCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) GetPlaybackRouteForStream(ctx context.Context, stream uint64) error {
	done := make(chan struct{}, 1)
	a.GetPlaybackRouteForStreamWithCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PlayAlertWithOverrideCompletionSync is a synchronous wrapper around [AVVoiceController.PlayAlertWithOverrideCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) PlayAlertWithOverrideCompletionSync(ctx context.Context, alert int32, override int64) error {
	done := make(chan struct{}, 1)
	a.PlayAlertWithOverrideCompletion(alert, override, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PrepareRecordForStreamCompletionSync is a synchronous wrapper around [AVVoiceController.PrepareRecordForStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) PrepareRecordForStreamCompletionSync(ctx context.Context, stream objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.PrepareRecordForStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// RemoveStreamCompletionSync is a synchronous wrapper around [AVVoiceController.RemoveStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) RemoveStreamCompletionSync(ctx context.Context, stream uint64) error {
	done := make(chan struct{}, 1)
	a.RemoveStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetContextCompletionSync is a synchronous wrapper around [AVVoiceController.SetContextCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) SetContextCompletionSync(ctx context.Context, context objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.SetContextCompletion(context, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetRecordStatusChangeBlockSync is a synchronous wrapper around [AVVoiceController.SetRecordStatusChangeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) SetRecordStatusChangeBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.SetRecordStatusChangeBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StartKeepAliveQueueForStreamCompletionSync is a synchronous wrapper around [AVVoiceController.StartKeepAliveQueueForStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) StartKeepAliveQueueForStreamCompletionSync(ctx context.Context, stream uint64) error {
	done := make(chan struct{}, 1)
	a.StartKeepAliveQueueForStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StartRecordForStreamCompletionSync is a synchronous wrapper around [AVVoiceController.StartRecordForStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) StartRecordForStreamCompletionSync(ctx context.Context, stream objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.StartRecordForStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StartRecordWithSettingsCompletionAlertCompletionAudioCallbackSync is a synchronous wrapper around [AVVoiceController.StartRecordWithSettingsCompletionAlertCompletionAudioCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) StartRecordWithSettingsCompletionAlertCompletionAudioCallbackSync(ctx context.Context, settings objectivec.IObject, completion VoidHandler, completion2 VoidHandler) error {
	done := make(chan struct{}, 1)
	a.StartRecordWithSettingsCompletionAlertCompletionAudioCallback(settings, completion, completion2, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StopKeepAliveQueueForStreamCompletionSync is a synchronous wrapper around [AVVoiceController.StopKeepAliveQueueForStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) StopKeepAliveQueueForStreamCompletionSync(ctx context.Context, stream uint64) error {
	done := make(chan struct{}, 1)
	a.StopKeepAliveQueueForStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// StopRecordForStreamCompletionSync is a synchronous wrapper around [AVVoiceController.StopRecordForStreamCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVVoiceController) StopRecordForStreamCompletionSync(ctx context.Context, stream uint64) error {
	done := make(chan struct{}, 1)
	a.StopRecordForStreamCompletion(stream, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

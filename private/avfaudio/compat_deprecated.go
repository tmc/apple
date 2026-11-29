// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated constructor names retained for compatibility with v0.6.18 and
// earlier. Run "go fix ./..." to rewrite callers to the current names.
// These wrappers are removed in v0.7.0.

package avfaudio

import (
	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objectivec"
	"unsafe"
)

// NewAudioClockWithNode is the pre-v0.6.19 name of NewAVAudioClockWithNode.
//
// Deprecated: use NewAVAudioClockWithNode.
//
//go:fix inline
func NewAudioClockWithNode(node unsafe.Pointer) AVAudioClock {
	return NewAVAudioClockWithNode(node)
}

// NewAudioSharedBufferTokenWithCoder is the pre-v0.6.19 name of NewAVAudioSharedBufferTokenWithCoder.
//
// Deprecated: use NewAVAudioSharedBufferTokenWithCoder.
//
//go:fix inline
func NewAudioSharedBufferTokenWithCoder(coder objectivec.IObject) AVAudioSharedBufferToken {
	return NewAVAudioSharedBufferTokenWithCoder(coder)
}

// NewAudioSharedBufferTokenWithSurfaceTaskToken is the pre-v0.6.19 name of NewAVAudioSharedBufferTokenWithSurfaceTaskToken.
//
// Deprecated: use NewAVAudioSharedBufferTokenWithSurfaceTaskToken.
//
//go:fix inline
func NewAudioSharedBufferTokenWithSurfaceTaskToken(surface iosurface.IOSurfaceRef, token uint32) AVAudioSharedBufferToken {
	return NewAVAudioSharedBufferTokenWithSurfaceTaskToken(surface, token)
}

// NewAudioSharedPCMBufferWithFormatByteCapacity is the pre-v0.6.19 name of NewAVAudioSharedPCMBufferWithFormatByteCapacity.
//
// Deprecated: use NewAVAudioSharedPCMBufferWithFormatByteCapacity.
//
//go:fix inline
func NewAudioSharedPCMBufferWithFormatByteCapacity(format objectivec.IObject, capacity uint32) AVAudioSharedPCMBuffer {
	return NewAVAudioSharedPCMBufferWithFormatByteCapacity(format, capacity)
}

// NewAudioSharedPCMBufferWithPCMFormatFrameCapacity is the pre-v0.6.19 name of NewAVAudioSharedPCMBufferWithPCMFormatFrameCapacity.
//
// Deprecated: use NewAVAudioSharedPCMBufferWithPCMFormatFrameCapacity.
//
//go:fix inline
func NewAudioSharedPCMBufferWithPCMFormatFrameCapacity(pCMFormat objectivec.IObject, capacity uint32) AVAudioSharedPCMBuffer {
	return NewAVAudioSharedPCMBufferWithPCMFormatFrameCapacity(pCMFormat, capacity)
}

// NewAudioSharedPCMBufferWithPCMFormatSharedBufferToken is the pre-v0.6.19 name of NewAVAudioSharedPCMBufferWithPCMFormatSharedBufferToken.
//
// Deprecated: use NewAVAudioSharedPCMBufferWithPCMFormatSharedBufferToken.
//
//go:fix inline
func NewAudioSharedPCMBufferWithPCMFormatSharedBufferToken(pCMFormat objectivec.IObject, token objectivec.IObject) AVAudioSharedPCMBuffer {
	return NewAVAudioSharedPCMBufferWithPCMFormatSharedBufferToken(pCMFormat, token)
}

// NewAudioUnitDSPGraphWithImpl is the pre-v0.6.19 name of NewAVAudioUnitDSPGraphWithImpl.
//
// Deprecated: use NewAVAudioUnitDSPGraphWithImpl.
//
//go:fix inline
func NewAudioUnitDSPGraphWithImpl(impl unsafe.Pointer) AVAudioUnitDSPGraph {
	return NewAVAudioUnitDSPGraphWithImpl(impl)
}

// NewAudioUnitSplitterWithAudioComponentDescription is the pre-v0.6.19 name of NewAVAudioUnitSplitterWithAudioComponentDescription.
//
// Deprecated: use NewAVAudioUnitSplitterWithAudioComponentDescription.
//
//go:fix inline
func NewAudioUnitSplitterWithAudioComponentDescription(description audiotoolbox.AudioComponentDescription) AVAudioUnitSplitter {
	return NewAVAudioUnitSplitterWithAudioComponentDescription(description)
}

// NewAudioUnitSplitterWithImpl is the pre-v0.6.19 name of NewAVAudioUnitSplitterWithImpl.
//
// Deprecated: use NewAVAudioUnitSplitterWithImpl.
//
//go:fix inline
func NewAudioUnitSplitterWithImpl(impl unsafe.Pointer) AVAudioUnitSplitter {
	return NewAVAudioUnitSplitterWithImpl(impl)
}

// NewMusicTrackEventIteratorWithImpl is the pre-v0.6.19 name of NewAVMusicTrackEventIteratorWithImpl.
//
// Deprecated: use NewAVMusicTrackEventIteratorWithImpl.
//
//go:fix inline
func NewMusicTrackEventIteratorWithImpl(impl *MusicTrackEventIteratorImpl) AVMusicTrackEventIterator {
	return NewAVMusicTrackEventIteratorWithImpl(impl)
}

// NewVCAudioDeviceManagerWithActivationContextWithError is the pre-v0.6.19 name of NewAVVCAudioDeviceManagerWithActivationContextWithError.
//
// Deprecated: use NewAVVCAudioDeviceManagerWithActivationContextWithError.
//
//go:fix inline
func NewVCAudioDeviceManagerWithActivationContextWithError(context objectivec.IObject) (AVVCAudioDeviceManager, error) {
	return NewAVVCAudioDeviceManagerWithActivationContextWithError(context)
}

// NewVCAudioDeviceManagerWithError is the pre-v0.6.19 name of NewAVVCAudioDeviceManagerWithError.
//
// Deprecated: use NewAVVCAudioDeviceManagerWithError.
//
//go:fix inline
func NewVCAudioDeviceManagerWithError() (AVVCAudioDeviceManager, error) {
	return NewAVVCAudioDeviceManagerWithError()
}

// NewVCConfigureAlertBehaviorSettingsWithStreamID is the pre-v0.6.19 name of NewAVVCConfigureAlertBehaviorSettingsWithStreamID.
//
// Deprecated: use NewAVVCConfigureAlertBehaviorSettingsWithStreamID.
//
//go:fix inline
func NewVCConfigureAlertBehaviorSettingsWithStreamID(id uint64) AVVCConfigureAlertBehaviorSettings {
	return NewAVVCConfigureAlertBehaviorSettingsWithStreamID(id)
}

// NewVCContextSettingsWithModeDeviceUID is the pre-v0.6.19 name of NewAVVCContextSettingsWithModeDeviceUID.
//
// Deprecated: use NewAVVCContextSettingsWithModeDeviceUID.
//
//go:fix inline
func NewVCContextSettingsWithModeDeviceUID(mode int64, uid objectivec.IObject) AVVCContextSettings {
	return NewAVVCContextSettingsWithModeDeviceUID(mode, uid)
}

// NewVCDuckFadeDurationWithFadeInFadeOut is the pre-v0.6.19 name of NewAVVCDuckFadeDurationWithFadeInFadeOut.
//
// Deprecated: use NewAVVCDuckFadeDurationWithFadeInFadeOut.
//
//go:fix inline
func NewVCDuckFadeDurationWithFadeInFadeOut(in objectivec.IObject, out objectivec.IObject) AVVCDuckFadeDuration {
	return NewAVVCDuckFadeDurationWithFadeInFadeOut(in, out)
}

// NewVCDuckOverrideWithDuckOthersDuckToLevelMixWithOthers is the pre-v0.6.19 name of NewAVVCDuckOverrideWithDuckOthersDuckToLevelMixWithOthers.
//
// Deprecated: use NewAVVCDuckOverrideWithDuckOthersDuckToLevelMixWithOthers.
//
//go:fix inline
func NewVCDuckOverrideWithDuckOthersDuckToLevelMixWithOthers(others objectivec.IObject, level objectivec.IObject, others2 objectivec.IObject) AVVCDuckOverride {
	return NewAVVCDuckOverrideWithDuckOthersDuckToLevelMixWithOthers(others, level, others2)
}

// NewVCPrepareRecordSettingsWithStreamIDSettingsBufferDuration is the pre-v0.6.19 name of NewAVVCPrepareRecordSettingsWithStreamIDSettingsBufferDuration.
//
// Deprecated: use NewAVVCPrepareRecordSettingsWithStreamIDSettingsBufferDuration.
//
//go:fix inline
func NewVCPrepareRecordSettingsWithStreamIDSettingsBufferDuration(id uint64, settings objectivec.IObject, duration float64) AVVCPrepareRecordSettings {
	return NewAVVCPrepareRecordSettingsWithStreamIDSettingsBufferDuration(id, settings, duration)
}

// NewVCSessionManagerWithSession is the pre-v0.6.19 name of NewAVVCSessionManagerWithSession.
//
// Deprecated: use NewAVVCSessionManagerWithSession.
//
//go:fix inline
func NewVCSessionManagerWithSession(session objectivec.IObject) AVVCSessionManager {
	return NewAVVCSessionManagerWithSession(session)
}

// NewVCStartRecordSettingsWithStreamIDAtStartHostTime is the pre-v0.6.19 name of NewAVVCStartRecordSettingsWithStreamIDAtStartHostTime.
//
// Deprecated: use NewAVVCStartRecordSettingsWithStreamIDAtStartHostTime.
//
//go:fix inline
func NewVCStartRecordSettingsWithStreamIDAtStartHostTime(id uint64, time uint64) AVVCStartRecordSettings {
	return NewAVVCStartRecordSettingsWithStreamIDAtStartHostTime(id, time)
}

// NewVoiceControllerVoiceControllerForClientWithError is the pre-v0.6.19 name of NewAVVoiceControllerVoiceControllerForClientWithError.
//
// Deprecated: use NewAVVoiceControllerVoiceControllerForClientWithError.
//
//go:fix inline
func NewVoiceControllerVoiceControllerForClientWithError(client int64) (AVVoiceController, error) {
	return NewAVVoiceControllerVoiceControllerForClientWithError(client)
}

// NewVoiceControllerWithError is the pre-v0.6.19 name of NewAVVoiceControllerWithError.
//
// Deprecated: use NewAVVoiceControllerWithError.
//
//go:fix inline
func NewVoiceControllerWithError() (AVVoiceController, error) {
	return NewAVVoiceControllerWithError()
}

// NewVoiceTriggerClientWithValue is the pre-v0.6.19 name of NewAVVoiceTriggerClientWithValue.
//
// Deprecated: use NewAVVoiceTriggerClientWithValue.
//
//go:fix inline
func NewVoiceTriggerClientWithValue(init_ int64) AVVoiceTriggerClient {
	return NewAVVoiceTriggerClientWithValue(init_)
}

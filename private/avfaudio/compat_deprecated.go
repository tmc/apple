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

// NewAudioApplicationDelegateForProcessProcessAttribution is the pre-v0.6.19 name of NewAVAudioApplicationDelegateForProcessProcessAttribution.
//
// Deprecated: use NewAVAudioApplicationDelegateForProcessProcessAttribution.
//
//go:fix inline
func NewAudioApplicationDelegateForProcessProcessAttribution(process unsafe.Pointer, attribution objectivec.IObject) AVAudioApplication {
	return NewAVAudioApplicationDelegateForProcessProcessAttribution(process, attribution)
}

// NewAudioApplicationPrivate is the pre-v0.6.19 name of NewAVAudioApplicationPrivate.
//
// Deprecated: use NewAVAudioApplicationPrivate.
//
//go:fix inline
func NewAudioApplicationPrivate(private objectivec.IObject) AVAudioApplication {
	return NewAVAudioApplicationPrivate(private)
}

// NewAudioApplicationProxyForProcess is the pre-v0.6.19 name of NewAVAudioApplicationProxyForProcess.
//
// Deprecated: use NewAVAudioApplicationProxyForProcess.
//
//go:fix inline
func NewAudioApplicationProxyForProcess(process unsafe.Pointer) AVAudioApplication {
	return NewAVAudioApplicationProxyForProcess(process)
}

// NewAudioApplicationWithSpecification is the pre-v0.6.19 name of NewAVAudioApplicationWithSpecification.
//
// Deprecated: use NewAVAudioApplicationWithSpecification.
//
//go:fix inline
func NewAudioApplicationWithSpecification(specification objectivec.IObject) AVAudioApplication {
	return NewAVAudioApplicationWithSpecification(specification)
}

// NewAudioBufferWithFormatByteCapacity is the pre-v0.6.19 name of NewAVAudioBufferWithFormatByteCapacity.
//
// Deprecated: use NewAVAudioBufferWithFormatByteCapacity.
//
//go:fix inline
func NewAudioBufferWithFormatByteCapacity(format objectivec.IObject, capacity uint32) AVAudioBuffer {
	return NewAVAudioBufferWithFormatByteCapacity(format, capacity)
}

// NewAudioClockWithNode is the pre-v0.6.19 name of NewAVAudioClockWithNode.
//
// Deprecated: use NewAVAudioClockWithNode.
//
//go:fix inline
func NewAudioClockWithNode(node unsafe.Pointer) AVAudioClock {
	return NewAVAudioClockWithNode(node)
}

// NewAudioEnvironmentDistanceAttenuationParametersWithEnvironment is the pre-v0.6.19 name of NewAVAudioEnvironmentDistanceAttenuationParametersWithEnvironment.
//
// Deprecated: use NewAVAudioEnvironmentDistanceAttenuationParametersWithEnvironment.
//
//go:fix inline
func NewAudioEnvironmentDistanceAttenuationParametersWithEnvironment(environment unsafe.Pointer) AVAudioEnvironmentDistanceAttenuationParameters {
	return NewAVAudioEnvironmentDistanceAttenuationParametersWithEnvironment(environment)
}

// NewAudioEnvironmentNodeWithImpl is the pre-v0.6.19 name of NewAVAudioEnvironmentNodeWithImpl.
//
// Deprecated: use NewAVAudioEnvironmentNodeWithImpl.
//
//go:fix inline
func NewAudioEnvironmentNodeWithImpl(impl unsafe.Pointer) AVAudioEnvironmentNode {
	return NewAVAudioEnvironmentNodeWithImpl(impl)
}

// NewAudioEnvironmentReverbParametersWithEnvironment is the pre-v0.6.19 name of NewAVAudioEnvironmentReverbParametersWithEnvironment.
//
// Deprecated: use NewAVAudioEnvironmentReverbParametersWithEnvironment.
//
//go:fix inline
func NewAudioEnvironmentReverbParametersWithEnvironment(environment unsafe.Pointer) AVAudioEnvironmentReverbParameters {
	return NewAVAudioEnvironmentReverbParametersWithEnvironment(environment)
}

// NewAudioFileForReadingFromExtAudioFileCommonFormatInterleavedError is the pre-v0.6.19 name of NewAVAudioFileForReadingFromExtAudioFileCommonFormatInterleavedError.
//
// Deprecated: use NewAVAudioFileForReadingFromExtAudioFileCommonFormatInterleavedError.
//
//go:fix inline
func NewAudioFileForReadingFromExtAudioFileCommonFormatInterleavedError(file OpaqueExtAudioFileRef, format uint64, interleaved bool) (AVAudioFile, error) {
	return NewAVAudioFileForReadingFromExtAudioFileCommonFormatInterleavedError(file, format, interleaved)
}

// NewAudioFileForReadingFromExtAudioFileError is the pre-v0.6.19 name of NewAVAudioFileForReadingFromExtAudioFileError.
//
// Deprecated: use NewAVAudioFileForReadingFromExtAudioFileError.
//
//go:fix inline
func NewAudioFileForReadingFromExtAudioFileError(file OpaqueExtAudioFileRef) (AVAudioFile, error) {
	return NewAVAudioFileForReadingFromExtAudioFileError(file)
}

// NewAudioFileSecondaryReaderFormatError is the pre-v0.6.19 name of NewAVAudioFileSecondaryReaderFormatError.
//
// Deprecated: use NewAVAudioFileSecondaryReaderFormatError.
//
//go:fix inline
func NewAudioFileSecondaryReaderFormatError(reader objectivec.IObject, format objectivec.IObject) (AVAudioFile, error) {
	return NewAVAudioFileSecondaryReaderFormatError(reader, format)
}

// NewAudioIONodeWithIOUnitIsInput is the pre-v0.6.19 name of NewAVAudioIONodeWithIOUnitIsInput.
//
// Deprecated: use NewAVAudioIONodeWithIOUnitIsInput.
//
//go:fix inline
func NewAudioIONodeWithIOUnitIsInput(iOUnit unsafe.Pointer, input bool) AVAudioIONode {
	return NewAVAudioIONodeWithIOUnitIsInput(iOUnit, input)
}

// NewAudioIONodeWithImpl is the pre-v0.6.19 name of NewAVAudioIONodeWithImpl.
//
// Deprecated: use NewAVAudioIONodeWithImpl.
//
//go:fix inline
func NewAudioIONodeWithImpl(impl unsafe.Pointer) AVAudioIONode {
	return NewAVAudioIONodeWithImpl(impl)
}

// NewAudioInputNodeWithIOUnitIsInput is the pre-v0.6.19 name of NewAVAudioInputNodeWithIOUnitIsInput.
//
// Deprecated: use NewAVAudioInputNodeWithIOUnitIsInput.
//
//go:fix inline
func NewAudioInputNodeWithIOUnitIsInput(iOUnit unsafe.Pointer, input bool) AVAudioInputNode {
	return NewAVAudioInputNodeWithIOUnitIsInput(iOUnit, input)
}

// NewAudioInputNodeWithImpl is the pre-v0.6.19 name of NewAVAudioInputNodeWithImpl.
//
// Deprecated: use NewAVAudioInputNodeWithImpl.
//
//go:fix inline
func NewAudioInputNodeWithImpl(impl unsafe.Pointer) AVAudioInputNode {
	return NewAVAudioInputNodeWithImpl(impl)
}

// NewAudioMixerNodeWithImpl is the pre-v0.6.19 name of NewAVAudioMixerNodeWithImpl.
//
// Deprecated: use NewAVAudioMixerNodeWithImpl.
//
//go:fix inline
func NewAudioMixerNodeWithImpl(impl unsafe.Pointer) AVAudioMixerNode {
	return NewAVAudioMixerNodeWithImpl(impl)
}

// NewAudioNodeWithImpl is the pre-v0.6.19 name of NewAVAudioNodeWithImpl.
//
// Deprecated: use NewAVAudioNodeWithImpl.
//
//go:fix inline
func NewAudioNodeWithImpl(impl unsafe.Pointer) AVAudioNode {
	return NewAVAudioNodeWithImpl(impl)
}

// NewAudioOutputNodeWithIOUnitIsInput is the pre-v0.6.19 name of NewAVAudioOutputNodeWithIOUnitIsInput.
//
// Deprecated: use NewAVAudioOutputNodeWithIOUnitIsInput.
//
//go:fix inline
func NewAudioOutputNodeWithIOUnitIsInput(iOUnit unsafe.Pointer, input bool) AVAudioOutputNode {
	return NewAVAudioOutputNodeWithIOUnitIsInput(iOUnit, input)
}

// NewAudioOutputNodeWithImpl is the pre-v0.6.19 name of NewAVAudioOutputNodeWithImpl.
//
// Deprecated: use NewAVAudioOutputNodeWithImpl.
//
//go:fix inline
func NewAudioOutputNodeWithImpl(impl unsafe.Pointer) AVAudioOutputNode {
	return NewAVAudioOutputNodeWithImpl(impl)
}

// NewAudioPCMBufferWithFormatByteCapacity is the pre-v0.6.19 name of NewAVAudioPCMBufferWithFormatByteCapacity.
//
// Deprecated: use NewAVAudioPCMBufferWithFormatByteCapacity.
//
//go:fix inline
func NewAudioPCMBufferWithFormatByteCapacity(format objectivec.IObject, capacity uint32) AVAudioPCMBuffer {
	return NewAVAudioPCMBufferWithFormatByteCapacity(format, capacity)
}

// NewAudioPlayerBase is the pre-v0.6.19 name of NewAVAudioPlayerBase.
//
// Deprecated: use NewAVAudioPlayerBase.
//
//go:fix inline
func NewAudioPlayerBase() AVAudioPlayer {
	return NewAVAudioPlayerBase()
}

// NewAudioPlayerNodeWithImpl is the pre-v0.6.19 name of NewAVAudioPlayerNodeWithImpl.
//
// Deprecated: use NewAVAudioPlayerNodeWithImpl.
//
//go:fix inline
func NewAudioPlayerNodeWithImpl(impl unsafe.Pointer) AVAudioPlayerNode {
	return NewAVAudioPlayerNodeWithImpl(impl)
}

// NewAudioSequencerWithImpl is the pre-v0.6.19 name of NewAVAudioSequencerWithImpl.
//
// Deprecated: use NewAVAudioSequencerWithImpl.
//
//go:fix inline
func NewAudioSequencerWithImpl(impl unsafe.Pointer) AVAudioSequencer {
	return NewAVAudioSequencerWithImpl(impl)
}

// NewAudioSessionCapabilityWithIsSupportedIsEnabled is the pre-v0.6.19 name of NewAVAudioSessionCapabilityWithIsSupportedIsEnabled.
//
// Deprecated: use NewAVAudioSessionCapabilityWithIsSupportedIsEnabled.
//
//go:fix inline
func NewAudioSessionCapabilityWithIsSupportedIsEnabled(supported bool, enabled bool) AVAudioSessionCapability {
	return NewAVAudioSessionCapabilityWithIsSupportedIsEnabled(supported, enabled)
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

// NewAudioSinkNodeWithImpl is the pre-v0.6.19 name of NewAVAudioSinkNodeWithImpl.
//
// Deprecated: use NewAVAudioSinkNodeWithImpl.
//
//go:fix inline
func NewAudioSinkNodeWithImpl(impl unsafe.Pointer) AVAudioSinkNode {
	return NewAVAudioSinkNodeWithImpl(impl)
}

// NewAudioSourceNodeWithImpl is the pre-v0.6.19 name of NewAVAudioSourceNodeWithImpl.
//
// Deprecated: use NewAVAudioSourceNodeWithImpl.
//
//go:fix inline
func NewAudioSourceNodeWithImpl(impl unsafe.Pointer) AVAudioSourceNode {
	return NewAVAudioSourceNodeWithImpl(impl)
}

// NewAudioUnitDSPGraphWithImpl is the pre-v0.6.19 name of NewAVAudioUnitDSPGraphWithImpl.
//
// Deprecated: use NewAVAudioUnitDSPGraphWithImpl.
//
//go:fix inline
func NewAudioUnitDSPGraphWithImpl(impl unsafe.Pointer) AVAudioUnitDSPGraph {
	return NewAVAudioUnitDSPGraphWithImpl(impl)
}

// NewAudioUnitGeneratorWithImpl is the pre-v0.6.19 name of NewAVAudioUnitGeneratorWithImpl.
//
// Deprecated: use NewAVAudioUnitGeneratorWithImpl.
//
//go:fix inline
func NewAudioUnitGeneratorWithImpl(impl unsafe.Pointer) AVAudioUnitGenerator {
	return NewAVAudioUnitGeneratorWithImpl(impl)
}

// NewAudioUnitMIDIInstrumentWithImpl is the pre-v0.6.19 name of NewAVAudioUnitMIDIInstrumentWithImpl.
//
// Deprecated: use NewAVAudioUnitMIDIInstrumentWithImpl.
//
//go:fix inline
func NewAudioUnitMIDIInstrumentWithImpl(impl unsafe.Pointer) AVAudioUnitMIDIInstrument {
	return NewAVAudioUnitMIDIInstrumentWithImpl(impl)
}

// NewAudioUnitSamplerWithImpl is the pre-v0.6.19 name of NewAVAudioUnitSamplerWithImpl.
//
// Deprecated: use NewAVAudioUnitSamplerWithImpl.
//
//go:fix inline
func NewAudioUnitSamplerWithImpl(impl unsafe.Pointer) AVAudioUnitSampler {
	return NewAVAudioUnitSamplerWithImpl(impl)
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

// NewAudioUnitWithImpl is the pre-v0.6.19 name of NewAVAudioUnitWithImpl.
//
// Deprecated: use NewAVAudioUnitWithImpl.
//
//go:fix inline
func NewAudioUnitWithImpl(impl unsafe.Pointer) AVAudioUnit {
	return NewAVAudioUnitWithImpl(impl)
}

// NewMIDIChannelEventWithChannelStatusData1Data2 is the pre-v0.6.19 name of NewAVMIDIChannelEventWithChannelStatusData1Data2.
//
// Deprecated: use NewAVMIDIChannelEventWithChannelStatusData1Data2.
//
//go:fix inline
func NewMIDIChannelEventWithChannelStatusData1Data2(channel byte, status byte, data1 byte, data2 byte) AVMIDIChannelEvent {
	return NewAVMIDIChannelEventWithChannelStatusData1Data2(channel, status, data1, data2)
}

// NewMIDIPlayerBase is the pre-v0.6.19 name of NewAVMIDIPlayerBase.
//
// Deprecated: use NewAVMIDIPlayerBase.
//
//go:fix inline
func NewMIDIPlayerBase() AVMIDIPlayer {
	return NewAVMIDIPlayerBase()
}

// NewMusicTrackEventIteratorWithImpl is the pre-v0.6.19 name of NewAVMusicTrackEventIteratorWithImpl.
//
// Deprecated: use NewAVMusicTrackEventIteratorWithImpl.
//
//go:fix inline
func NewMusicTrackEventIteratorWithImpl(impl *MusicTrackEventIteratorImpl) AVMusicTrackEventIterator {
	return NewAVMusicTrackEventIteratorWithImpl(impl)
}

// NewSpeechSynthesisVoiceWithLanguage is the pre-v0.6.19 name of NewAVSpeechSynthesisVoiceWithLanguage.
//
// Deprecated: use NewAVSpeechSynthesisVoiceWithLanguage.
//
//go:fix inline
func NewSpeechSynthesisVoiceWithLanguage(language objectivec.IObject) AVSpeechSynthesisVoice {
	return NewAVSpeechSynthesisVoiceWithLanguage(language)
}

// NewVCAlertInformationWithAlertTypeModeEndTime is the pre-v0.6.19 name of NewAVVCAlertInformationWithAlertTypeModeEndTime.
//
// Deprecated: use NewAVVCAlertInformationWithAlertTypeModeEndTime.
//
//go:fix inline
func NewVCAlertInformationWithAlertTypeModeEndTime(type_ int, mode int64, time uint64) AVVCAlertInformation {
	return NewAVVCAlertInformationWithAlertTypeModeEndTime(int32(type_), mode, time)
}

// NewVCAudioBufferWithAudioQueueBufferChannelsTimeStamp is the pre-v0.6.19 name of NewAVVCAudioBufferWithAudioQueueBufferChannelsTimeStamp.
//
// Deprecated: use NewAVVCAudioBufferWithAudioQueueBufferChannelsTimeStamp.
//
//go:fix inline
func NewVCAudioBufferWithAudioQueueBufferChannelsTimeStamp(buffer *MyAudioQueueBuffer, channels int, stamp uint64) AVVCAudioBuffer {
	return NewAVVCAudioBufferWithAudioQueueBufferChannelsTimeStamp(buffer, int32(channels), stamp)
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

// NewVCRecordDeviceInfoWithRecordingEngine is the pre-v0.6.19 name of NewAVVCRecordDeviceInfoWithRecordingEngine.
//
// Deprecated: use NewAVVCRecordDeviceInfoWithRecordingEngine.
//
//go:fix inline
func NewVCRecordDeviceInfoWithRecordingEngine(engine unsafe.Pointer) AVVCRecordDeviceInfo {
	return NewAVVCRecordDeviceInfoWithRecordingEngine(engine)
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

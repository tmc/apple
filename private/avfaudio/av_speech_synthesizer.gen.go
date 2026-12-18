// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVSpeechSynthesizer] class.
var (
	_AVSpeechSynthesizerClass     AVSpeechSynthesizerClass
	_AVSpeechSynthesizerClassOnce sync.Once
)

func getAVSpeechSynthesizerClass() AVSpeechSynthesizerClass {
	_AVSpeechSynthesizerClassOnce.Do(func() {
		_AVSpeechSynthesizerClass = AVSpeechSynthesizerClass{class: objc.GetClass("AVSpeechSynthesizer")}
	})
	return _AVSpeechSynthesizerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVSpeechSynthesizerClass returns the class object for AVSpeechSynthesizer.
func GetAVSpeechSynthesizerClass() AVSpeechSynthesizerClass {
	return getAVSpeechSynthesizerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVSpeechSynthesizerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVSpeechSynthesizerClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVSpeechSynthesizer extends [publicapi.AVSpeechSynthesizer] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVSpeechSynthesizer{AVSpeechSynthesizer: x}
//
// # Methods
//
//   - [AVSpeechSynthesizer._configureCoreSynthesizer]
//   - [AVSpeechSynthesizer.ConfigureCoreSynthesizer]
//   - [AVSpeechSynthesizer.CanConfigureCoreSynthesizer]
//   - [AVSpeechSynthesizer.AudioQueueFlags]
//   - [AVSpeechSynthesizer.SetActiveOptions]
//   - [AVSpeechSynthesizer.SetAudioQueueFlags]
//   - [AVSpeechSynthesizer.SetSetActiveOptions]
//   - [AVSpeechSynthesizer.AudioDeviceId]
//   - [AVSpeechSynthesizer.SetAudioDeviceId]
//   - [AVSpeechSynthesizer.CoreSynthesizer]
//   - [AVSpeechSynthesizer.ExistingCoreSynthesizer]
//   - [AVSpeechSynthesizer.IsInternalSynth]
//   - [AVSpeechSynthesizer.SetIsInternalSynth]
type AVSpeechSynthesizer struct {
	publicapi.AVSpeechSynthesizer
}

var _ publicapi.IAVSpeechSynthesizer = AVSpeechSynthesizer{}

func (a AVSpeechSynthesizer) _configureCoreSynthesizer(synthesizer objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("_configureCoreSynthesizer:"), synthesizer)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConfigureCoreSynthesizer is an exported wrapper for the private method _configureCoreSynthesizer.
func (a AVSpeechSynthesizer) ConfigureCoreSynthesizer(synthesizer objectivec.IObject) error {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_configureCoreSynthesizer:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configureCoreSynthesizer:"}
		return err
	}
	a._configureCoreSynthesizer(synthesizer)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConfigureCoreSynthesizer reports whether the receiver responds to the private selector _configureCoreSynthesizer:.
func (a AVSpeechSynthesizer) CanConfigureCoreSynthesizer() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_configureCoreSynthesizer:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) AudioQueueFlags() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("audioQueueFlags"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetActiveOptions() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("setActiveOptions"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetAudioQueueFlags(flags uint32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAudioQueueFlags:"), flags)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetSetActiveOptions(options uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSetActiveOptions:"), options)
}

func (_AVSpeechSynthesizerClass AVSpeechSynthesizerClass) _supportsSpeakingWithPersonalVoices() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVSpeechSynthesizerClass.class), objc.Sel("_supportsSpeakingWithPersonalVoices"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SupportsSpeakingWithPersonalVoices is an exported wrapper for the private method _supportsSpeakingWithPersonalVoices.
func (_AVSpeechSynthesizerClass AVSpeechSynthesizerClass) SupportsSpeakingWithPersonalVoices() (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_AVSpeechSynthesizerClass.class), objc.Sel("_supportsSpeakingWithPersonalVoices")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_supportsSpeakingWithPersonalVoices"}
		return false, err
	}
	return _AVSpeechSynthesizerClass._supportsSpeakingWithPersonalVoices(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSupportsSpeakingWithPersonalVoices reports whether the receiver responds to the private selector _supportsSpeakingWithPersonalVoices.
func (_AVSpeechSynthesizerClass AVSpeechSynthesizerClass) CanSupportsSpeakingWithPersonalVoices() bool {
	return objc.RespondsToSelector(objc.ID(_AVSpeechSynthesizerClass.class), objc.Sel("_supportsSpeakingWithPersonalVoices"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesizerClass AVSpeechSynthesizerClass) IsSoftAppUsageProtectionDisabled() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVSpeechSynthesizerClass.class), objc.Sel("isSoftAppUsageProtectionDisabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) AudioDeviceId() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("audioDeviceId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetAudioDeviceId(value uint32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAudioDeviceId:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) CoreSynthesizer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("coreSynthesizer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) ExistingCoreSynthesizer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("existingCoreSynthesizer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) IsInternalSynth() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isInternalSynth"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetIsInternalSynth(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsInternalSynth:"), value)
}

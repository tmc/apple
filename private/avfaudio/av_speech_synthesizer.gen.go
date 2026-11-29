// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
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
//   - [AVSpeechSynthesizer._applyWebKitBehaviors]
//   - [AVSpeechSynthesizer.ApplyWebKitBehaviors]
//   - [AVSpeechSynthesizer.CanApplyWebKitBehaviors]
//   - [AVSpeechSynthesizer._convertBoundary]
//   - [AVSpeechSynthesizer.ConvertBoundary]
//   - [AVSpeechSynthesizer.CanConvertBoundary]
//   - [AVSpeechSynthesizer._enqueueNextJob]
//   - [AVSpeechSynthesizer.EnqueueNextJob]
//   - [AVSpeechSynthesizer.CanEnqueueNextJob]
//   - [AVSpeechSynthesizer._handleSpeechDoneSuccessful]
//   - [AVSpeechSynthesizer.HandleSpeechDoneSuccessful]
//   - [AVSpeechSynthesizer.CanHandleSpeechDoneSuccessful]
//   - [AVSpeechSynthesizer._speakUtterance]
//   - [AVSpeechSynthesizer.CanSpeakUtterance]
//   - [AVSpeechSynthesizer.AudioQueueFlags]
//   - [AVSpeechSynthesizer.CoreSynth]
//   - [AVSpeechSynthesizer.IsInAudioInterruption]
//   - [AVSpeechSynthesizer.ProcessSpeechJobFinishedSuccessful]
//   - [AVSpeechSynthesizer.SetActiveOptions]
//   - [AVSpeechSynthesizer.SetAudioQueueFlags]
//   - [AVSpeechSynthesizer.SetAudioSessionInactiveTimeout]
//   - [AVSpeechSynthesizer.SetSetActiveOptions]
//   - [AVSpeechSynthesizer.SetSkipLuthorRules]
//   - [AVSpeechSynthesizer.SetSupportsAccurateWordCallbacks]
//   - [AVSpeechSynthesizer.SkipLuthorRules]
//   - [AVSpeechSynthesizer.SpeechManager]
//   - [AVSpeechSynthesizer.SpeechQueue]
//   - [AVSpeechSynthesizer.SupportsAccurateWordCallbacks]
//   - [AVSpeechSynthesizer.AudioDeviceId]
//   - [AVSpeechSynthesizer.SetAudioDeviceId]
//   - [AVSpeechSynthesizer.DetectSSMLAndModifyUtterances]
//   - [AVSpeechSynthesizer.SetDetectSSMLAndModifyUtterances]
//   - [AVSpeechSynthesizer.InflightUtterance]
//   - [AVSpeechSynthesizer.SetInflightUtterance]
//   - [AVSpeechSynthesizer.InitializedWebKitUsage]
//   - [AVSpeechSynthesizer.SetInitializedWebKitUsage]
//   - [AVSpeechSynthesizer.IsInternalSynth]
//   - [AVSpeechSynthesizer.SetIsInternalSynth]
//   - [AVSpeechSynthesizer.SpeechSource]
//   - [AVSpeechSynthesizer.SetSpeechSource]
type AVSpeechSynthesizer struct {
	publicapi.AVSpeechSynthesizer
}

var _ publicapi.IAVSpeechSynthesizer = AVSpeechSynthesizer{}

func (a AVSpeechSynthesizer) _applyWebKitBehaviors() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("_applyWebKitBehaviors"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ApplyWebKitBehaviors is an exported wrapper for the private method _applyWebKitBehaviors.
func (a AVSpeechSynthesizer) ApplyWebKitBehaviors() error {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_applyWebKitBehaviors")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_applyWebKitBehaviors"}
		return err
	}
	a._applyWebKitBehaviors()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanApplyWebKitBehaviors reports whether the receiver responds to the private selector _applyWebKitBehaviors.
func (a AVSpeechSynthesizer) CanApplyWebKitBehaviors() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_applyWebKitBehaviors"))
}
func (a AVSpeechSynthesizer) _convertBoundary(boundary int64) int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("_convertBoundary:"), boundary)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConvertBoundary is an exported wrapper for the private method _convertBoundary.
func (a AVSpeechSynthesizer) ConvertBoundary(boundary int64) (int64, error) {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_convertBoundary:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_convertBoundary:"}
		return 0, err
	}
	return a._convertBoundary(boundary), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConvertBoundary reports whether the receiver responds to the private selector _convertBoundary:.
func (a AVSpeechSynthesizer) CanConvertBoundary() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_convertBoundary:"))
}
func (a AVSpeechSynthesizer) _enqueueNextJob() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("_enqueueNextJob"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EnqueueNextJob is an exported wrapper for the private method _enqueueNextJob.
func (a AVSpeechSynthesizer) EnqueueNextJob() error {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_enqueueNextJob")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enqueueNextJob"}
		return err
	}
	a._enqueueNextJob()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanEnqueueNextJob reports whether the receiver responds to the private selector _enqueueNextJob.
func (a AVSpeechSynthesizer) CanEnqueueNextJob() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_enqueueNextJob"))
}
func (a AVSpeechSynthesizer) _handleSpeechDoneSuccessful(done objectivec.IObject, successful bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("_handleSpeechDone:successful:"), done, successful)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HandleSpeechDoneSuccessful is an exported wrapper for the private method _handleSpeechDoneSuccessful.
func (a AVSpeechSynthesizer) HandleSpeechDoneSuccessful(done objectivec.IObject, successful bool) error {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_handleSpeechDone:successful:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleSpeechDone:successful:"}
		return err
	}
	a._handleSpeechDoneSuccessful(done, successful)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHandleSpeechDoneSuccessful reports whether the receiver responds to the private selector _handleSpeechDone:successful:.
func (a AVSpeechSynthesizer) CanHandleSpeechDoneSuccessful() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_handleSpeechDone:successful:"))
}
func (a AVSpeechSynthesizer) _speakUtterance(utterance objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("_speakUtterance:"), utterance)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSpeakUtterance reports whether the receiver responds to the private selector _speakUtterance:.
func (a AVSpeechSynthesizer) CanSpeakUtterance() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_speakUtterance:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) AudioQueueFlags() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("audioQueueFlags"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) CoreSynth() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("coreSynth"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) IsInAudioInterruption() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isInAudioInterruption"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) ProcessSpeechJobFinishedSuccessful(finished objectivec.IObject, successful bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("processSpeechJobFinished:successful:"), finished, successful)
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
func (a AVSpeechSynthesizer) SetAudioSessionInactiveTimeout(timeout float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAudioSessionInactiveTimeout:"), timeout)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetSetActiveOptions(options uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSetActiveOptions:"), options)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetSkipLuthorRules(rules objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSkipLuthorRules:"), rules)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetSupportsAccurateWordCallbacks(callbacks objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSupportsAccurateWordCallbacks:"), callbacks)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SkipLuthorRules() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("skipLuthorRules"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SpeechManager() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("speechManager"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SpeechQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("speechQueue"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SupportsAccurateWordCallbacks() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("supportsAccurateWordCallbacks"))
	return objectivec.Object{ID: rv}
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
func (a AVSpeechSynthesizer) DetectSSMLAndModifyUtterances() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("detectSSMLAndModifyUtterances"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetDetectSSMLAndModifyUtterances(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setDetectSSMLAndModifyUtterances:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) InflightUtterance() publicapi.IAVSpeechUtterance {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("inflightUtterance"))
	return publicapi.AVSpeechUtteranceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetInflightUtterance(value publicapi.IAVSpeechUtterance) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setInflightUtterance:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) InitializedWebKitUsage() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("initializedWebKitUsage"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetInitializedWebKitUsage(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setInitializedWebKitUsage:"), value)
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

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SpeechSource() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("speechSource"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesizer) SetSpeechSource(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSpeechSource:"), objc.String(value))
}

// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/texttospeech"
)

// The class instance for the [AVSpeechUtterance] class.
var (
	_AVSpeechUtteranceClass     AVSpeechUtteranceClass
	_AVSpeechUtteranceClassOnce sync.Once
)

func getAVSpeechUtteranceClass() AVSpeechUtteranceClass {
	_AVSpeechUtteranceClassOnce.Do(func() {
		_AVSpeechUtteranceClass = AVSpeechUtteranceClass{class: objc.GetClass("AVSpeechUtterance")}
	})
	return _AVSpeechUtteranceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVSpeechUtteranceClass returns the class object for AVSpeechUtterance.
func GetAVSpeechUtteranceClass() AVSpeechUtteranceClass {
	return getAVSpeechUtteranceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVSpeechUtteranceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVSpeechUtteranceClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVSpeechUtterance extends [publicapi.AVSpeechUtterance] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVSpeechUtterance{AVSpeechUtterance: x}
//
// # Methods
//
//   - [AVSpeechUtterance.AudioBufferCallback]
//   - [AVSpeechUtterance.MarkerCallback]
//   - [AVSpeechUtterance.PrefersAssistiveTechnologyExceptions]
//   - [AVSpeechUtterance.ProcessEmoticons]
//   - [AVSpeechUtterance.SetAudioBufferCallback]
//   - [AVSpeechUtterance.SetMarkerCallback]
//   - [AVSpeechUtterance.SetPrefersAssistiveTechnologyExceptions]
//   - [AVSpeechUtterance.SetProcessEmoticons]
//   - [AVSpeechUtterance.SetSsmlRepresentation]
//   - [AVSpeechUtterance.SetVoiceSelection]
//   - [AVSpeechUtterance.SsmlRepresentation]
//   - [AVSpeechUtterance.VoiceSelection]
//   - [AVSpeechUtterance.Action]
//   - [AVSpeechUtterance.SetAction]
//   - [AVSpeechUtterance.SetAttributedSpeechString]
//   - [AVSpeechUtterance.SetSpeechString]
//   - [AVSpeechUtterance.SetAudioBufferCallbackSync]
//   - [AVSpeechUtterance.SetMarkerCallbackSync]
type AVSpeechUtterance struct {
	publicapi.AVSpeechUtterance
}

var _ publicapi.IAVSpeechUtterance = AVSpeechUtterance{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) AudioBufferCallback() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("audioBufferCallback"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) MarkerCallback() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("markerCallback"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) PrefersAssistiveTechnologyExceptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("prefersAssistiveTechnologyExceptions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) ProcessEmoticons() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("processEmoticons"))
	return rv
}

var _avspeechutterance_setaudiobuffercallback_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetAudioBufferCallback(callback VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAudioBufferCallback:"), _block0)
}

var _avspeechutterance_setmarkercallback_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetMarkerCallback(callback VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMarkerCallback:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetPrefersAssistiveTechnologyExceptions(exceptions objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setPrefersAssistiveTechnologyExceptions:"), exceptions)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetProcessEmoticons(emoticons bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setProcessEmoticons:"), emoticons)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetSsmlRepresentation(representation objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSsmlRepresentation:"), representation)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetVoiceSelection(selection objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVoiceSelection:"), selection)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SsmlRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("ssmlRepresentation"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) VoiceSelection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("voiceSelection"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechUtteranceClass AVSpeechUtteranceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVSpeechUtteranceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechUtteranceClass AVSpeechUtteranceClass) TransformUtteranceBasedOnSSMLIfDetected(detected objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_AVSpeechUtteranceClass.class), objc.Sel("transformUtteranceBasedOnSSMLIfDetected:"), detected)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) Action() texttospeech.TTSSpeechAction {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("action"))
	return texttospeech.TTSSpeechActionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetAction(value texttospeech.TTSSpeechAction) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAction:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetAttributedSpeechString(value foundation.NSAttributedString) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAttributedSpeechString:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechUtterance) SetSpeechString(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSpeechString:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAudioBufferCallbackSync is a synchronous wrapper around [AVSpeechUtterance.SetAudioBufferCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVSpeechUtterance) SetAudioBufferCallbackSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	a.SetAudioBufferCallback(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetMarkerCallbackSync is a synchronous wrapper around [AVSpeechUtterance.SetMarkerCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVSpeechUtterance) SetMarkerCallbackSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	a.SetMarkerCallback(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

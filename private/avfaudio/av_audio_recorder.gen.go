// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioRecorder extends [publicapi.AVAudioRecorder] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioRecorder{AVAudioRecorder: x}
//
// # Methods
//
//   - [AVAudioRecorder.AutoreleaseDelegate]
//   - [AVAudioRecorder.BaseInit]
//   - [AVAudioRecorder.FinishedRecording]
//   - [AVAudioRecorder.InstantaneousMetering]
//   - [AVAudioRecorder.PrivCommonCleanup]
//   - [AVAudioRecorder.PrivRemoveSessionPropertyListeners]
//   - [AVAudioRecorder.PrivSetDelegate]
//   - [AVAudioRecorder.SetInstantaneousMetering]
type AVAudioRecorder struct {
	publicapi.AVAudioRecorder
}

var _ publicapi.IAVAudioRecorder = AVAudioRecorder{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) AutoreleaseDelegate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("autoreleaseDelegate"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) BaseInit() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("baseInit"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) FinishedRecording(recording objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("finishedRecording:"), recording)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) InstantaneousMetering() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("instantaneousMetering"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) PrivCommonCleanup() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("privCommonCleanup"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) PrivRemoveSessionPropertyListeners() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("privRemoveSessionPropertyListeners"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) PrivSetDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("privSetDelegate:"), delegate)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioRecorder) SetInstantaneousMetering(metering bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setInstantaneousMetering:"), metering)
}

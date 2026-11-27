// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioSequencer extends [publicapi.AVAudioSequencer] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioSequencer{AVAudioSequencer: x}
//
// # Methods
//
//   - [AVAudioSequencer.CleanTracks]
//   - [AVAudioSequencer.GetTempoTrack]
//   - [AVAudioSequencer.NumberOfTracks]
//   - [AVAudioSequencer.SetTempoTrack]
//   - [AVAudioSequencer.SetTrackArray]
//   - [AVAudioSequencer.SetupTrackArray]
//   - [AVAudioSequencer.SetupTracks]
//   - [AVAudioSequencer.TrackArray]
//   - [AVAudioSequencer.InitWithImpl]
type AVAudioSequencer struct {
	publicapi.AVAudioSequencer
}

var _ publicapi.IAVAudioSequencer = AVAudioSequencer{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) CleanTracks() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("cleanTracks"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) GetTempoTrack() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("getTempoTrack"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) NumberOfTracks() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("numberOfTracks"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) SetTempoTrack(track objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setTempoTrack:"), track)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) SetTrackArray(array objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setTrackArray:"), array)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) SetupTrackArray() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setupTrackArray"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) SetupTracks() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setupTracks"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) TrackArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("trackArray"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSequencer) InitWithImpl(impl unsafe.Pointer) publicapi.AVAudioSequencer {
	rv := objc.SendIfResponds[publicapi.AVAudioSequencer](a.ID, objc.Sel("initWithImpl:"), impl)
	return rv
}

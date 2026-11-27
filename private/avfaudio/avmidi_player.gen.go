// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVMIDIPlayer extends [publicapi.AVMIDIPlayer] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVMIDIPlayer{AVMIDIPlayer: x}
//
// # Methods
//
//   - [AVMIDIPlayer.BeatsForHostTime]
//   - [AVMIDIPlayer.DestroyBase]
//   - [AVMIDIPlayer.HostTimeForBeats]
//   - [AVMIDIPlayer.InitBase]
type AVMIDIPlayer struct {
	publicapi.AVMIDIPlayer
}

var _ publicapi.IAVMIDIPlayer = AVMIDIPlayer{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIPlayer) BeatsForHostTime(time uint64) float64 {
	rv := objc.SendIfResponds[float64](a.ID, objc.Sel("beatsForHostTime:"), time)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIPlayer) DestroyBase() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("destroyBase"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIPlayer) HostTimeForBeats(beats float64) uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hostTimeForBeats:"), beats)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIPlayer) InitBase() publicapi.AVMIDIPlayer {
	rv := objc.SendIfResponds[publicapi.AVMIDIPlayer](a.ID, objc.Sel("initBase"))
	return rv
}

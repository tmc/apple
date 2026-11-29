// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnitMIDIInstrument extends [publicapi.AVAudioUnitMIDIInstrument] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioUnitMIDIInstrument{AVAudioUnitMIDIInstrument: x}
//
// # Methods
//
//   - [AVAudioUnitMIDIInstrument.Hash]
//   - [AVAudioUnitMIDIInstrument.Superclass]
type AVAudioUnitMIDIInstrument struct {
	publicapi.AVAudioUnitMIDIInstrument
}

var _ publicapi.IAVAudioUnitMIDIInstrument = AVAudioUnitMIDIInstrument{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitMIDIInstrument) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitMIDIInstrument) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

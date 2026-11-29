// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioMixingDestination extends [publicapi.AVAudioMixingDestination] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioMixingDestination{AVAudioMixingDestination: x}
//
// # Methods
//
//   - [AVAudioMixingDestination.Hash]
//   - [AVAudioMixingDestination.Superclass]
type AVAudioMixingDestination struct {
	publicapi.AVAudioMixingDestination
}

var _ publicapi.IAVAudioMixingDestination = AVAudioMixingDestination{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioMixingDestination) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioMixingDestination) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

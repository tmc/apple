// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnitGenerator extends [publicapi.AVAudioUnitGenerator] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioUnitGenerator{AVAudioUnitGenerator: x}
//
// # Methods
//
//   - [AVAudioUnitGenerator.Hash]
//   - [AVAudioUnitGenerator.Superclass]
type AVAudioUnitGenerator struct {
	publicapi.AVAudioUnitGenerator
}

var _ publicapi.IAVAudioUnitGenerator = AVAudioUnitGenerator{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitGenerator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitGenerator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

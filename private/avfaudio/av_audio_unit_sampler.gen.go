// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnitSampler extends [publicapi.AVAudioUnitSampler] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioUnitSampler{AVAudioUnitSampler: x}
//
// # Methods
//
//   - [AVAudioUnitSampler.MasterGain]
//   - [AVAudioUnitSampler.SetMasterGain]
type AVAudioUnitSampler struct {
	publicapi.AVAudioUnitSampler
}

var _ publicapi.IAVAudioUnitSampler = AVAudioUnitSampler{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitSampler) MasterGain() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("masterGain"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitSampler) SetMasterGain(value float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMasterGain:"), value)
}

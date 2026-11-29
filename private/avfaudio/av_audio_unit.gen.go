// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnit extends [publicapi.AVAudioUnit] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioUnit{AVAudioUnit: x}
//
// # Methods
//
//   - [AVAudioUnit.SetValueForParam]
//   - [AVAudioUnit.ValueForParam]
type AVAudioUnit struct {
	publicapi.AVAudioUnit
}

var _ publicapi.IAVAudioUnit = AVAudioUnit{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnit) SetValueForParam(value float32, param uint32) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setValue:forParam:"), value, param)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnit) ValueForParam(param uint32) float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("valueForParam:"), param)
	return rv
}

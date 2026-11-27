// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioSessionCapability extends [publicapi.AVAudioSessionCapability] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioSessionCapability{AVAudioSessionCapability: x}
//
// # Methods
//
//   - [AVAudioSessionCapability.InitWithIsSupportedIsEnabled]
type AVAudioSessionCapability struct {
	publicapi.AVAudioSessionCapability
}

var _ publicapi.IAVAudioSessionCapability = AVAudioSessionCapability{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSessionCapability) InitWithIsSupportedIsEnabled(supported bool, enabled bool) publicapi.AVAudioSessionCapability {
	rv := objc.SendIfResponds[publicapi.AVAudioSessionCapability](a.ID, objc.Sel("initWithIsSupported:isEnabled:"), supported, enabled)
	return rv
}

// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioEnvironmentDistanceAttenuationParameters extends [publicapi.AVAudioEnvironmentDistanceAttenuationParameters] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioEnvironmentDistanceAttenuationParameters{AVAudioEnvironmentDistanceAttenuationParameters: x}
//
// # Methods
//
//   - [AVAudioEnvironmentDistanceAttenuationParameters.InitWithEnvironment]
type AVAudioEnvironmentDistanceAttenuationParameters struct {
	publicapi.AVAudioEnvironmentDistanceAttenuationParameters
}

var _ publicapi.IAVAudioEnvironmentDistanceAttenuationParameters = AVAudioEnvironmentDistanceAttenuationParameters{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEnvironmentDistanceAttenuationParameters) InitWithEnvironment(environment unsafe.Pointer) publicapi.AVAudioEnvironmentDistanceAttenuationParameters {
	rv := objc.SendIfResponds[publicapi.AVAudioEnvironmentDistanceAttenuationParameters](a.ID, objc.Sel("initWithEnvironment:"), environment)
	return rv
}

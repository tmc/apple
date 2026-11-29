// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioEnvironmentReverbParameters extends [publicapi.AVAudioEnvironmentReverbParameters] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioEnvironmentReverbParameters{AVAudioEnvironmentReverbParameters: x}
//
// # Methods
//
//   - [AVAudioEnvironmentReverbParameters.InitWithEnvironment]
type AVAudioEnvironmentReverbParameters struct {
	publicapi.AVAudioEnvironmentReverbParameters
}

var _ publicapi.IAVAudioEnvironmentReverbParameters = AVAudioEnvironmentReverbParameters{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEnvironmentReverbParameters) InitWithEnvironment(environment unsafe.Pointer) publicapi.AVAudioEnvironmentReverbParameters {
	rv := objc.SendIfResponds[publicapi.AVAudioEnvironmentReverbParameters](a.ID, objc.Sel("initWithEnvironment:"), environment)
	return rv
}

// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioPlayer extends [publicapi.AVAudioPlayer] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioPlayer{AVAudioPlayer: x}
//
// # Methods
//
//   - [AVAudioPlayer.STSLabel]
//   - [AVAudioPlayer.AutoreleaseDelegate]
//   - [AVAudioPlayer.DecodeError]
//   - [AVAudioPlayer.FinishedPlaying]
//   - [AVAudioPlayer.Impl]
//   - [AVAudioPlayer.MixToUplink]
//   - [AVAudioPlayer.PrivRemoveSessionListener]
//   - [AVAudioPlayer.SetMixToUplink]
//   - [AVAudioPlayer.SetSTSLabel]
//   - [AVAudioPlayer.SetUseInjectionDevice]
//   - [AVAudioPlayer.UseInjectionDevice]
//   - [AVAudioPlayer.InitBase]
type AVAudioPlayer struct {
	publicapi.AVAudioPlayer
}

var _ publicapi.IAVAudioPlayer = AVAudioPlayer{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) STSLabel() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("STSLabel"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) AutoreleaseDelegate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("autoreleaseDelegate"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) DecodeError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("decodeError:"), error_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) FinishedPlaying(playing objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("finishedPlaying:"), playing)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) Impl() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("impl"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) MixToUplink() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("mixToUplink"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) PrivRemoveSessionListener() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("privRemoveSessionListener"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) SetMixToUplink(uplink bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMixToUplink:"), uplink)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) SetSTSLabel(sTSLabel objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSTSLabel:"), sTSLabel)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) SetUseInjectionDevice(device bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setUseInjectionDevice:"), device)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) UseInjectionDevice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("useInjectionDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayer) InitBase() publicapi.AVAudioPlayer {
	rv := objc.SendIfResponds[publicapi.AVAudioPlayer](a.ID, objc.Sel("initBase"))
	return rv
}

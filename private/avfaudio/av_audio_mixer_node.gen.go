// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioMixerNode extends [publicapi.AVAudioMixerNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioMixerNode{AVAudioMixerNode: x}
//
// # Methods
//
//   - [AVAudioMixerNode.InputConnected]
//   - [AVAudioMixerNode.SetInputPanBus]
//   - [AVAudioMixerNode.SetInputVolumeBus]
//   - [AVAudioMixerNode.Hash]
//   - [AVAudioMixerNode.Superclass]
type AVAudioMixerNode struct {
	publicapi.AVAudioMixerNode
}

var _ publicapi.IAVAudioMixerNode = AVAudioMixerNode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioMixerNode) InputConnected(connected uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("inputConnected:"), connected)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioMixerNode) SetInputPanBus(pan float32, bus uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setInputPan:bus:"), pan, bus)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioMixerNode) SetInputVolumeBus(volume float32, bus uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setInputVolume:bus:"), volume, bus)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioMixerNode) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioMixerNode) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

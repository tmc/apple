// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioInputNode extends [publicapi.AVAudioInputNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioInputNode{AVAudioInputNode: x}
//
// # Methods
//
//   - [AVAudioInputNode.Hash]
//   - [AVAudioInputNode.Superclass]
type AVAudioInputNode struct {
	publicapi.AVAudioInputNode
}

var _ publicapi.IAVAudioInputNode = AVAudioInputNode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioInputNode) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioInputNode) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

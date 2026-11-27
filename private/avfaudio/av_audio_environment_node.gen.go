// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioEnvironmentNode extends [publicapi.AVAudioEnvironmentNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioEnvironmentNode{AVAudioEnvironmentNode: x}
//
// # Methods
//
//   - [AVAudioEnvironmentNode.Hash]
//   - [AVAudioEnvironmentNode.Superclass]
type AVAudioEnvironmentNode struct {
	publicapi.AVAudioEnvironmentNode
}

var _ publicapi.IAVAudioEnvironmentNode = AVAudioEnvironmentNode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEnvironmentNode) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEnvironmentNode) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioOutputNode extends [publicapi.AVAudioOutputNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioOutputNode{AVAudioOutputNode: x}
//
// # Methods
//
//   - [AVAudioOutputNode.ManualRenderingFormat]
//   - [AVAudioOutputNode.ManualRenderingMaximumFrameCount]
//   - [AVAudioOutputNode.SetManualRenderingPCMFormatMaximumFrameCount]
type AVAudioOutputNode struct {
	publicapi.AVAudioOutputNode
}

var _ publicapi.IAVAudioOutputNode = AVAudioOutputNode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioOutputNode) ManualRenderingFormat() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("manualRenderingFormat"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioOutputNode) ManualRenderingMaximumFrameCount() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("manualRenderingMaximumFrameCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioOutputNode) SetManualRenderingPCMFormatMaximumFrameCount(pCMFormat objectivec.IObject, count uint32) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setManualRenderingPCMFormat:maximumFrameCount:"), pCMFormat, count)
	return rv
}

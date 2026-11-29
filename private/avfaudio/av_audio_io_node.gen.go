// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioIONode extends [publicapi.AVAudioIONode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioIONode{AVAudioIONode: x}
//
// # Methods
//
//   - [AVAudioIONode.EnableManualRenderingModeIsInput]
//   - [AVAudioIONode.EnableRealtimeRenderingModeWithIOUnitIsInputForceIOUnitReset]
//   - [AVAudioIONode.IsInManualRenderingMode]
//   - [AVAudioIONode.ManualRenderingMode]
//   - [AVAudioIONode.InitWithIOUnitIsInput]
type AVAudioIONode struct {
	publicapi.AVAudioIONode
}

var _ publicapi.IAVAudioIONode = AVAudioIONode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioIONode) EnableManualRenderingModeIsInput(mode int64, input bool) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("enableManualRenderingMode:isInput:"), mode, input)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioIONode) EnableRealtimeRenderingModeWithIOUnitIsInputForceIOUnitReset(iOUnit unsafe.Pointer, input bool, reset bool) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("enableRealtimeRenderingModeWithIOUnit:isInput:forceIOUnitReset:"), iOUnit, input, reset)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioIONode) IsInManualRenderingMode() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isInManualRenderingMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioIONode) ManualRenderingMode() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("manualRenderingMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioIONode) InitWithIOUnitIsInput(iOUnit unsafe.Pointer, input bool) publicapi.AVAudioIONode {
	rv := objc.SendIfResponds[publicapi.AVAudioIONode](a.ID, objc.Sel("initWithIOUnit:isInput:"), iOUnit, input)
	return rv
}

// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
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
//   - [AVAudioInputNode.SetRealtimeSafeManualRenderingInputPCMFormatInputBlock]
//   - [AVAudioInputNode.Hash]
//   - [AVAudioInputNode.Superclass]
//   - [AVAudioInputNode.SetRealtimeSafeManualRenderingInputPCMFormatInputBlockSync]
type AVAudioInputNode struct {
	publicapi.AVAudioInputNode
}

var _ publicapi.IAVAudioInputNode = AVAudioInputNode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioInputNode) SetRealtimeSafeManualRenderingInputPCMFormatInputBlock(pCMFormat objectivec.IObject, block VoidHandler) bool {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setRealtimeSafeManualRenderingInputPCMFormat:inputBlock:"), pCMFormat, _block1)
	return rv
}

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

// SPI: undocumented; may change or disappear between OS releases.
//
// SetRealtimeSafeManualRenderingInputPCMFormatInputBlockSync is a synchronous wrapper around [AVAudioInputNode.SetRealtimeSafeManualRenderingInputPCMFormatInputBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioInputNode) SetRealtimeSafeManualRenderingInputPCMFormatInputBlockSync(ctx context.Context, pCMFormat objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	a.SetRealtimeSafeManualRenderingInputPCMFormatInputBlock(pCMFormat, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

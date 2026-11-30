// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioSourceNode] class.
var (
	_AVAudioSourceNodeClass     AVAudioSourceNodeClass
	_AVAudioSourceNodeClassOnce sync.Once
)

func getAVAudioSourceNodeClass() AVAudioSourceNodeClass {
	_AVAudioSourceNodeClassOnce.Do(func() {
		_AVAudioSourceNodeClass = AVAudioSourceNodeClass{class: objc.GetClass("AVAudioSourceNode")}
	})
	return _AVAudioSourceNodeClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioSourceNodeClass returns the class object for AVAudioSourceNode.
func GetAVAudioSourceNodeClass() AVAudioSourceNodeClass {
	return getAVAudioSourceNodeClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioSourceNodeClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioSourceNodeClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioSourceNode extends [publicapi.AVAudioSourceNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioSourceNode{AVAudioSourceNode: x}
//
// # Methods
//
//   - [AVAudioSourceNode.InitWithFormatRealtimeSafeRenderBlock]
//   - [AVAudioSourceNode.InitWithRealtimeSafeRenderBlock]
//   - [AVAudioSourceNode.Hash]
//   - [AVAudioSourceNode.Superclass]
//   - [AVAudioSourceNode.InitWithFormatRealtimeSafeRenderBlockSync]
//   - [AVAudioSourceNode.InitWithRealtimeSafeRenderBlockSync]
type AVAudioSourceNode struct {
	publicapi.AVAudioSourceNode
}

var _ publicapi.IAVAudioSourceNode = AVAudioSourceNode{}

var _avaudiosourcenode_initwithformat_realtimesaferenderblock_p1_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSourceNode) InitWithFormatRealtimeSafeRenderBlock(format objectivec.IObject, block VoidHandler) publicapi.AVAudioSourceNode {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[publicapi.AVAudioSourceNode](a.ID, objc.Sel("initWithFormat:realtimeSafeRenderBlock:"), format, _block1)
	return rv
}

var _avaudiosourcenode_initwithrealtimesaferenderblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSourceNode) InitWithRealtimeSafeRenderBlock(block VoidHandler) publicapi.AVAudioSourceNode {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[publicapi.AVAudioSourceNode](a.ID, objc.Sel("initWithRealtimeSafeRenderBlock:"), _block0)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioSourceNodeClass AVAudioSourceNodeClass) PullInputBlockFromRealtimeSafeRenderBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVAudioSourceNodeClass.class), objc.Sel("pullInputBlockFromRealtimeSafeRenderBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioSourceNodeClass AVAudioSourceNodeClass) PullInputBlockFromRenderBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVAudioSourceNodeClass.class), objc.Sel("pullInputBlockFromRenderBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSourceNode) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSourceNode) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithFormatRealtimeSafeRenderBlockSync is a synchronous wrapper around [AVAudioSourceNode.InitWithFormatRealtimeSafeRenderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioSourceNode) InitWithFormatRealtimeSafeRenderBlockSync(ctx context.Context, format objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.InitWithFormatRealtimeSafeRenderBlock(format, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithRealtimeSafeRenderBlockSync is a synchronous wrapper around [AVAudioSourceNode.InitWithRealtimeSafeRenderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioSourceNode) InitWithRealtimeSafeRenderBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.InitWithRealtimeSafeRenderBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PullInputBlockFromRealtimeSafeRenderBlockSync is a synchronous wrapper around [AVAudioSourceNode.PullInputBlockFromRealtimeSafeRenderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVAudioSourceNodeClass) PullInputBlockFromRealtimeSafeRenderBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	ac.PullInputBlockFromRealtimeSafeRenderBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PullInputBlockFromRenderBlockSync is a synchronous wrapper around [AVAudioSourceNode.PullInputBlockFromRenderBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVAudioSourceNodeClass) PullInputBlockFromRenderBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	ac.PullInputBlockFromRenderBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

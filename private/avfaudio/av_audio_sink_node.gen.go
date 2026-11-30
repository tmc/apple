// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVAudioSinkNode] class.
var (
	_AVAudioSinkNodeClass     AVAudioSinkNodeClass
	_AVAudioSinkNodeClassOnce sync.Once
)

func getAVAudioSinkNodeClass() AVAudioSinkNodeClass {
	_AVAudioSinkNodeClassOnce.Do(func() {
		_AVAudioSinkNodeClass = AVAudioSinkNodeClass{class: objc.GetClass("AVAudioSinkNode")}
	})
	return _AVAudioSinkNodeClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioSinkNodeClass returns the class object for AVAudioSinkNode.
func GetAVAudioSinkNodeClass() AVAudioSinkNodeClass {
	return getAVAudioSinkNodeClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioSinkNodeClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioSinkNodeClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioSinkNode extends [publicapi.AVAudioSinkNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioSinkNode{AVAudioSinkNode: x}
//
// # Methods
//
//   - [AVAudioSinkNode.InitWithRealtimeSafeReceiverBlock]
//   - [AVAudioSinkNode.InitWithRealtimeSafeReceiverBlockSync]
type AVAudioSinkNode struct {
	publicapi.AVAudioSinkNode
}

var _ publicapi.IAVAudioSinkNode = AVAudioSinkNode{}

var _avaudiosinknode_initwithrealtimesafereceiverblock_p0_key byte

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioSinkNode) InitWithRealtimeSafeReceiverBlock(block VoidHandler) publicapi.AVAudioSinkNode {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	rv := objc.SendIfResponds[publicapi.AVAudioSinkNode](a.ID, objc.Sel("initWithRealtimeSafeReceiverBlock:"), _block0)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioSinkNodeClass AVAudioSinkNodeClass) PullInputBlockFromRealtimeSafeReceiverBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVAudioSinkNodeClass.class), objc.Sel("pullInputBlockFromRealtimeSafeReceiverBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioSinkNodeClass AVAudioSinkNodeClass) PullInputBlockFromReceiverBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVAudioSinkNodeClass.class), objc.Sel("pullInputBlockFromReceiverBlock:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithRealtimeSafeReceiverBlockSync is a synchronous wrapper around [AVAudioSinkNode.InitWithRealtimeSafeReceiverBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioSinkNode) InitWithRealtimeSafeReceiverBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	a.InitWithRealtimeSafeReceiverBlock(func() {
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
// PullInputBlockFromRealtimeSafeReceiverBlockSync is a synchronous wrapper around [AVAudioSinkNode.PullInputBlockFromRealtimeSafeReceiverBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVAudioSinkNodeClass) PullInputBlockFromRealtimeSafeReceiverBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	ac.PullInputBlockFromRealtimeSafeReceiverBlock(func() {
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
// PullInputBlockFromReceiverBlockSync is a synchronous wrapper around [AVAudioSinkNode.PullInputBlockFromReceiverBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVAudioSinkNodeClass) PullInputBlockFromReceiverBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	ac.PullInputBlockFromReceiverBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

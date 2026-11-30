// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"errors"
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioPlayerNode extends [publicapi.AVAudioPlayerNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioPlayerNode{AVAudioPlayerNode: x}
//
// # Methods
//
//   - [AVAudioPlayerNode.CallLegacyCompletionHandlerForTypeLegacyHandler]
//   - [AVAudioPlayerNode.PlayAndReturnError]
//   - [AVAudioPlayerNode.PlayAtTimeError]
//   - [AVAudioPlayerNode.Hash]
//   - [AVAudioPlayerNode.Superclass]
//   - [AVAudioPlayerNode.CallLegacyCompletionHandlerForTypeLegacyHandlerSync]
type AVAudioPlayerNode struct {
	publicapi.AVAudioPlayerNode
}

var _ publicapi.IAVAudioPlayerNode = AVAudioPlayerNode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayerNode) CallLegacyCompletionHandlerForTypeLegacyHandler(type_ int64, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("callLegacyCompletionHandlerForType:legacyHandler:"), type_, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayerNode) PlayAndReturnError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("playAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("playAndReturnError: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayerNode) PlayAtTimeError(time objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("playAtTime:error:"), time, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("playAtTime:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayerNode) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPlayerNode) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](a.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CallLegacyCompletionHandlerForTypeLegacyHandlerSync is a synchronous wrapper around [AVAudioPlayerNode.CallLegacyCompletionHandlerForTypeLegacyHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioPlayerNode) CallLegacyCompletionHandlerForTypeLegacyHandlerSync(ctx context.Context, type_ int64) error {
	done := make(chan struct{}, 1)
	a.CallLegacyCompletionHandlerForTypeLegacyHandler(type_, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

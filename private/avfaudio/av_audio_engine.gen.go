// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioEngine extends [publicapi.AVAudioEngine] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioEngine{AVAudioEngine: x}
//
// # Methods
//
//   - [AVAudioEngine.ConnectMIDIToFormatBlock]
//   - [AVAudioEngine.ConnectMIDIToNodesFormatBlock]
//   - [AVAudioEngine.Implementation]
//   - [AVAudioEngine.ConnectMIDIToFormatBlockSync]
//   - [AVAudioEngine.ConnectMIDIToNodesFormatBlockSync]
type AVAudioEngine struct {
	publicapi.AVAudioEngine
}

var _ publicapi.IAVAudioEngine = AVAudioEngine{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectMIDIToFormatBlock(midi objectivec.IObject, to objectivec.IObject, format objectivec.IObject, block VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("connectMIDI:to:format:block:"), midi, to, format, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectMIDIToNodesFormatBlock(midi objectivec.IObject, nodes objectivec.IObject, format objectivec.IObject, block VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("connectMIDI:toNodes:format:block:"), midi, nodes, format, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) Implementation() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("implementation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ConnectMIDIToFormatBlockSync is a synchronous wrapper around [AVAudioEngine.ConnectMIDIToFormatBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioEngine) ConnectMIDIToFormatBlockSync(ctx context.Context, midi objectivec.IObject, to objectivec.IObject, format objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.ConnectMIDIToFormatBlock(midi, to, format, func() {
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
// ConnectMIDIToNodesFormatBlockSync is a synchronous wrapper around [AVAudioEngine.ConnectMIDIToNodesFormatBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioEngine) ConnectMIDIToNodesFormatBlockSync(ctx context.Context, midi objectivec.IObject, nodes objectivec.IObject, format objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.ConnectMIDIToNodesFormatBlock(midi, nodes, format, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

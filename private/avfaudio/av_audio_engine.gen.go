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
// AVAudioEngine extends [publicapi.AVAudioEngine] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioEngine{AVAudioEngine: x}
//
// # Methods
//
//   - [AVAudioEngine.ConnectToFormatError]
//   - [AVAudioEngine.ConnectToFromBusToBusFormatError]
//   - [AVAudioEngine.ConnectToConnectionPointsFromBusFormatError]
//   - [AVAudioEngine.ConnectMIDIToFormatBlock]
//   - [AVAudioEngine.ConnectMIDIToFormatEventListProvider]
//   - [AVAudioEngine.ConnectMIDIToNodesFormatBlock]
//   - [AVAudioEngine.ConnectMIDIToNodesFormatEventListProvider]
//   - [AVAudioEngine.Implementation]
//   - [AVAudioEngine.Lock]
//   - [AVAudioEngine.ConnectMIDIToFormatBlockSync]
//   - [AVAudioEngine.ConnectMIDIToFormatEventListProviderSync]
//   - [AVAudioEngine.ConnectMIDIToNodesFormatBlockSync]
//   - [AVAudioEngine.ConnectMIDIToNodesFormatEventListProviderSync]
type AVAudioEngine struct {
	publicapi.AVAudioEngine
}

var _ publicapi.IAVAudioEngine = AVAudioEngine{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectToFormatError(connect objectivec.IObject, to objectivec.IObject, format objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("connect:to:format:error:"), connect, to, format, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connect:to:format:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectToFromBusToBusFormatError(connect objectivec.IObject, to objectivec.IObject, bus uint64, bus2 uint64, format objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("connect:to:fromBus:toBus:format:error:"), connect, to, bus, bus2, format, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connect:to:fromBus:toBus:format:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectToConnectionPointsFromBusFormatError(connect objectivec.IObject, points objectivec.IObject, bus uint64, format objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("connect:toConnectionPoints:fromBus:format:error:"), connect, points, bus, format, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connect:toConnectionPoints:fromBus:format:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectMIDIToFormatBlock(midi objectivec.IObject, to objectivec.IObject, format objectivec.IObject, block VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("connectMIDI:to:format:block:"), midi, to, format, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectMIDIToFormatEventListProvider(midi objectivec.IObject, to objectivec.IObject, format objectivec.IObject, provider VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(provider)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("connectMIDI:to:format:eventListProvider:"), midi, to, format, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectMIDIToNodesFormatBlock(midi objectivec.IObject, nodes objectivec.IObject, format objectivec.IObject, block VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(block)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("connectMIDI:toNodes:format:block:"), midi, nodes, format, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) ConnectMIDIToNodesFormatEventListProvider(midi objectivec.IObject, nodes objectivec.IObject, format objectivec.IObject, provider VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(provider)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("connectMIDI:toNodes:format:eventListProvider:"), midi, nodes, format, _block3)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) Implementation() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("implementation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioEngine) Lock() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("lock"))
	return objectivec.Object{ID: rv}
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
// ConnectMIDIToFormatEventListProviderSync is a synchronous wrapper around [AVAudioEngine.ConnectMIDIToFormatEventListProvider].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioEngine) ConnectMIDIToFormatEventListProviderSync(ctx context.Context, midi objectivec.IObject, to objectivec.IObject, format objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.ConnectMIDIToFormatEventListProvider(midi, to, format, func() {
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

// SPI: undocumented; may change or disappear between OS releases.
//
// ConnectMIDIToNodesFormatEventListProviderSync is a synchronous wrapper around [AVAudioEngine.ConnectMIDIToNodesFormatEventListProvider].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioEngine) ConnectMIDIToNodesFormatEventListProviderSync(ctx context.Context, midi objectivec.IObject, nodes objectivec.IObject, format objectivec.IObject) error {
	done := make(chan struct{}, 1)
	a.ConnectMIDIToNodesFormatEventListProvider(midi, nodes, format, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

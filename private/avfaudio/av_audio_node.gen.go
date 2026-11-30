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
// AVAudioNode extends [publicapi.AVAudioNode] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioNode{AVAudioNode: x}
//
// # Methods
//
//   - [AVAudioNode.Clock]
//   - [AVAudioNode.DestinationForMixerBus]
//   - [AVAudioNode.DidAttachToEngine]
//   - [AVAudioNode.DidDetachFromEngineError]
//   - [AVAudioNode.InstallTapOnBusBufferSizeFormatErrorBlock]
//   - [AVAudioNode.Lock]
//   - [AVAudioNode.Obstruction]
//   - [AVAudioNode.Occlusion]
//   - [AVAudioNode.Pan]
//   - [AVAudioNode.PointSourceInHeadMode]
//   - [AVAudioNode.Rate]
//   - [AVAudioNode.RenderingAlgorithm]
//   - [AVAudioNode.ResetImpl]
//   - [AVAudioNode.ReverbBlend]
//   - [AVAudioNode.SetInputFormatForBusError]
//   - [AVAudioNode.SetNumberOfInputs]
//   - [AVAudioNode.SetNumberOfOutputs]
//   - [AVAudioNode.SetObstruction]
//   - [AVAudioNode.SetOcclusion]
//   - [AVAudioNode.SetOutputFormatForBusError]
//   - [AVAudioNode.SetPan]
//   - [AVAudioNode.SetPointSourceInHeadMode]
//   - [AVAudioNode.SetRate]
//   - [AVAudioNode.SetRenderingAlgorithm]
//   - [AVAudioNode.SetReverbBlend]
//   - [AVAudioNode.SetSourceMode]
//   - [AVAudioNode.SetVolume]
//   - [AVAudioNode.SourceMode]
//   - [AVAudioNode.Volume]
//   - [AVAudioNode.InitWithImpl]
//   - [AVAudioNode.Impl]
//   - [AVAudioNode.InstallTapOnBusBufferSizeFormatErrorBlockSync]
type AVAudioNode struct {
	publicapi.AVAudioNode
}

var _ publicapi.IAVAudioNode = AVAudioNode{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Clock() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("clock"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) DestinationForMixerBus(mixer objectivec.IObject, bus uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("destinationForMixer:bus:"), mixer, bus)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) DidAttachToEngine(engine objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("didAttachToEngine:"), engine)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) DidDetachFromEngineError(engine objectivec.IObject) error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("didDetachFromEngine:error:"), engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) InstallTapOnBusBufferSizeFormatErrorBlock(bus uint64, size uint32, format objectivec.IObject, error_ *objc.ID, block VoidHandler) bool {
	_block4, _cleanup4 := NewVoidBlock(block)
	defer _cleanup4()
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("installTapOnBus:bufferSize:format:error:block:"), bus, size, format, error_, _block4)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Lock() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("lock"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Obstruction() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("obstruction"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Occlusion() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("occlusion"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Pan() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("pan"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) PointSourceInHeadMode() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("pointSourceInHeadMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Rate() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("rate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) RenderingAlgorithm() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("renderingAlgorithm"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) ResetImpl(impl unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("resetImpl:"), impl)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) ReverbBlend() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("reverbBlend"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetInputFormatForBusError(format objectivec.IObject, bus uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setInputFormat:forBus:error:"), format, bus, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setInputFormat:forBus:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetNumberOfInputs(inputs uint32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setNumberOfInputs:"), inputs)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetNumberOfOutputs(outputs uint32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setNumberOfOutputs:"), outputs)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetObstruction(obstruction float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setObstruction:"), obstruction)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetOcclusion(occlusion float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setOcclusion:"), occlusion)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetOutputFormatForBusError(format objectivec.IObject, bus uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("setOutputFormat:forBus:error:"), format, bus, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setOutputFormat:forBus:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetPan(pan float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setPan:"), pan)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetPointSourceInHeadMode(mode int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setPointSourceInHeadMode:"), mode)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetRate(rate float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRate:"), rate)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetRenderingAlgorithm(algorithm int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setRenderingAlgorithm:"), algorithm)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetReverbBlend(blend float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setReverbBlend:"), blend)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetSourceMode(mode int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSourceMode:"), mode)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SetVolume(volume float32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVolume:"), volume)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) SourceMode() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("sourceMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Volume() float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("volume"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) InitWithImpl(impl unsafe.Pointer) publicapi.AVAudioNode {
	rv := objc.SendIfResponds[publicapi.AVAudioNode](a.ID, objc.Sel("initWithImpl:"), impl)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioNode) Impl() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("impl"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InstallTapOnBusBufferSizeFormatErrorBlockSync is a synchronous wrapper around [AVAudioNode.InstallTapOnBusBufferSizeFormatErrorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioNode) InstallTapOnBusBufferSizeFormatErrorBlockSync(ctx context.Context, bus uint64, size uint32, format objectivec.IObject, error_ *objc.ID) error {
	done := make(chan struct{}, 1)
	a.InstallTapOnBusBufferSizeFormatErrorBlock(bus, size, format, error_, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

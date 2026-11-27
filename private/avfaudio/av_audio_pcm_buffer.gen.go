// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioPCMBuffer extends [publicapi.AVAudioPCMBuffer] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioPCMBuffer{AVAudioPCMBuffer: x}
//
// # Methods
//
//   - [AVAudioPCMBuffer._initChannelPtrs]
//   - [AVAudioPCMBuffer.InitChannelPtrs]
//   - [AVAudioPCMBuffer.CanInitChannelPtrs]
//   - [AVAudioPCMBuffer.AppendDataFromBuffer]
//   - [AVAudioPCMBuffer.AppendDataFromBufferChannel]
//   - [AVAudioPCMBuffer.CalculatePower]
//   - [AVAudioPCMBuffer.CalculatePowerForFloatDataStrideFrameLength]
//   - [AVAudioPCMBuffer.SplitIntoSingleChannelBuffers]
//   - [AVAudioPCMBuffer.AveragePowerPerChannel]
//   - [AVAudioPCMBuffer.PeakPowerPerChannel]
type AVAudioPCMBuffer struct {
	publicapi.AVAudioPCMBuffer
}

var _ publicapi.IAVAudioPCMBuffer = AVAudioPCMBuffer{}

func (a AVAudioPCMBuffer) _initChannelPtrs() {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("_initChannelPtrs"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitChannelPtrs is an exported wrapper for the private method _initChannelPtrs.
func (a AVAudioPCMBuffer) InitChannelPtrs() error {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_initChannelPtrs")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initChannelPtrs"}
		return err
	}
	a._initChannelPtrs()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitChannelPtrs reports whether the receiver responds to the private selector _initChannelPtrs.
func (a AVAudioPCMBuffer) CanInitChannelPtrs() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_initChannelPtrs"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPCMBuffer) AppendDataFromBuffer(buffer objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("appendDataFromBuffer:"), buffer)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPCMBuffer) AppendDataFromBufferChannel(buffer objectivec.IObject, channel int64) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("appendDataFromBuffer:channel:"), buffer, channel)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPCMBuffer) CalculatePower(power uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("calculatePower:"), power)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPCMBuffer) CalculatePowerForFloatDataStrideFrameLength(power uint64, data *float32, stride int64, length uint32) float32 {
	rv := objc.SendIfResponds[float32](a.ID, objc.Sel("calculatePower:forFloatData:stride:frameLength:"), power, data, stride, length)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPCMBuffer) SplitIntoSingleChannelBuffers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("splitIntoSingleChannelBuffers"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPCMBuffer) AveragePowerPerChannel() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("averagePowerPerChannel"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioPCMBuffer) PeakPowerPerChannel() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("peakPowerPerChannel"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

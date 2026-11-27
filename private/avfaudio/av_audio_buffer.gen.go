// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioBuffer extends [publicapi.AVAudioBuffer] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioBuffer{AVAudioBuffer: x}
//
// # Methods
//
//   - [AVAudioBuffer.ByteCapacity]
//   - [AVAudioBuffer.ByteLength]
//   - [AVAudioBuffer.SetByteLength]
//   - [AVAudioBuffer.InitWithFormatByteCapacity]
type AVAudioBuffer struct {
	publicapi.AVAudioBuffer
}

var _ publicapi.IAVAudioBuffer = AVAudioBuffer{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioBuffer) ByteCapacity() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("byteCapacity"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioBuffer) ByteLength() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("byteLength"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioBuffer) SetByteLength(length uint32) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setByteLength:"), length)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioBuffer) InitWithFormatByteCapacity(format objectivec.IObject, capacity uint32) publicapi.AVAudioBuffer {
	rv := objc.SendIfResponds[publicapi.AVAudioBuffer](a.ID, objc.Sel("initWithFormat:byteCapacity:"), format, capacity)
	return rv
}

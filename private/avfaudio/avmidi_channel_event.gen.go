// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVMIDIChannelEvent extends [publicapi.AVMIDIChannelEvent] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVMIDIChannelEvent{AVMIDIChannelEvent: x}
//
// # Methods
//
//   - [AVMIDIChannelEvent.Data1]
//   - [AVMIDIChannelEvent.Data2]
//   - [AVMIDIChannelEvent.SetData1]
//   - [AVMIDIChannelEvent.SetData2]
//   - [AVMIDIChannelEvent.InitWithChannelStatusData1Data2]
type AVMIDIChannelEvent struct {
	publicapi.AVMIDIChannelEvent
}

var _ publicapi.IAVMIDIChannelEvent = AVMIDIChannelEvent{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIChannelEvent) Data1() byte {
	rv := objc.SendIfResponds[byte](a.ID, objc.Sel("data1"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIChannelEvent) Data2() byte {
	rv := objc.SendIfResponds[byte](a.ID, objc.Sel("data2"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIChannelEvent) SetData1(data1 byte) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setData1:"), data1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIChannelEvent) SetData2(data2 byte) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setData2:"), data2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMIDIChannelEvent) InitWithChannelStatusData1Data2(channel byte, status byte, data1 byte, data2 byte) publicapi.AVMIDIChannelEvent {
	rv := objc.SendIfResponds[publicapi.AVMIDIChannelEvent](a.ID, objc.Sel("initWithChannel:status:data1:data2:"), channel, status, data1, data2)
	return rv
}

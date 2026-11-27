// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVMusicTrack extends [publicapi.AVMusicTrack] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVMusicTrack{AVMusicTrack: x}
//
// # Methods
//
//   - [AVMusicTrack.CreateEventIterator]
//   - [AVMusicTrack.DoAddAUPresetEventAtBeat]
//   - [AVMusicTrack.DoAddExtendedNoteOnEventAtBeat]
//   - [AVMusicTrack.DoAddExtendedTempoEventAtBeat]
//   - [AVMusicTrack.DoAddMIDIChannelEventAtBeat]
//   - [AVMusicTrack.DoAddMIDIMetaEventAtBeat]
//   - [AVMusicTrack.DoAddMIDINoteEventAtBeat]
//   - [AVMusicTrack.DoAddMIDISysexEventAtBeat]
//   - [AVMusicTrack.DoAddParameterEventAtBeat]
//   - [AVMusicTrack.DoAddUserEventAtBeat]
//   - [AVMusicTrack.Index]
//   - [AVMusicTrack.Track]
type AVMusicTrack struct {
	publicapi.AVMusicTrack
}

var _ publicapi.IAVMusicTrack = AVMusicTrack{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) CreateEventIterator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("createEventIterator"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddAUPresetEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddAUPresetEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddExtendedNoteOnEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddExtendedNoteOnEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddExtendedTempoEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddExtendedTempoEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddMIDIChannelEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDIChannelEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddMIDIMetaEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDIMetaEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddMIDINoteEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDINoteEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddMIDISysexEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDISysexEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddParameterEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddParameterEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) DoAddUserEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddUserEvent:atBeat:"), event, beat)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) Index() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("index"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVMusicTrack) Track() OpaqueMusicTrackRef {
	rv := objc.SendIfResponds[OpaqueMusicTrackRef](a.ID, objc.Sel("track"))
	return OpaqueMusicTrackRef(rv)
}

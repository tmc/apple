// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVMusicTrack] class.
var (
	_AVMusicTrackClass     AVMusicTrackClass
	_AVMusicTrackClassOnce sync.Once
)

func getAVMusicTrackClass() AVMusicTrackClass {
	_AVMusicTrackClassOnce.Do(func() {
		_AVMusicTrackClass = AVMusicTrackClass{class: objc.GetClass("AVMusicTrack")}
	})
	return _AVMusicTrackClass
}

// GetAVMusicTrackClass returns the class object for AVMusicTrack.
func GetAVMusicTrackClass() AVMusicTrackClass {
	return getAVMusicTrackClass()
}

type AVMusicTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMusicTrackClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMusicTrackClass) Alloc() AVMusicTrack {
	rv := objc.SendIfResponds[AVMusicTrack](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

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
//   - [AVMusicTrack.IsLoopingEnabled]
//   - [AVMusicTrack.SetLoopingEnabled]
//   - [AVMusicTrack.IsMuted]
//   - [AVMusicTrack.SetMuted]
//   - [AVMusicTrack.IsSoloed]
//   - [AVMusicTrack.SetSoloed]
type AVMusicTrack struct {
	objectivec.Object
}

// AVMusicTrackFromID constructs a [AVMusicTrack] from an objc.ID.
func AVMusicTrackFromID(id objc.ID) AVMusicTrack {
	return AVMusicTrack{objectivec.Object{ID: id}}
}

// Ensure AVMusicTrack implements IAVMusicTrack.
var _ IAVMusicTrack = AVMusicTrack{}

// An interface definition for the [AVMusicTrack] class.
//
// # Methods
//
//   - [IAVMusicTrack.CreateEventIterator]
//   - [IAVMusicTrack.DoAddAUPresetEventAtBeat]
//   - [IAVMusicTrack.DoAddExtendedNoteOnEventAtBeat]
//   - [IAVMusicTrack.DoAddExtendedTempoEventAtBeat]
//   - [IAVMusicTrack.DoAddMIDIChannelEventAtBeat]
//   - [IAVMusicTrack.DoAddMIDIMetaEventAtBeat]
//   - [IAVMusicTrack.DoAddMIDINoteEventAtBeat]
//   - [IAVMusicTrack.DoAddMIDISysexEventAtBeat]
//   - [IAVMusicTrack.DoAddParameterEventAtBeat]
//   - [IAVMusicTrack.DoAddUserEventAtBeat]
//   - [IAVMusicTrack.Index]
//   - [IAVMusicTrack.Track]
//   - [IAVMusicTrack.IsLoopingEnabled]
//   - [IAVMusicTrack.SetLoopingEnabled]
//   - [IAVMusicTrack.IsMuted]
//   - [IAVMusicTrack.SetMuted]
//   - [IAVMusicTrack.IsSoloed]
//   - [IAVMusicTrack.SetSoloed]
type IAVMusicTrack interface {
	objectivec.IObject

	// Topic: Methods

	CreateEventIterator() objectivec.IObject
	DoAddAUPresetEventAtBeat(event objectivec.IObject, beat float64)
	DoAddExtendedNoteOnEventAtBeat(event objectivec.IObject, beat float64)
	DoAddExtendedTempoEventAtBeat(event objectivec.IObject, beat float64)
	DoAddMIDIChannelEventAtBeat(event objectivec.IObject, beat float64)
	DoAddMIDIMetaEventAtBeat(event objectivec.IObject, beat float64)
	DoAddMIDINoteEventAtBeat(event objectivec.IObject, beat float64)
	DoAddMIDISysexEventAtBeat(event objectivec.IObject, beat float64)
	DoAddParameterEventAtBeat(event objectivec.IObject, beat float64)
	DoAddUserEventAtBeat(event objectivec.IObject, beat float64)
	Index() uint64
	Track() OpaqueMusicTrackRef
	IsLoopingEnabled() bool
	SetLoopingEnabled(value bool)
	IsMuted() bool
	SetMuted(value bool)
	IsSoloed() bool
	SetSoloed(value bool)
}

// Init initializes the instance.
func (a AVMusicTrack) Init() AVMusicTrack {
	rv := objc.SendIfResponds[AVMusicTrack](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVMusicTrack) Autorelease() AVMusicTrack {
	rv := objc.SendIfResponds[AVMusicTrack](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMusicTrack creates a new AVMusicTrack instance.
func NewAVMusicTrack() AVMusicTrack {
	class := getAVMusicTrackClass()
	rv := objc.SendIfResponds[AVMusicTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (a AVMusicTrack) CreateEventIterator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("createEventIterator"))
	return objectivec.Object{ID: rv}
}
func (a AVMusicTrack) DoAddAUPresetEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddAUPresetEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddExtendedNoteOnEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddExtendedNoteOnEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddExtendedTempoEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddExtendedTempoEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddMIDIChannelEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDIChannelEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddMIDIMetaEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDIMetaEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddMIDINoteEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDINoteEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddMIDISysexEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddMIDISysexEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddParameterEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddParameterEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) DoAddUserEventAtBeat(event objectivec.IObject, beat float64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("doAddUserEvent:atBeat:"), event, beat)
}
func (a AVMusicTrack) Index() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("index"))
	return rv
}
func (a AVMusicTrack) Track() OpaqueMusicTrackRef {
	rv := objc.SendIfResponds[OpaqueMusicTrackRef](a.ID, objc.Sel("track"))
	return OpaqueMusicTrackRef(rv)
}

func (a AVMusicTrack) IsLoopingEnabled() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isLoopingEnabled"))
	return rv
}
func (a AVMusicTrack) SetLoopingEnabled(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setLoopingEnabled:"), value)
}
func (a AVMusicTrack) IsMuted() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isMuted"))
	return rv
}
func (a AVMusicTrack) SetMuted(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMuted:"), value)
}
func (a AVMusicTrack) IsSoloed() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isSoloed"))
	return rv
}
func (a AVMusicTrack) SetSoloed(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSoloed:"), value)
}

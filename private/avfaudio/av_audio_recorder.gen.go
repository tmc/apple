// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioRecorder] class.
var (
	_AVAudioRecorderClass     AVAudioRecorderClass
	_AVAudioRecorderClassOnce sync.Once
)

func getAVAudioRecorderClass() AVAudioRecorderClass {
	_AVAudioRecorderClassOnce.Do(func() {
		_AVAudioRecorderClass = AVAudioRecorderClass{class: objc.GetClass("AVAudioRecorder")}
	})
	return _AVAudioRecorderClass
}

// GetAVAudioRecorderClass returns the class object for AVAudioRecorder.
func GetAVAudioRecorderClass() AVAudioRecorderClass {
	return getAVAudioRecorderClass()
}

type AVAudioRecorderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAudioRecorderClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAudioRecorderClass) Alloc() AVAudioRecorder {
	rv := objc.SendIfResponds[AVAudioRecorder](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [AVAudioRecorder.BaseInit]
//   - [AVAudioRecorder.FinishedRecording]
//   - [AVAudioRecorder.InstantaneousMetering]
//   - [AVAudioRecorder.PrivCommonCleanup]
//   - [AVAudioRecorder.PrivRemoveSessionPropertyListeners]
//   - [AVAudioRecorder.PrivSetDelegate]
//   - [AVAudioRecorder.SetInstantaneousMetering]
//   - [AVAudioRecorder.Url]
//   - [AVAudioRecorder.IsMeteringEnabled]
//   - [AVAudioRecorder.SetMeteringEnabled]
//   - [AVAudioRecorder.IsRecording]
type AVAudioRecorder struct {
	objectivec.Object
}

// AVAudioRecorderFromID constructs a [AVAudioRecorder] from an objc.ID.
func AVAudioRecorderFromID(id objc.ID) AVAudioRecorder {
	return AVAudioRecorder{objectivec.Object{ID: id}}
}

// Ensure AVAudioRecorder implements IAVAudioRecorder.
var _ IAVAudioRecorder = AVAudioRecorder{}

// An interface definition for the [AVAudioRecorder] class.
//
// # Methods
//
//   - [IAVAudioRecorder.BaseInit]
//   - [IAVAudioRecorder.FinishedRecording]
//   - [IAVAudioRecorder.InstantaneousMetering]
//   - [IAVAudioRecorder.PrivCommonCleanup]
//   - [IAVAudioRecorder.PrivRemoveSessionPropertyListeners]
//   - [IAVAudioRecorder.PrivSetDelegate]
//   - [IAVAudioRecorder.SetInstantaneousMetering]
//   - [IAVAudioRecorder.Url]
//   - [IAVAudioRecorder.IsMeteringEnabled]
//   - [IAVAudioRecorder.SetMeteringEnabled]
//   - [IAVAudioRecorder.IsRecording]
type IAVAudioRecorder interface {
	objectivec.IObject

	// Topic: Methods

	BaseInit() objectivec.IObject
	FinishedRecording(recording objectivec.IObject)
	InstantaneousMetering() bool
	PrivCommonCleanup()
	PrivRemoveSessionPropertyListeners()
	PrivSetDelegate(delegate objectivec.IObject)
	SetInstantaneousMetering(metering bool)
	Url() foundation.NSURL
	IsMeteringEnabled() bool
	SetMeteringEnabled(value bool)
	IsRecording() bool
}

// Init initializes the instance.
func (a AVAudioRecorder) Init() AVAudioRecorder {
	rv := objc.SendIfResponds[AVAudioRecorder](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioRecorder) Autorelease() AVAudioRecorder {
	rv := objc.SendIfResponds[AVAudioRecorder](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAudioRecorder creates a new AVAudioRecorder instance.
func NewAVAudioRecorder() AVAudioRecorder {
	class := getAVAudioRecorderClass()
	rv := objc.SendIfResponds[AVAudioRecorder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (a AVAudioRecorder) BaseInit() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("baseInit"))
	return objectivec.Object{ID: rv}
}
func (a AVAudioRecorder) FinishedRecording(recording objectivec.IObject) {
	objc.SendIfResponds[objc.ID](a.ID, objc.Sel("finishedRecording:"), recording)
}
func (a AVAudioRecorder) InstantaneousMetering() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("instantaneousMetering"))
	return rv
}
func (a AVAudioRecorder) PrivCommonCleanup() {
	objc.SendIfResponds[objc.ID](a.ID, objc.Sel("privCommonCleanup"))
}
func (a AVAudioRecorder) PrivRemoveSessionPropertyListeners() {
	objc.SendIfResponds[objc.ID](a.ID, objc.Sel("privRemoveSessionPropertyListeners"))
}
func (a AVAudioRecorder) PrivSetDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[objc.ID](a.ID, objc.Sel("privSetDelegate:"), delegate)
}
func (a AVAudioRecorder) SetInstantaneousMetering(metering bool) {
	objc.SendIfResponds[objc.ID](a.ID, objc.Sel("setInstantaneousMetering:"), metering)
}

func (a AVAudioRecorder) IsMeteringEnabled() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isMeteringEnabled"))
	return rv
}
func (a AVAudioRecorder) SetMeteringEnabled(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setMeteringEnabled:"), value)
}
func (a AVAudioRecorder) IsRecording() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isRecording"))
	return rv
}
func (a AVAudioRecorder) Url() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("url"))
	return foundation.NSURLFromID(objc.ID(rv))
}

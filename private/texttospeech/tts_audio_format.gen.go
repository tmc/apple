// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"sync"

	"github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TTSAudioFormat] class.
var (
	_TTSAudioFormatClass     TTSAudioFormatClass
	_TTSAudioFormatClassOnce sync.Once
)

func getTTSAudioFormatClass() TTSAudioFormatClass {
	_TTSAudioFormatClassOnce.Do(func() {
		_TTSAudioFormatClass = TTSAudioFormatClass{class: objc.GetClass("TTSAudioFormat")}
	})
	return _TTSAudioFormatClass
}

// GetTTSAudioFormatClass returns the class object for TTSAudioFormat.
func GetTTSAudioFormatClass() TTSAudioFormatClass {
	return getTTSAudioFormatClass()
}

type TTSAudioFormatClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TTSAudioFormatClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TTSAudioFormatClass) Alloc() TTSAudioFormat {
	rv := objc.SendIfResponds[TTSAudioFormat](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [TTSAudioFormat.AvFormat]
//   - [TTSAudioFormat.ChannelCount]
//   - [TTSAudioFormat.ChannelLayoutTag]
//   - [TTSAudioFormat.SetChannelLayoutTag]
//   - [TTSAudioFormat.SampleRate]
//   - [TTSAudioFormat.StreamDescription]
//   - [TTSAudioFormat.SetStreamDescription]
//   - [TTSAudioFormat.InitWithStreamDescription]
//   - [TTSAudioFormat.InitWithStreamDescriptionChannelLayoutTag]
type TTSAudioFormat struct {
	objectivec.Object
}

// TTSAudioFormatFromID constructs a [TTSAudioFormat] from an objc.ID.
func TTSAudioFormatFromID(id objc.ID) TTSAudioFormat {
	return TTSAudioFormat{objectivec.Object{ID: id}}
}

// Ensure TTSAudioFormat implements ITTSAudioFormat.
var _ ITTSAudioFormat = TTSAudioFormat{}

// An interface definition for the [TTSAudioFormat] class.
//
// # Methods
//
//   - [ITTSAudioFormat.AvFormat]
//   - [ITTSAudioFormat.ChannelCount]
//   - [ITTSAudioFormat.ChannelLayoutTag]
//   - [ITTSAudioFormat.SetChannelLayoutTag]
//   - [ITTSAudioFormat.SampleRate]
//   - [ITTSAudioFormat.StreamDescription]
//   - [ITTSAudioFormat.SetStreamDescription]
//   - [ITTSAudioFormat.InitWithStreamDescription]
//   - [ITTSAudioFormat.InitWithStreamDescriptionChannelLayoutTag]
type ITTSAudioFormat interface {
	objectivec.IObject

	// Topic: Methods

	AvFormat() avfaudio.AVAudioFormat
	ChannelCount() uint32
	ChannelLayoutTag() uint32
	SetChannelLayoutTag(value uint32)
	SampleRate() float64
	StreamDescription() coreaudiotypes.AudioStreamBasicDescription
	SetStreamDescription(value coreaudiotypes.AudioStreamBasicDescription)
	InitWithStreamDescription(description coreaudiotypes.AudioStreamBasicDescription) TTSAudioFormat
	InitWithStreamDescriptionChannelLayoutTag(description coreaudiotypes.AudioStreamBasicDescription, tag uint32) TTSAudioFormat
}

// Init initializes the instance.
func (t TTSAudioFormat) Init() TTSAudioFormat {
	rv := objc.SendIfResponds[TTSAudioFormat](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TTSAudioFormat) Autorelease() TTSAudioFormat {
	rv := objc.SendIfResponds[TTSAudioFormat](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTTSAudioFormat creates a new TTSAudioFormat instance.
func NewTTSAudioFormat() TTSAudioFormat {
	class := getTTSAudioFormatClass()
	rv := objc.SendIfResponds[TTSAudioFormat](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTTSAudioFormatWithStreamDescription(description coreaudiotypes.AudioStreamBasicDescription) TTSAudioFormat {
	instance := getTTSAudioFormatClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStreamDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSAudioFormat{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStreamDescription:"), description)
	return TTSAudioFormatFromID(rv)
}

func NewTTSAudioFormatWithStreamDescriptionChannelLayoutTag(description coreaudiotypes.AudioStreamBasicDescription, tag uint32) TTSAudioFormat {
	instance := getTTSAudioFormatClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStreamDescription:channelLayoutTag:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSAudioFormat{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStreamDescription:channelLayoutTag:"), description, tag)
	return TTSAudioFormatFromID(rv)
}

func (t TTSAudioFormat) InitWithStreamDescription(description coreaudiotypes.AudioStreamBasicDescription) TTSAudioFormat {
	rv := objc.SendIfResponds[TTSAudioFormat](t.ID, objc.Sel("initWithStreamDescription:"), description)
	return rv
}
func (t TTSAudioFormat) InitWithStreamDescriptionChannelLayoutTag(description coreaudiotypes.AudioStreamBasicDescription, tag uint32) TTSAudioFormat {
	rv := objc.SendIfResponds[TTSAudioFormat](t.ID, objc.Sel("initWithStreamDescription:channelLayoutTag:"), description, tag)
	return rv
}

func (t TTSAudioFormat) AvFormat() avfaudio.AVAudioFormat {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("avFormat"))
	return avfaudio.AVAudioFormatFromID(objc.ID(rv))
}
func (t TTSAudioFormat) ChannelCount() uint32 {
	rv := objc.SendIfResponds[uint32](t.ID, objc.Sel("channelCount"))
	return rv
}
func (t TTSAudioFormat) ChannelLayoutTag() uint32 {
	rv := objc.SendIfResponds[uint32](t.ID, objc.Sel("channelLayoutTag"))
	return rv
}
func (t TTSAudioFormat) SetChannelLayoutTag(value uint32) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setChannelLayoutTag:"), value)
}
func (t TTSAudioFormat) SampleRate() float64 {
	rv := objc.SendIfResponds[float64](t.ID, objc.Sel("sampleRate"))
	return rv
}
func (t TTSAudioFormat) StreamDescription() coreaudiotypes.AudioStreamBasicDescription {
	rv := objc.SendIfResponds[coreaudiotypes.AudioStreamBasicDescription](t.ID, objc.Sel("streamDescription"))
	return coreaudiotypes.AudioStreamBasicDescription(rv)
}
func (t TTSAudioFormat) SetStreamDescription(value coreaudiotypes.AudioStreamBasicDescription) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setStreamDescription:"), value)
}

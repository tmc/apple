// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AudioPlayerImpl] class.
var (
	_AudioPlayerImplClass     AudioPlayerImplClass
	_AudioPlayerImplClassOnce sync.Once
)

func getAudioPlayerImplClass() AudioPlayerImplClass {
	_AudioPlayerImplClassOnce.Do(func() {
		_AudioPlayerImplClass = AudioPlayerImplClass{class: objc.GetClass("AudioPlayerImpl")}
	})
	return _AudioPlayerImplClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAudioPlayerImplClass returns the class object for AudioPlayerImpl.
func GetAudioPlayerImplClass() AudioPlayerImplClass {
	return getAudioPlayerImplClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AudioPlayerImplClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AudioPlayerImplClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AudioPlayerImplClass) Alloc() AudioPlayerImpl {
	rv := objc.SendIfResponds[AudioPlayerImpl](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type AudioPlayerImpl struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AudioPlayerImplFromID constructs a [AudioPlayerImpl] from an objc.ID.
func AudioPlayerImplFromID(id objc.ID) AudioPlayerImpl {
	return AudioPlayerImpl{objectivec.Object{ID: id}}
}

// Ensure AudioPlayerImpl implements IAudioPlayerImpl.
var _ IAudioPlayerImpl = AudioPlayerImpl{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AudioPlayerImpl] class.
type IAudioPlayerImpl interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AudioPlayerImpl) Init() AudioPlayerImpl {
	rv := objc.SendIfResponds[AudioPlayerImpl](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AudioPlayerImpl) Autorelease() AudioPlayerImpl {
	rv := objc.SendIfResponds[AudioPlayerImpl](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAudioPlayerImpl creates a new AudioPlayerImpl instance.
func NewAudioPlayerImpl() AudioPlayerImpl {
	class := getAudioPlayerImplClass()
	rv := objc.SendIfResponds[AudioPlayerImpl](objc.ID(class.class), objc.Sel("new"))
	return rv
}

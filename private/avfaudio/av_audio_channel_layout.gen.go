// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVAudioChannelLayout] class.
var (
	_AVAudioChannelLayoutClass     AVAudioChannelLayoutClass
	_AVAudioChannelLayoutClassOnce sync.Once
)

func getAVAudioChannelLayoutClass() AVAudioChannelLayoutClass {
	_AVAudioChannelLayoutClassOnce.Do(func() {
		_AVAudioChannelLayoutClass = AVAudioChannelLayoutClass{class: objc.GetClass("AVAudioChannelLayout")}
	})
	return _AVAudioChannelLayoutClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioChannelLayoutClass returns the class object for AVAudioChannelLayout.
func GetAVAudioChannelLayoutClass() AVAudioChannelLayoutClass {
	return getAVAudioChannelLayoutClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioChannelLayoutClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioChannelLayoutClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioChannelLayout extends [publicapi.AVAudioChannelLayout] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioChannelLayout{AVAudioChannelLayout: x}
//
// # Methods
//
//   - [AVAudioChannelLayout.LayoutSize]
type AVAudioChannelLayout struct {
	publicapi.AVAudioChannelLayout
}

var _ publicapi.IAVAudioChannelLayout = AVAudioChannelLayout{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioChannelLayout) LayoutSize() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("layoutSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioChannelLayoutClass AVAudioChannelLayoutClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVAudioChannelLayoutClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

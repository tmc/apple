// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [AVSpeechSynthesisMarker] class.
var (
	_AVSpeechSynthesisMarkerClass     AVSpeechSynthesisMarkerClass
	_AVSpeechSynthesisMarkerClassOnce sync.Once
)

func getAVSpeechSynthesisMarkerClass() AVSpeechSynthesisMarkerClass {
	_AVSpeechSynthesisMarkerClassOnce.Do(func() {
		_AVSpeechSynthesisMarkerClass = AVSpeechSynthesisMarkerClass{class: objc.GetClass("AVSpeechSynthesisMarker")}
	})
	return _AVSpeechSynthesisMarkerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVSpeechSynthesisMarkerClass returns the class object for AVSpeechSynthesisMarker.
func GetAVSpeechSynthesisMarkerClass() AVSpeechSynthesisMarkerClass {
	return getAVSpeechSynthesisMarkerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVSpeechSynthesisMarkerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVSpeechSynthesisMarkerClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisMarkerClass AVSpeechSynthesisMarkerClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVSpeechSynthesisMarkerClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

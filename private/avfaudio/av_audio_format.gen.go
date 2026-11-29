// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioFormat] class.
var (
	_AVAudioFormatClass     AVAudioFormatClass
	_AVAudioFormatClassOnce sync.Once
)

func getAVAudioFormatClass() AVAudioFormatClass {
	_AVAudioFormatClassOnce.Do(func() {
		_AVAudioFormatClass = AVAudioFormatClass{class: objc.GetClass("AVAudioFormat")}
	})
	return _AVAudioFormatClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioFormatClass returns the class object for AVAudioFormat.
func GetAVAudioFormatClass() AVAudioFormatClass {
	return getAVAudioFormatClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioFormatClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioFormatClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioFormatClass AVAudioFormatClass) FormatWithInvalidSampleRateAndChannelCount() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVAudioFormatClass.class), objc.Sel("formatWithInvalidSampleRateAndChannelCount"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioFormatClass AVAudioFormatClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVAudioFormatClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

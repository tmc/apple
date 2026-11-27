// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioConnectionPoint] class.
var (
	_AVAudioConnectionPointClass     AVAudioConnectionPointClass
	_AVAudioConnectionPointClassOnce sync.Once
)

func getAVAudioConnectionPointClass() AVAudioConnectionPointClass {
	_AVAudioConnectionPointClassOnce.Do(func() {
		_AVAudioConnectionPointClass = AVAudioConnectionPointClass{class: objc.GetClass("AVAudioConnectionPoint")}
	})
	return _AVAudioConnectionPointClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioConnectionPointClass returns the class object for AVAudioConnectionPoint.
func GetAVAudioConnectionPointClass() AVAudioConnectionPointClass {
	return getAVAudioConnectionPointClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioConnectionPointClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioConnectionPointClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioConnectionPointClass AVAudioConnectionPointClass) ConnectionPointWithNodeBus(node objectivec.IObject, bus uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVAudioConnectionPointClass.class), objc.Sel("connectionPointWithNode:bus:"), node, bus)
	return objectivec.Object{ID: rv}
}

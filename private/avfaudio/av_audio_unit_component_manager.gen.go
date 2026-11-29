// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioUnitComponentManager] class.
var (
	_AVAudioUnitComponentManagerClass     AVAudioUnitComponentManagerClass
	_AVAudioUnitComponentManagerClassOnce sync.Once
)

func getAVAudioUnitComponentManagerClass() AVAudioUnitComponentManagerClass {
	_AVAudioUnitComponentManagerClassOnce.Do(func() {
		_AVAudioUnitComponentManagerClass = AVAudioUnitComponentManagerClass{class: objc.GetClass("AVAudioUnitComponentManager")}
	})
	return _AVAudioUnitComponentManagerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVAudioUnitComponentManagerClass returns the class object for AVAudioUnitComponentManager.
func GetAVAudioUnitComponentManagerClass() AVAudioUnitComponentManagerClass {
	return getAVAudioUnitComponentManagerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVAudioUnitComponentManagerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVAudioUnitComponentManagerClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioUnitComponentManager extends [publicapi.AVAudioUnitComponentManager] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioUnitComponentManager{AVAudioUnitComponentManager: x}
//
// # Methods
//
//   - [AVAudioUnitComponentManager.LocaleChanged]
//   - [AVAudioUnitComponentManager.RegistrationsChanged]
type AVAudioUnitComponentManager struct {
	publicapi.AVAudioUnitComponentManager
}

var _ publicapi.IAVAudioUnitComponentManager = AVAudioUnitComponentManager{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitComponentManager) LocaleChanged(changed objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("localeChanged:"), changed)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioUnitComponentManager) RegistrationsChanged(changed objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("registrationsChanged:"), changed)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVAudioUnitComponentManagerClass AVAudioUnitComponentManagerClass) PrivateAllocInitSingleton() {
	objc.SendIfResponds[struct{}](objc.ID(_AVAudioUnitComponentManagerClass.class), objc.Sel("privateAllocInitSingleton"))
}

// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCDuckFadeDuration] class.
var (
	_AVVCDuckFadeDurationClass     AVVCDuckFadeDurationClass
	_AVVCDuckFadeDurationClassOnce sync.Once
)

func getAVVCDuckFadeDurationClass() AVVCDuckFadeDurationClass {
	_AVVCDuckFadeDurationClassOnce.Do(func() {
		_AVVCDuckFadeDurationClass = AVVCDuckFadeDurationClass{class: objc.GetClass("AVVCDuckFadeDuration")}
	})
	return _AVVCDuckFadeDurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCDuckFadeDurationClass returns the class object for AVVCDuckFadeDuration.
func GetAVVCDuckFadeDurationClass() AVVCDuckFadeDurationClass {
	return getAVVCDuckFadeDurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCDuckFadeDurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCDuckFadeDurationClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCDuckFadeDurationClass) Alloc() AVVCDuckFadeDuration {
	rv := objc.SendIfResponds[AVVCDuckFadeDuration](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCDuckFadeDuration.FadeIn]
//   - [AVVCDuckFadeDuration.SetFadeIn]
//   - [AVVCDuckFadeDuration.FadeOut]
//   - [AVVCDuckFadeDuration.SetFadeOut]
//   - [AVVCDuckFadeDuration.InitWithFadeInFadeOut]
type AVVCDuckFadeDuration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCDuckFadeDurationFromID constructs a [AVVCDuckFadeDuration] from an objc.ID.
func AVVCDuckFadeDurationFromID(id objc.ID) AVVCDuckFadeDuration {
	return AVVCDuckFadeDuration{objectivec.Object{ID: id}}
}

// Ensure AVVCDuckFadeDuration implements IAVVCDuckFadeDuration.
var _ IAVVCDuckFadeDuration = AVVCDuckFadeDuration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCDuckFadeDuration] class.
//
// # Methods
//
//   - [IAVVCDuckFadeDuration.FadeIn]
//   - [IAVVCDuckFadeDuration.SetFadeIn]
//   - [IAVVCDuckFadeDuration.FadeOut]
//   - [IAVVCDuckFadeDuration.SetFadeOut]
//   - [IAVVCDuckFadeDuration.InitWithFadeInFadeOut]
type IAVVCDuckFadeDuration interface {
	objectivec.IObject

	// Topic: Methods

	FadeIn() foundation.NSNumber
	SetFadeIn(value foundation.NSNumber)
	FadeOut() foundation.NSNumber
	SetFadeOut(value foundation.NSNumber)
	InitWithFadeInFadeOut(in objectivec.IObject, out objectivec.IObject) AVVCDuckFadeDuration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCDuckFadeDuration) Init() AVVCDuckFadeDuration {
	rv := objc.SendIfResponds[AVVCDuckFadeDuration](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCDuckFadeDuration) Autorelease() AVVCDuckFadeDuration {
	rv := objc.SendIfResponds[AVVCDuckFadeDuration](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCDuckFadeDuration creates a new AVVCDuckFadeDuration instance.
func NewAVVCDuckFadeDuration() AVVCDuckFadeDuration {
	class := getAVVCDuckFadeDurationClass()
	rv := objc.SendIfResponds[AVVCDuckFadeDuration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewAVVCDuckFadeDurationWithFadeInFadeOut(in objectivec.IObject, out objectivec.IObject) AVVCDuckFadeDuration {
	instance := getAVVCDuckFadeDurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFadeIn:fadeOut:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return AVVCDuckFadeDuration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFadeIn:fadeOut:"), in, out)
	return AVVCDuckFadeDurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckFadeDuration) InitWithFadeInFadeOut(in objectivec.IObject, out objectivec.IObject) AVVCDuckFadeDuration {
	rv := objc.SendIfResponds[AVVCDuckFadeDuration](a.ID, objc.Sel("initWithFadeIn:fadeOut:"), in, out)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckFadeDuration) FadeIn() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("fadeIn"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckFadeDuration) SetFadeIn(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setFadeIn:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckFadeDuration) FadeOut() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("fadeOut"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckFadeDuration) SetFadeOut(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setFadeOut:"), value)
}

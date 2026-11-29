// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCDuckSettings] class.
var (
	_AVVCDuckSettingsClass     AVVCDuckSettingsClass
	_AVVCDuckSettingsClassOnce sync.Once
)

func getAVVCDuckSettingsClass() AVVCDuckSettingsClass {
	_AVVCDuckSettingsClassOnce.Do(func() {
		_AVVCDuckSettingsClass = AVVCDuckSettingsClass{class: objc.GetClass("AVVCDuckSettings")}
	})
	return _AVVCDuckSettingsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCDuckSettingsClass returns the class object for AVVCDuckSettings.
func GetAVVCDuckSettingsClass() AVVCDuckSettingsClass {
	return getAVVCDuckSettingsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCDuckSettingsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCDuckSettingsClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCDuckSettingsClass) Alloc() AVVCDuckSettings {
	rv := objc.SendIfResponds[AVVCDuckSettings](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCDuckSettings.DuckLevel]
//   - [AVVCDuckSettings.SetDuckLevel]
//   - [AVVCDuckSettings.DuckOverride]
//   - [AVVCDuckSettings.SetDuckOverride]
//   - [AVVCDuckSettings.FadeDuration]
//   - [AVVCDuckSettings.SetFadeDuration]
type AVVCDuckSettings struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCDuckSettingsFromID constructs a [AVVCDuckSettings] from an objc.ID.
func AVVCDuckSettingsFromID(id objc.ID) AVVCDuckSettings {
	return AVVCDuckSettings{objectivec.Object{ID: id}}
}

// Ensure AVVCDuckSettings implements IAVVCDuckSettings.
var _ IAVVCDuckSettings = AVVCDuckSettings{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCDuckSettings] class.
//
// # Methods
//
//   - [IAVVCDuckSettings.DuckLevel]
//   - [IAVVCDuckSettings.SetDuckLevel]
//   - [IAVVCDuckSettings.DuckOverride]
//   - [IAVVCDuckSettings.SetDuckOverride]
//   - [IAVVCDuckSettings.FadeDuration]
//   - [IAVVCDuckSettings.SetFadeDuration]
type IAVVCDuckSettings interface {
	objectivec.IObject

	// Topic: Methods

	DuckLevel() IAVVCDuckLevel
	SetDuckLevel(value IAVVCDuckLevel)
	DuckOverride() IAVVCDuckOverride
	SetDuckOverride(value IAVVCDuckOverride)
	FadeDuration() IAVVCDuckFadeDuration
	SetFadeDuration(value IAVVCDuckFadeDuration)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCDuckSettings) Init() AVVCDuckSettings {
	rv := objc.SendIfResponds[AVVCDuckSettings](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCDuckSettings) Autorelease() AVVCDuckSettings {
	rv := objc.SendIfResponds[AVVCDuckSettings](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCDuckSettings creates a new AVVCDuckSettings instance.
func NewAVVCDuckSettings() AVVCDuckSettings {
	class := getAVVCDuckSettingsClass()
	rv := objc.SendIfResponds[AVVCDuckSettings](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckSettings) DuckLevel() IAVVCDuckLevel {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("duckLevel"))
	return AVVCDuckLevelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckSettings) SetDuckLevel(value IAVVCDuckLevel) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setDuckLevel:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckSettings) DuckOverride() IAVVCDuckOverride {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("duckOverride"))
	return AVVCDuckOverrideFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckSettings) SetDuckOverride(value IAVVCDuckOverride) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setDuckOverride:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckSettings) FadeDuration() IAVVCDuckFadeDuration {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("fadeDuration"))
	return AVVCDuckFadeDurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDuckSettings) SetFadeDuration(value IAVVCDuckFadeDuration) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setFadeDuration:"), value)
}

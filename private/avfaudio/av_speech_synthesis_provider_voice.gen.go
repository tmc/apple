// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVSpeechSynthesisProviderVoice] class.
var (
	_AVSpeechSynthesisProviderVoiceClass     AVSpeechSynthesisProviderVoiceClass
	_AVSpeechSynthesisProviderVoiceClassOnce sync.Once
)

func getAVSpeechSynthesisProviderVoiceClass() AVSpeechSynthesisProviderVoiceClass {
	_AVSpeechSynthesisProviderVoiceClassOnce.Do(func() {
		_AVSpeechSynthesisProviderVoiceClass = AVSpeechSynthesisProviderVoiceClass{class: objc.GetClass("AVSpeechSynthesisProviderVoice")}
	})
	return _AVSpeechSynthesisProviderVoiceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVSpeechSynthesisProviderVoiceClass returns the class object for AVSpeechSynthesisProviderVoice.
func GetAVSpeechSynthesisProviderVoiceClass() AVSpeechSynthesisProviderVoiceClass {
	return getAVSpeechSynthesisProviderVoiceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVSpeechSynthesisProviderVoiceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVSpeechSynthesisProviderVoiceClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVSpeechSynthesisProviderVoice extends [publicapi.AVSpeechSynthesisProviderVoice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVSpeechSynthesisProviderVoice{AVSpeechSynthesisProviderVoice: x}
//
// # Methods
//
//   - [AVSpeechSynthesisProviderVoice.FullBundleIdentifier]
//   - [AVSpeechSynthesisProviderVoice.RawTTSIdentifier]
//   - [AVSpeechSynthesisProviderVoice.SupportedCharacterSet]
//   - [AVSpeechSynthesisProviderVoice.UniqueAudioDescSpeechSynthTuple]
//   - [AVSpeechSynthesisProviderVoice.UniqueAudioDescTriple]
//   - [AVSpeechSynthesisProviderVoice.ExtraAttributes]
//   - [AVSpeechSynthesisProviderVoice.SetExtraAttributes]
//   - [AVSpeechSynthesisProviderVoice.GroupName]
//   - [AVSpeechSynthesisProviderVoice.SetIdentifier]
//   - [AVSpeechSynthesisProviderVoice.IsFirstParty]
//   - [AVSpeechSynthesisProviderVoice.SetIsFirstParty]
//   - [AVSpeechSynthesisProviderVoice.IsPersonalVoice]
//   - [AVSpeechSynthesisProviderVoice.SetIsPersonalVoice]
//   - [AVSpeechSynthesisProviderVoice.ManufacturerName]
//   - [AVSpeechSynthesisProviderVoice.SetManufacturerName]
//   - [AVSpeechSynthesisProviderVoice.SetName]
//   - [AVSpeechSynthesisProviderVoice.SetPrimaryLanguages]
//   - [AVSpeechSynthesisProviderVoice.SetSupportedLanguages]
//   - [AVSpeechSynthesisProviderVoice.SynthesizerBundleIdentifier]
//   - [AVSpeechSynthesisProviderVoice.SetSynthesizerBundleIdentifier]
type AVSpeechSynthesisProviderVoice struct {
	publicapi.AVSpeechSynthesisProviderVoice
}

var _ publicapi.IAVSpeechSynthesisProviderVoice = AVSpeechSynthesisProviderVoice{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) FullBundleIdentifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("fullBundleIdentifier"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) RawTTSIdentifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("rawTTSIdentifier"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SupportedCharacterSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("supportedCharacterSet"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) UniqueAudioDescSpeechSynthTuple() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("uniqueAudioDescSpeechSynthTuple"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) UniqueAudioDescTriple() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("uniqueAudioDescTriple"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisProviderVoiceClass AVSpeechSynthesisProviderVoiceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVSpeechSynthesisProviderVoiceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisProviderVoiceClass AVSpeechSynthesisProviderVoiceClass) UpdateSpeechVoicesForClient(client objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_AVSpeechSynthesisProviderVoiceClass.class), objc.Sel("updateSpeechVoicesForClient:"), client)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) ExtraAttributes() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("extraAttributes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetExtraAttributes(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setExtraAttributes:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) GroupName() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("groupName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetIdentifier(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIdentifier:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) IsFirstParty() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isFirstParty"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetIsFirstParty(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsFirstParty:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) IsPersonalVoice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isPersonalVoice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetIsPersonalVoice(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsPersonalVoice:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) ManufacturerName() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("manufacturerName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetManufacturerName(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setManufacturerName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetName(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetPrimaryLanguages(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setPrimaryLanguages:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetSupportedLanguages(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSupportedLanguages:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SynthesizerBundleIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("synthesizerBundleIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderVoice) SetSynthesizerBundleIdentifier(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSynthesizerBundleIdentifier:"), objc.String(value))
}

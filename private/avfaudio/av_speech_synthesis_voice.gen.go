// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVSpeechSynthesisVoice] class.
var (
	_AVSpeechSynthesisVoiceClass     AVSpeechSynthesisVoiceClass
	_AVSpeechSynthesisVoiceClassOnce sync.Once
)

func getAVSpeechSynthesisVoiceClass() AVSpeechSynthesisVoiceClass {
	_AVSpeechSynthesisVoiceClassOnce.Do(func() {
		_AVSpeechSynthesisVoiceClass = AVSpeechSynthesisVoiceClass{class: objc.GetClass("AVSpeechSynthesisVoice")}
	})
	return _AVSpeechSynthesisVoiceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVSpeechSynthesisVoiceClass returns the class object for AVSpeechSynthesisVoice.
func GetAVSpeechSynthesisVoiceClass() AVSpeechSynthesisVoiceClass {
	return getAVSpeechSynthesisVoiceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVSpeechSynthesisVoiceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVSpeechSynthesisVoiceClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVSpeechSynthesisVoice extends [publicapi.AVSpeechSynthesisVoice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVSpeechSynthesisVoice{AVSpeechSynthesisVoice: x}
//
// # Methods
//
//   - [AVSpeechSynthesisVoice.AssetSize]
//   - [AVSpeechSynthesisVoice.BackupName]
//   - [AVSpeechSynthesisVoice.CanBeDownloaded]
//   - [AVSpeechSynthesisVoice.IsDefault]
//   - [AVSpeechSynthesisVoice.IsInstalled]
//   - [AVSpeechSynthesisVoice.IsSystemVoice]
//   - [AVSpeechSynthesisVoice.SetAssetSize]
//   - [AVSpeechSynthesisVoice.SetBackupName]
//   - [AVSpeechSynthesisVoice.SetCanBeDownloaded]
//   - [AVSpeechSynthesisVoice.SetIsDefault]
//   - [AVSpeechSynthesisVoice.SetIsInstalled]
//   - [AVSpeechSynthesisVoice.SetNonLocalizedNameWithoutQuality]
//   - [AVSpeechSynthesisVoice.SiriDisplayName]
//   - [AVSpeechSynthesisVoice.InitWithLanguage]
//   - [AVSpeechSynthesisVoice.CoreVoiceIsSiriVoice]
//   - [AVSpeechSynthesisVoice.CoreVoiceIsSystemVoice]
//   - [AVSpeechSynthesisVoice.CoreVoiceLocalizedName]
//   - [AVSpeechSynthesisVoice.CoreVoiceWrapper]
//   - [AVSpeechSynthesisVoice.SetCoreVoiceWrapper]
//   - [AVSpeechSynthesisVoice.SetGender]
//   - [AVSpeechSynthesisVoice.SetIdentifier]
//   - [AVSpeechSynthesisVoice.IsNoveltyVoice]
//   - [AVSpeechSynthesisVoice.SetIsNoveltyVoice]
//   - [AVSpeechSynthesisVoice.IsSiriVoice]
//   - [AVSpeechSynthesisVoice.SetLanguage]
//   - [AVSpeechSynthesisVoice.NameWithoutQuality]
//   - [AVSpeechSynthesisVoice.NonLocalizedName]
//   - [AVSpeechSynthesisVoice.NonLocalizedNameWithoutQuality]
//   - [AVSpeechSynthesisVoice.SetQuality]
//   - [AVSpeechSynthesisVoice.SynthesisProviderVoice]
//   - [AVSpeechSynthesisVoice.SetSynthesisProviderVoice]
type AVSpeechSynthesisVoice struct {
	publicapi.AVSpeechSynthesisVoice
}

var _ publicapi.IAVSpeechSynthesisVoice = AVSpeechSynthesisVoice{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) AssetSize() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("assetSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) BackupName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("backupName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) CanBeDownloaded() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("canBeDownloaded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) IsDefault() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isDefault"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) IsInstalled() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isInstalled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) IsSystemVoice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isSystemVoice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetAssetSize(size int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAssetSize:"), size)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetBackupName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setBackupName:"), name)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetCanBeDownloaded(downloaded bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setCanBeDownloaded:"), downloaded)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetIsDefault(default_ bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsDefault:"), default_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetIsInstalled(installed bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsInstalled:"), installed)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetNonLocalizedNameWithoutQuality(quality objectivec.IObject) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setNonLocalizedNameWithoutQuality:"), quality)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SiriDisplayName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("siriDisplayName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) InitWithLanguage(language objectivec.IObject) publicapi.AVSpeechSynthesisVoice {
	rv := objc.SendIfResponds[publicapi.AVSpeechSynthesisVoice](a.ID, objc.Sel("initWithLanguage:"), language)
	return rv
}

func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) _speechVoicesIncludingSiri() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiri"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeechVoicesIncludingSiri is an exported wrapper for the private method _speechVoicesIncludingSiri.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSiri() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiri")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_speechVoicesIncludingSiri"}
		return nil, err
	}
	return _AVSpeechSynthesisVoiceClass._speechVoicesIncludingSiri(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSpeechVoicesIncludingSiri reports whether the receiver responds to the private selector _speechVoicesIncludingSiri.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) CanSpeechVoicesIncludingSiri() bool {
	return objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiri"))
}
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) _speechVoicesIncludingSiriWithSiri(siri bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiri:"), siri)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeechVoicesIncludingSiriWithSiri is an exported wrapper for the private method _speechVoicesIncludingSiriWithSiri.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSiriWithSiri(siri bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiri:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_speechVoicesIncludingSiri:"}
		return nil, err
	}
	return _AVSpeechSynthesisVoiceClass._speechVoicesIncludingSiriWithSiri(siri), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSpeechVoicesIncludingSiriWithSiri reports whether the receiver responds to the private selector _speechVoicesIncludingSiri:.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) CanSpeechVoicesIncludingSiriWithSiri() bool {
	return objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiri:"))
}
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) _speechVoicesIncludingSiriAndSuperCompact() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriAndSuperCompact"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeechVoicesIncludingSiriAndSuperCompact is an exported wrapper for the private method _speechVoicesIncludingSiriAndSuperCompact.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSiriAndSuperCompact() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriAndSuperCompact")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_speechVoicesIncludingSiriAndSuperCompact"}
		return nil, err
	}
	return _AVSpeechSynthesisVoiceClass._speechVoicesIncludingSiriAndSuperCompact(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSpeechVoicesIncludingSiriAndSuperCompact reports whether the receiver responds to the private selector _speechVoicesIncludingSiriAndSuperCompact.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) CanSpeechVoicesIncludingSiriAndSuperCompact() bool {
	return objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriAndSuperCompact"))
}
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) _speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeechVoicesIncludingSiriAndSuperCompactWithCompletionHandler is an exported wrapper for the private method _speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSiriAndSuperCompactWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler:"}
		return err
	}
	_AVSpeechSynthesisVoiceClass._speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSpeechVoicesIncludingSiriAndSuperCompactWithCompletionHandler reports whether the receiver responds to the private selector _speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler:.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) CanSpeechVoicesIncludingSiriAndSuperCompactWithCompletionHandler() bool {
	return objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler:"))
}
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) _speechVoicesIncludingSiriWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeechVoicesIncludingSiriWithCompletionHandler is an exported wrapper for the private method _speechVoicesIncludingSiriWithCompletionHandler.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSiriWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_speechVoicesIncludingSiriWithCompletionHandler:"}
		return err
	}
	_AVSpeechSynthesisVoiceClass._speechVoicesIncludingSiriWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSpeechVoicesIncludingSiriWithCompletionHandler reports whether the receiver responds to the private selector _speechVoicesIncludingSiriWithCompletionHandler:.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) CanSpeechVoicesIncludingSiriWithCompletionHandler() bool {
	return objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_speechVoicesIncludingSiriWithCompletionHandler:"))
}
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) _voiceFromInternalVoiceListWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_voiceFromInternalVoiceListWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VoiceFromInternalVoiceListWithIdentifier is an exported wrapper for the private method _voiceFromInternalVoiceListWithIdentifier.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) VoiceFromInternalVoiceListWithIdentifier(identifier objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_voiceFromInternalVoiceListWithIdentifier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_voiceFromInternalVoiceListWithIdentifier:"}
		return nil, err
	}
	return _AVSpeechSynthesisVoiceClass._voiceFromInternalVoiceListWithIdentifier(identifier), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVoiceFromInternalVoiceListWithIdentifier reports whether the receiver responds to the private selector _voiceFromInternalVoiceListWithIdentifier:.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) CanVoiceFromInternalVoiceListWithIdentifier() bool {
	return objc.RespondsToSelector(objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("_voiceFromInternalVoiceListWithIdentifier:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSuperCompact() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("speechVoicesIncludingSuperCompact"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSuperCompactWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("speechVoicesIncludingSuperCompactWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SpeechVoicesWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("speechVoicesWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) Test_setInternalSpeechVoices(voices objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("test_setInternalSpeechVoices:"), voices)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) Test_speechVoices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("test_speechVoices"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) VoiceWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("voiceWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisVoiceClass AVSpeechSynthesisVoiceClass) VoiceWithLanguage(language objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVSpeechSynthesisVoiceClass.class), objc.Sel("voiceWithLanguage:"), language)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) CoreVoiceIsSiriVoice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("coreVoiceIsSiriVoice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) CoreVoiceIsSystemVoice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("coreVoiceIsSystemVoice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) CoreVoiceLocalizedName() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("coreVoiceLocalizedName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) CoreVoiceWrapper() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("coreVoiceWrapper"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetCoreVoiceWrapper(value objectivec.Object) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setCoreVoiceWrapper:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetGender(value int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setGender:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetIdentifier(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIdentifier:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) IsNoveltyVoice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isNoveltyVoice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetIsNoveltyVoice(value bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIsNoveltyVoice:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) IsSiriVoice() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isSiriVoice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetLanguage(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setLanguage:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) NameWithoutQuality() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("nameWithoutQuality"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) NonLocalizedName() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("nonLocalizedName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) NonLocalizedNameWithoutQuality() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("nonLocalizedNameWithoutQuality"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetQuality(value int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setQuality:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SynthesisProviderVoice() publicapi.IAVSpeechSynthesisProviderVoice {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("synthesisProviderVoice"))
	return publicapi.AVSpeechSynthesisProviderVoiceFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisVoice) SetSynthesisProviderVoice(value publicapi.IAVSpeechSynthesisProviderVoice) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSynthesisProviderVoice:"), value)
}

// _speechVoicesIncludingSiriAndSuperCompactSync is a synchronous wrapper around [AVSpeechSynthesisVoice._speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVSpeechSynthesisVoiceClass) _speechVoicesIncludingSiriAndSuperCompactSync(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	ac._speechVoicesIncludingSiriAndSuperCompactWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _speechVoicesIncludingSiriSync is a synchronous wrapper around [AVSpeechSynthesisVoice._speechVoicesIncludingSiriWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVSpeechSynthesisVoiceClass) _speechVoicesIncludingSiriSync(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	ac._speechVoicesIncludingSiriWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeechVoicesIncludingSuperCompactSync is a synchronous wrapper around [AVSpeechSynthesisVoice.SpeechVoicesIncludingSuperCompactWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVSpeechSynthesisVoiceClass) SpeechVoicesIncludingSuperCompactSync(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	ac.SpeechVoicesIncludingSuperCompactWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SpeechVoices is a synchronous wrapper around [AVSpeechSynthesisVoice.SpeechVoicesWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (ac AVSpeechSynthesisVoiceClass) SpeechVoices(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	ac.SpeechVoicesWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

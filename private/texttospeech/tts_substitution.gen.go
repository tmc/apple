// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TTSSubstitution] class.
var (
	_TTSSubstitutionClass     TTSSubstitutionClass
	_TTSSubstitutionClassOnce sync.Once
)

func getTTSSubstitutionClass() TTSSubstitutionClass {
	_TTSSubstitutionClassOnce.Do(func() {
		_TTSSubstitutionClass = TTSSubstitutionClass{class: objc.GetClass("TTSSubstitution")}
	})
	return _TTSSubstitutionClass
}

// GetTTSSubstitutionClass returns the class object for TTSSubstitution.
func GetTTSSubstitutionClass() TTSSubstitutionClass {
	return getTTSSubstitutionClass()
}

type TTSSubstitutionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TTSSubstitutionClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TTSSubstitutionClass) Alloc() TTSSubstitution {
	rv := objc.SendIfResponds[TTSSubstitution](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [TTSSubstitution.Active]
//   - [TTSSubstitution.SetActive]
//   - [TTSSubstitution.AppliesToAllApps]
//   - [TTSSubstitution.SetAppliesToAllApps]
//   - [TTSSubstitution.BundleIdentifiers]
//   - [TTSSubstitution.SetBundleIdentifiers]
//   - [TTSSubstitution.EncodeWithCoder]
//   - [TTSSubstitution.IgnoreCase]
//   - [TTSSubstitution.SetIgnoreCase]
//   - [TTSSubstitution.IsReplacementTextAllPunctuation]
//   - [TTSSubstitution.IsReplacementTextSurroundedByPunctuation]
//   - [TTSSubstitution.IsUserSubstitution]
//   - [TTSSubstitution.SetIsUserSubstitution]
//   - [TTSSubstitution.Languages]
//   - [TTSSubstitution.SetLanguages]
//   - [TTSSubstitution.OriginalString]
//   - [TTSSubstitution.SetOriginalString]
//   - [TTSSubstitution.Phonemes]
//   - [TTSSubstitution.SetPhonemes]
//   - [TTSSubstitution.ReplacementRange]
//   - [TTSSubstitution.SetReplacementRange]
//   - [TTSSubstitution.ReplacementString]
//   - [TTSSubstitution.SetReplacementString]
//   - [TTSSubstitution.Uuid]
//   - [TTSSubstitution.SetUuid]
//   - [TTSSubstitution.VoiceIds]
//   - [TTSSubstitution.SetVoiceIds]
//   - [TTSSubstitution.InitWithCoder]
type TTSSubstitution struct {
	objectivec.Object
}

// TTSSubstitutionFromID constructs a [TTSSubstitution] from an objc.ID.
func TTSSubstitutionFromID(id objc.ID) TTSSubstitution {
	return TTSSubstitution{objectivec.Object{ID: id}}
}

// Ensure TTSSubstitution implements ITTSSubstitution.
var _ ITTSSubstitution = TTSSubstitution{}

// An interface definition for the [TTSSubstitution] class.
//
// # Methods
//
//   - [ITTSSubstitution.Active]
//   - [ITTSSubstitution.SetActive]
//   - [ITTSSubstitution.AppliesToAllApps]
//   - [ITTSSubstitution.SetAppliesToAllApps]
//   - [ITTSSubstitution.BundleIdentifiers]
//   - [ITTSSubstitution.SetBundleIdentifiers]
//   - [ITTSSubstitution.EncodeWithCoder]
//   - [ITTSSubstitution.IgnoreCase]
//   - [ITTSSubstitution.SetIgnoreCase]
//   - [ITTSSubstitution.IsReplacementTextAllPunctuation]
//   - [ITTSSubstitution.IsReplacementTextSurroundedByPunctuation]
//   - [ITTSSubstitution.IsUserSubstitution]
//   - [ITTSSubstitution.SetIsUserSubstitution]
//   - [ITTSSubstitution.Languages]
//   - [ITTSSubstitution.SetLanguages]
//   - [ITTSSubstitution.OriginalString]
//   - [ITTSSubstitution.SetOriginalString]
//   - [ITTSSubstitution.Phonemes]
//   - [ITTSSubstitution.SetPhonemes]
//   - [ITTSSubstitution.ReplacementRange]
//   - [ITTSSubstitution.SetReplacementRange]
//   - [ITTSSubstitution.ReplacementString]
//   - [ITTSSubstitution.SetReplacementString]
//   - [ITTSSubstitution.Uuid]
//   - [ITTSSubstitution.SetUuid]
//   - [ITTSSubstitution.VoiceIds]
//   - [ITTSSubstitution.SetVoiceIds]
//   - [ITTSSubstitution.InitWithCoder]
type ITTSSubstitution interface {
	objectivec.IObject

	// Topic: Methods

	Active() bool
	SetActive(value bool)
	AppliesToAllApps() bool
	SetAppliesToAllApps(value bool)
	BundleIdentifiers() foundation.INSSet
	SetBundleIdentifiers(value foundation.INSSet)
	EncodeWithCoder(coder foundation.INSCoder)
	IgnoreCase() bool
	SetIgnoreCase(value bool)
	IsReplacementTextAllPunctuation() bool
	IsReplacementTextSurroundedByPunctuation() bool
	IsUserSubstitution() bool
	SetIsUserSubstitution(value bool)
	Languages() foundation.INSSet
	SetLanguages(value foundation.INSSet)
	OriginalString() string
	SetOriginalString(value string)
	Phonemes() string
	SetPhonemes(value string)
	ReplacementRange() foundation.Range
	SetReplacementRange(value foundation.Range)
	ReplacementString() string
	SetReplacementString(value string)
	Uuid() foundation.NSUUID
	SetUuid(value foundation.NSUUID)
	VoiceIds() foundation.INSSet
	SetVoiceIds(value foundation.INSSet)
	InitWithCoder(coder foundation.INSCoder) TTSSubstitution
}

// Init initializes the instance.
func (t TTSSubstitution) Init() TTSSubstitution {
	rv := objc.SendIfResponds[TTSSubstitution](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TTSSubstitution) Autorelease() TTSSubstitution {
	rv := objc.SendIfResponds[TTSSubstitution](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTTSSubstitution creates a new TTSSubstitution instance.
func NewTTSSubstitution() TTSSubstitution {
	class := getTTSSubstitutionClass()
	rv := objc.SendIfResponds[TTSSubstitution](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTTSSubstitutionWithCoder(coder objectivec.IObject) TTSSubstitution {
	instance := getTTSSubstitutionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSSubstitution{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return TTSSubstitutionFromID(rv)
}

func (t TTSSubstitution) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (t TTSSubstitution) InitWithCoder(coder foundation.INSCoder) TTSSubstitution {
	rv := objc.SendIfResponds[TTSSubstitution](t.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_TTSSubstitutionClass TTSSubstitutionClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_TTSSubstitutionClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (t TTSSubstitution) Active() bool {
	rv := objc.SendIfResponds[bool](t.ID, objc.Sel("active"))
	return rv
}
func (t TTSSubstitution) SetActive(value bool) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setActive:"), value)
}
func (t TTSSubstitution) AppliesToAllApps() bool {
	rv := objc.SendIfResponds[bool](t.ID, objc.Sel("appliesToAllApps"))
	return rv
}
func (t TTSSubstitution) SetAppliesToAllApps(value bool) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setAppliesToAllApps:"), value)
}
func (t TTSSubstitution) BundleIdentifiers() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("bundleIdentifiers"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (t TTSSubstitution) SetBundleIdentifiers(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setBundleIdentifiers:"), value)
}
func (t TTSSubstitution) IgnoreCase() bool {
	rv := objc.SendIfResponds[bool](t.ID, objc.Sel("ignoreCase"))
	return rv
}
func (t TTSSubstitution) SetIgnoreCase(value bool) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setIgnoreCase:"), value)
}
func (t TTSSubstitution) IsReplacementTextAllPunctuation() bool {
	rv := objc.SendIfResponds[bool](t.ID, objc.Sel("isReplacementTextAllPunctuation"))
	return rv
}
func (t TTSSubstitution) IsReplacementTextSurroundedByPunctuation() bool {
	rv := objc.SendIfResponds[bool](t.ID, objc.Sel("isReplacementTextSurroundedByPunctuation"))
	return rv
}
func (t TTSSubstitution) IsUserSubstitution() bool {
	rv := objc.SendIfResponds[bool](t.ID, objc.Sel("isUserSubstitution"))
	return rv
}
func (t TTSSubstitution) SetIsUserSubstitution(value bool) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setIsUserSubstitution:"), value)
}
func (t TTSSubstitution) Languages() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("languages"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (t TTSSubstitution) SetLanguages(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setLanguages:"), value)
}
func (t TTSSubstitution) OriginalString() string {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("originalString"))
	return foundation.NSStringFromID(rv).String()
}
func (t TTSSubstitution) SetOriginalString(value string) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setOriginalString:"), objc.String(value))
}
func (t TTSSubstitution) Phonemes() string {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("phonemes"))
	return foundation.NSStringFromID(rv).String()
}
func (t TTSSubstitution) SetPhonemes(value string) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setPhonemes:"), objc.String(value))
}
func (t TTSSubstitution) ReplacementRange() foundation.Range {
	rv := objc.SendIfResponds[foundation.NSRange](t.ID, objc.Sel("replacementRange"))
	return foundation.Range(rv)
}
func (t TTSSubstitution) SetReplacementRange(value foundation.Range) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setReplacementRange:"), value)
}
func (t TTSSubstitution) ReplacementString() string {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("replacementString"))
	return foundation.NSStringFromID(rv).String()
}
func (t TTSSubstitution) SetReplacementString(value string) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setReplacementString:"), objc.String(value))
}
func (t TTSSubstitution) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (t TTSSubstitution) SetUuid(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setUuid:"), value)
}
func (t TTSSubstitution) VoiceIds() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("voiceIds"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (t TTSSubstitution) SetVoiceIds(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setVoiceIds:"), value)
}

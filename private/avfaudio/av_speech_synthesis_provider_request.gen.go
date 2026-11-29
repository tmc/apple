// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVSpeechSynthesisProviderRequest] class.
var (
	_AVSpeechSynthesisProviderRequestClass     AVSpeechSynthesisProviderRequestClass
	_AVSpeechSynthesisProviderRequestClassOnce sync.Once
)

func getAVSpeechSynthesisProviderRequestClass() AVSpeechSynthesisProviderRequestClass {
	_AVSpeechSynthesisProviderRequestClassOnce.Do(func() {
		_AVSpeechSynthesisProviderRequestClass = AVSpeechSynthesisProviderRequestClass{class: objc.GetClass("AVSpeechSynthesisProviderRequest")}
	})
	return _AVSpeechSynthesisProviderRequestClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVSpeechSynthesisProviderRequestClass returns the class object for AVSpeechSynthesisProviderRequest.
func GetAVSpeechSynthesisProviderRequestClass() AVSpeechSynthesisProviderRequestClass {
	return getAVSpeechSynthesisProviderRequestClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVSpeechSynthesisProviderRequestClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVSpeechSynthesisProviderRequestClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVSpeechSynthesisProviderRequest extends [publicapi.AVSpeechSynthesisProviderRequest] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVSpeechSynthesisProviderRequest{AVSpeechSynthesisProviderRequest: x}
//
// # Methods
//
//   - [AVSpeechSynthesisProviderRequest.JobIdentifier]
//   - [AVSpeechSynthesisProviderRequest.SetJobIdentifier]
//   - [AVSpeechSynthesisProviderRequest.SetSsmlRepresentation]
//   - [AVSpeechSynthesisProviderRequest.SetVoice]
type AVSpeechSynthesisProviderRequest struct {
	publicapi.AVSpeechSynthesisProviderRequest
}

var _ publicapi.IAVSpeechSynthesisProviderRequest = AVSpeechSynthesisProviderRequest{}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVSpeechSynthesisProviderRequestClass AVSpeechSynthesisProviderRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_AVSpeechSynthesisProviderRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderRequest) JobIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("jobIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderRequest) SetJobIdentifier(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setJobIdentifier:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderRequest) SetSsmlRepresentation(value string) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setSsmlRepresentation:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVSpeechSynthesisProviderRequest) SetVoice(value publicapi.IAVSpeechSynthesisProviderVoice) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setVoice:"), value)
}

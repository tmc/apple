// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// TTSSpeechSynthesizerDelegate protocol.
type TTSSpeechSynthesizerDelegate interface {
	objectivec.IObject

	// SpeechSynthesizerDidContinueSpeakingRequest protocol.
	SpeechSynthesizerDidContinueSpeakingRequest(synthesizer objectivec.IObject, request objectivec.IObject)

	// SpeechSynthesizerDidEncounterMarkerForRequest protocol.
	SpeechSynthesizerDidEncounterMarkerForRequest(synthesizer objectivec.IObject, marker objectivec.IObject, request objectivec.IObject)

	// SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyPhonemesSpokenWithError protocol.
	SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyPhonemesSpokenWithError(synthesizer objectivec.IObject, request objectivec.IObject, successfully bool, spoken objectivec.IObject, error_ objectivec.IObject)

	// SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyWithError protocol.
	SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyWithError(synthesizer objectivec.IObject, request objectivec.IObject, successfully bool, error_ objectivec.IObject)

	// SpeechSynthesizerDidPauseSpeakingRequest protocol.
	SpeechSynthesizerDidPauseSpeakingRequest(synthesizer objectivec.IObject, request objectivec.IObject)

	// SpeechSynthesizerDidStartSpeakingRequest protocol.
	SpeechSynthesizerDidStartSpeakingRequest(synthesizer objectivec.IObject, request objectivec.IObject)

	// SpeechSynthesizerWillSpeakRangeOfSpeechStringForRequest protocol.
	SpeechSynthesizerWillSpeakRangeOfSpeechStringForRequest(synthesizer objectivec.IObject, string_ foundation.NSRange, request objectivec.IObject)
}

// TTSSpeechSynthesizerDelegateObject wraps an existing Objective-C object that conforms to the TTSSpeechSynthesizerDelegate protocol.
type TTSSpeechSynthesizerDelegateObject struct {
	objectivec.Object
}

func (o TTSSpeechSynthesizerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// TTSSpeechSynthesizerDelegateObjectFromID constructs a [TTSSpeechSynthesizerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func TTSSpeechSynthesizerDelegateObjectFromID(id objc.ID) TTSSpeechSynthesizerDelegateObject {
	return TTSSpeechSynthesizerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o TTSSpeechSynthesizerDelegateObject) SpeechSynthesizerDidContinueSpeakingRequest(synthesizer objectivec.IObject, request objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("speechSynthesizer:didContinueSpeakingRequest:"), synthesizer, request)
}
func (o TTSSpeechSynthesizerDelegateObject) SpeechSynthesizerDidEncounterMarkerForRequest(synthesizer objectivec.IObject, marker objectivec.IObject, request objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("speechSynthesizer:didEncounterMarker:forRequest:"), synthesizer, marker, request)
}
func (o TTSSpeechSynthesizerDelegateObject) SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyPhonemesSpokenWithError(synthesizer objectivec.IObject, request objectivec.IObject, successfully bool, spoken objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("speechSynthesizer:didFinishSpeakingRequest:successfully:phonemesSpoken:withError:"), synthesizer, request, successfully, spoken, error_)
}
func (o TTSSpeechSynthesizerDelegateObject) SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyWithError(synthesizer objectivec.IObject, request objectivec.IObject, successfully bool, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("speechSynthesizer:didFinishSpeakingRequest:successfully:withError:"), synthesizer, request, successfully, error_)
}
func (o TTSSpeechSynthesizerDelegateObject) SpeechSynthesizerDidPauseSpeakingRequest(synthesizer objectivec.IObject, request objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("speechSynthesizer:didPauseSpeakingRequest:"), synthesizer, request)
}
func (o TTSSpeechSynthesizerDelegateObject) SpeechSynthesizerDidStartSpeakingRequest(synthesizer objectivec.IObject, request objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("speechSynthesizer:didStartSpeakingRequest:"), synthesizer, request)
}
func (o TTSSpeechSynthesizerDelegateObject) SpeechSynthesizerWillSpeakRangeOfSpeechStringForRequest(synthesizer objectivec.IObject, string_ foundation.NSRange, request objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("speechSynthesizer:willSpeakRangeOfSpeechString:forRequest:"), synthesizer, string_, request)
}

// TTSSpeechSynthesizerDelegateConfig holds optional typed callbacks for [TTSSpeechSynthesizerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type TTSSpeechSynthesizerDelegateConfig struct {

	// Other Methods
	SpeechSynthesizerDidContinueSpeakingRequest                                  func(synthesizer objectivec.IObject, request objectivec.IObject)
	SpeechSynthesizerDidEncounterMarkerForRequest                                func(synthesizer objectivec.IObject, marker objectivec.IObject, request objectivec.IObject)
	SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyPhonemesSpokenWithError func(synthesizer objectivec.IObject, request objectivec.IObject, successfully bool, spoken objectivec.IObject, error_ objectivec.IObject)
	SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyWithError               func(synthesizer objectivec.IObject, request objectivec.IObject, successfully bool, error_ objectivec.IObject)
	SpeechSynthesizerDidPauseSpeakingRequest                                     func(synthesizer objectivec.IObject, request objectivec.IObject)
	SpeechSynthesizerDidStartSpeakingRequest                                     func(synthesizer objectivec.IObject, request objectivec.IObject)
	SpeechSynthesizerWillSpeakRangeOfSpeechStringForRequest                      func(synthesizer objectivec.IObject, string_ foundation.NSRange, request objectivec.IObject)
}

// NewTTSSpeechSynthesizerDelegate creates an Objective-C object implementing the [TTSSpeechSynthesizerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [TTSSpeechSynthesizerDelegateObject] satisfies the [TTSSpeechSynthesizerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewTTSSpeechSynthesizerDelegate(config TTSSpeechSynthesizerDelegateConfig) TTSSpeechSynthesizerDelegateObject {
	instance, err := delegateClassTTSSpeechSynthesizerDelegate.New(&config, []bool{
		config.SpeechSynthesizerDidContinueSpeakingRequest != nil,
		config.SpeechSynthesizerDidEncounterMarkerForRequest != nil,
		config.SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyPhonemesSpokenWithError != nil,
		config.SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyWithError != nil,
		config.SpeechSynthesizerDidPauseSpeakingRequest != nil,
		config.SpeechSynthesizerDidStartSpeakingRequest != nil,
		config.SpeechSynthesizerWillSpeakRangeOfSpeechStringForRequest != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewTTSSpeechSynthesizerDelegate: %v", err))
	}
	return TTSSpeechSynthesizerDelegateObjectFromID(instance)
}

// delegateClassTTSSpeechSynthesizerDelegate holds the Objective-C classes behind
// [NewTTSSpeechSynthesizerDelegate]. Its methods are shared by every object and find the
// object's [TTSSpeechSynthesizerDelegateConfig] with [objc.DelegateConfig].
var delegateClassTTSSpeechSynthesizerDelegate = objc.NewDelegateClass("TTSSpeechSynthesizerDelegate",
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didContinueSpeakingRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, requestID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*TTSSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidContinueSpeakingRequest == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidContinueSpeakingRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("TTSSpeechSynthesizerDelegate", "speechSynthesizer:didContinueSpeakingRequest:")
				}
			}()
			synthesizer := objectivec.ObjectFromID(synthesizerID)
			request := objectivec.ObjectFromID(requestID)
			fn(synthesizer, request)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didEncounterMarker:forRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, markerID objc.ID, requestID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*TTSSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidEncounterMarkerForRequest == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidEncounterMarkerForRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("TTSSpeechSynthesizerDelegate", "speechSynthesizer:didEncounterMarker:forRequest:")
				}
			}()
			synthesizer := objectivec.ObjectFromID(synthesizerID)
			marker := objectivec.ObjectFromID(markerID)
			request := objectivec.ObjectFromID(requestID)
			fn(synthesizer, marker, request)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didFinishSpeakingRequest:successfully:phonemesSpoken:withError:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, requestID objc.ID, successfully bool, spokenID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*TTSSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyPhonemesSpokenWithError == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyPhonemesSpokenWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("TTSSpeechSynthesizerDelegate", "speechSynthesizer:didFinishSpeakingRequest:successfully:phonemesSpoken:withError:")
				}
			}()
			synthesizer := objectivec.ObjectFromID(synthesizerID)
			request := objectivec.ObjectFromID(requestID)
			spoken := objectivec.ObjectFromID(spokenID)
			error_ := objectivec.ObjectFromID(error_ID)
			fn(synthesizer, request, successfully, spoken, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didFinishSpeakingRequest:successfully:withError:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, requestID objc.ID, successfully bool, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*TTSSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyWithError == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidFinishSpeakingRequestSuccessfullyWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("TTSSpeechSynthesizerDelegate", "speechSynthesizer:didFinishSpeakingRequest:successfully:withError:")
				}
			}()
			synthesizer := objectivec.ObjectFromID(synthesizerID)
			request := objectivec.ObjectFromID(requestID)
			error_ := objectivec.ObjectFromID(error_ID)
			fn(synthesizer, request, successfully, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didPauseSpeakingRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, requestID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*TTSSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidPauseSpeakingRequest == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidPauseSpeakingRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("TTSSpeechSynthesizerDelegate", "speechSynthesizer:didPauseSpeakingRequest:")
				}
			}()
			synthesizer := objectivec.ObjectFromID(synthesizerID)
			request := objectivec.ObjectFromID(requestID)
			fn(synthesizer, request)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didStartSpeakingRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, requestID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*TTSSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidStartSpeakingRequest == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidStartSpeakingRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("TTSSpeechSynthesizerDelegate", "speechSynthesizer:didStartSpeakingRequest:")
				}
			}()
			synthesizer := objectivec.ObjectFromID(synthesizerID)
			request := objectivec.ObjectFromID(requestID)
			fn(synthesizer, request)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:willSpeakRangeOfSpeechString:forRequest:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, string_ foundation.NSRange, requestID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*TTSSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerWillSpeakRangeOfSpeechStringForRequest == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerWillSpeakRangeOfSpeechStringForRequest
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("TTSSpeechSynthesizerDelegate", "speechSynthesizer:willSpeakRangeOfSpeechString:forRequest:")
				}
			}()
			synthesizer := objectivec.ObjectFromID(synthesizerID)
			request := objectivec.ObjectFromID(requestID)
			fn(synthesizer, string_, request)
			_delegateDone = true
		},
	},
)

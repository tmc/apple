// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A delegate protocol that contains optional methods you can implement to respond to events that occur during speech synthesis.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate
type AVSpeechSynthesizerDelegate interface {
	objectivec.IObject
}

// AVSpeechSynthesizerDelegateObject wraps an existing Objective-C object that conforms to the AVSpeechSynthesizerDelegate protocol.
type AVSpeechSynthesizerDelegateObject struct {
	objectivec.Object
}

func (o AVSpeechSynthesizerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVSpeechSynthesizerDelegateObjectFromID constructs a [AVSpeechSynthesizerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVSpeechSynthesizerDelegateObjectFromID(id objc.ID) AVSpeechSynthesizerDelegateObject {
	return AVSpeechSynthesizerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate when the synthesizer begins speaking an utterance.
//
// synthesizer: The speech synthesizer that starts speaking the utterance.
//
// utterance: The utterance that the speech synthesizer starts speaking.
//
// # Discussion
//
// If the utterance’s [AVSpeechUtterance.PreUtteranceDelay] property is
// greater than zero, the system calls this method after the delay completes
// and speech begins.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate/speechSynthesizer(_:didStart:)
func (o AVSpeechSynthesizerDelegateObject) SpeechSynthesizerDidStartSpeechUtterance(synthesizer IAVSpeechSynthesizer, utterance IAVSpeechUtterance) {
	objc.Send[struct{}](o.ID, objc.Sel("speechSynthesizer:didStartSpeechUtterance:"), synthesizer, utterance)
}

// Tells the delegate when the synthesizer is about to speak a portion of an
// utterance’s text.
//
// synthesizer: The speech synthesizer that’s about to speak an utterance.
//
// characterRange: The range of characters in the utterance’s
// [AVSpeechUtterance.SpeechString] that correspond to the unit of speech the
// synthesizer is about to speak.
//
// utterance: The utterance that the speech synthesizer is about to speak.
//
// # Discussion
//
// The system calls this method once for each unit of speech in the
// utterance’s text, which is generally a word.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate/speechSynthesizer(_:willSpeakRangeOfSpeechString:utterance:)
func (o AVSpeechSynthesizerDelegateObject) SpeechSynthesizerWillSpeakRangeOfSpeechStringUtterance(synthesizer IAVSpeechSynthesizer, characterRange foundation.NSRange, utterance IAVSpeechUtterance) {
	objc.Send[struct{}](o.ID, objc.Sel("speechSynthesizer:willSpeakRangeOfSpeechString:utterance:"), synthesizer, characterRange, utterance)
}

// Tells the delegate when the synthesizer is about to speak a marker of an
// utterance’s text.
//
// synthesizer: The speech synthesizer that’s about to speak a marker of an utterance.
//
// marker: The synthesized audio that the speech synthesizer is about to speak.
//
// utterance: The utterance that the speech synthesizer pauses speaking.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate/speechSynthesizer(_:willSpeak:utterance:)
func (o AVSpeechSynthesizerDelegateObject) SpeechSynthesizerWillSpeakMarkerUtterance(synthesizer IAVSpeechSynthesizer, marker IAVSpeechSynthesisMarker, utterance IAVSpeechUtterance) {
	objc.Send[struct{}](o.ID, objc.Sel("speechSynthesizer:willSpeakMarker:utterance:"), synthesizer, marker, utterance)
}

// Tells the delegate when the synthesizer pauses while speaking an utterance.
//
// synthesizer: The speech synthesizer that pauses speaking the utterance.
//
// utterance: The utterance that the speech synthesizer pauses speaking.
//
// # Discussion
//
// The system only calls this method if a speech synthesizer is speaking an
// utterance and the system calls its
// [AVSpeechSynthesizer.PauseSpeakingAtBoundary] method. The system doesn’t
// call this method if the synthesizer is in a delay between utterances when
// speech pauses.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate/speechSynthesizer(_:didPause:)
func (o AVSpeechSynthesizerDelegateObject) SpeechSynthesizerDidPauseSpeechUtterance(synthesizer IAVSpeechSynthesizer, utterance IAVSpeechUtterance) {
	objc.Send[struct{}](o.ID, objc.Sel("speechSynthesizer:didPauseSpeechUtterance:"), synthesizer, utterance)
}

// Tells the delegate when the synthesizer resumes speaking an utterance after
// pausing.
//
// synthesizer: The speech synthesizer that resumes speaking the utterance.
//
// utterance: The utterance that the speech synthesizer resumes speaking.
//
// # Discussion
//
// The system only calls this method if a speech synthesizer pauses speaking
// and the system calls its [AVSpeechSynthesizer.PauseSpeakingAtBoundary]
// method. The system doesn’t call this method if the synthesizer pauses
// while in a delay between utterances.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate/speechSynthesizer(_:didContinue:)
func (o AVSpeechSynthesizerDelegateObject) SpeechSynthesizerDidContinueSpeechUtterance(synthesizer IAVSpeechSynthesizer, utterance IAVSpeechUtterance) {
	objc.Send[struct{}](o.ID, objc.Sel("speechSynthesizer:didContinueSpeechUtterance:"), synthesizer, utterance)
}

// Tells the delegate when the synthesizer finishes speaking an utterance.
//
// synthesizer: The speech synthesizer that finishes speaking the utterance.
//
// utterance: The utterance that the speech synthesizer finishes speaking.
//
// # Discussion
//
// The system ignores the final utterance’s
// [AVSpeechUtterance.PostUtteranceDelay] and calls this method immediately
// when speech ends.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate/speechSynthesizer(_:didFinish:)
func (o AVSpeechSynthesizerDelegateObject) SpeechSynthesizerDidFinishSpeechUtterance(synthesizer IAVSpeechSynthesizer, utterance IAVSpeechUtterance) {
	objc.Send[struct{}](o.ID, objc.Sel("speechSynthesizer:didFinishSpeechUtterance:"), synthesizer, utterance)
}

// Tells the delegate when the synthesizer cancels speaking an utterance.
//
// synthesizer: The speech synthesizer that cancels speaking the utterance.
//
// utterance: The utterance that the speech synthesizer cancels speaking.
//
// # Discussion
//
// The system only calls this method if a speech synthesizer is speaking an
// utterance and the system calls its
// [AVSpeechSynthesizer.StopSpeakingAtBoundary] method. The system doesn’t
// call this method if the synthesizer is in a delay between utterances when
// speech stops, and it doesn’t call it for unspoken utterances.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVSpeechSynthesizerDelegate/speechSynthesizer(_:didCancel:)
func (o AVSpeechSynthesizerDelegateObject) SpeechSynthesizerDidCancelSpeechUtterance(synthesizer IAVSpeechSynthesizer, utterance IAVSpeechUtterance) {
	objc.Send[struct{}](o.ID, objc.Sel("speechSynthesizer:didCancelSpeechUtterance:"), synthesizer, utterance)
}

// AVSpeechSynthesizerDelegateConfig holds optional typed callbacks for [AVSpeechSynthesizerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfaudio/avspeechsynthesizerdelegate
type AVSpeechSynthesizerDelegateConfig struct {

	// Responding to speech synthesis events
	// SpeechSynthesizerWillSpeakRangeOfSpeechStringUtterance — Tells the delegate when the synthesizer is about to speak a portion of an utterance’s text.
	SpeechSynthesizerWillSpeakRangeOfSpeechStringUtterance func(synthesizer AVSpeechSynthesizer, characterRange foundation.NSRange, utterance AVSpeechUtterance)

	// Other Methods
	// SpeechSynthesizerDidStartSpeechUtterance — Tells the delegate when the synthesizer begins speaking an utterance.
	SpeechSynthesizerDidStartSpeechUtterance func(synthesizer AVSpeechSynthesizer, utterance AVSpeechUtterance)
	// SpeechSynthesizerWillSpeakMarkerUtterance — Tells the delegate when the synthesizer is about to speak a marker of an utterance’s text.
	SpeechSynthesizerWillSpeakMarkerUtterance func(synthesizer AVSpeechSynthesizer, marker AVSpeechSynthesisMarker, utterance AVSpeechUtterance)
	// SpeechSynthesizerDidPauseSpeechUtterance — Tells the delegate when the synthesizer pauses while speaking an utterance.
	SpeechSynthesizerDidPauseSpeechUtterance func(synthesizer AVSpeechSynthesizer, utterance AVSpeechUtterance)
	// SpeechSynthesizerDidContinueSpeechUtterance — Tells the delegate when the synthesizer resumes speaking an utterance after pausing.
	SpeechSynthesizerDidContinueSpeechUtterance func(synthesizer AVSpeechSynthesizer, utterance AVSpeechUtterance)
	// SpeechSynthesizerDidFinishSpeechUtterance — Tells the delegate when the synthesizer finishes speaking an utterance.
	SpeechSynthesizerDidFinishSpeechUtterance func(synthesizer AVSpeechSynthesizer, utterance AVSpeechUtterance)
	// SpeechSynthesizerDidCancelSpeechUtterance — Tells the delegate when the synthesizer cancels speaking an utterance.
	SpeechSynthesizerDidCancelSpeechUtterance func(synthesizer AVSpeechSynthesizer, utterance AVSpeechUtterance)
}

// NewAVSpeechSynthesizerDelegate creates an Objective-C object implementing the [AVSpeechSynthesizerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVSpeechSynthesizerDelegateObject] satisfies the [AVSpeechSynthesizerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfaudio/avspeechsynthesizerdelegate
func NewAVSpeechSynthesizerDelegate(config AVSpeechSynthesizerDelegateConfig) AVSpeechSynthesizerDelegateObject {
	instance, err := delegateClassAVSpeechSynthesizerDelegate.New(&config, []bool{
		config.SpeechSynthesizerDidStartSpeechUtterance != nil,
		config.SpeechSynthesizerWillSpeakRangeOfSpeechStringUtterance != nil,
		config.SpeechSynthesizerWillSpeakMarkerUtterance != nil,
		config.SpeechSynthesizerDidPauseSpeechUtterance != nil,
		config.SpeechSynthesizerDidContinueSpeechUtterance != nil,
		config.SpeechSynthesizerDidFinishSpeechUtterance != nil,
		config.SpeechSynthesizerDidCancelSpeechUtterance != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVSpeechSynthesizerDelegate: %v", err))
	}
	return AVSpeechSynthesizerDelegateObjectFromID(instance)
}

// delegateClassAVSpeechSynthesizerDelegate holds the Objective-C classes behind
// [NewAVSpeechSynthesizerDelegate]. Its methods are shared by every object and find the
// object's [AVSpeechSynthesizerDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVSpeechSynthesizerDelegate = objc.NewDelegateClass("AVSpeechSynthesizerDelegate",
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didStartSpeechUtterance:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, utteranceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidStartSpeechUtterance == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidStartSpeechUtterance
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVSpeechSynthesizerDelegate", "speechSynthesizer:didStartSpeechUtterance:")
				}
			}()
			synthesizer := AVSpeechSynthesizerFromID(synthesizerID)
			utterance := AVSpeechUtteranceFromID(utteranceID)
			fn(synthesizer, utterance)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:willSpeakRangeOfSpeechString:utterance:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, characterRange foundation.NSRange, utteranceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerWillSpeakRangeOfSpeechStringUtterance == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerWillSpeakRangeOfSpeechStringUtterance
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVSpeechSynthesizerDelegate", "speechSynthesizer:willSpeakRangeOfSpeechString:utterance:")
				}
			}()
			synthesizer := AVSpeechSynthesizerFromID(synthesizerID)
			utterance := AVSpeechUtteranceFromID(utteranceID)
			fn(synthesizer, characterRange, utterance)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:willSpeakMarker:utterance:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, markerID objc.ID, utteranceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerWillSpeakMarkerUtterance == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerWillSpeakMarkerUtterance
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVSpeechSynthesizerDelegate", "speechSynthesizer:willSpeakMarker:utterance:")
				}
			}()
			synthesizer := AVSpeechSynthesizerFromID(synthesizerID)
			marker := AVSpeechSynthesisMarkerFromID(markerID)
			utterance := AVSpeechUtteranceFromID(utteranceID)
			fn(synthesizer, marker, utterance)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didPauseSpeechUtterance:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, utteranceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidPauseSpeechUtterance == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidPauseSpeechUtterance
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVSpeechSynthesizerDelegate", "speechSynthesizer:didPauseSpeechUtterance:")
				}
			}()
			synthesizer := AVSpeechSynthesizerFromID(synthesizerID)
			utterance := AVSpeechUtteranceFromID(utteranceID)
			fn(synthesizer, utterance)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didContinueSpeechUtterance:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, utteranceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidContinueSpeechUtterance == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidContinueSpeechUtterance
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVSpeechSynthesizerDelegate", "speechSynthesizer:didContinueSpeechUtterance:")
				}
			}()
			synthesizer := AVSpeechSynthesizerFromID(synthesizerID)
			utterance := AVSpeechUtteranceFromID(utteranceID)
			fn(synthesizer, utterance)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didFinishSpeechUtterance:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, utteranceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidFinishSpeechUtterance == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidFinishSpeechUtterance
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVSpeechSynthesizerDelegate", "speechSynthesizer:didFinishSpeechUtterance:")
				}
			}()
			synthesizer := AVSpeechSynthesizerFromID(synthesizerID)
			utterance := AVSpeechUtteranceFromID(utteranceID)
			fn(synthesizer, utterance)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "speechSynthesizer:didCancelSpeechUtterance:",
		Fn: func(self objc.ID, _cmd objc.SEL, synthesizerID objc.ID, utteranceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVSpeechSynthesizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechSynthesizerDidCancelSpeechUtterance == nil {
				return
			}
			fn := _delegateConfig.SpeechSynthesizerDidCancelSpeechUtterance
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVSpeechSynthesizerDelegate", "speechSynthesizer:didCancelSpeechUtterance:")
				}
			}()
			synthesizer := AVSpeechSynthesizerFromID(synthesizerID)
			utterance := AVSpeechUtteranceFromID(utteranceID)
			fn(synthesizer, utterance)
			_delegateDone = true
		},
	},
)

// Code generated from Apple documentation for Speech. DO NOT EDIT.

package speech

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that you adopt in your objects to track the availability of a speech recognizer.
//
// See: https://developer.apple.com/documentation/Speech/SFSpeechRecognizerDelegate
type SFSpeechRecognizerDelegate interface {
	objectivec.IObject
}

// SFSpeechRecognizerDelegateObject wraps an existing Objective-C object that conforms to the SFSpeechRecognizerDelegate protocol.
type SFSpeechRecognizerDelegateObject struct {
	objectivec.Object
}

func (o SFSpeechRecognizerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SFSpeechRecognizerDelegateObjectFromID constructs a [SFSpeechRecognizerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SFSpeechRecognizerDelegateObjectFromID(id objc.ID) SFSpeechRecognizerDelegateObject {
	return SFSpeechRecognizerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the availability of its associated speech
// recognizer changed.
//
// speechRecognizer: The [SFSpeechRecognizer] object whose availability changed.
//
// available: A Boolean value that indicates the new availability of the speech
// recognizer.
//
// See: https://developer.apple.com/documentation/Speech/SFSpeechRecognizerDelegate/speechRecognizer(_:availabilityDidChange:)
func (o SFSpeechRecognizerDelegateObject) SpeechRecognizerAvailabilityDidChange(speechRecognizer ISFSpeechRecognizer, available bool) {
	objc.Send[struct{}](o.ID, objc.Sel("speechRecognizer:availabilityDidChange:"), speechRecognizer, available)
}

// SFSpeechRecognizerDelegateConfig holds optional typed callbacks for [SFSpeechRecognizerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/speech/sfspeechrecognizerdelegate
type SFSpeechRecognizerDelegateConfig struct {

	// Monitoring speech recognizer availability
	// SpeechRecognizerAvailabilityDidChange — Tells the delegate that the availability of its associated speech recognizer changed.
	SpeechRecognizerAvailabilityDidChange func(speechRecognizer SFSpeechRecognizer, available bool)
}

// NewSFSpeechRecognizerDelegate creates an Objective-C object implementing the [SFSpeechRecognizerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [SFSpeechRecognizerDelegateObject] satisfies the [SFSpeechRecognizerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/speech/sfspeechrecognizerdelegate
func NewSFSpeechRecognizerDelegate(config SFSpeechRecognizerDelegateConfig) SFSpeechRecognizerDelegateObject {
	instance, err := delegateClassSFSpeechRecognizerDelegate.New(&config, []bool{
		config.SpeechRecognizerAvailabilityDidChange != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewSFSpeechRecognizerDelegate: %v", err))
	}
	return SFSpeechRecognizerDelegateObjectFromID(instance)
}

// delegateClassSFSpeechRecognizerDelegate holds the Objective-C classes behind
// [NewSFSpeechRecognizerDelegate]. Its methods are shared by every object and find the
// object's [SFSpeechRecognizerDelegateConfig] with [objc.DelegateConfig].
var delegateClassSFSpeechRecognizerDelegate = objc.NewDelegateClass("SFSpeechRecognizerDelegate",
	objc.DelegateMethod{
		Selector: "speechRecognizer:availabilityDidChange:",
		Fn: func(self objc.ID, _cmd objc.SEL, speechRecognizerID objc.ID, available bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SFSpeechRecognizerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SpeechRecognizerAvailabilityDidChange == nil {
				return
			}
			fn := _delegateConfig.SpeechRecognizerAvailabilityDidChange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SFSpeechRecognizerDelegate", "speechRecognizer:availabilityDidChange:")
				}
			}()
			speechRecognizer := SFSpeechRecognizerFromID(speechRecognizerID)
			fn(speechRecognizer, available)
			_delegateDone = true
		},
	},
)

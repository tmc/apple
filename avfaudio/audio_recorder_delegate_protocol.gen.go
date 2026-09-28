// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that defines the methods to respond to audio recording events and encoding errors.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioRecorderDelegate
type AVAudioRecorderDelegate interface {
	objectivec.IObject
}

// AVAudioRecorderDelegateObject wraps an existing Objective-C object that conforms to the AVAudioRecorderDelegate protocol.
type AVAudioRecorderDelegateObject struct {
	objectivec.Object
}

func (o AVAudioRecorderDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVAudioRecorderDelegateObjectFromID constructs a [AVAudioRecorderDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVAudioRecorderDelegateObjectFromID(id objc.ID) AVAudioRecorderDelegateObject {
	return AVAudioRecorderDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate when recording stops or finishes due to reaching its
// time limit.
//
// recorder: The audio recorder that finished recording.
//
// flag: A Boolean value that indicates whether the recording stopped successfully.
//
// # Discussion
//
// The system doesn’t call this method if the recorder stops due to an
// interruption.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioRecorderDelegate/audioRecorderDidFinishRecording(_:successfully:)
func (o AVAudioRecorderDelegateObject) AudioRecorderDidFinishRecordingSuccessfully(recorder IAVAudioRecorder, flag bool) {
	objc.Send[struct{}](o.ID, objc.Sel("audioRecorderDidFinishRecording:successfully:"), recorder, flag)
}

// Tells the delegate that the audio recorder encountered an encoding error
// during recording.
//
// recorder: The audio recorder that encountered the encoding error.
//
// error: An object that provides the details of the encoding error.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioRecorderDelegate/audioRecorderEncodeErrorDidOccur(_:error:)
func (o AVAudioRecorderDelegateObject) AudioRecorderEncodeErrorDidOccurError(recorder IAVAudioRecorder, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("audioRecorderEncodeErrorDidOccur:error:"), recorder, error_)
}

// Tells the delegate that the system interrupted the audio recording.
//
// recorder: The interrupted audio recorder.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioRecorderDelegate/audioRecorderBeginInterruption(_:)
func (o AVAudioRecorderDelegateObject) AudioRecorderBeginInterruption(recorder IAVAudioRecorder) {
	objc.Send[struct{}](o.ID, objc.Sel("audioRecorderBeginInterruption:"), recorder)
}

// Tells the delegate that the audio session interruption ended.
//
// recorder: The interrupted audio recorder.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioRecorderDelegate/audioRecorderEndInterruption(_:)
func (o AVAudioRecorderDelegateObject) AudioRecorderEndInterruption(recorder IAVAudioRecorder) {
	objc.Send[struct{}](o.ID, objc.Sel("audioRecorderEndInterruption:"), recorder)
}

// Tells the delegate that the audio session interruption ended with options.
//
// recorder: The interrupted audio recorder.
//
// flags: The options that indicate the state of the audio session.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioRecorderDelegate/audioRecorderEndInterruption(_:withOptions:)
func (o AVAudioRecorderDelegateObject) AudioRecorderEndInterruptionWithOptions(recorder IAVAudioRecorder, flags uint) {
	objc.Send[struct{}](o.ID, objc.Sel("audioRecorderEndInterruption:withOptions:"), recorder, flags)
}

// Tells the delegate that the audio session interruption ended with flags.
//
// recorder: The interrupted audio recorder.
//
// flags: The flags that indicate the state of the audio session.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioRecorderDelegate/audioRecorderEndInterruption(_:withFlags:)
func (o AVAudioRecorderDelegateObject) AudioRecorderEndInterruptionWithFlags(recorder IAVAudioRecorder, flags uint) {
	objc.Send[struct{}](o.ID, objc.Sel("audioRecorderEndInterruption:withFlags:"), recorder, flags)
}

// AVAudioRecorderDelegateConfig holds optional typed callbacks for [AVAudioRecorderDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfaudio/avaudiorecorderdelegate
type AVAudioRecorderDelegateConfig struct {

	// Responding to Recording Completion
	// AudioRecorderDidFinishRecordingSuccessfully — Tells the delegate when recording stops or finishes due to reaching its time limit.
	AudioRecorderDidFinishRecordingSuccessfully func(recorder AVAudioRecorder, flag bool)

	// Responding to Audio Encoding Errors
	// AudioRecorderEncodeErrorDidOccurError — Tells the delegate that the audio recorder encountered an encoding error during recording.
	AudioRecorderEncodeErrorDidOccurError func(recorder AVAudioRecorder, error_ foundation.NSError)
}

// NewAVAudioRecorderDelegate creates an Objective-C object implementing the [AVAudioRecorderDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVAudioRecorderDelegateObject] satisfies the [AVAudioRecorderDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfaudio/avaudiorecorderdelegate
func NewAVAudioRecorderDelegate(config AVAudioRecorderDelegateConfig) AVAudioRecorderDelegateObject {
	instance, err := delegateClassAVAudioRecorderDelegate.New(&config, []bool{
		config.AudioRecorderDidFinishRecordingSuccessfully != nil,
		config.AudioRecorderEncodeErrorDidOccurError != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVAudioRecorderDelegate: %v", err))
	}
	return AVAudioRecorderDelegateObjectFromID(instance)
}

// delegateClassAVAudioRecorderDelegate holds the Objective-C classes behind
// [NewAVAudioRecorderDelegate]. Its methods are shared by every object and find the
// object's [AVAudioRecorderDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVAudioRecorderDelegate = objc.NewDelegateClass("AVAudioRecorderDelegate",
	objc.DelegateMethod{
		Selector: "audioRecorderDidFinishRecording:successfully:",
		Fn: func(self objc.ID, _cmd objc.SEL, recorderID objc.ID, flag bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAudioRecorderDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AudioRecorderDidFinishRecordingSuccessfully == nil {
				return
			}
			fn := _delegateConfig.AudioRecorderDidFinishRecordingSuccessfully
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAudioRecorderDelegate", "audioRecorderDidFinishRecording:successfully:")
				}
			}()
			recorder := AVAudioRecorderFromID(recorderID)
			fn(recorder, flag)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "audioRecorderEncodeErrorDidOccur:error:",
		Fn: func(self objc.ID, _cmd objc.SEL, recorderID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAudioRecorderDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AudioRecorderEncodeErrorDidOccurError == nil {
				return
			}
			fn := _delegateConfig.AudioRecorderEncodeErrorDidOccurError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAudioRecorderDelegate", "audioRecorderEncodeErrorDidOccur:error:")
				}
			}()
			recorder := AVAudioRecorderFromID(recorderID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(recorder, error_)
			_delegateDone = true
		},
	},
)

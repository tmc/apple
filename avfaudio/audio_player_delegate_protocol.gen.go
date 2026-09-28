// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that defines the methods to respond to audio playback events and decoding errors.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioPlayerDelegate
type AVAudioPlayerDelegate interface {
	objectivec.IObject
}

// AVAudioPlayerDelegateObject wraps an existing Objective-C object that conforms to the AVAudioPlayerDelegate protocol.
type AVAudioPlayerDelegateObject struct {
	objectivec.Object
}

func (o AVAudioPlayerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVAudioPlayerDelegateObjectFromID constructs a [AVAudioPlayerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVAudioPlayerDelegateObjectFromID(id objc.ID) AVAudioPlayerDelegateObject {
	return AVAudioPlayerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate when the audio finishes playing.
//
// player: The audio player that finishes playing.
//
// flag: A Boolean value that indicates whether the audio finishes playing
// successfully.
//
// # Discussion
//
// The system doesn’t call this method on an audio interruption.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioPlayerDelegate/audioPlayerDidFinishPlaying(_:successfully:)
func (o AVAudioPlayerDelegateObject) AudioPlayerDidFinishPlayingSuccessfully(player IAVAudioPlayer, flag bool) {
	objc.Send[struct{}](o.ID, objc.Sel("audioPlayerDidFinishPlaying:successfully:"), player, flag)
}

// Tells the delegate when an audio player encounters a decoding error during
// playback.
//
// player: The audio player that encounters the decoding error.
//
// error: The decoding error.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioPlayerDelegate/audioPlayerDecodeErrorDidOccur(_:error:)
func (o AVAudioPlayerDelegateObject) AudioPlayerDecodeErrorDidOccurError(player IAVAudioPlayer, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("audioPlayerDecodeErrorDidOccur:error:"), player, error_)
}

// Tells the delegate when the system interrupts the audio player’s
// playback.
//
// player: The interrupted audio player.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioPlayerDelegate/audioPlayerBeginInterruption(_:)
func (o AVAudioPlayerDelegateObject) AudioPlayerBeginInterruption(player IAVAudioPlayer) {
	objc.Send[struct{}](o.ID, objc.Sel("audioPlayerBeginInterruption:"), player)
}

// Tells the delegate when the audio session interruption ends.
//
// player: The audio player with the interruption that ends.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioPlayerDelegate/audioPlayerEndInterruption(_:)
func (o AVAudioPlayerDelegateObject) AudioPlayerEndInterruption(player IAVAudioPlayer) {
	objc.Send[struct{}](o.ID, objc.Sel("audioPlayerEndInterruption:"), player)
}

// Tells the delegate when the audio session interruption ends with options.
//
// player: The audio player with the interruption that ends.
//
// flags: The options that indicate the state of the audio session.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioPlayerDelegate/audioPlayerEndInterruption(_:withOptions:)
func (o AVAudioPlayerDelegateObject) AudioPlayerEndInterruptionWithOptions(player IAVAudioPlayer, flags uint) {
	objc.Send[struct{}](o.ID, objc.Sel("audioPlayerEndInterruption:withOptions:"), player, flags)
}

// Tells the delegate when the audio session interruption ends with flags.
//
// player: The audio player with the interruption that ends.
//
// flags: The flags that indicate the state of the audio session.
//
// See: https://developer.apple.com/documentation/AVFAudio/AVAudioPlayerDelegate/audioPlayerEndInterruption(_:withFlags:)
func (o AVAudioPlayerDelegateObject) AudioPlayerEndInterruptionWithFlags(player IAVAudioPlayer, flags uint) {
	objc.Send[struct{}](o.ID, objc.Sel("audioPlayerEndInterruption:withFlags:"), player, flags)
}

// AVAudioPlayerDelegateConfig holds optional typed callbacks for [AVAudioPlayerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfaudio/avaudioplayerdelegate
type AVAudioPlayerDelegateConfig struct {

	// Responding to Playback Completion
	// AudioPlayerDidFinishPlayingSuccessfully — Tells the delegate when the audio finishes playing.
	AudioPlayerDidFinishPlayingSuccessfully func(player AVAudioPlayer, flag bool)

	// Responding to Audio Decoding Errors
	// AudioPlayerDecodeErrorDidOccurError — Tells the delegate when an audio player encounters a decoding error during playback.
	AudioPlayerDecodeErrorDidOccurError func(player AVAudioPlayer, error_ foundation.NSError)
}

// NewAVAudioPlayerDelegate creates an Objective-C object implementing the [AVAudioPlayerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVAudioPlayerDelegateObject] satisfies the [AVAudioPlayerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfaudio/avaudioplayerdelegate
func NewAVAudioPlayerDelegate(config AVAudioPlayerDelegateConfig) AVAudioPlayerDelegateObject {
	instance, err := delegateClassAVAudioPlayerDelegate.New(&config, []bool{
		config.AudioPlayerDidFinishPlayingSuccessfully != nil,
		config.AudioPlayerDecodeErrorDidOccurError != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVAudioPlayerDelegate: %v", err))
	}
	return AVAudioPlayerDelegateObjectFromID(instance)
}

// delegateClassAVAudioPlayerDelegate holds the Objective-C classes behind
// [NewAVAudioPlayerDelegate]. Its methods are shared by every object and find the
// object's [AVAudioPlayerDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVAudioPlayerDelegate = objc.NewDelegateClass("AVAudioPlayerDelegate",
	objc.DelegateMethod{
		Selector: "audioPlayerDidFinishPlaying:successfully:",
		Fn: func(self objc.ID, _cmd objc.SEL, playerID objc.ID, flag bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAudioPlayerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AudioPlayerDidFinishPlayingSuccessfully == nil {
				return
			}
			fn := _delegateConfig.AudioPlayerDidFinishPlayingSuccessfully
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAudioPlayerDelegate", "audioPlayerDidFinishPlaying:successfully:")
				}
			}()
			player := AVAudioPlayerFromID(playerID)
			fn(player, flag)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "audioPlayerDecodeErrorDidOccur:error:",
		Fn: func(self objc.ID, _cmd objc.SEL, playerID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAudioPlayerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AudioPlayerDecodeErrorDidOccurError == nil {
				return
			}
			fn := _delegateConfig.AudioPlayerDecodeErrorDidOccurError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAudioPlayerDelegate", "audioPlayerDecodeErrorDidOccur:error:")
				}
			}()
			player := AVAudioPlayerFromID(playerID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(player, error_)
			_delegateDone = true
		},
	},
)

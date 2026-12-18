// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// AVAudioPlayerDelegate protocol.
type AVAudioPlayerDelegate interface {
	objectivec.IObject

	// AudioPlayerDecodeErrorDidOccurError protocol.
	AudioPlayerDecodeErrorDidOccurError(occur objectivec.IObject, error_ objectivec.IObject)

	// AudioPlayerDidFinishPlayingSuccessfully protocol.
	AudioPlayerDidFinishPlayingSuccessfully(playing objectivec.IObject, successfully bool)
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

func (o AVAudioPlayerDelegateObject) AudioPlayerDecodeErrorDidOccurError(occur objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("audioPlayerDecodeErrorDidOccur:error:"), occur, error_)
}
func (o AVAudioPlayerDelegateObject) AudioPlayerDidFinishPlayingSuccessfully(playing objectivec.IObject, successfully bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("audioPlayerDidFinishPlaying:successfully:"), playing, successfully)
}

// AVAudioPlayerDelegateConfig holds optional typed callbacks for [AVAudioPlayerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type AVAudioPlayerDelegateConfig struct {

	// Other Methods
	AudioPlayerDecodeErrorDidOccurError     func(occur objectivec.IObject, error_ objectivec.IObject)
	AudioPlayerDidFinishPlayingSuccessfully func(playing objectivec.IObject, successfully bool)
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
func NewAVAudioPlayerDelegate(config AVAudioPlayerDelegateConfig) AVAudioPlayerDelegateObject {
	instance, err := delegateClassAVAudioPlayerDelegate.New(&config, []bool{
		config.AudioPlayerDecodeErrorDidOccurError != nil,
		config.AudioPlayerDidFinishPlayingSuccessfully != nil,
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
		Selector: "audioPlayerDecodeErrorDidOccur:error:",
		Fn: func(self objc.ID, _cmd objc.SEL, occurID objc.ID, error_ID objc.ID) {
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
			occur := objectivec.ObjectFromID(occurID)
			error_ := objectivec.ObjectFromID(error_ID)
			fn(occur, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "audioPlayerDidFinishPlaying:successfully:",
		Fn: func(self objc.ID, _cmd objc.SEL, playingID objc.ID, successfully bool) {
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
			playing := objectivec.ObjectFromID(playingID)
			fn(playing, successfully)
			_delegateDone = true
		},
	},
)

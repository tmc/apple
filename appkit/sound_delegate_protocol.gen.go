// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods implemented by delegates of [NSSound](<https://developer.apple.com/documentation/AppKit/NSSound>) objects.
//
// See: https://developer.apple.com/documentation/AppKit/NSSoundDelegate
type NSSoundDelegate interface {
	objectivec.IObject
}

// NSSoundDelegateObject wraps an existing Objective-C object that conforms to the NSSoundDelegate protocol.
type NSSoundDelegateObject struct {
	objectivec.Object
}

func (o NSSoundDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSSoundDelegateObjectFromID constructs a [NSSoundDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSSoundDelegateObjectFromID(id objc.ID) NSSoundDelegateObject {
	return NSSoundDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// This delegate method is called when an [NSSound] instance has completed
// playback of its sound data.
//
// sound: The [NSSound] that has completed playback of its sound data.
//
// flag: true when playback was successful; false otherwise.
//
// See: https://developer.apple.com/documentation/AppKit/NSSoundDelegate/sound(_:didFinishPlaying:)
func (o NSSoundDelegateObject) SoundDidFinishPlaying(sound INSSound, flag bool) {
	objc.Send[struct{}](o.ID, objc.Sel("sound:didFinishPlaying:"), sound, flag)
}

// NSSoundDelegateConfig holds optional typed callbacks for [NSSoundDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nssounddelegate
type NSSoundDelegateConfig struct {

	// Playing Sounds
	// SoundDidFinishPlaying — This delegate method is called when an [NSSound] instance has completed playback of its sound data.
	SoundDidFinishPlaying func(sound NSSound, flag bool)
}

// NewNSSoundDelegate creates an Objective-C object implementing the [NSSoundDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSSoundDelegateObject] satisfies the [NSSoundDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nssounddelegate
func NewNSSoundDelegate(config NSSoundDelegateConfig) NSSoundDelegateObject {
	instance, err := delegateClassNSSoundDelegate.New(&config, []bool{
		config.SoundDidFinishPlaying != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSSoundDelegate: %v", err))
	}
	return NSSoundDelegateObjectFromID(instance)
}

// delegateClassNSSoundDelegate holds the Objective-C classes behind
// [NewNSSoundDelegate]. Its methods are shared by every object and find the
// object's [NSSoundDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSSoundDelegate = objc.NewDelegateClass("NSSoundDelegate",
	objc.DelegateMethod{
		Selector: "sound:didFinishPlaying:",
		Fn: func(self objc.ID, _cmd objc.SEL, soundID objc.ID, flag bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSSoundDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SoundDidFinishPlaying == nil {
				return
			}
			fn := _delegateConfig.SoundDidFinishPlaying
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSSoundDelegate", "sound:didFinishPlaying:")
				}
			}()
			sound := NSSoundFromID(soundID)
			fn(sound, flag)
			_delegateDone = true
		},
	},
)

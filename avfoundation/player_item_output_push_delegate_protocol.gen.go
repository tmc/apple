// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that defines the methods to implement to respond to changes in the media data sequence.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemOutputPushDelegate
type AVPlayerItemOutputPushDelegate interface {
	objectivec.IObject
}

// AVPlayerItemOutputPushDelegateObject wraps an existing Objective-C object that conforms to the AVPlayerItemOutputPushDelegate protocol.
type AVPlayerItemOutputPushDelegateObject struct {
	objectivec.Object
}

func (o AVPlayerItemOutputPushDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVPlayerItemOutputPushDelegateObjectFromID constructs a [AVPlayerItemOutputPushDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVPlayerItemOutputPushDelegateObjectFromID(id objc.ID) AVPlayerItemOutputPushDelegateObject {
	return AVPlayerItemOutputPushDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the output is starting a new sequence of media
// data.
//
// output: The [AVPlayerItemOutput] object.
//
// # Discussion
//
// This method is invoked after any seeking and change in playback direction.
// If you are maintaining any queued future media data, you may want to
// discard those objects after receiving this message.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemOutputPushDelegate/outputSequenceWasFlushed(_:)
func (o AVPlayerItemOutputPushDelegateObject) OutputSequenceWasFlushed(output IAVPlayerItemOutput) {
	objc.Send[struct{}](o.ID, objc.Sel("outputSequenceWasFlushed:"), output)
}

// AVPlayerItemOutputPushDelegateConfig holds optional typed callbacks for [AVPlayerItemOutputPushDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avplayeritemoutputpushdelegate
type AVPlayerItemOutputPushDelegateConfig struct {

	// Flushing sequence state
	// OutputSequenceWasFlushed — Tells the delegate that the output is starting a new sequence of media data.
	OutputSequenceWasFlushed func(output AVPlayerItemOutput)
}

// NewAVPlayerItemOutputPushDelegate creates an Objective-C object implementing the [AVPlayerItemOutputPushDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVPlayerItemOutputPushDelegateObject] satisfies the [AVPlayerItemOutputPushDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avplayeritemoutputpushdelegate
func NewAVPlayerItemOutputPushDelegate(config AVPlayerItemOutputPushDelegateConfig) AVPlayerItemOutputPushDelegateObject {
	instance, err := delegateClassAVPlayerItemOutputPushDelegate.New(&config, []bool{
		config.OutputSequenceWasFlushed != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVPlayerItemOutputPushDelegate: %v", err))
	}
	return AVPlayerItemOutputPushDelegateObjectFromID(instance)
}

// delegateClassAVPlayerItemOutputPushDelegate holds the Objective-C classes behind
// [NewAVPlayerItemOutputPushDelegate]. Its methods are shared by every object and find the
// object's [AVPlayerItemOutputPushDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVPlayerItemOutputPushDelegate = objc.NewDelegateClass("AVPlayerItemOutputPushDelegate",
	objc.DelegateMethod{
		Selector: "outputSequenceWasFlushed:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVPlayerItemOutputPushDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OutputSequenceWasFlushed == nil {
				return
			}
			fn := _delegateConfig.OutputSequenceWasFlushed
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVPlayerItemOutputPushDelegate", "outputSequenceWasFlushed:")
				}
			}()
			output := AVPlayerItemOutputFromID(outputID)
			fn(output)
			_delegateDone = true
		},
	},
)

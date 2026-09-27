// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods you can implement to respond to pixel buffer changes.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemOutputPullDelegate
type AVPlayerItemOutputPullDelegate interface {
	objectivec.IObject
}

// AVPlayerItemOutputPullDelegateObject wraps an existing Objective-C object that conforms to the AVPlayerItemOutputPullDelegate protocol.
type AVPlayerItemOutputPullDelegateObject struct {
	objectivec.Object
}

func (o AVPlayerItemOutputPullDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVPlayerItemOutputPullDelegateObjectFromID constructs a [AVPlayerItemOutputPullDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVPlayerItemOutputPullDelegateObjectFromID(id objc.ID) AVPlayerItemOutputPullDelegateObject {
	return AVPlayerItemOutputPullDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that new samples are about to arrive.
//
// sender: The output object that sent the message.
//
// # Discussion
//
// You can use this method to prepare for any new sample data. This method is
// called at some point after a call to your video output object’s “
// method.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemOutputPullDelegate/outputMediaDataWillChange(_:)
func (o AVPlayerItemOutputPullDelegateObject) OutputMediaDataWillChange(sender IAVPlayerItemOutput) {
	objc.Send[struct{}](o.ID, objc.Sel("outputMediaDataWillChange:"), sender)
}

// Tells the delegate that a new sample sequence is commencing.
//
// output: The output object that sent the message.
//
// # Discussion
//
// This method is called after any attempt to seek or change the playback
// direction of the item’s content. If you are maintaining any queued future
// samples, you can use your implementation of this method to discard those
// samples.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemOutputPullDelegate/outputSequenceWasFlushed(_:)
func (o AVPlayerItemOutputPullDelegateObject) OutputSequenceWasFlushed(output IAVPlayerItemOutput) {
	objc.Send[struct{}](o.ID, objc.Sel("outputSequenceWasFlushed:"), output)
}

// AVPlayerItemOutputPullDelegateConfig holds optional typed callbacks for [AVPlayerItemOutputPullDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avplayeritemoutputpulldelegate
type AVPlayerItemOutputPullDelegateConfig struct {

	// Responding to pixel buffer changes
	// OutputMediaDataWillChange — Tells the delegate that new samples are about to arrive.
	OutputMediaDataWillChange func(sender AVPlayerItemOutput)
	// OutputSequenceWasFlushed — Tells the delegate that a new sample sequence is commencing.
	OutputSequenceWasFlushed func(output AVPlayerItemOutput)
}

// NewAVPlayerItemOutputPullDelegate creates an Objective-C object implementing the [AVPlayerItemOutputPullDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVPlayerItemOutputPullDelegateObject] satisfies the [AVPlayerItemOutputPullDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avplayeritemoutputpulldelegate
func NewAVPlayerItemOutputPullDelegate(config AVPlayerItemOutputPullDelegateConfig) AVPlayerItemOutputPullDelegateObject {
	instance, err := delegateClassAVPlayerItemOutputPullDelegate.New(&config, []bool{
		config.OutputMediaDataWillChange != nil,
		config.OutputSequenceWasFlushed != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVPlayerItemOutputPullDelegate: %v", err))
	}
	return AVPlayerItemOutputPullDelegateObjectFromID(instance)
}

// delegateClassAVPlayerItemOutputPullDelegate holds the Objective-C classes behind
// [NewAVPlayerItemOutputPullDelegate]. Its methods are shared by every object and find the
// object's [AVPlayerItemOutputPullDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVPlayerItemOutputPullDelegate = objc.NewDelegateClass("AVPlayerItemOutputPullDelegate",
	objc.DelegateMethod{
		Selector: "outputMediaDataWillChange:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVPlayerItemOutputPullDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OutputMediaDataWillChange == nil {
				return
			}
			fn := _delegateConfig.OutputMediaDataWillChange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVPlayerItemOutputPullDelegate", "outputMediaDataWillChange:")
				}
			}()
			sender := AVPlayerItemOutputFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "outputSequenceWasFlushed:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVPlayerItemOutputPullDelegateConfig)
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
					objc.NoteDelegatePanic("AVPlayerItemOutputPullDelegate", "outputSequenceWasFlushed:")
				}
			}()
			output := AVPlayerItemOutputFromID(outputID)
			fn(output)
			_delegateDone = true
		},
	},
)

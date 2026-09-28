// Code generated from Apple documentation for QuartzCore. DO NOT EDIT.

package quartzcore

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods your app can implement to respond when animations start and stop.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAAnimationDelegate
type CAAnimationDelegate interface {
	objectivec.IObject
}

// CAAnimationDelegateObject wraps an existing Objective-C object that conforms to the CAAnimationDelegate protocol.
type CAAnimationDelegateObject struct {
	objectivec.Object
}

func (o CAAnimationDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// CAAnimationDelegateObjectFromID constructs a [CAAnimationDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CAAnimationDelegateObjectFromID(id objc.ID) CAAnimationDelegateObject {
	return CAAnimationDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate the animation has started.
//
// anim: The [CAAnimation] object that has started.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAAnimationDelegate/animationDidStart(_:)
func (o CAAnimationDelegateObject) AnimationDidStart(anim ICAAnimation) {
	objc.Send[struct{}](o.ID, objc.Sel("animationDidStart:"), anim)
}

// Tells the delegate the animation has ended.
//
// anim: The [CAAnimation] object that has ended.
//
// flag: A flag indicating whether the animation has completed by reaching the end
// of its duration.
//
// # Discussion
//
// The animation may have ended because it has completed its active duration
// or because it has been removed from the layer it is attached to. `flag` is
// true if the animation reached the end of its duration without being
// removed.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAAnimationDelegate/animationDidStop(_:finished:)
func (o CAAnimationDelegateObject) AnimationDidStopFinished(anim ICAAnimation, flag bool) {
	objc.Send[struct{}](o.ID, objc.Sel("animationDidStop:finished:"), anim, flag)
}

// CAAnimationDelegateConfig holds optional typed callbacks for [CAAnimationDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/quartzcore/caanimationdelegate
type CAAnimationDelegateConfig struct {

	// Customizing Start and Stop Times
	// AnimationDidStart — Tells the delegate the animation has started.
	AnimationDidStart func(anim CAAnimation)
	// AnimationDidStopFinished — Tells the delegate the animation has ended.
	AnimationDidStopFinished func(anim CAAnimation, flag bool)
}

// NewCAAnimationDelegate creates an Objective-C object implementing the [CAAnimationDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [CAAnimationDelegateObject] satisfies the [CAAnimationDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/quartzcore/caanimationdelegate
func NewCAAnimationDelegate(config CAAnimationDelegateConfig) CAAnimationDelegateObject {
	instance, err := delegateClassCAAnimationDelegate.New(&config, []bool{
		config.AnimationDidStart != nil,
		config.AnimationDidStopFinished != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewCAAnimationDelegate: %v", err))
	}
	return CAAnimationDelegateObjectFromID(instance)
}

// delegateClassCAAnimationDelegate holds the Objective-C classes behind
// [NewCAAnimationDelegate]. Its methods are shared by every object and find the
// object's [CAAnimationDelegateConfig] with [objc.DelegateConfig].
var delegateClassCAAnimationDelegate = objc.NewDelegateClass("CAAnimationDelegate",
	objc.DelegateMethod{
		Selector: "animationDidStart:",
		Fn: func(self objc.ID, _cmd objc.SEL, animID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*CAAnimationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AnimationDidStart == nil {
				return
			}
			fn := _delegateConfig.AnimationDidStart
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("CAAnimationDelegate", "animationDidStart:")
				}
			}()
			anim := CAAnimationFromID(animID)
			fn(anim)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "animationDidStop:finished:",
		Fn: func(self objc.ID, _cmd objc.SEL, animID objc.ID, flag bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*CAAnimationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AnimationDidStopFinished == nil {
				return
			}
			fn := _delegateConfig.AnimationDidStopFinished
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("CAAnimationDelegate", "animationDidStop:finished:")
				}
			}()
			anim := CAAnimationFromID(animID)
			fn(anim, flag)
			_delegateDone = true
		},
	},
)

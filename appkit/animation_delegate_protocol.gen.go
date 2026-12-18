// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods implemented by delegates of [NSAnimation](<https://developer.apple.com/documentation/AppKit/NSAnimation>) objects.
//
// See: https://developer.apple.com/documentation/AppKit/NSAnimationDelegate
type NSAnimationDelegate interface {
	objectivec.IObject
}

// NSAnimationDelegateObject wraps an existing Objective-C object that conforms to the NSAnimationDelegate protocol.
type NSAnimationDelegateObject struct {
	objectivec.Object
}

func (o NSAnimationDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSAnimationDelegateObjectFromID constructs a [NSAnimationDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSAnimationDelegateObjectFromID(id objc.ID) NSAnimationDelegateObject {
	return NSAnimationDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Sent to the delegate when the specified animation completes its run.
//
// animation: The [NSAnimation] instance that completed its run.
//
// # Discussion
//
// When an [NSAnimation] object reaches the end of its planned duration, it
// has a progress value of 1.0.
//
// See: https://developer.apple.com/documentation/AppKit/NSAnimationDelegate/animationDidEnd(_:)
func (o NSAnimationDelegateObject) AnimationDidEnd(animation INSAnimation) {
	objc.Send[struct{}](o.ID, objc.Sel("animationDidEnd:"), animation)
}

// Sent to the delegate when the specified animation is stopped before it
// completes its run.
//
// animation: The [NSAnimation] instance that was stopped.
//
// # Discussion
//
// An [NSAnimation] object stops running when it receives a
// [NSAnimation.StopAnimation] message.
//
// See: https://developer.apple.com/documentation/AppKit/NSAnimationDelegate/animationDidStop(_:)
func (o NSAnimationDelegateObject) AnimationDidStop(animation INSAnimation) {
	objc.Send[struct{}](o.ID, objc.Sel("animationDidStop:"), animation)
}

// Sent to the delegate just after an animation is started.
//
// animation: The [NSAnimation] object that was just started.
//
// # Return Value
//
// false to cancel the animation, true to have the animation proceed.
//
// # Discussion
//
// The delegate is sent this message just after `animation` receives a
// [NSAnimation.StartAnimation] message. The delegate can use this method to
// prepare objects and resources for the effect.
//
// See: https://developer.apple.com/documentation/AppKit/NSAnimationDelegate/animationShouldStart(_:)
func (o NSAnimationDelegateObject) AnimationShouldStart(animation INSAnimation) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("animationShouldStart:"), animation)
	return rv
}

// Requests a custom curve value for the current progress value.
//
// animation: An [NSAnimation] object that is running.
//
// progress: A `float` value (typed as [NSAnimationProgress]) that indicates a progress
// mark of `animation`. This value is always between 0.0 and 1.0.
//
// # Return Value
//
// A `float` value representing a custom curve.
//
// # Discussion
//
// The delegate can compute and return a custom curve value for the given
// progress value. If the delegate does not implement this method,
// [NSAnimation] computes the current curve value.
//
// The animation:valueForProgress: message is sent to the delegate when an
// [NSAnimation] object receives a [NSAnimation.CurrentValue] message. The
// value the delegate returns is used as the value of
// [NSAnimation.CurrentValue]; if there is no delegate, or it doesn’t
// implement animation:valueForProgress:, [NSAnimation] computes and returns
// the current value. [NSAnimation] does not invoke
// [NSAnimation.CurrentValue]itself, but subclasses might.
//
// See the description of [NSAnimation.CurrentValue] for more information.
//
// See: https://developer.apple.com/documentation/AppKit/NSAnimationDelegate/animation(_:valueForProgress:)
func (o NSAnimationDelegateObject) AnimationValueForProgress(animation INSAnimation, progress NSAnimationProgress) float32 {
	rv := objc.Send[float32](o.ID, objc.Sel("animation:valueForProgress:"), animation, progress)
	return rv
}

// Sent to the delegate when an animation reaches a specific progress mark.
//
// animation: A running [NSAnimation] object that has reached a progress mark.
//
// progress: A `float` value (typed as [NSAnimationProgress]) that indicates a progress
// mark of `animation`.
//
// # Discussion
//
// The delegate typically implements this method to perform some animation
// effect for the time slice indicated by `progress`, such as redrawing
// objects in a view with new coordinates or changing the frame location or
// size of a window or view. As an alternative to this delegation message, you
// may choose to observe the [progressMarkNotification] notification.
//
// See: https://developer.apple.com/documentation/AppKit/NSAnimationDelegate/animation(_:didReachProgressMark:)
//
// [progressMarkNotification]: https://developer.apple.com/documentation/AppKit/NSAnimation/progressMarkNotification
func (o NSAnimationDelegateObject) AnimationDidReachProgressMark(animation INSAnimation, progress NSAnimationProgress) {
	objc.Send[struct{}](o.ID, objc.Sel("animation:didReachProgressMark:"), animation, progress)
}

// NSAnimationDelegateConfig holds optional typed callbacks for [NSAnimationDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsanimationdelegate
type NSAnimationDelegateConfig struct {

	// Controlling and Monitoring an Animation
	// DidEnd — Sent to the delegate when the specified animation completes its run.
	DidEnd func(animation NSAnimation)
	// DidStop — Sent to the delegate when the specified animation is stopped before it completes its run.
	DidStop func(animation NSAnimation)
	// ShouldStart — Sent to the delegate just after an animation is started.
	ShouldStart func(animation NSAnimation) bool

	// Managing Progress Marks
	// DidReachProgressMark — Sent to the delegate when an animation reaches a specific progress mark.
	DidReachProgressMark func(animation NSAnimation, progress NSAnimationProgress)
}

// NewNSAnimationDelegate creates an Objective-C object implementing the [NSAnimationDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSAnimationDelegateObject] satisfies the [NSAnimationDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsanimationdelegate
func NewNSAnimationDelegate(config NSAnimationDelegateConfig) NSAnimationDelegateObject {
	instance, err := delegateClassNSAnimationDelegate.New(&config, []bool{
		config.DidEnd != nil,
		config.DidStop != nil,
		config.ShouldStart != nil,
		config.DidReachProgressMark != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSAnimationDelegate: %v", err))
	}
	return NSAnimationDelegateObjectFromID(instance)
}

// delegateClassNSAnimationDelegate holds the Objective-C classes behind
// [NewNSAnimationDelegate]. Its methods are shared by every object and find the
// object's [NSAnimationDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSAnimationDelegate = objc.NewDelegateClass("NSAnimationDelegate",
	objc.DelegateMethod{
		Selector: "animationDidEnd:",
		Fn: func(self objc.ID, _cmd objc.SEL, animationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSAnimationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidEnd == nil {
				return
			}
			fn := _delegateConfig.DidEnd
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSAnimationDelegate", "animationDidEnd:")
				}
			}()
			animation := NSAnimationFromID(animationID)
			fn(animation)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "animationDidStop:",
		Fn: func(self objc.ID, _cmd objc.SEL, animationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSAnimationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidStop == nil {
				return
			}
			fn := _delegateConfig.DidStop
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSAnimationDelegate", "animationDidStop:")
				}
			}()
			animation := NSAnimationFromID(animationID)
			fn(animation)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "animationShouldStart:",
		Fn: func(self objc.ID, _cmd objc.SEL, animationID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSAnimationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldStart == nil {
				return
			}
			fn := _delegateConfig.ShouldStart
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSAnimationDelegate", "animationShouldStart:")
				}
			}()
			animation := NSAnimationFromID(animationID)
			_delegateResult = fn(animation)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "animation:didReachProgressMark:",
		Fn: func(self objc.ID, _cmd objc.SEL, animationID objc.ID, progress NSAnimationProgress) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSAnimationDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidReachProgressMark == nil {
				return
			}
			fn := _delegateConfig.DidReachProgressMark
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSAnimationDelegate", "animation:didReachProgressMark:")
				}
			}()
			animation := NSAnimationFromID(animationID)
			fn(animation, progress)
			_delegateDone = true
		},
	},
)

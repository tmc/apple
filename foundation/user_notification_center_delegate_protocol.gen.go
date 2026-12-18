// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// An interface that enables customizing the behavior of the default notification center.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenterDelegate
type NSUserNotificationCenterDelegate interface {
	objectivec.IObject
}

// NSUserNotificationCenterDelegateObject wraps an existing Objective-C object that conforms to the NSUserNotificationCenterDelegate protocol.
type NSUserNotificationCenterDelegateObject struct {
	objectivec.Object
}

func (o NSUserNotificationCenterDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSUserNotificationCenterDelegateObjectFromID constructs a [NSUserNotificationCenterDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSUserNotificationCenterDelegateObjectFromID(id objc.ID) NSUserNotificationCenterDelegateObject {
	return NSUserNotificationCenterDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Sent to the delegate when a notification delivery date has arrived.
//
// center: The user notification center.
//
// notification: The user notification object.
//
// # Discussion
//
// This method is always called, regardless of your application state and even
// if you deliver the user notification yourself using [deliver(_:)].
//
// This delegate method is invoked before the
// [UserNotificationCenterShouldPresentNotification] delegate method.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenterDelegate/userNotificationCenter(_:didDeliver:)
//
// [deliver(_:)]: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenter/deliver(_:)
func (o NSUserNotificationCenterDelegateObject) UserNotificationCenterDidDeliverNotification(center INSUserNotificationCenter, notification INSUserNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("userNotificationCenter:didDeliverNotification:"), center, notification)
}

// Sent to the delegate when a user clicks on a user notification presented by
// the user notification center.
//
// center: The user notification center.
//
// notification: The user notification object.
//
// # Discussion
//
// This would be a good time to take action in response to user interacting
// with a specific notification.
//
// To take an action when your application is launched as a result of a user
// clicking on a notification, be sure to implement the
// [applicationDidFinishLaunching(_:)] method in the application class that
// implements the [NSApplicationDelegate] protocol. The notification parameter
// to that method has a `userInfo` dictionary, and if that dictionary has the
// [NSApplicationLaunchUserNotificationKey] key. The value of that key is the
// [NSUserNotification] object that caused the application to launch. The
// [NSUserNotification] object is delivered to the [NSApplication] delegate
// because that message will be sent before your application has a chance to
// set a delegate for the [NSUserNotificationCenter].
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenterDelegate/userNotificationCenter(_:didActivate:)
//
// [NSApplicationDelegate]: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate
// [applicationDidFinishLaunching(_:)]: https://developer.apple.com/documentation/AppKit/NSApplicationDelegate/applicationDidFinishLaunching(_:)
func (o NSUserNotificationCenterDelegateObject) UserNotificationCenterDidActivateNotification(center INSUserNotificationCenter, notification INSUserNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("userNotificationCenter:didActivateNotification:"), center, notification)
}

// Sent to the delegate when the user notification center has decided not to
// present your notification.
//
// center: The user notification center.
//
// notification: The user notification object.
//
// # Return Value
//
// true if the user notification should be displayed regardless; false
// otherwise.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserNotificationCenterDelegate/userNotificationCenter(_:shouldPresent:)
func (o NSUserNotificationCenterDelegateObject) UserNotificationCenterShouldPresentNotification(center INSUserNotificationCenter, notification INSUserNotification) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("userNotificationCenter:shouldPresentNotification:"), center, notification)
	return rv
}

// NSUserNotificationCenterDelegateConfig holds optional typed callbacks for [NSUserNotificationCenterDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsusernotificationcenterdelegate
type NSUserNotificationCenterDelegateConfig struct {

	// Other Methods
	// UserNotificationCenterDidDeliverNotification — Sent to the delegate when a notification delivery date has arrived.
	UserNotificationCenterDidDeliverNotification func(center NSUserNotificationCenter, notification NSUserNotification)
	// UserNotificationCenterDidActivateNotification — Sent to the delegate when a user clicks on a user notification presented by the user notification center.
	UserNotificationCenterDidActivateNotification func(center NSUserNotificationCenter, notification NSUserNotification)
	// UserNotificationCenterShouldPresentNotification — Sent to the delegate when the user notification center has decided not to present your notification.
	UserNotificationCenterShouldPresentNotification func(center NSUserNotificationCenter, notification NSUserNotification) bool
}

// NewNSUserNotificationCenterDelegate creates an Objective-C object implementing the [NSUserNotificationCenterDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSUserNotificationCenterDelegateObject] satisfies the [NSUserNotificationCenterDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsusernotificationcenterdelegate
func NewNSUserNotificationCenterDelegate(config NSUserNotificationCenterDelegateConfig) NSUserNotificationCenterDelegateObject {
	instance, err := delegateClassNSUserNotificationCenterDelegate.New(&config, []bool{
		config.UserNotificationCenterDidDeliverNotification != nil,
		config.UserNotificationCenterDidActivateNotification != nil,
		config.UserNotificationCenterShouldPresentNotification != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSUserNotificationCenterDelegate: %v", err))
	}
	return NSUserNotificationCenterDelegateObjectFromID(instance)
}

// delegateClassNSUserNotificationCenterDelegate holds the Objective-C classes behind
// [NewNSUserNotificationCenterDelegate]. Its methods are shared by every object and find the
// object's [NSUserNotificationCenterDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSUserNotificationCenterDelegate = objc.NewDelegateClass("NSUserNotificationCenterDelegate",
	objc.DelegateMethod{
		Selector: "userNotificationCenter:didDeliverNotification:",
		Fn: func(self objc.ID, _cmd objc.SEL, centerID objc.ID, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSUserNotificationCenterDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UserNotificationCenterDidDeliverNotification == nil {
				return
			}
			fn := _delegateConfig.UserNotificationCenterDidDeliverNotification
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSUserNotificationCenterDelegate", "userNotificationCenter:didDeliverNotification:")
				}
			}()
			center := NSUserNotificationCenterFromID(centerID)
			notification := NSUserNotificationFromID(notificationID)
			fn(center, notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "userNotificationCenter:didActivateNotification:",
		Fn: func(self objc.ID, _cmd objc.SEL, centerID objc.ID, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSUserNotificationCenterDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UserNotificationCenterDidActivateNotification == nil {
				return
			}
			fn := _delegateConfig.UserNotificationCenterDidActivateNotification
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSUserNotificationCenterDelegate", "userNotificationCenter:didActivateNotification:")
				}
			}()
			center := NSUserNotificationCenterFromID(centerID)
			notification := NSUserNotificationFromID(notificationID)
			fn(center, notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "userNotificationCenter:shouldPresentNotification:",
		Fn: func(self objc.ID, _cmd objc.SEL, centerID objc.ID, notificationID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSUserNotificationCenterDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UserNotificationCenterShouldPresentNotification == nil {
				return
			}
			fn := _delegateConfig.UserNotificationCenterShouldPresentNotification
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSUserNotificationCenterDelegate", "userNotificationCenter:shouldPresentNotification:")
				}
			}()
			center := NSUserNotificationCenterFromID(centerID)
			notification := NSUserNotificationFromID(notificationID)
			_delegateResult = fn(center, notification)
			_delegateDone = true
			return _delegateResult
		},
	},
)

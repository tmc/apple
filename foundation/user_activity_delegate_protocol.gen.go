// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The interface through which a user activity instance notifies its delegate of updates.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserActivityDelegate
type NSUserActivityDelegate interface {
	objectivec.IObject
}

// NSUserActivityDelegateObject wraps an existing Objective-C object that conforms to the NSUserActivityDelegate protocol.
type NSUserActivityDelegateObject struct {
	objectivec.Object
}

func (o NSUserActivityDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSUserActivityDelegateObjectFromID constructs a [NSUserActivityDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSUserActivityDelegateObjectFromID(id objc.ID) NSUserActivityDelegateObject {
	return NSUserActivityDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Notifies the user activity delegate that an input and output streams are
// available to open.
//
// userActivity: The user activity that is continuing on another device. This user
// activity’s [NSUserActivity.SupportsContinuationStreams] property must be
// true.
//
// inputStream: The stream from which the originating app can read data written from the
// continuing app.
//
// outputStream: The stream to which the originating app writes data to be read by the
// continuing app.
//
// # Discussion
//
// If [NSUserActivity.SupportsContinuationStreams] is true, the continuing app
// can request streams back to the originating app. This delegate callback is
// received with the streams from the continuing side. The streams are
// provided in an unopened state, and the delegate should open them
// immediately to start communicating with the continuing side.
//
// Continuation streams are an optional feature of Handoff, and most user
// activities do not need them for successful continuation. When streams are
// needed, a simple request from the continuing app accompanied by a response
// from the originating app is enough for most continuation events.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserActivityDelegate/userActivity(_:didReceive:outputStream:)
func (o NSUserActivityDelegateObject) UserActivityDidReceiveInputStreamOutputStream(userActivity INSUserActivity, inputStream INSInputStream, outputStream INSOutputStream) {
	objc.Send[struct{}](o.ID, objc.Sel("userActivity:didReceiveInputStream:outputStream:"), userActivity, inputStream, outputStream)
}

// Notifies the delegate that the user activity was continued on another
// device.
//
// userActivity: The user activity that was continued.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserActivityDelegate/userActivityWasContinued(_:)
func (o NSUserActivityDelegateObject) UserActivityWasContinued(userActivity INSUserActivity) {
	objc.Send[struct{}](o.ID, objc.Sel("userActivityWasContinued:"), userActivity)
}

// Notifies the delegate that the user activity will be saved to be continued
// or persisted.
//
// userActivity: The user activity to update.
//
// # Discussion
//
// The delegate overrides this method to update the activity with current
// state.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserActivityDelegate/userActivityWillSave(_:)
func (o NSUserActivityDelegateObject) UserActivityWillSave(userActivity INSUserActivity) {
	objc.Send[struct{}](o.ID, objc.Sel("userActivityWillSave:"), userActivity)
}

// NSUserActivityDelegateConfig holds optional typed callbacks for [NSUserActivityDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsuseractivitydelegate
type NSUserActivityDelegateConfig struct {

	// Managing activity continuation
	// UserActivityWasContinued — Notifies the delegate that the user activity was continued on another device.
	UserActivityWasContinued func(userActivity NSUserActivity)
	// UserActivityWillSave — Notifies the delegate that the user activity will be saved to be continued or persisted.
	UserActivityWillSave func(userActivity NSUserActivity)

	// Other Methods
	// UserActivityDidReceiveInputStreamOutputStream — Notifies the user activity delegate that an input and output streams are available to open.
	UserActivityDidReceiveInputStreamOutputStream func(userActivity NSUserActivity, inputStream NSInputStream, outputStream NSOutputStream)
}

// NewNSUserActivityDelegate creates an Objective-C object implementing the [NSUserActivityDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSUserActivityDelegateObject] satisfies the [NSUserActivityDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsuseractivitydelegate
func NewNSUserActivityDelegate(config NSUserActivityDelegateConfig) NSUserActivityDelegateObject {
	instance, err := delegateClassNSUserActivityDelegate.New(&config, []bool{
		config.UserActivityDidReceiveInputStreamOutputStream != nil,
		config.UserActivityWasContinued != nil,
		config.UserActivityWillSave != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSUserActivityDelegate: %v", err))
	}
	return NSUserActivityDelegateObjectFromID(instance)
}

// delegateClassNSUserActivityDelegate holds the Objective-C classes behind
// [NewNSUserActivityDelegate]. Its methods are shared by every object and find the
// object's [NSUserActivityDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSUserActivityDelegate = objc.NewDelegateClass("NSUserActivityDelegate",
	objc.DelegateMethod{
		Selector: "userActivity:didReceiveInputStream:outputStream:",
		Fn: func(self objc.ID, _cmd objc.SEL, userActivityID objc.ID, inputStreamID objc.ID, outputStreamID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSUserActivityDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UserActivityDidReceiveInputStreamOutputStream == nil {
				return
			}
			fn := _delegateConfig.UserActivityDidReceiveInputStreamOutputStream
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSUserActivityDelegate", "userActivity:didReceiveInputStream:outputStream:")
				}
			}()
			userActivity := NSUserActivityFromID(userActivityID)
			inputStream := NSInputStreamFromID(inputStreamID)
			outputStream := NSOutputStreamFromID(outputStreamID)
			fn(userActivity, inputStream, outputStream)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "userActivityWasContinued:",
		Fn: func(self objc.ID, _cmd objc.SEL, userActivityID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSUserActivityDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UserActivityWasContinued == nil {
				return
			}
			fn := _delegateConfig.UserActivityWasContinued
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSUserActivityDelegate", "userActivityWasContinued:")
				}
			}()
			userActivity := NSUserActivityFromID(userActivityID)
			fn(userActivity)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "userActivityWillSave:",
		Fn: func(self objc.ID, _cmd objc.SEL, userActivityID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSUserActivityDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UserActivityWillSave == nil {
				return
			}
			fn := _delegateConfig.UserActivityWillSave
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSUserActivityDelegate", "userActivityWillSave:")
				}
			}()
			userActivity := NSUserActivityFromID(userActivityID)
			fn(userActivity)
			_delegateDone = true
		},
	},
)

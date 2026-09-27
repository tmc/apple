// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that defines the interface to respond to events about a capture session’s deferred start.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureSessionDeferredStartDelegate
type AVCaptureSessionDeferredStartDelegate interface {
	objectivec.IObject

	// This method gets called by the session when deferred start has finished running.
	//
	// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureSessionDeferredStartDelegate/sessionDidRunDeferredStart(_:)
	SessionDidRunDeferredStart(session IAVCaptureSession)

	// This method gets called by the session when deferred start is about to run.
	//
	// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureSessionDeferredStartDelegate/sessionWillRunDeferredStart(_:)
	SessionWillRunDeferredStart(session IAVCaptureSession)
}

// AVCaptureSessionDeferredStartDelegateObject wraps an existing Objective-C object that conforms to the AVCaptureSessionDeferredStartDelegate protocol.
type AVCaptureSessionDeferredStartDelegateObject struct {
	objectivec.Object
}

func (o AVCaptureSessionDeferredStartDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVCaptureSessionDeferredStartDelegateObjectFromID constructs a [AVCaptureSessionDeferredStartDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVCaptureSessionDeferredStartDelegateObjectFromID(id objc.ID) AVCaptureSessionDeferredStartDelegateObject {
	return AVCaptureSessionDeferredStartDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// This method gets called by the session when deferred start has finished
// running.
//
// session: The [AVCaptureSession] instance that runs the deferred start.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureSessionDeferredStartDelegate/sessionDidRunDeferredStart(_:)
func (o AVCaptureSessionDeferredStartDelegateObject) SessionDidRunDeferredStart(session IAVCaptureSession) {
	objc.Send[struct{}](o.ID, objc.Sel("sessionDidRunDeferredStart:"), session)
}

// This method gets called by the session when deferred start is about to run.
//
// session: The [AVCaptureSession] instance that runs the deferred start.
//
// # Discussion
//
// Delegates receive this message when the session has finished the deferred
// start. This message will be sent regardless of whether the session’s
// [AVCaptureSession.AutomaticallyRunsDeferredStart] property is set. See
// [AVCaptureSession.SetDeferredStartDelegateDeferredStartDelegateCallbackQueue]
// documentation for more information.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureSessionDeferredStartDelegate/sessionWillRunDeferredStart(_:)
func (o AVCaptureSessionDeferredStartDelegateObject) SessionWillRunDeferredStart(session IAVCaptureSession) {
	objc.Send[struct{}](o.ID, objc.Sel("sessionWillRunDeferredStart:"), session)
}

// AVCaptureSessionDeferredStartDelegateConfig holds optional typed callbacks for [AVCaptureSessionDeferredStartDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturesessiondeferredstartdelegate
type AVCaptureSessionDeferredStartDelegateConfig struct {

	// Responding to deferred start events
	// SessionDidRunDeferredStart — This method gets called by the session when deferred start has finished running.
	SessionDidRunDeferredStart func(session AVCaptureSession)
	// SessionWillRunDeferredStart — This method gets called by the session when deferred start is about to run.
	SessionWillRunDeferredStart func(session AVCaptureSession)
}

// NewAVCaptureSessionDeferredStartDelegate creates an Objective-C object implementing the [AVCaptureSessionDeferredStartDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVCaptureSessionDeferredStartDelegateObject] satisfies the [AVCaptureSessionDeferredStartDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturesessiondeferredstartdelegate
func NewAVCaptureSessionDeferredStartDelegate(config AVCaptureSessionDeferredStartDelegateConfig) AVCaptureSessionDeferredStartDelegateObject {
	instance, err := delegateClassAVCaptureSessionDeferredStartDelegate.New(&config, []bool{
		config.SessionDidRunDeferredStart != nil,
		config.SessionWillRunDeferredStart != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVCaptureSessionDeferredStartDelegate: %v", err))
	}
	return AVCaptureSessionDeferredStartDelegateObjectFromID(instance)
}

// delegateClassAVCaptureSessionDeferredStartDelegate holds the Objective-C classes behind
// [NewAVCaptureSessionDeferredStartDelegate]. Its methods are shared by every object and find the
// object's [AVCaptureSessionDeferredStartDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVCaptureSessionDeferredStartDelegate = objc.NewDelegateClass("AVCaptureSessionDeferredStartDelegate",
	objc.DelegateMethod{
		Selector: "sessionDidRunDeferredStart:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCaptureSessionDeferredStartDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SessionDidRunDeferredStart == nil {
				return
			}
			fn := _delegateConfig.SessionDidRunDeferredStart
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCaptureSessionDeferredStartDelegate", "sessionDidRunDeferredStart:")
				}
			}()
			session := AVCaptureSessionFromID(sessionID)
			fn(session)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "sessionWillRunDeferredStart:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCaptureSessionDeferredStartDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.SessionWillRunDeferredStart == nil {
				return
			}
			fn := _delegateConfig.SessionWillRunDeferredStart
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCaptureSessionDeferredStartDelegate", "sessionWillRunDeferredStart:")
				}
			}()
			session := AVCaptureSessionFromID(sessionID)
			fn(session)
			_delegateDone = true
		},
	},
)

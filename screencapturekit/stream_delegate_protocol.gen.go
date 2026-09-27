// Code generated from Apple documentation for ScreenCaptureKit. DO NOT EDIT.

package screencapturekit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A delegate protocol your app implements to respond to stream events.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamDelegate
type SCStreamDelegate interface {
	objectivec.IObject
}

// SCStreamDelegateObject wraps an existing Objective-C object that conforms to the SCStreamDelegate protocol.
type SCStreamDelegateObject struct {
	objectivec.Object
}

func (o SCStreamDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SCStreamDelegateObjectFromID constructs a [SCStreamDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SCStreamDelegateObjectFromID(id objc.ID) SCStreamDelegateObject {
	return SCStreamDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that Presenter Overlay started.
//
// stream: The stream using Presenter Overlay.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamDelegate/outputVideoEffectDidStart(for:)
func (o SCStreamDelegateObject) OutputVideoEffectDidStartForStream(stream ISCStream) {
	objc.Send[struct{}](o.ID, objc.Sel("outputVideoEffectDidStartForStream:"), stream)
}

// Tells the delegate that Presenter Overlay stopped.
//
// stream: The stream that was using Presenter Overlay.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamDelegate/outputVideoEffectDidStop(for:)
func (o SCStreamDelegateObject) OutputVideoEffectDidStopForStream(stream ISCStream) {
	objc.Send[struct{}](o.ID, objc.Sel("outputVideoEffectDidStopForStream:"), stream)
}

// Tells the delegate that the stream stopped with an error.
//
// stream: The stream that stopped.
//
// error: The error that caused the stream stoppage.
//
// # Discussion
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamDelegate/stream(_:didStopWithError:)
func (o SCStreamDelegateObject) StreamDidStopWithError(stream ISCStream, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("stream:didStopWithError:"), stream, error_)
}

// stream: The SCStream object
//
// # Discussion
//
// streamDidBecomeActive:
//
// notifies the delegate the first time any window that was being shared in
// the stream is re-opened after all the windows being shared are closed. When
// all the windows being shared are closed, the client will receive
// streamDidBecomeInactive:.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamDelegate/streamDidBecomeActive(_:)
func (o SCStreamDelegateObject) StreamDidBecomeActive(stream ISCStream) {
	objc.Send[struct{}](o.ID, objc.Sel("streamDidBecomeActive:"), stream)
}

// stream: The SCStream object
//
// # Discussion
//
// streamDidBecomeInactive:
//
// notifies the delegate that all the windows that are currently being shared
// are exited. This callback occurs for all content filter types.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamDelegate/streamDidBecomeInactive(_:)
func (o SCStreamDelegateObject) StreamDidBecomeInactive(stream ISCStream) {
	objc.Send[struct{}](o.ID, objc.Sel("streamDidBecomeInactive:"), stream)
}

// SCStreamDelegateConfig holds optional typed callbacks for [SCStreamDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/screencapturekit/scstreamdelegate
type SCStreamDelegateConfig struct {

	// Responding to stream stoppage
	// StreamDidStopWithError — Tells the delegate that the stream stopped with an error.
	StreamDidStopWithError func(stream SCStream, error_ foundation.NSError)

	// Instance Methods
	StreamDidBecomeActive   func(stream SCStream)
	StreamDidBecomeInactive func(stream SCStream)

	// Other Methods
	// OutputVideoEffectDidStartForStream — Tells the delegate that Presenter Overlay started.
	OutputVideoEffectDidStartForStream func(stream SCStream)
	// OutputVideoEffectDidStopForStream — Tells the delegate that Presenter Overlay stopped.
	OutputVideoEffectDidStopForStream func(stream SCStream)
}

// NewSCStreamDelegate creates an Objective-C object implementing the [SCStreamDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [SCStreamDelegateObject] satisfies the [SCStreamDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/screencapturekit/scstreamdelegate
func NewSCStreamDelegate(config SCStreamDelegateConfig) SCStreamDelegateObject {
	instance, err := delegateClassSCStreamDelegate.New(&config, []bool{
		config.OutputVideoEffectDidStartForStream != nil,
		config.OutputVideoEffectDidStopForStream != nil,
		config.StreamDidStopWithError != nil,
		config.StreamDidBecomeActive != nil,
		config.StreamDidBecomeInactive != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewSCStreamDelegate: %v", err))
	}
	return SCStreamDelegateObjectFromID(instance)
}

// delegateClassSCStreamDelegate holds the Objective-C classes behind
// [NewSCStreamDelegate]. Its methods are shared by every object and find the
// object's [SCStreamDelegateConfig] with [objc.DelegateConfig].
var delegateClassSCStreamDelegate = objc.NewDelegateClass("SCStreamDelegate",
	objc.DelegateMethod{
		Selector: "outputVideoEffectDidStartForStream:",
		Fn: func(self objc.ID, _cmd objc.SEL, streamID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCStreamDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OutputVideoEffectDidStartForStream == nil {
				return
			}
			fn := _delegateConfig.OutputVideoEffectDidStartForStream
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCStreamDelegate", "outputVideoEffectDidStartForStream:")
				}
			}()
			stream := SCStreamFromID(streamID)
			fn(stream)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "outputVideoEffectDidStopForStream:",
		Fn: func(self objc.ID, _cmd objc.SEL, streamID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCStreamDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.OutputVideoEffectDidStopForStream == nil {
				return
			}
			fn := _delegateConfig.OutputVideoEffectDidStopForStream
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCStreamDelegate", "outputVideoEffectDidStopForStream:")
				}
			}()
			stream := SCStreamFromID(streamID)
			fn(stream)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "stream:didStopWithError:",
		Fn: func(self objc.ID, _cmd objc.SEL, streamID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCStreamDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StreamDidStopWithError == nil {
				return
			}
			fn := _delegateConfig.StreamDidStopWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCStreamDelegate", "stream:didStopWithError:")
				}
			}()
			stream := SCStreamFromID(streamID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(stream, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "streamDidBecomeActive:",
		Fn: func(self objc.ID, _cmd objc.SEL, streamID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCStreamDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StreamDidBecomeActive == nil {
				return
			}
			fn := _delegateConfig.StreamDidBecomeActive
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCStreamDelegate", "streamDidBecomeActive:")
				}
			}()
			stream := SCStreamFromID(streamID)
			fn(stream)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "streamDidBecomeInactive:",
		Fn: func(self objc.ID, _cmd objc.SEL, streamID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCStreamDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StreamDidBecomeInactive == nil {
				return
			}
			fn := _delegateConfig.StreamDidBecomeInactive
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCStreamDelegate", "streamDidBecomeInactive:")
				}
			}()
			stream := SCStreamFromID(streamID)
			fn(stream)
			_delegateDone = true
		},
	},
)

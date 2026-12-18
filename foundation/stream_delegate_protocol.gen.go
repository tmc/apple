// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// An interface that delegates of a stream instance use to handle events on the stream.
//
// See: https://developer.apple.com/documentation/Foundation/StreamDelegate
type NSStreamDelegate interface {
	objectivec.IObject
}

// NSStreamDelegateObject wraps an existing Objective-C object that conforms to the NSStreamDelegate protocol.
type NSStreamDelegateObject struct {
	objectivec.Object
}

func (o NSStreamDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSStreamDelegateObjectFromID constructs a [NSStreamDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSStreamDelegateObjectFromID(id objc.ID) NSStreamDelegateObject {
	return NSStreamDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// The delegate receives this message when a given event has occurred on a
// given stream.
//
// aStream: The stream on which `streamEvent` occurred.
//
// eventCode: The stream event that occurred.
//
// # Discussion
//
// The delegate receives this message only if `theStream` is scheduled on a
// run loop. The message is sent on the stream object’s thread. The delegate
// should examine `streamEvent` to determine the appropriate action it should
// take.
//
// See: https://developer.apple.com/documentation/Foundation/StreamDelegate/stream(_:handle:)
func (o NSStreamDelegateObject) StreamHandleEvent(aStream INSStream, eventCode NSStreamEvent) {
	objc.Send[struct{}](o.ID, objc.Sel("stream:handleEvent:"), aStream, eventCode)
}

// NSStreamDelegateConfig holds optional typed callbacks for [NSStreamDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsstreamdelegate
type NSStreamDelegateConfig struct {

	// Other Methods
	// StreamHandleEvent — The delegate receives this message when a given event has occurred on a given stream.
	StreamHandleEvent func(aStream NSStream, eventCode NSStreamEvent)
}

// NewNSStreamDelegate creates an Objective-C object implementing the [NSStreamDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSStreamDelegateObject] satisfies the [NSStreamDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/foundation/nsstreamdelegate
func NewNSStreamDelegate(config NSStreamDelegateConfig) NSStreamDelegateObject {
	instance, err := delegateClassNSStreamDelegate.New(&config, []bool{
		config.StreamHandleEvent != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSStreamDelegate: %v", err))
	}
	return NSStreamDelegateObjectFromID(instance)
}

// delegateClassNSStreamDelegate holds the Objective-C classes behind
// [NewNSStreamDelegate]. Its methods are shared by every object and find the
// object's [NSStreamDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSStreamDelegate = objc.NewDelegateClass("NSStreamDelegate",
	objc.DelegateMethod{
		Selector: "stream:handleEvent:",
		Fn: func(self objc.ID, _cmd objc.SEL, aStreamID objc.ID, eventCode NSStreamEvent) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSStreamDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.StreamHandleEvent == nil {
				return
			}
			fn := _delegateConfig.StreamHandleEvent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSStreamDelegate", "stream:handleEvent:")
				}
			}()
			aStream := NSStreamFromID(aStreamID)
			fn(aStream, eventCode)
			_delegateDone = true
		},
	},
)

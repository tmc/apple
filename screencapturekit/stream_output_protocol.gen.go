// Code generated from Apple documentation for ScreenCaptureKit. DO NOT EDIT.

package screencapturekit

import (
	"fmt"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A delegate protocol your app implements to receive capture stream output events.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamOutput
type SCStreamOutput interface {
	objectivec.IObject
}

// SCStreamOutputObject wraps an existing Objective-C object that conforms to the SCStreamOutput protocol.
type SCStreamOutputObject struct {
	objectivec.Object
}

func (o SCStreamOutputObject) BaseObject() objectivec.Object {
	return o.Object
}

// SCStreamOutputObjectFromID constructs a [SCStreamOutputObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SCStreamOutputObjectFromID(id objc.ID) SCStreamOutputObject {
	return SCStreamOutputObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that a capture stream produced a frame.
//
// stream: The frame capture stream that produced this frame.
//
// sampleBuffer: The sample buffer containing capture data.
//
// type: The type of capture contained in the sample buffer.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCStreamOutput/stream(_:didOutputSampleBuffer:of:)
func (o SCStreamOutputObject) StreamDidOutputSampleBufferOfType(stream ISCStream, sampleBuffer coremedia.CMSampleBufferRef, type_ SCStreamOutputType) {
	objc.Send[struct{}](o.ID, objc.Sel("stream:didOutputSampleBuffer:ofType:"), stream, sampleBuffer, type_)
}

// SCStreamOutputConfig holds optional typed callbacks for [SCStreamOutput] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/screencapturekit/scstreamoutput
type SCStreamOutputConfig struct {

	// Other Methods
	// StreamDidOutputSampleBufferOfType — Tells the delegate that a capture stream produced a frame.
	StreamDidOutputSampleBufferOfType func(stream SCStream, sampleBuffer coremedia.CMSampleBufferRef, type_ SCStreamOutputType)
}

// NewSCStreamOutput creates an Objective-C object implementing the [SCStreamOutput] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [SCStreamOutputObject] satisfies the [SCStreamOutput] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/screencapturekit/scstreamoutput
func NewSCStreamOutput(config SCStreamOutputConfig) SCStreamOutputObject {
	instance, err := delegateClassSCStreamOutput.New(&config, []bool{
		config.StreamDidOutputSampleBufferOfType != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewSCStreamOutput: %v", err))
	}
	return SCStreamOutputObjectFromID(instance)
}

// delegateClassSCStreamOutput holds the Objective-C classes behind
// [NewSCStreamOutput]. Its methods are shared by every object and find the
// object's [SCStreamOutputConfig] with [objc.DelegateConfig].
var delegateClassSCStreamOutput = objc.NewDelegateClass("SCStreamOutput",
	objc.DelegateMethod{
		Selector: "stream:didOutputSampleBuffer:ofType:",
		Fn: func(self objc.ID, _cmd objc.SEL, streamID objc.ID, sampleBuffer coremedia.CMSampleBufferRef, type_ SCStreamOutputType) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCStreamOutputConfig)
			if _delegateConfig == nil || _delegateConfig.StreamDidOutputSampleBufferOfType == nil {
				return
			}
			fn := _delegateConfig.StreamDidOutputSampleBufferOfType
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCStreamOutput", "stream:didOutputSampleBuffer:ofType:")
				}
			}()
			stream := SCStreamFromID(streamID)
			fn(stream, sampleBuffer, type_)
			_delegateDone = true
		},
	},
)

// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods for receiving audio sample data from an audio capture.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureAudioDataOutputSampleBufferDelegate
type AVCaptureAudioDataOutputSampleBufferDelegate interface {
	objectivec.IObject
}

// AVCaptureAudioDataOutputSampleBufferDelegateObject wraps an existing Objective-C object that conforms to the AVCaptureAudioDataOutputSampleBufferDelegate protocol.
type AVCaptureAudioDataOutputSampleBufferDelegateObject struct {
	objectivec.Object
}

func (o AVCaptureAudioDataOutputSampleBufferDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVCaptureAudioDataOutputSampleBufferDelegateObjectFromID constructs a [AVCaptureAudioDataOutputSampleBufferDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVCaptureAudioDataOutputSampleBufferDelegateObjectFromID(id objc.ID) AVCaptureAudioDataOutputSampleBufferDelegateObject {
	return AVCaptureAudioDataOutputSampleBufferDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Notifies the delegate that a sample buffer was written.
//
// output: The capture output object.
//
// sampleBuffer: The sample buffer that was output.
//
// connection: The connection.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureAudioDataOutputSampleBufferDelegate/captureOutput(_:didOutput:from:)
func (o AVCaptureAudioDataOutputSampleBufferDelegateObject) CaptureOutputDidOutputSampleBufferFromConnection(output IAVCaptureOutput, sampleBuffer coremedia.CMSampleBufferRef, connection IAVCaptureConnection) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didOutputSampleBuffer:fromConnection:"), output, sampleBuffer, connection)
}

// AVCaptureAudioDataOutputSampleBufferDelegateConfig holds optional typed callbacks for [AVCaptureAudioDataOutputSampleBufferDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcaptureaudiodataoutputsamplebufferdelegate
type AVCaptureAudioDataOutputSampleBufferDelegateConfig struct {

	// Other Methods
	// CaptureOutputDidOutputSampleBufferFromConnection — Notifies the delegate that a sample buffer was written.
	CaptureOutputDidOutputSampleBufferFromConnection func(output AVCaptureOutput, sampleBuffer coremedia.CMSampleBufferRef, connection AVCaptureConnection)
}

// NewAVCaptureAudioDataOutputSampleBufferDelegate creates an Objective-C object implementing the [AVCaptureAudioDataOutputSampleBufferDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVCaptureAudioDataOutputSampleBufferDelegateObject] satisfies the [AVCaptureAudioDataOutputSampleBufferDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcaptureaudiodataoutputsamplebufferdelegate
func NewAVCaptureAudioDataOutputSampleBufferDelegate(config AVCaptureAudioDataOutputSampleBufferDelegateConfig) AVCaptureAudioDataOutputSampleBufferDelegateObject {
	instance, err := delegateClassAVCaptureAudioDataOutputSampleBufferDelegate.New(&config, []bool{
		config.CaptureOutputDidOutputSampleBufferFromConnection != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVCaptureAudioDataOutputSampleBufferDelegate: %v", err))
	}
	return AVCaptureAudioDataOutputSampleBufferDelegateObjectFromID(instance)
}

// delegateClassAVCaptureAudioDataOutputSampleBufferDelegate holds the Objective-C classes behind
// [NewAVCaptureAudioDataOutputSampleBufferDelegate]. Its methods are shared by every object and find the
// object's [AVCaptureAudioDataOutputSampleBufferDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVCaptureAudioDataOutputSampleBufferDelegate = objc.NewDelegateClass("AVCaptureAudioDataOutputSampleBufferDelegate",
	objc.DelegateMethod{
		Selector: "captureOutput:didOutputSampleBuffer:fromConnection:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID, sampleBuffer coremedia.CMSampleBufferRef, connectionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCaptureAudioDataOutputSampleBufferDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CaptureOutputDidOutputSampleBufferFromConnection == nil {
				return
			}
			fn := _delegateConfig.CaptureOutputDidOutputSampleBufferFromConnection
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCaptureAudioDataOutputSampleBufferDelegate", "captureOutput:didOutputSampleBuffer:fromConnection:")
				}
			}()
			output := AVCaptureOutputFromID(outputID)
			connection := AVCaptureConnectionFromID(connectionID)
			fn(output, sampleBuffer, connection)
			_delegateDone = true
		},
	},
)

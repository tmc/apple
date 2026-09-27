// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Methods for monitoring or controlling the output of a media file capture.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureFileOutputDelegate
type AVCaptureFileOutputDelegate interface {
	objectivec.IObject

	// Allows a client to opt in to frame accurate recording in [fileOutput(_:didOutputSampleBuffer:from:)](<https://developer.apple.com/documentation/AVFoundation/AVCaptureFileOutputDelegate/fileOutput(_:didOutputSampleBuffer:from:)>).
	//
	// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureFileOutputDelegate/fileOutputShouldProvideSampleAccurateRecordingStart(_:)
	CaptureOutputShouldProvideSampleAccurateRecordingStart(output IAVCaptureOutput) bool
}

// AVCaptureFileOutputDelegateObject wraps an existing Objective-C object that conforms to the AVCaptureFileOutputDelegate protocol.
type AVCaptureFileOutputDelegateObject struct {
	objectivec.Object
}

func (o AVCaptureFileOutputDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVCaptureFileOutputDelegateObjectFromID constructs a [AVCaptureFileOutputDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVCaptureFileOutputDelegateObjectFromID(id objc.ID) AVCaptureFileOutputDelegateObject {
	return AVCaptureFileOutputDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Allows a client to opt in to frame accurate recording in
// [CaptureOutputDidOutputSampleBufferFromConnection].
//
// output: The capture file output instance that is associated with the delegate.
//
// # Return Value
//
// true if frame accurate recording is required; otherwise false.
//
// # Discussion
//
// In apps linked before OS X Mountain Lion, delegates that implement the
// [CaptureOutputDidOutputSampleBufferFromConnection] method can ensure that
// starting and stopping a recording is frame accurate by calling
// [AVCaptureFileOutput.StartRecordingToOutputFileURLRecordingDelegate] or
// [AVCaptureFileOutput.StopRecording] from within the callback. Frame
// accurate recording requires the capture output to apply outputSettings when
// the session starts running, so it is ready to start and/or stop recording
// on any given frame boundary. Applying compression settings for the entire
// length of the session has power, thermal, and CPU implications.
//
// In apps linked on or after OS X Mountain Lion, delegates must implement
// this method to indicate whether frame accurate recording is required. The
// capture file output calls this method only once when the delegate is added
// and never again. If your delegate returns false, the capture file output
// applies compression settings only when
// [AVCaptureFileOutput.StartRecordingToOutputFileURLRecordingDelegate] is
// called and disables these settings once the recording stops.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureFileOutputDelegate/fileOutputShouldProvideSampleAccurateRecordingStart(_:)
func (o AVCaptureFileOutputDelegateObject) CaptureOutputShouldProvideSampleAccurateRecordingStart(output IAVCaptureOutput) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("captureOutputShouldProvideSampleAccurateRecordingStart:"), output)
	return rv
}

// Gives the delegate the opportunity to inspect samples as they are received
// by the output and start and stop recording at exact times.
//
// output: The capture file output that is receiving the media data.
//
// sampleBuffer: A [CMSampleBuffer] object containing the sample data and additional
// information about the sample, such as its format and presentation time.
//
// connection: The [AVCaptureConnection] object attached to the file output from which the
// sample data was received.
//
// # Discussion
//
// This method is called whenever the file output receives a single sample
// buffer (a single video frame or audio buffer, for example) from the given
// connection. This gives delegates an opportunity to start and stop recording
// or change output files at an exact sample boundary. If called from within
// this method, the file output’s
// [AVCaptureFileOutput.StartRecordingToOutputFileURLRecordingDelegate] and
// [AVCaptureFileOutput.ResumeRecording] methods are guaranteed to include the
// received sample buffer in the new file, whereas calls to
// [AVCaptureFileOutput.StopRecording] and
// [AVCaptureFileOutput.PauseRecording] are guaranteed to include all samples
// leading up to those in the current sample buffer in the existing file.
//
// You can gather information particular to the samples by inspecting the
// [CMSampleBuffer] object. Sample buffers always contain a single frame of
// video if called from this method but may also contain multiple samples of
// audio. For B-frame video formats, samples are always delivered in
// presentation order.
//
// If you need to reference the [CMSampleBuffer] object outside of the scope
// of this method, you must retain it and then release it when you have
// finished with it.
//
// To maintain optimal performance, some sample buffers directly reference
// pools of memory that may need to be reused by the device system and other
// capture inputs. This is frequently the case for uncompressed device native
// capture where memory blocks are copied as little as possible. If multiple
// sample buffers reference such pools of memory for too long, inputs will no
// longer be able to copy new samples into memory and those samples will be
// dropped. If your application is causing samples to be dropped by retaining
// the provided [CMSampleBuffer] objects for too long, but it needs access to
// the sample data for a long period of time, consider copying the data into a
// new buffer and then calling [CFRelease] on the sample buffer (if it was
// previously retained) so that the memory it references can be reused.
//
// You should not assume that this method will be called on a specific thread.
// In addition, this method is called frequently, so it must be efficient to
// prevent capture performance problems.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureFileOutputDelegate/fileOutput(_:didOutputSampleBuffer:from:)
func (o AVCaptureFileOutputDelegateObject) CaptureOutputDidOutputSampleBufferFromConnection(output IAVCaptureFileOutput, sampleBuffer coremedia.CMSampleBufferRef, connection IAVCaptureConnection) {
	objc.Send[struct{}](o.ID, objc.Sel("captureOutput:didOutputSampleBuffer:fromConnection:"), output, sampleBuffer, connection)
}

// AVCaptureFileOutputDelegateConfig holds optional typed callbacks for [AVCaptureFileOutputDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturefileoutputdelegate
type AVCaptureFileOutputDelegateConfig struct {

	// Other Methods
	// CaptureOutputShouldProvideSampleAccurateRecordingStart — Allows a client to opt in to frame accurate recording in [fileOutput(_:didOutputSampleBuffer:from:)](<https://developer.apple.com/documentation/AVFoundation/AVCaptureFileOutputDelegate/fileOutput(_:didOutputSampleBuffer:from:)>).
	CaptureOutputShouldProvideSampleAccurateRecordingStart func(output AVCaptureOutput) bool
	// CaptureOutputDidOutputSampleBufferFromConnection — Gives the delegate the opportunity to inspect samples as they are received by the output and start and stop recording at exact times.
	CaptureOutputDidOutputSampleBufferFromConnection func(output AVCaptureFileOutput, sampleBuffer coremedia.CMSampleBufferRef, connection AVCaptureConnection)
}

// NewAVCaptureFileOutputDelegate creates an Objective-C object implementing the [AVCaptureFileOutputDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVCaptureFileOutputDelegateObject] satisfies the [AVCaptureFileOutputDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturefileoutputdelegate
func NewAVCaptureFileOutputDelegate(config AVCaptureFileOutputDelegateConfig) AVCaptureFileOutputDelegateObject {
	instance, err := delegateClassAVCaptureFileOutputDelegate.New(&config, []bool{
		config.CaptureOutputShouldProvideSampleAccurateRecordingStart != nil,
		config.CaptureOutputDidOutputSampleBufferFromConnection != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVCaptureFileOutputDelegate: %v", err))
	}
	return AVCaptureFileOutputDelegateObjectFromID(instance)
}

// delegateClassAVCaptureFileOutputDelegate holds the Objective-C classes behind
// [NewAVCaptureFileOutputDelegate]. Its methods are shared by every object and find the
// object's [AVCaptureFileOutputDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVCaptureFileOutputDelegate = objc.NewDelegateClass("AVCaptureFileOutputDelegate",
	objc.DelegateMethod{
		Selector: "captureOutputShouldProvideSampleAccurateRecordingStart:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCaptureFileOutputDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CaptureOutputShouldProvideSampleAccurateRecordingStart == nil {
				return
			}
			fn := _delegateConfig.CaptureOutputShouldProvideSampleAccurateRecordingStart
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCaptureFileOutputDelegate", "captureOutputShouldProvideSampleAccurateRecordingStart:")
				}
			}()
			output := AVCaptureOutputFromID(outputID)
			_delegateResult = fn(output)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "captureOutput:didOutputSampleBuffer:fromConnection:",
		Fn: func(self objc.ID, _cmd objc.SEL, outputID objc.ID, sampleBuffer coremedia.CMSampleBufferRef, connectionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCaptureFileOutputDelegateConfig)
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
					objc.NoteDelegatePanic("AVCaptureFileOutputDelegate", "captureOutput:didOutputSampleBuffer:fromConnection:")
				}
			}()
			output := AVCaptureFileOutputFromID(outputID)
			connection := AVCaptureConnectionFromID(connectionID)
			fn(output, sampleBuffer, connection)
			_delegateDone = true
		},
	},
)

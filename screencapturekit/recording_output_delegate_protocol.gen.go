// Code generated from Apple documentation for ScreenCaptureKit. DO NOT EDIT.

package screencapturekit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SCRecordingOutputDelegate protocol.
//
// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCRecordingOutputDelegate
type SCRecordingOutputDelegate interface {
	objectivec.IObject
}

// SCRecordingOutputDelegateObject wraps an existing Objective-C object that conforms to the SCRecordingOutputDelegate protocol.
type SCRecordingOutputDelegateObject struct {
	objectivec.Object
}

func (o SCRecordingOutputDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SCRecordingOutputDelegateObjectFromID constructs a [SCRecordingOutputDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SCRecordingOutputDelegateObjectFromID(id objc.ID) SCRecordingOutputDelegateObject {
	return SCRecordingOutputDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCRecordingOutputDelegate/recordingOutput(_:didFailWithError:)
func (o SCRecordingOutputDelegateObject) RecordingOutputDidFailWithError(recordingOutput ISCRecordingOutput, error_ foundation.NSError) {
	objc.Send[struct{}](o.ID, objc.Sel("recordingOutput:didFailWithError:"), recordingOutput, error_)
}

// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCRecordingOutputDelegate/recordingOutputDidFinishRecording(_:)
func (o SCRecordingOutputDelegateObject) RecordingOutputDidFinishRecording(recordingOutput ISCRecordingOutput) {
	objc.Send[struct{}](o.ID, objc.Sel("recordingOutputDidFinishRecording:"), recordingOutput)
}

// See: https://developer.apple.com/documentation/ScreenCaptureKit/SCRecordingOutputDelegate/recordingOutputDidStartRecording(_:)
func (o SCRecordingOutputDelegateObject) RecordingOutputDidStartRecording(recordingOutput ISCRecordingOutput) {
	objc.Send[struct{}](o.ID, objc.Sel("recordingOutputDidStartRecording:"), recordingOutput)
}

// SCRecordingOutputDelegateConfig holds optional typed callbacks for [SCRecordingOutputDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/screencapturekit/screcordingoutputdelegate
type SCRecordingOutputDelegateConfig struct {

	// Instance Methods
	RecordingOutputDidFailWithError   func(recordingOutput SCRecordingOutput, error_ foundation.NSError)
	RecordingOutputDidFinishRecording func(recordingOutput SCRecordingOutput)
	RecordingOutputDidStartRecording  func(recordingOutput SCRecordingOutput)
}

// NewSCRecordingOutputDelegate creates an Objective-C object implementing the [SCRecordingOutputDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [SCRecordingOutputDelegateObject] satisfies the [SCRecordingOutputDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/screencapturekit/screcordingoutputdelegate
func NewSCRecordingOutputDelegate(config SCRecordingOutputDelegateConfig) SCRecordingOutputDelegateObject {
	instance, err := delegateClassSCRecordingOutputDelegate.New(&config, []bool{
		config.RecordingOutputDidFailWithError != nil,
		config.RecordingOutputDidFinishRecording != nil,
		config.RecordingOutputDidStartRecording != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewSCRecordingOutputDelegate: %v", err))
	}
	return SCRecordingOutputDelegateObjectFromID(instance)
}

// delegateClassSCRecordingOutputDelegate holds the Objective-C classes behind
// [NewSCRecordingOutputDelegate]. Its methods are shared by every object and find the
// object's [SCRecordingOutputDelegateConfig] with [objc.DelegateConfig].
var delegateClassSCRecordingOutputDelegate = objc.NewDelegateClass("SCRecordingOutputDelegate",
	objc.DelegateMethod{
		Selector: "recordingOutput:didFailWithError:",
		Fn: func(self objc.ID, _cmd objc.SEL, recordingOutputID objc.ID, error_ID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCRecordingOutputDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RecordingOutputDidFailWithError == nil {
				return
			}
			fn := _delegateConfig.RecordingOutputDidFailWithError
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCRecordingOutputDelegate", "recordingOutput:didFailWithError:")
				}
			}()
			recordingOutput := SCRecordingOutputFromID(recordingOutputID)
			error_ := foundation.NSErrorFromID(error_ID)
			fn(recordingOutput, error_)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "recordingOutputDidFinishRecording:",
		Fn: func(self objc.ID, _cmd objc.SEL, recordingOutputID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCRecordingOutputDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RecordingOutputDidFinishRecording == nil {
				return
			}
			fn := _delegateConfig.RecordingOutputDidFinishRecording
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCRecordingOutputDelegate", "recordingOutputDidFinishRecording:")
				}
			}()
			recordingOutput := SCRecordingOutputFromID(recordingOutputID)
			fn(recordingOutput)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "recordingOutputDidStartRecording:",
		Fn: func(self objc.ID, _cmd objc.SEL, recordingOutputID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*SCRecordingOutputDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.RecordingOutputDidStartRecording == nil {
				return
			}
			fn := _delegateConfig.RecordingOutputDidStartRecording
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("SCRecordingOutputDelegate", "recordingOutputDidStartRecording:")
				}
			}()
			recordingOutput := SCRecordingOutputFromID(recordingOutputID)
			fn(recordingOutput)
			_delegateDone = true
		},
	},
)

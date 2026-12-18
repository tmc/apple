// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A delegate protocol that defines the methods to implement to respond to asset-writing events.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterDelegate
type AVAssetWriterDelegate interface {
	objectivec.IObject
}

// AVAssetWriterDelegateObject wraps an existing Objective-C object that conforms to the AVAssetWriterDelegate protocol.
type AVAssetWriterDelegateObject struct {
	objectivec.Object
}

func (o AVAssetWriterDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVAssetWriterDelegateObjectFromID constructs a [AVAssetWriterDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVAssetWriterDelegateObjectFromID(id objc.ID) AVAssetWriterDelegateObject {
	return AVAssetWriterDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the asset writer output segment data.
//
// writer: The asset writer that output segment data.
//
// segmentData: The data for the segment.
//
// segmentType: The type of segment data.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterDelegate/assetWriter(_:didOutputSegmentData:segmentType:)
func (o AVAssetWriterDelegateObject) AssetWriterDidOutputSegmentDataSegmentType(writer IAVAssetWriter, segmentData foundation.NSData, segmentType AVAssetSegmentType) {
	objc.Send[struct{}](o.ID, objc.Sel("assetWriter:didOutputSegmentData:segmentType:"), writer, segmentData, segmentType)
}

// Tells the delegate that the asset writer output segment data and a report.
//
// writer: The asset writer that output segment data.
//
// segmentData: The data for the segment.
//
// segmentType: The type of segment data.
//
// segmentReport: A report for the segment data.
//
// # Discussion
//
// The asset writer stops normal file writing when you implement this method.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterDelegate/assetWriter(_:didOutputSegmentData:segmentType:segmentReport:)
func (o AVAssetWriterDelegateObject) AssetWriterDidOutputSegmentDataSegmentTypeSegmentReport(writer IAVAssetWriter, segmentData foundation.NSData, segmentType AVAssetSegmentType, segmentReport IAVAssetSegmentReport) {
	objc.Send[struct{}](o.ID, objc.Sel("assetWriter:didOutputSegmentData:segmentType:segmentReport:"), writer, segmentData, segmentType, segmentReport)
}

// AVAssetWriterDelegateConfig holds optional typed callbacks for [AVAssetWriterDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avassetwriterdelegate
type AVAssetWriterDelegateConfig struct {

	// Responding to segment output
	// AssetWriterDidOutputSegmentDataSegmentType — Tells the delegate that the asset writer output segment data.
	AssetWriterDidOutputSegmentDataSegmentType func(writer AVAssetWriter, segmentData foundation.NSData, segmentType AVAssetSegmentType)
	// AssetWriterDidOutputSegmentDataSegmentTypeSegmentReport — Tells the delegate that the asset writer output segment data and a report.
	AssetWriterDidOutputSegmentDataSegmentTypeSegmentReport func(writer AVAssetWriter, segmentData foundation.NSData, segmentType AVAssetSegmentType, segmentReport AVAssetSegmentReport)
}

// NewAVAssetWriterDelegate creates an Objective-C object implementing the [AVAssetWriterDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVAssetWriterDelegateObject] satisfies the [AVAssetWriterDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avassetwriterdelegate
func NewAVAssetWriterDelegate(config AVAssetWriterDelegateConfig) AVAssetWriterDelegateObject {
	instance, err := delegateClassAVAssetWriterDelegate.New(&config, []bool{
		config.AssetWriterDidOutputSegmentDataSegmentType != nil,
		config.AssetWriterDidOutputSegmentDataSegmentTypeSegmentReport != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVAssetWriterDelegate: %v", err))
	}
	return AVAssetWriterDelegateObjectFromID(instance)
}

// delegateClassAVAssetWriterDelegate holds the Objective-C classes behind
// [NewAVAssetWriterDelegate]. Its methods are shared by every object and find the
// object's [AVAssetWriterDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVAssetWriterDelegate = objc.NewDelegateClass("AVAssetWriterDelegate",
	objc.DelegateMethod{
		Selector: "assetWriter:didOutputSegmentData:segmentType:",
		Fn: func(self objc.ID, _cmd objc.SEL, writerID objc.ID, segmentDataID objc.ID, segmentType AVAssetSegmentType) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetWriterDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AssetWriterDidOutputSegmentDataSegmentType == nil {
				return
			}
			fn := _delegateConfig.AssetWriterDidOutputSegmentDataSegmentType
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetWriterDelegate", "assetWriter:didOutputSegmentData:segmentType:")
				}
			}()
			writer := AVAssetWriterFromID(writerID)
			segmentData := foundation.NSDataFromID(segmentDataID)
			fn(writer, segmentData, segmentType)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "assetWriter:didOutputSegmentData:segmentType:segmentReport:",
		Fn: func(self objc.ID, _cmd objc.SEL, writerID objc.ID, segmentDataID objc.ID, segmentType AVAssetSegmentType, segmentReportID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetWriterDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.AssetWriterDidOutputSegmentDataSegmentTypeSegmentReport == nil {
				return
			}
			fn := _delegateConfig.AssetWriterDidOutputSegmentDataSegmentTypeSegmentReport
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetWriterDelegate", "assetWriter:didOutputSegmentData:segmentType:segmentReport:")
				}
			}()
			writer := AVAssetWriterFromID(writerID)
			segmentData := foundation.NSDataFromID(segmentDataID)
			segmentReport := AVAssetSegmentReportFromID(segmentReportID)
			fn(writer, segmentData, segmentType, segmentReport)
			_delegateDone = true
		},
	},
)

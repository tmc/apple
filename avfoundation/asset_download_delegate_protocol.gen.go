// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A protocol that defines the methods to implement to respond to asset-download events.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate
type AVAssetDownloadDelegate interface {
	objectivec.IObject
	foundation.URLSessionDelegate
	foundation.URLSessionTaskDelegate
}

// AVAssetDownloadDelegateObject wraps an existing Objective-C object that conforms to the AVAssetDownloadDelegate protocol.
type AVAssetDownloadDelegateObject struct {
	foundation.NSURLSessionDelegateObject
}

func (o AVAssetDownloadDelegateObject) BaseObject() objectivec.Object {
	return o.NSURLSessionDelegateObject.BaseObject()
}

// AVAssetDownloadDelegateObjectFromID constructs a [AVAssetDownloadDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVAssetDownloadDelegateObjectFromID(id objc.ID) AVAssetDownloadDelegateObject {
	return AVAssetDownloadDelegateObject{
		NSURLSessionDelegateObject: foundation.NSURLSessionDelegateObjectFromID(id),
	}
}

// Tells the delegate that a download task resolved the media selection to
// download, including any automatic selections.
//
// session: The session the asset download task is on.
//
// assetDownloadTask: The task that resolved the media selection.
//
// resolvedMediaSelection: The media selection the task resolved.
//
// # Discussion
//
// For the best chance of playing back downloaded content without further
// network I/O, set this selection on the associated [AVPlayerItem].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:assetDownloadTask:didResolve:)
func (o AVAssetDownloadDelegateObject) URLSessionAssetDownloadTaskDidResolveMediaSelection(session foundation.NSURLSession, assetDownloadTask IAVAssetDownloadTask, resolvedMediaSelection IAVMediaSelection) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:assetDownloadTask:didResolveMediaSelection:"), session, assetDownloadTask, resolvedMediaSelection)
}

// Tells the delegate that a download task loaded a new time range.
//
// session: The session the asset download task is on.
//
// assetDownloadTask: The download task that loaded a new time range.
//
// timeRange: A [CMTimeRange] value that indicates the time range the task loaded since
// the last call to this method.
//
// loadedTimeRanges: An array of [CMTimeRange] values that indicate the time ranges the task has
// downloaded so far.
//
// timeRangeExpectedToLoad: A [CMTimeRange] value that indicates the expected duration of the
// downloaded asset.
//
// # Discussion
//
// Implement this method to track the download status of an asset. The
// following example shows how to calculate the percentage complete for the
// current download.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:assetDownloadTask:didLoad:totalTimeRangesLoaded:timeRangeExpectedToLoad:)
//
// [CMTimeRange]: https://developer.apple.com/documentation/CoreMedia/CMTimeRange
//
// [CMTimeRange]: https://developer.apple.com/documentation/CoreMedia/CMTimeRange
// [CMTimeRange]: https://developer.apple.com/documentation/CoreMedia/CMTimeRange
func (o AVAssetDownloadDelegateObject) URLSessionAssetDownloadTaskDidLoadTimeRangeTotalTimeRangesLoadedTimeRangeExpectedToLoad(session foundation.NSURLSession, assetDownloadTask IAVAssetDownloadTask, timeRange coremedia.CMTimeRange, loadedTimeRanges []foundation.NSValue, timeRangeExpectedToLoad coremedia.CMTimeRange) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:assetDownloadTask:didLoadTimeRange:totalTimeRangesLoaded:timeRangeExpectedToLoad:"), session, assetDownloadTask, timeRange, objectivec.IObjectSliceToNSArray(loadedTimeRanges), timeRangeExpectedToLoad)
}

// Tells the delegate that a download task finished downloading the requested
// asset.
//
// session: The session the asset download task is on.
//
// assetDownloadTask: The download task whose downloaded completed.
//
// location: The download location of the asset.
//
// # Discussion
//
// Don’t move the downloaded asset from this location. Downloaded assets
// must remain at the system-provided URL. Instead, save a persistent
// reference to this URL for future use.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:assetDownloadTask:didFinishDownloadingTo:)
func (o AVAssetDownloadDelegateObject) URLSessionAssetDownloadTaskDidFinishDownloadingToURL(session foundation.NSURLSession, assetDownloadTask IAVAssetDownloadTask, location foundation.NSURL) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:assetDownloadTask:didFinishDownloadingToURL:"), session, assetDownloadTask, location)
}

// Tells the delegate that a download task completed variant selection.
//
// session: The session the asset download task is on.
//
// assetDownloadTask: The task that finished selecting variant selection.
//
// variants: The asset variants to download.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:assetDownloadTask:willDownloadVariants:)
func (o AVAssetDownloadDelegateObject) URLSessionAssetDownloadTaskWillDownloadVariants(session foundation.NSURLSession, assetDownloadTask IAVAssetDownloadTask, variants []AVAssetVariant) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:assetDownloadTask:willDownloadVariants:"), session, assetDownloadTask, objectivec.IObjectSliceToNSArray(variants))
}

// Tells the delegate when a download task determines its download location.
//
// session: The session the asset download task is on.
//
// assetDownloadTask: The download task.
//
// location: The URL the task downloads the asset to.
//
// # Discussion
//
// Save the returned URL to instantiate the asset in the future.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:assetDownloadTask:willDownloadTo:)
func (o AVAssetDownloadDelegateObject) URLSessionAssetDownloadTaskWillDownloadToURL(session foundation.NSURLSession, assetDownloadTask IAVAssetDownloadTask, location foundation.NSURL) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:assetDownloadTask:willDownloadToURL:"), session, assetDownloadTask, location)
}

// Sent when a download task receives an AVMetricEvent.
//
// session: The NSURLSession corresponding to this AVAssetDownloadTask.
//
// assetDownloadTask: The asset download task.
//
// metricEvent: The metric event received.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:assetDownloadTask:didReceive:)
func (o AVAssetDownloadDelegateObject) URLSessionAssetDownloadTaskDidReceiveMetricEvent(session foundation.NSURLSession, assetDownloadTask IAVAssetDownloadTask, metricEvent IAVMetricEvent) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:assetDownloadTask:didReceiveMetricEvent:"), session, assetDownloadTask, metricEvent)
}

// Tells the delegate the final location of the asset when the download
// completes.
//
// session: The session the asset download task is on.
//
// aggregateAssetDownloadTask: The task that downloads the asset.
//
// location: The file URL to which the task downloads media.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:aggregateAssetDownloadTask:willDownloadTo:)
func (o AVAssetDownloadDelegateObject) URLSessionAggregateAssetDownloadTaskWillDownloadToURL(session foundation.NSURLSession, aggregateAssetDownloadTask IAVAggregateAssetDownloadTask, location foundation.NSURL) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:aggregateAssetDownloadTask:willDownloadToURL:"), session, aggregateAssetDownloadTask, location)
}

// Tells the delegate that the aggregate download task loaded a new time
// range.
//
// session: The session the asset download task is on.
//
// aggregateAssetDownloadTask: The download task that loaded a new time range.
//
// timeRange: A [CMTimeRange] value that indicates the time range the task loaded since
// the last call to this method.
//
// loadedTimeRanges: An array of CMTimeRange values that indicate the time ranges the task has
// downloaded so far.
//
// timeRangeExpectedToLoad: A CMTimeRange value that indicates the expected duration of the downloaded
// asset.
//
// mediaSelection: The media selection the task is downloading.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:aggregateAssetDownloadTask:didLoad:totalTimeRangesLoaded:timeRangeExpectedToLoad:for:)
//
// [CMTimeRange]: https://developer.apple.com/documentation/CoreMedia/CMTimeRange
func (o AVAssetDownloadDelegateObject) URLSessionAggregateAssetDownloadTaskDidLoadTimeRangeTotalTimeRangesLoadedTimeRangeExpectedToLoadForMediaSelection(session foundation.NSURLSession, aggregateAssetDownloadTask IAVAggregateAssetDownloadTask, timeRange coremedia.CMTimeRange, loadedTimeRanges []foundation.NSValue, timeRangeExpectedToLoad coremedia.CMTimeRange, mediaSelection IAVMediaSelection) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:aggregateAssetDownloadTask:didLoadTimeRange:totalTimeRangesLoaded:timeRangeExpectedToLoad:forMediaSelection:"), session, aggregateAssetDownloadTask, timeRange, objectivec.IObjectSliceToNSArray(loadedTimeRanges), timeRangeExpectedToLoad, mediaSelection)
}

// Tells the delegate that a child task finished downloading a media
// selection.
//
// session: The session the asset download task is on.
//
// aggregateAssetDownloadTask: The download task that finished downloading the media selection.
//
// mediaSelection: The downloaded media selection.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetDownloadDelegate/urlSession(_:aggregateAssetDownloadTask:didCompleteFor:)
func (o AVAssetDownloadDelegateObject) URLSessionAggregateAssetDownloadTaskDidCompleteForMediaSelection(session foundation.NSURLSession, aggregateAssetDownloadTask IAVAggregateAssetDownloadTask, mediaSelection IAVMediaSelection) {
	objc.Send[struct{}](o.ID, objc.Sel("URLSession:aggregateAssetDownloadTask:didCompleteForMediaSelection:"), session, aggregateAssetDownloadTask, mediaSelection)
}

// AVAssetDownloadDelegateConfig holds optional typed callbacks for [AVAssetDownloadDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avassetdownloaddelegate
type AVAssetDownloadDelegateConfig struct {

	// Other Methods
	// URLSessionAssetDownloadTaskDidResolveMediaSelection — Tells the delegate that a download task resolved the media selection to download, including any automatic selections.
	URLSessionAssetDownloadTaskDidResolveMediaSelection func(session foundation.NSURLSession, assetDownloadTask AVAssetDownloadTask, resolvedMediaSelection AVMediaSelection)
	// URLSessionAssetDownloadTaskDidFinishDownloadingToURL — Tells the delegate that a download task finished downloading the requested asset.
	URLSessionAssetDownloadTaskDidFinishDownloadingToURL func(session foundation.NSURLSession, assetDownloadTask AVAssetDownloadTask, location foundation.NSURL)
	// URLSessionAssetDownloadTaskWillDownloadToURL — Tells the delegate when a download task determines its download location.
	URLSessionAssetDownloadTaskWillDownloadToURL func(session foundation.NSURLSession, assetDownloadTask AVAssetDownloadTask, location foundation.NSURL)
	// URLSessionAssetDownloadTaskDidReceiveMetricEvent — Sent when a download task receives an AVMetricEvent.
	URLSessionAssetDownloadTaskDidReceiveMetricEvent func(session foundation.NSURLSession, assetDownloadTask AVAssetDownloadTask, metricEvent AVMetricEvent)
	// URLSessionAggregateAssetDownloadTaskWillDownloadToURL — Tells the delegate the final location of the asset when the download completes.
	URLSessionAggregateAssetDownloadTaskWillDownloadToURL func(session foundation.NSURLSession, aggregateAssetDownloadTask AVAggregateAssetDownloadTask, location foundation.NSURL)
	// URLSessionAggregateAssetDownloadTaskDidCompleteForMediaSelection — Tells the delegate that a child task finished downloading a media selection.
	URLSessionAggregateAssetDownloadTaskDidCompleteForMediaSelection func(session foundation.NSURLSession, aggregateAssetDownloadTask AVAggregateAssetDownloadTask, mediaSelection AVMediaSelection)
}

// NewAVAssetDownloadDelegate creates an Objective-C object implementing the [AVAssetDownloadDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVAssetDownloadDelegateObject] satisfies the [AVAssetDownloadDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avassetdownloaddelegate
func NewAVAssetDownloadDelegate(config AVAssetDownloadDelegateConfig) AVAssetDownloadDelegateObject {
	instance, err := delegateClassAVAssetDownloadDelegate.New(&config, []bool{
		config.URLSessionAssetDownloadTaskDidResolveMediaSelection != nil,
		config.URLSessionAssetDownloadTaskDidFinishDownloadingToURL != nil,
		config.URLSessionAssetDownloadTaskWillDownloadToURL != nil,
		config.URLSessionAssetDownloadTaskDidReceiveMetricEvent != nil,
		config.URLSessionAggregateAssetDownloadTaskWillDownloadToURL != nil,
		config.URLSessionAggregateAssetDownloadTaskDidCompleteForMediaSelection != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVAssetDownloadDelegate: %v", err))
	}
	return AVAssetDownloadDelegateObjectFromID(instance)
}

// delegateClassAVAssetDownloadDelegate holds the Objective-C classes behind
// [NewAVAssetDownloadDelegate]. Its methods are shared by every object and find the
// object's [AVAssetDownloadDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVAssetDownloadDelegate = objc.NewDelegateClass("AVAssetDownloadDelegate",
	objc.DelegateMethod{
		Selector: "URLSession:assetDownloadTask:didResolveMediaSelection:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID, assetDownloadTaskID objc.ID, resolvedMediaSelectionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.URLSessionAssetDownloadTaskDidResolveMediaSelection == nil {
				return
			}
			fn := _delegateConfig.URLSessionAssetDownloadTaskDidResolveMediaSelection
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetDownloadDelegate", "URLSession:assetDownloadTask:didResolveMediaSelection:")
				}
			}()
			session := foundation.NSURLSessionFromID(sessionID)
			assetDownloadTask := AVAssetDownloadTaskFromID(assetDownloadTaskID)
			resolvedMediaSelection := AVMediaSelectionFromID(resolvedMediaSelectionID)
			fn(session, assetDownloadTask, resolvedMediaSelection)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "URLSession:assetDownloadTask:didFinishDownloadingToURL:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID, assetDownloadTaskID objc.ID, locationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.URLSessionAssetDownloadTaskDidFinishDownloadingToURL == nil {
				return
			}
			fn := _delegateConfig.URLSessionAssetDownloadTaskDidFinishDownloadingToURL
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetDownloadDelegate", "URLSession:assetDownloadTask:didFinishDownloadingToURL:")
				}
			}()
			session := foundation.NSURLSessionFromID(sessionID)
			assetDownloadTask := AVAssetDownloadTaskFromID(assetDownloadTaskID)
			location := foundation.NSURLFromID(locationID)
			fn(session, assetDownloadTask, location)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "URLSession:assetDownloadTask:willDownloadToURL:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID, assetDownloadTaskID objc.ID, locationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.URLSessionAssetDownloadTaskWillDownloadToURL == nil {
				return
			}
			fn := _delegateConfig.URLSessionAssetDownloadTaskWillDownloadToURL
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetDownloadDelegate", "URLSession:assetDownloadTask:willDownloadToURL:")
				}
			}()
			session := foundation.NSURLSessionFromID(sessionID)
			assetDownloadTask := AVAssetDownloadTaskFromID(assetDownloadTaskID)
			location := foundation.NSURLFromID(locationID)
			fn(session, assetDownloadTask, location)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "URLSession:assetDownloadTask:didReceiveMetricEvent:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID, assetDownloadTaskID objc.ID, metricEventID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.URLSessionAssetDownloadTaskDidReceiveMetricEvent == nil {
				return
			}
			fn := _delegateConfig.URLSessionAssetDownloadTaskDidReceiveMetricEvent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetDownloadDelegate", "URLSession:assetDownloadTask:didReceiveMetricEvent:")
				}
			}()
			session := foundation.NSURLSessionFromID(sessionID)
			assetDownloadTask := AVAssetDownloadTaskFromID(assetDownloadTaskID)
			metricEvent := AVMetricEventFromID(metricEventID)
			fn(session, assetDownloadTask, metricEvent)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "URLSession:aggregateAssetDownloadTask:willDownloadToURL:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID, aggregateAssetDownloadTaskID objc.ID, locationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.URLSessionAggregateAssetDownloadTaskWillDownloadToURL == nil {
				return
			}
			fn := _delegateConfig.URLSessionAggregateAssetDownloadTaskWillDownloadToURL
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetDownloadDelegate", "URLSession:aggregateAssetDownloadTask:willDownloadToURL:")
				}
			}()
			session := foundation.NSURLSessionFromID(sessionID)
			aggregateAssetDownloadTask := AVAggregateAssetDownloadTaskFromID(aggregateAssetDownloadTaskID)
			location := foundation.NSURLFromID(locationID)
			fn(session, aggregateAssetDownloadTask, location)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "URLSession:aggregateAssetDownloadTask:didCompleteForMediaSelection:",
		Fn: func(self objc.ID, _cmd objc.SEL, sessionID objc.ID, aggregateAssetDownloadTaskID objc.ID, mediaSelectionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVAssetDownloadDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.URLSessionAggregateAssetDownloadTaskDidCompleteForMediaSelection == nil {
				return
			}
			fn := _delegateConfig.URLSessionAggregateAssetDownloadTaskDidCompleteForMediaSelection
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVAssetDownloadDelegate", "URLSession:aggregateAssetDownloadTask:didCompleteForMediaSelection:")
				}
			}()
			session := foundation.NSURLSessionFromID(sessionID)
			aggregateAssetDownloadTask := AVAggregateAssetDownloadTaskFromID(aggregateAssetDownloadTaskID)
			mediaSelection := AVMediaSelectionFromID(mediaSelectionID)
			fn(session, aggregateAssetDownloadTask, mediaSelection)
			_delegateDone = true
		},
	},
)

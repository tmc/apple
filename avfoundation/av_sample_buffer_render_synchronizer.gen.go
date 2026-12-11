// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVSampleBufferRenderSynchronizer] class.
var (
	_AVSampleBufferRenderSynchronizerClass     AVSampleBufferRenderSynchronizerClass
	_AVSampleBufferRenderSynchronizerClassOnce sync.Once
)

func getAVSampleBufferRenderSynchronizerClass() AVSampleBufferRenderSynchronizerClass {
	_AVSampleBufferRenderSynchronizerClassOnce.Do(func() {
		_AVSampleBufferRenderSynchronizerClass = AVSampleBufferRenderSynchronizerClass{class: objc.GetClass("AVSampleBufferRenderSynchronizer")}
	})
	return _AVSampleBufferRenderSynchronizerClass
}

// GetAVSampleBufferRenderSynchronizerClass returns the class object for AVSampleBufferRenderSynchronizer.
func GetAVSampleBufferRenderSynchronizerClass() AVSampleBufferRenderSynchronizerClass {
	return getAVSampleBufferRenderSynchronizerClass()
}

type AVSampleBufferRenderSynchronizerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVSampleBufferRenderSynchronizerClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVSampleBufferRenderSynchronizerClass) Alloc() AVSampleBufferRenderSynchronizer {
	rv := objc.Send[AVSampleBufferRenderSynchronizer](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object used to synchronize multiple queued sample buffers to a single
// timeline.
//
// # Overview
//
// This class synchronizes multiple objects that conform to
// [AVQueuedSampleBufferRendering] to a single timeline.
//
// # Managing renderers
//
//   - [AVSampleBufferRenderSynchronizer.Renderers]: An array of queued sample buffer renderers currently attached to the synchronizer.
//   - [AVSampleBufferRenderSynchronizer.AddRenderer]: Adds a renderer to the list of renderers under the synchronizer’s control.
//
// # Accessing time information
//
//   - [AVSampleBufferRenderSynchronizer.Timebase]: The synchronizer’s rendering timebase which determines how it interprets timestamps.
//   - [AVSampleBufferRenderSynchronizer.Rate]: The current playback rate.
//   - [AVSampleBufferRenderSynchronizer.SetRate]
//   - [AVSampleBufferRenderSynchronizer.DelaysRateChangeUntilHasSufficientMediaData]: A Boolean value that Indicates whether the playback should start immediately on rate change requests.
//   - [AVSampleBufferRenderSynchronizer.SetDelaysRateChangeUntilHasSufficientMediaData]
//
// # Observing time
//
//   - [AVSampleBufferRenderSynchronizer.AddBoundaryTimeObserverForTimesQueueUsingBlock]: Requests invocation of a block when specified times are traversed during normal rendering.
//   - [AVSampleBufferRenderSynchronizer.RemoveTimeObserver]: Cancels the specified time observer.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer
type AVSampleBufferRenderSynchronizer struct {
	objectivec.Object
}

// AVSampleBufferRenderSynchronizerFromID constructs a [AVSampleBufferRenderSynchronizer] from an objc.ID.
//
// An object used to synchronize multiple queued sample buffers to a single
// timeline.
func AVSampleBufferRenderSynchronizerFromID(id objc.ID) AVSampleBufferRenderSynchronizer {
	return AVSampleBufferRenderSynchronizer{objectivec.Object{ID: id}}
}

// NOTE: AVSampleBufferRenderSynchronizer adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVSampleBufferRenderSynchronizer] class.
//
// # Managing renderers
//
//   - [IAVSampleBufferRenderSynchronizer.Renderers]: An array of queued sample buffer renderers currently attached to the synchronizer.
//   - [IAVSampleBufferRenderSynchronizer.AddRenderer]: Adds a renderer to the list of renderers under the synchronizer’s control.
//
// # Accessing time information
//
//   - [IAVSampleBufferRenderSynchronizer.Timebase]: The synchronizer’s rendering timebase which determines how it interprets timestamps.
//   - [IAVSampleBufferRenderSynchronizer.Rate]: The current playback rate.
//   - [IAVSampleBufferRenderSynchronizer.SetRate]
//   - [IAVSampleBufferRenderSynchronizer.DelaysRateChangeUntilHasSufficientMediaData]: A Boolean value that Indicates whether the playback should start immediately on rate change requests.
//   - [IAVSampleBufferRenderSynchronizer.SetDelaysRateChangeUntilHasSufficientMediaData]
//
// # Observing time
//
//   - [IAVSampleBufferRenderSynchronizer.AddBoundaryTimeObserverForTimesQueueUsingBlock]: Requests invocation of a block when specified times are traversed during normal rendering.
//   - [IAVSampleBufferRenderSynchronizer.RemoveTimeObserver]: Cancels the specified time observer.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer
type IAVSampleBufferRenderSynchronizer interface {
	objectivec.IObject

	// Topic: Managing renderers

	// An array of queued sample buffer renderers currently attached to the synchronizer.
	Renderers() []objectivec.IObject
	// Adds a renderer to the list of renderers under the synchronizer’s control.
	AddRenderer(renderer AVQueuedSampleBufferRendering)

	// Topic: Accessing time information

	// The synchronizer’s rendering timebase which determines how it interprets timestamps.
	Timebase() coremedia.CMTimebaseRef
	// The current playback rate.
	Rate() float32
	SetRate(value float32)
	// A Boolean value that Indicates whether the playback should start immediately on rate change requests.
	DelaysRateChangeUntilHasSufficientMediaData() bool
	SetDelaysRateChangeUntilHasSufficientMediaData(value bool)

	// Topic: Observing time

	// Requests invocation of a block when specified times are traversed during normal rendering.
	AddBoundaryTimeObserverForTimesQueueUsingBlock(times []foundation.NSValue, queue dispatch.Queue, block VoidHandler) objectivec.IObject
	// Cancels the specified time observer.
	RemoveTimeObserver(observer objectivec.IObject)
}

// Init initializes the instance.
func (s AVSampleBufferRenderSynchronizer) Init() AVSampleBufferRenderSynchronizer {
	rv := objc.Send[AVSampleBufferRenderSynchronizer](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s AVSampleBufferRenderSynchronizer) Autorelease() AVSampleBufferRenderSynchronizer {
	rv := objc.Send[AVSampleBufferRenderSynchronizer](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVSampleBufferRenderSynchronizer creates a new AVSampleBufferRenderSynchronizer instance.
func NewAVSampleBufferRenderSynchronizer() AVSampleBufferRenderSynchronizer {
	class := getAVSampleBufferRenderSynchronizerClass()
	rv := objc.Send[AVSampleBufferRenderSynchronizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVSampleBufferRenderSynchronizer instead.
var NewSampleBufferRenderSynchronizer = NewAVSampleBufferRenderSynchronizer

// Adds a renderer to the list of renderers under the synchronizer’s
// control.
//
// renderer: The render to be added.
//
// # Discussion
//
// This method can be called while [AVSampleBufferRenderSynchronizer.Rate] is
// not `0.0`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer/addRenderer(_:)
func (s AVSampleBufferRenderSynchronizer) AddRenderer(renderer AVQueuedSampleBufferRendering) {
	objc.Send[struct{}](s.ID, objc.Sel("addRenderer:"), renderer)
}

// Requests invocation of a block when specified times are traversed during
// normal rendering.
//
// times: An array containing the times for which the observer requests notification.
//
// queue: The serial queue the block should be unqueued on. If you pass [NULL], the
// main queue is used. Passing a concurrent queue results in undefined
// behavior.
//
// block: The block to be invoked when any of the specified times is crossed during
// normal rendering.
//
// # Return Value
//
// An object that conforms to [NSObject]. You must retain this value as long
// as you want the time observer to be invoked by the synchronizer. Pass this
// object to [AVSampleBufferRenderSynchronizer.RemoveTimeObserver] to cancel
// time observation.
//
// # Discussion
//
// Always pair a call to this method with a call to
// [AVSampleBufferRenderSynchronizer.RemoveTimeObserver]. Releasing the
// observer without calling `removeTimeObserver(_:)` results in undefined
// behavior.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer/addBoundaryTimeObserver(forTimes:queue:using:)
//
// [NSObject]: https://developer.apple.com/documentation/ObjectiveC/NSObject-swift.class
func (s AVSampleBufferRenderSynchronizer) AddBoundaryTimeObserverForTimesQueueUsingBlock(times []foundation.NSValue, queue dispatch.Queue, block VoidHandler) objectivec.IObject {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	rv := objc.Send[objc.ID](s.ID, objc.Sel("addBoundaryTimeObserverForTimes:queue:usingBlock:"), times, uintptr(queue.Handle()), _block2)
	return objectivec.Object{ID: rv}
}

// Cancels the specified time observer.
//
// observer: The time observer to be cancelled.
//
// # Discussion
//
// Use this method to explicitly cancel time observers added using
// [AVSampleBufferRenderSynchronizer.AddPeriodicTimeObserverForIntervalQueueUsingBlock]
// or
// [AVSampleBufferRenderSynchronizer.AddBoundaryTimeObserverForTimesQueueUsingBlock]
//
// Upon return, the caller is guaranteed that no new time observer blocks will
// begin executing. Depending on the calling thread and the queue used to add
// the time observer, an in-flight block may continue to execute after this
// method returns. You can guarantee synchronous time observer removal by
// enqueuing the call to “ on that queue. Call [sync(execute:)] after “ to
// wait for any in-flight blocks to finish executing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer/removeTimeObserver(_:)
//
// [sync(execute:)]: https://developer.apple.com/documentation/Dispatch/DispatchQueue/sync(execute:)-3segw
func (s AVSampleBufferRenderSynchronizer) RemoveTimeObserver(observer objectivec.IObject) {
	objc.Send[struct{}](s.ID, objc.Sel("removeTimeObserver:"), observer)
}

// An array of queued sample buffer renderers currently attached to the
// synchronizer.
//
// # Discussion
//
// This property includes all renderers that have been added to the
// synchronizer and haven’t been removed, including renderers that have been
// scheduled for removal, but have yet to be removed. This property is not KVO
// observable.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer/renderers
func (s AVSampleBufferRenderSynchronizer) Renderers() []objectivec.IObject {
	rv := objc.Send[[]objc.ID](s.ID, objc.Sel("renderers"))
	return objc.ConvertSlice(rv, func(id objc.ID) objectivec.IObject {
		return objectivec.Object{ID: id}
	})
}

// The synchronizer’s rendering timebase which determines how it interprets
// timestamps.
//
// # Discussion
//
// The default for this property is the clock for an added
// [AVSampleBufferAudioRenderer] object. If you haven’t added a renderer,
// the timebase is the system host clock.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer/timebase
func (s AVSampleBufferRenderSynchronizer) Timebase() coremedia.CMTimebaseRef {
	rv := objc.Send[coremedia.CMTimebaseRef](s.ID, objc.Sel("timebase"))
	return coremedia.CMTimebaseRef(rv)
}

// The current playback rate.
//
// # Discussion
//
// A value of `0.0` means playback has stopped. A value of `1.0` tells the
// renderer to play at the natural rate of the media. This property must be
// greater than or equal to `0.0`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer/rate
func (s AVSampleBufferRenderSynchronizer) Rate() float32 {
	rv := objc.Send[float32](s.ID, objc.Sel("rate"))
	return rv
}
func (s AVSampleBufferRenderSynchronizer) SetRate(value float32) {
	objc.Send[struct{}](s.ID, objc.Sel("setRate:"), value)
}

// A Boolean value that Indicates whether the playback should start
// immediately on rate change requests.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleBufferRenderSynchronizer/delaysRateChangeUntilHasSufficientMediaData
func (s AVSampleBufferRenderSynchronizer) DelaysRateChangeUntilHasSufficientMediaData() bool {
	rv := objc.Send[bool](s.ID, objc.Sel("delaysRateChangeUntilHasSufficientMediaData"))
	return rv
}
func (s AVSampleBufferRenderSynchronizer) SetDelaysRateChangeUntilHasSufficientMediaData(value bool) {
	objc.Send[struct{}](s.ID, objc.Sel("setDelaysRateChangeUntilHasSufficientMediaData:"), value)
}

// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVMetricHLSMediaSegmentRequestEvent] class.
var (
	_AVMetricHLSMediaSegmentRequestEventClass     AVMetricHLSMediaSegmentRequestEventClass
	_AVMetricHLSMediaSegmentRequestEventClassOnce sync.Once
)

func getAVMetricHLSMediaSegmentRequestEventClass() AVMetricHLSMediaSegmentRequestEventClass {
	_AVMetricHLSMediaSegmentRequestEventClassOnce.Do(func() {
		_AVMetricHLSMediaSegmentRequestEventClass = AVMetricHLSMediaSegmentRequestEventClass{class: objc.GetClass("AVMetricHLSMediaSegmentRequestEvent")}
	})
	return _AVMetricHLSMediaSegmentRequestEventClass
}

// GetAVMetricHLSMediaSegmentRequestEventClass returns the class object for AVMetricHLSMediaSegmentRequestEvent.
func GetAVMetricHLSMediaSegmentRequestEventClass() AVMetricHLSMediaSegmentRequestEventClass {
	return getAVMetricHLSMediaSegmentRequestEventClass()
}

type AVMetricHLSMediaSegmentRequestEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMetricHLSMediaSegmentRequestEventClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMetricHLSMediaSegmentRequestEventClass) Alloc() AVMetricHLSMediaSegmentRequestEvent {
	rv := objc.Send[AVMetricHLSMediaSegmentRequestEvent](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An event that represents a live streaming media segment resource request.
//
// # Inspecting the event
//
//   - [AVMetricHLSMediaSegmentRequestEvent.ByteRange]
//   - [AVMetricHLSMediaSegmentRequestEvent.IndexFileURL]
//   - [AVMetricHLSMediaSegmentRequestEvent.IsMapSegment]
//   - [AVMetricHLSMediaSegmentRequestEvent.MediaResourceRequestEvent]
//   - [AVMetricHLSMediaSegmentRequestEvent.MediaType]
//   - [AVMetricHLSMediaSegmentRequestEvent.SegmentDuration]: Returns the duration of segment in seconds.
//   - [AVMetricHLSMediaSegmentRequestEvent.Url]
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent
type AVMetricHLSMediaSegmentRequestEvent struct {
	AVMetricEvent
}

// AVMetricHLSMediaSegmentRequestEventFromID constructs a [AVMetricHLSMediaSegmentRequestEvent] from an objc.ID.
//
// An event that represents a live streaming media segment resource request.
func AVMetricHLSMediaSegmentRequestEventFromID(id objc.ID) AVMetricHLSMediaSegmentRequestEvent {
	return AVMetricHLSMediaSegmentRequestEvent{AVMetricEvent: AVMetricEventFromID(id)}
}

// NOTE: AVMetricHLSMediaSegmentRequestEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMetricHLSMediaSegmentRequestEvent] class.
//
// # Inspecting the event
//
//   - [IAVMetricHLSMediaSegmentRequestEvent.ByteRange]
//   - [IAVMetricHLSMediaSegmentRequestEvent.IndexFileURL]
//   - [IAVMetricHLSMediaSegmentRequestEvent.IsMapSegment]
//   - [IAVMetricHLSMediaSegmentRequestEvent.MediaResourceRequestEvent]
//   - [IAVMetricHLSMediaSegmentRequestEvent.MediaType]
//   - [IAVMetricHLSMediaSegmentRequestEvent.SegmentDuration]: Returns the duration of segment in seconds.
//   - [IAVMetricHLSMediaSegmentRequestEvent.Url]
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent
type IAVMetricHLSMediaSegmentRequestEvent interface {
	IAVMetricEvent

	// Topic: Inspecting the event

	ByteRange() foundation.NSRange
	IndexFileURL() foundation.NSURL
	IsMapSegment() bool
	MediaResourceRequestEvent() IAVMetricMediaResourceRequestEvent
	MediaType() AVMediaType
	// Returns the duration of segment in seconds.
	SegmentDuration() foundation.NSTimeInterval
	Url() foundation.NSURL
}

// Init initializes the instance.
func (m AVMetricHLSMediaSegmentRequestEvent) Init() AVMetricHLSMediaSegmentRequestEvent {
	rv := objc.Send[AVMetricHLSMediaSegmentRequestEvent](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMetricHLSMediaSegmentRequestEvent) Autorelease() AVMetricHLSMediaSegmentRequestEvent {
	rv := objc.Send[AVMetricHLSMediaSegmentRequestEvent](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMetricHLSMediaSegmentRequestEvent creates a new AVMetricHLSMediaSegmentRequestEvent instance.
func NewAVMetricHLSMediaSegmentRequestEvent() AVMetricHLSMediaSegmentRequestEvent {
	class := getAVMetricHLSMediaSegmentRequestEventClass()
	rv := objc.Send[AVMetricHLSMediaSegmentRequestEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVMetricHLSMediaSegmentRequestEvent] instead.
//
//go:fix inline
func NewMetricHLSMediaSegmentRequestEvent() AVMetricHLSMediaSegmentRequestEvent {
	return NewAVMetricHLSMediaSegmentRequestEvent()
}

// See: https://developer.apple.com/documentation/AVFoundation/AVMetricEvent/init(coder:)
func NewAVMetricHLSMediaSegmentRequestEventWithCoder(coder foundation.INSCoder) AVMetricHLSMediaSegmentRequestEvent {
	instance := getAVMetricHLSMediaSegmentRequestEventClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return AVMetricHLSMediaSegmentRequestEventFromID(rv)
}

// Deprecated: Use [NewAVMetricHLSMediaSegmentRequestEventWithCoder] instead.
//
//go:fix inline
func NewMetricHLSMediaSegmentRequestEventWithCoder(coder foundation.INSCoder) AVMetricHLSMediaSegmentRequestEvent {
	return NewAVMetricHLSMediaSegmentRequestEventWithCoder(coder)
}

// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent/byteRange
func (m AVMetricHLSMediaSegmentRequestEvent) ByteRange() foundation.NSRange {
	rv := objc.Send[foundation.NSRange](m.ID, objc.Sel("byteRange"))
	return foundation.NSRange(rv)
}

// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent/indexFileURL
func (m AVMetricHLSMediaSegmentRequestEvent) IndexFileURL() foundation.NSURL {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("indexFileURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent/isMapSegment
func (m AVMetricHLSMediaSegmentRequestEvent) IsMapSegment() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isMapSegment"))
	return rv
}

// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent/mediaResourceRequestEvent
func (m AVMetricHLSMediaSegmentRequestEvent) MediaResourceRequestEvent() IAVMetricMediaResourceRequestEvent {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("mediaResourceRequestEvent"))
	return AVMetricMediaResourceRequestEventFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent/mediaType
func (m AVMetricHLSMediaSegmentRequestEvent) MediaType() AVMediaType {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("mediaType"))
	return AVMediaType(foundation.NSStringFromID(rv).String())
}

// Returns the duration of segment in seconds.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent/segmentDuration
func (m AVMetricHLSMediaSegmentRequestEvent) SegmentDuration() foundation.NSTimeInterval {
	rv := objc.Send[foundation.NSTimeInterval](m.ID, objc.Sel("segmentDuration"))
	return foundation.NSTimeInterval(rv)
}

// See: https://developer.apple.com/documentation/AVFoundation/AVMetricHLSMediaSegmentRequestEvent/url
func (m AVMetricHLSMediaSegmentRequestEvent) Url() foundation.NSURL {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("url"))
	return foundation.NSURLFromID(objc.ID(rv))
}

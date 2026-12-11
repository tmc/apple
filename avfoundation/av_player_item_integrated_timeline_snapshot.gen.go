// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVPlayerItemIntegratedTimelineSnapshot] class.
var (
	_AVPlayerItemIntegratedTimelineSnapshotClass     AVPlayerItemIntegratedTimelineSnapshotClass
	_AVPlayerItemIntegratedTimelineSnapshotClassOnce sync.Once
)

func getAVPlayerItemIntegratedTimelineSnapshotClass() AVPlayerItemIntegratedTimelineSnapshotClass {
	_AVPlayerItemIntegratedTimelineSnapshotClassOnce.Do(func() {
		_AVPlayerItemIntegratedTimelineSnapshotClass = AVPlayerItemIntegratedTimelineSnapshotClass{class: objc.GetClass("AVPlayerItemIntegratedTimelineSnapshot")}
	})
	return _AVPlayerItemIntegratedTimelineSnapshotClass
}

// GetAVPlayerItemIntegratedTimelineSnapshotClass returns the class object for AVPlayerItemIntegratedTimelineSnapshot.
func GetAVPlayerItemIntegratedTimelineSnapshotClass() AVPlayerItemIntegratedTimelineSnapshotClass {
	return getAVPlayerItemIntegratedTimelineSnapshotClass()
}

type AVPlayerItemIntegratedTimelineSnapshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVPlayerItemIntegratedTimelineSnapshotClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVPlayerItemIntegratedTimelineSnapshotClass) Alloc() AVPlayerItemIntegratedTimelineSnapshot {
	rv := objc.Send[AVPlayerItemIntegratedTimelineSnapshot](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An immutable representation of inspectable details of an integrated
// timeline object.
//
// # Overview
//
// A snapshot doesn’t reflect the new timeline state as playback progresses.
// You can request a new snapshot instance from an
// [AVPlayerItemIntegratedTimeline] that reflect the latest timeline state.
//
// # Inspecting the snapshot
//
//   - [AVPlayerItemIntegratedTimelineSnapshot.CurrentSegment]: The currently playing segment.
//   - [AVPlayerItemIntegratedTimelineSnapshot.Segments]: The segments for this snapshot.
//   - [AVPlayerItemIntegratedTimelineSnapshot.CurrentDate]: The current date on the integrated timeline when the system created the snapshot.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemIntegratedTimelineSnapshot
type AVPlayerItemIntegratedTimelineSnapshot struct {
	objectivec.Object
}

// AVPlayerItemIntegratedTimelineSnapshotFromID constructs a [AVPlayerItemIntegratedTimelineSnapshot] from an objc.ID.
//
// An immutable representation of inspectable details of an integrated
// timeline object.
func AVPlayerItemIntegratedTimelineSnapshotFromID(id objc.ID) AVPlayerItemIntegratedTimelineSnapshot {
	return AVPlayerItemIntegratedTimelineSnapshot{objectivec.Object{ID: id}}
}

// NOTE: AVPlayerItemIntegratedTimelineSnapshot adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVPlayerItemIntegratedTimelineSnapshot] class.
//
// # Inspecting the snapshot
//
//   - [IAVPlayerItemIntegratedTimelineSnapshot.CurrentSegment]: The currently playing segment.
//   - [IAVPlayerItemIntegratedTimelineSnapshot.Segments]: The segments for this snapshot.
//   - [IAVPlayerItemIntegratedTimelineSnapshot.CurrentDate]: The current date on the integrated timeline when the system created the snapshot.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemIntegratedTimelineSnapshot
type IAVPlayerItemIntegratedTimelineSnapshot interface {
	objectivec.IObject

	// Topic: Inspecting the snapshot

	// The currently playing segment.
	CurrentSegment() IAVPlayerItemSegment
	// The segments for this snapshot.
	Segments() []AVPlayerItemSegment
	// The current date on the integrated timeline when the system created the snapshot.
	CurrentDate() foundation.NSDate
}

// Init initializes the instance.
func (p AVPlayerItemIntegratedTimelineSnapshot) Init() AVPlayerItemIntegratedTimelineSnapshot {
	rv := objc.Send[AVPlayerItemIntegratedTimelineSnapshot](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p AVPlayerItemIntegratedTimelineSnapshot) Autorelease() AVPlayerItemIntegratedTimelineSnapshot {
	rv := objc.Send[AVPlayerItemIntegratedTimelineSnapshot](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVPlayerItemIntegratedTimelineSnapshot creates a new AVPlayerItemIntegratedTimelineSnapshot instance.
func NewAVPlayerItemIntegratedTimelineSnapshot() AVPlayerItemIntegratedTimelineSnapshot {
	class := getAVPlayerItemIntegratedTimelineSnapshotClass()
	rv := objc.Send[AVPlayerItemIntegratedTimelineSnapshot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVPlayerItemIntegratedTimelineSnapshot instead.
var NewPlayerItemIntegratedTimelineSnapshot = NewAVPlayerItemIntegratedTimelineSnapshot

// The currently playing segment.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemIntegratedTimelineSnapshot/currentSegment
func (p AVPlayerItemIntegratedTimelineSnapshot) CurrentSegment() IAVPlayerItemSegment {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("currentSegment"))
	return AVPlayerItemSegmentFromID(objc.ID(rv))
}

// The segments for this snapshot.
//
// # Discussion
//
// The system presents segments in chronological order, contiguous from the
// previous element, and non-overlapping.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemIntegratedTimelineSnapshot/segments
func (p AVPlayerItemIntegratedTimelineSnapshot) Segments() []AVPlayerItemSegment {
	rv := objc.Send[[]objc.ID](p.ID, objc.Sel("segments"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVPlayerItemSegment {
		return AVPlayerItemSegmentFromID(id)
	})
}

// The current date on the integrated timeline when the system created the
// snapshot.
//
// # Discussion
//
// This value is `nil` if playback doesn’t map to a date.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlayerItemIntegratedTimelineSnapshot/currentDate
func (p AVPlayerItemIntegratedTimelineSnapshot) CurrentDate() foundation.NSDate {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("currentDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}

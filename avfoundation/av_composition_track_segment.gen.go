// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVCompositionTrackSegment] class.
var (
	_AVCompositionTrackSegmentClass     AVCompositionTrackSegmentClass
	_AVCompositionTrackSegmentClassOnce sync.Once
)

func getAVCompositionTrackSegmentClass() AVCompositionTrackSegmentClass {
	_AVCompositionTrackSegmentClassOnce.Do(func() {
		_AVCompositionTrackSegmentClass = AVCompositionTrackSegmentClass{class: objc.GetClass("AVCompositionTrackSegment")}
	})
	return _AVCompositionTrackSegmentClass
}

// GetAVCompositionTrackSegmentClass returns the class object for AVCompositionTrackSegment.
func GetAVCompositionTrackSegmentClass() AVCompositionTrackSegmentClass {
	return getAVCompositionTrackSegmentClass()
}

type AVCompositionTrackSegmentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVCompositionTrackSegmentClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVCompositionTrackSegmentClass) Alloc() AVCompositionTrackSegment {
	rv := objc.Send[AVCompositionTrackSegment](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A track segment that maps a time from the source media track to the
// composition track.
//
// # Overview
//
// You typically use this class to save a low-level representation of a
// composition.
//
// # Accessing segment properties
//
//   - [AVCompositionTrackSegment.SourceURL]: A URL of the container file whose media this track segment presents.
//   - [AVCompositionTrackSegment.SourceTrackID]: An identifier of a track in the container file whose media this track segment presents.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrackSegment
type AVCompositionTrackSegment struct {
	AVAssetTrackSegment
}

// AVCompositionTrackSegmentFromID constructs a [AVCompositionTrackSegment] from an objc.ID.
//
// A track segment that maps a time from the source media track to the
// composition track.
func AVCompositionTrackSegmentFromID(id objc.ID) AVCompositionTrackSegment {
	return AVCompositionTrackSegment{AVAssetTrackSegment: AVAssetTrackSegmentFromID(id)}
}

// NOTE: AVCompositionTrackSegment adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVCompositionTrackSegment] class.
//
// # Accessing segment properties
//
//   - [IAVCompositionTrackSegment.SourceURL]: A URL of the container file whose media this track segment presents.
//   - [IAVCompositionTrackSegment.SourceTrackID]: An identifier of a track in the container file whose media this track segment presents.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrackSegment
type IAVCompositionTrackSegment interface {
	IAVAssetTrackSegment

	// Topic: Accessing segment properties

	// A URL of the container file whose media this track segment presents.
	SourceURL() foundation.NSURL
	// An identifier of a track in the container file whose media this track segment presents.
	SourceTrackID() coremedia.CMPersistentTrackID
}

// Init initializes the instance.
func (c AVCompositionTrackSegment) Init() AVCompositionTrackSegment {
	rv := objc.Send[AVCompositionTrackSegment](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c AVCompositionTrackSegment) Autorelease() AVCompositionTrackSegment {
	rv := objc.Send[AVCompositionTrackSegment](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVCompositionTrackSegment creates a new AVCompositionTrackSegment instance.
func NewAVCompositionTrackSegment() AVCompositionTrackSegment {
	class := getAVCompositionTrackSegmentClass()
	rv := objc.Send[AVCompositionTrackSegment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVCompositionTrackSegment instead.
var NewCompositionTrackSegment = NewAVCompositionTrackSegment

// A URL of the container file whose media this track segment presents.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrackSegment/sourceURL
func (c AVCompositionTrackSegment) SourceURL() foundation.NSURL {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("sourceURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// An identifier of a track in the container file whose media this track
// segment presents.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrackSegment/sourceTrackID
func (c AVCompositionTrackSegment) SourceTrackID() coremedia.CMPersistentTrackID {
	rv := objc.Send[coremedia.CMPersistentTrackID](c.ID, objc.Sel("sourceTrackID"))
	return coremedia.CMPersistentTrackID(rv)
}

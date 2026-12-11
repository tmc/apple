// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [AVCompositionTrack] class.
var (
	_AVCompositionTrackClass     AVCompositionTrackClass
	_AVCompositionTrackClassOnce sync.Once
)

func getAVCompositionTrackClass() AVCompositionTrackClass {
	_AVCompositionTrackClassOnce.Do(func() {
		_AVCompositionTrackClass = AVCompositionTrackClass{class: objc.GetClass("AVCompositionTrack")}
	})
	return _AVCompositionTrackClass
}

// GetAVCompositionTrackClass returns the class object for AVCompositionTrack.
func GetAVCompositionTrackClass() AVCompositionTrackClass {
	return getAVCompositionTrackClass()
}

type AVCompositionTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVCompositionTrackClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVCompositionTrackClass) Alloc() AVCompositionTrack {
	rv := objc.Send[AVCompositionTrack](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A track in a composition that presents media of a uniform type.
//
// # Overview
//
// This object provides an immutable composition track. The framework also
// provides a mutable subclass, [AVMutableCompositionTrack].
//
// # Accessing track information
//
//   - [AVCompositionTrack.IsPlayable]: A Boolean value that indicates whether the track is playable in the current environment.
//   - [AVCompositionTrack.IsDecodable]: A Boolean value that indicates whether the track is decodable in the current environment.
//   - [AVCompositionTrack.IsEnabled]: A Boolean value that indicates whether the track’s container enables it.
//   - [AVCompositionTrack.IsSelfContained]: A Boolean value that indicates whether this track references sample data only within its container file.
//
// # Managing format descriptions
//
//   - [AVCompositionTrack.FormatDescriptionReplacements]: The replacement format descriptions.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack
type AVCompositionTrack struct {
	AVAssetTrack
}

// AVCompositionTrackFromID constructs a [AVCompositionTrack] from an objc.ID.
//
// A track in a composition that presents media of a uniform type.
func AVCompositionTrackFromID(id objc.ID) AVCompositionTrack {
	return AVCompositionTrack{AVAssetTrack: AVAssetTrackFromID(id)}
}

// NOTE: AVCompositionTrack adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVCompositionTrack] class.
//
// # Accessing track information
//
//   - [IAVCompositionTrack.IsPlayable]: A Boolean value that indicates whether the track is playable in the current environment.
//   - [IAVCompositionTrack.IsDecodable]: A Boolean value that indicates whether the track is decodable in the current environment.
//   - [IAVCompositionTrack.IsEnabled]: A Boolean value that indicates whether the track’s container enables it.
//   - [IAVCompositionTrack.IsSelfContained]: A Boolean value that indicates whether this track references sample data only within its container file.
//
// # Managing format descriptions
//
//   - [IAVCompositionTrack.FormatDescriptionReplacements]: The replacement format descriptions.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack
type IAVCompositionTrack interface {
	IAVAssetTrack

	// Topic: Accessing track information

	// A Boolean value that indicates whether the track is playable in the current environment.
	IsPlayable() bool
	// A Boolean value that indicates whether the track is decodable in the current environment.
	IsDecodable() bool
	// A Boolean value that indicates whether the track’s container enables it.
	IsEnabled() bool
	// A Boolean value that indicates whether this track references sample data only within its container file.
	IsSelfContained() bool

	// Topic: Managing format descriptions

	// The replacement format descriptions.
	FormatDescriptionReplacements() []AVCompositionTrackFormatDescriptionReplacement
}

// Init initializes the instance.
func (c AVCompositionTrack) Init() AVCompositionTrack {
	rv := objc.Send[AVCompositionTrack](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c AVCompositionTrack) Autorelease() AVCompositionTrack {
	rv := objc.Send[AVCompositionTrack](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVCompositionTrack creates a new AVCompositionTrack instance.
func NewAVCompositionTrack() AVCompositionTrack {
	class := getAVCompositionTrackClass()
	rv := objc.Send[AVCompositionTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVCompositionTrack instead.
var NewCompositionTrack = NewAVCompositionTrack

// A Boolean value that indicates whether the track is playable in the current
// environment.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/isPlayable
func (c AVCompositionTrack) IsPlayable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isPlayable"))
	return rv
}

// A Boolean value that indicates whether the track is decodable in the
// current environment.
//
// # Discussion
//
// When this property is true, the system can decode the track, even if
// decoding may be too slow for real-time playback.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/isDecodable
func (c AVCompositionTrack) IsDecodable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isDecodable"))
	return rv
}

// A Boolean value that indicates whether the track’s container enables it.
//
// # Discussion
//
// For file-based media, you can change its [AVPlayerItemTrack.Enabled]
// presentation state using [AVPlayerItemTrack].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/isEnabled
func (c AVCompositionTrack) IsEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isEnabled"))
	return rv
}

// A Boolean value that indicates whether this track references sample data
// only within its container file.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/isSelfContained
func (c AVCompositionTrack) IsSelfContained() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isSelfContained"))
	return rv
}

// The replacement format descriptions.
//
// # Discussion
//
// The property’s values specify an original and a replacement format
// description, as set in a previous call to
// [AVMutableCompositionTrack.ReplaceFormatDescriptionWithFormatDescription].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/formatDescriptionReplacements
func (c AVCompositionTrack) FormatDescriptionReplacements() []AVCompositionTrackFormatDescriptionReplacement {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("formatDescriptionReplacements"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVCompositionTrackFormatDescriptionReplacement {
		return AVCompositionTrackFormatDescriptionReplacementFromID(id)
	})
}

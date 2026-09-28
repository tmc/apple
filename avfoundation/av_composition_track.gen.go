// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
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
//   - [AVCompositionTrack.HasMediaCharacteristic]: Returns a Boolean value that indicates whether the track references media with the specified media characteristic.
//
// # Accessing temporal information
//
//   - [AVCompositionTrack.SamplePresentationTimeForTrackTime]: Maps the specified track time through the appropriate time mapping and returns the resulting sample presentation time.
//
// # Managing format descriptions
//
//   - [AVCompositionTrack.FormatDescriptionReplacements]: The replacement format descriptions.
//
// # Accessing metadata
//
//   - [AVCompositionTrack.MetadataForFormat]: Returns metadata items that a track contains for the specified format.
//
// # Accessing track segments
//
//   - [AVCompositionTrack.SegmentForTrackTime]: Returns a segment whose target time range contains, or is closest to, the specified track time.
//
// # Accessing track associations
//
//   - [AVCompositionTrack.AssociatedTracksOfType]: Returns an array of associated tracks that have the specified association type.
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
//   - [IAVCompositionTrack.HasMediaCharacteristic]: Returns a Boolean value that indicates whether the track references media with the specified media characteristic.
//
// # Accessing temporal information
//
//   - [IAVCompositionTrack.SamplePresentationTimeForTrackTime]: Maps the specified track time through the appropriate time mapping and returns the resulting sample presentation time.
//
// # Managing format descriptions
//
//   - [IAVCompositionTrack.FormatDescriptionReplacements]: The replacement format descriptions.
//
// # Accessing metadata
//
//   - [IAVCompositionTrack.MetadataForFormat]: Returns metadata items that a track contains for the specified format.
//
// # Accessing track segments
//
//   - [IAVCompositionTrack.SegmentForTrackTime]: Returns a segment whose target time range contains, or is closest to, the specified track time.
//
// # Accessing track associations
//
//   - [IAVCompositionTrack.AssociatedTracksOfType]: Returns an array of associated tracks that have the specified association type.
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
	// Returns a Boolean value that indicates whether the track references media with the specified media characteristic.
	HasMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) bool

	// Topic: Accessing temporal information

	// Maps the specified track time through the appropriate time mapping and returns the resulting sample presentation time.
	SamplePresentationTimeForTrackTime(trackTime coremedia.CMTime) coremedia.CMTime

	// Topic: Managing format descriptions

	// The replacement format descriptions.
	FormatDescriptionReplacements() []AVCompositionTrackFormatDescriptionReplacement

	// Topic: Accessing metadata

	// Returns metadata items that a track contains for the specified format.
	MetadataForFormat(format AVMetadataFormat) []AVMetadataItem

	// Topic: Accessing track segments

	// Returns a segment whose target time range contains, or is closest to, the specified track time.
	SegmentForTrackTime(trackTime coremedia.CMTime) IAVCompositionTrackSegment

	// Topic: Accessing track associations

	// Returns an array of associated tracks that have the specified association type.
	AssociatedTracksOfType(trackAssociationType AVTrackAssociationType) []AVAssetTrack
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

// Deprecated: Use [NewAVCompositionTrack] instead.
//
//go:fix inline
func NewCompositionTrack() AVCompositionTrack {
	return NewAVCompositionTrack()
}

// Returns a Boolean value that indicates whether the track references media
// with the specified media characteristic.
//
// mediaCharacteristic: The media characteristic of interest.
//
// # Return Value
//
// true if the track references media with the specified characteristic;
// otherwise, false.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/hasMediaCharacteristic(_:)
func (c AVCompositionTrack) HasMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) bool {
	rv := objc.Send[bool](c.ID, objc.Sel("hasMediaCharacteristic:"), objc.String(string(mediaCharacteristic)))
	return rv
}

// Maps the specified track time through the appropriate time mapping and
// returns the resulting sample presentation time.
//
// trackTime: The track time for which to request the sample presentation time.
//
// # Return Value
//
// The sample presentation time corresponding to the specified time; otherwise
// [invalid] if the time is out of range.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/samplePresentationTime(forTrackTime:)
//
// [invalid]: https://developer.apple.com/documentation/CoreMedia/CMTime/invalid
func (c AVCompositionTrack) SamplePresentationTimeForTrackTime(trackTime coremedia.CMTime) coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](c.ID, objc.Sel("samplePresentationTimeForTrackTime:"), trackTime)
	return coremedia.CMTime(rv)
}

// Returns metadata items that a track contains for the specified format.
//
// format: The format of the metadata items to retrieve.
//
// # Return Value
//
// An array of metadata items matching the specified format, or an empty array
// if none are found.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/metadata(forFormat:)
func (c AVCompositionTrack) MetadataForFormat(format AVMetadataFormat) []AVMetadataItem {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("metadataForFormat:"), objc.String(string(format)))
	return objc.ConvertSlice(rv, func(id objc.ID) AVMetadataItem {
		return AVMetadataItemFromID(id)
	})
}

// Returns a segment whose target time range contains, or is closest to, the
// specified track time.
//
// trackTime: The track time of the segment to return.
//
// # Return Value
//
// The [AVCompositionTrackSegment] associated with the track time.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/segment(forTrackTime:)
func (c AVCompositionTrack) SegmentForTrackTime(trackTime coremedia.CMTime) IAVCompositionTrackSegment {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("segmentForTrackTime:"), trackTime)
	return AVCompositionTrackSegmentFromID(rv)
}

// Returns an array of associated tracks that have the specified association
// type.
//
// trackAssociationType: The requested track association type.
//
// # Return Value
//
// An array of tracks matching the specified track association type, or an
// empty array if none are found.
//
// # Discussion
//
// Apple discourages using this method in iOS 15, tvOS 15, macOS 12, and
// watchOS 8 or later. Load associated tracks asynchronously using
// [AVAssetTrack.LoadAssociatedTracksOfTypeCompletionHandler] instead.
//
// You can call this method without blocking the current thread after you’ve
// loaded the [AVAssetTrack.AvailableTrackAssociationTypes] property.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCompositionTrack/associatedTracks(ofType:)
func (c AVCompositionTrack) AssociatedTracksOfType(trackAssociationType AVTrackAssociationType) []AVAssetTrack {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("associatedTracksOfType:"), objc.String(string(trackAssociationType)))
	return objc.ConvertSlice(rv, func(id objc.ID) AVAssetTrack {
		return AVAssetTrackFromID(id)
	})
}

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

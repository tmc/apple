// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVMutableMovieTrack] class.
var (
	_AVMutableMovieTrackClass     AVMutableMovieTrackClass
	_AVMutableMovieTrackClassOnce sync.Once
)

func getAVMutableMovieTrackClass() AVMutableMovieTrackClass {
	_AVMutableMovieTrackClassOnce.Do(func() {
		_AVMutableMovieTrackClass = AVMutableMovieTrackClass{class: objc.GetClass("AVMutableMovieTrack")}
	})
	return _AVMutableMovieTrackClass
}

// GetAVMutableMovieTrackClass returns the class object for AVMutableMovieTrack.
func GetAVMutableMovieTrackClass() AVMutableMovieTrackClass {
	return getAVMutableMovieTrackClass()
}

type AVMutableMovieTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableMovieTrackClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableMovieTrackClass) Alloc() AVMutableMovieTrack {
	rv := objc.Send[AVMutableMovieTrack](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable track that conforms to the QuickTime or ISO base media file
// format.
//
// # Managing time ranges
//
//   - [AVMutableMovieTrack.InsertTimeRangeOfTrackAtTimeCopySampleDataError]: Inserts a portion of an asset track into the target movie.
//   - [AVMutableMovieTrack.InsertEmptyTimeRange]: Adds an empty time range to a track.
//   - [AVMutableMovieTrack.RemoveTimeRange]: Removes the specified time range from a track.
//   - [AVMutableMovieTrack.ScaleTimeRangeToDuration]: Changes the duration of a time range in a track.
//
// # Appending sample data
//
//   - [AVMutableMovieTrack.InsertMediaTimeRangeIntoTimeRange]: Inserts a reference to a media time range into a track.
//
// # Accessing media chunks
//
//   - [AVMutableMovieTrack.PreferredMediaChunkAlignment]: The boundary for media chunk alignment for file types that support media chunk alignment.
//   - [AVMutableMovieTrack.SetPreferredMediaChunkAlignment]
//   - [AVMutableMovieTrack.PreferredMediaChunkDuration]: The maximum duration to use for each chunk of sample data written to the file for file types that support media chunk duration.
//   - [AVMutableMovieTrack.SetPreferredMediaChunkDuration]
//   - [AVMutableMovieTrack.PreferredMediaChunkSize]: The maximum size to use for each chunk of sample data written to the file for file types that support media chunk duration.
//   - [AVMutableMovieTrack.SetPreferredMediaChunkSize]
//
// # Changing format descriptions
//
//   - [AVMutableMovieTrack.ReplaceFormatDescriptionWithFormatDescription]: Replaces the track’s format description with a new format description.
//
// # Configuring track information
//
//   - [AVMutableMovieTrack.IsModified]: A Boolean value that indicates whether a track is in a modified state.
//   - [AVMutableMovieTrack.SetModified]
//   - [AVMutableMovieTrack.SetAlternateGroupID]: A number that identifies the track as a member of a particular alternate group.
//   - [AVMutableMovieTrack.SetMediaDataStorage]: A storage container for the media data to be added to a track.
//   - [AVMutableMovieTrack.SampleReferenceBaseURL]: The base URL for sample references.
//   - [AVMutableMovieTrack.SetSampleReferenceBaseURL]
//
// # Accessing track information
//
//   - [AVMutableMovieTrack.IsPlayable]: A Boolean value that indicates whether the track is playable in the current environment.
//   - [AVMutableMovieTrack.IsDecodable]: A Boolean value that indicates whether the track is decodable in the current environment.
//   - [AVMutableMovieTrack.SetEnabled]: A Boolean value that indicates whether the track’s container enables it.
//   - [AVMutableMovieTrack.IsSelfContained]: A Boolean value that indicates whether this track references sample data only within its container file.
//   - [AVMutableMovieTrack.HasProtectedContent]: A Boolean value that indicates whether a track contains protected content.
//   - [AVMutableMovieTrack.HasMediaCharacteristic]: Returns a Boolean value that indicates whether the track references media with the specified media characteristic.
//
// # Accessing temporal information
//
//   - [AVMutableMovieTrack.Timescale]: The time scale for tracks that contain the `moov` atom.
//   - [AVMutableMovieTrack.SetTimescale]
//   - [AVMutableMovieTrack.SamplePresentationTimeForTrackTime]: Maps the specified track time through the appropriate time mapping and returns the resulting sample presentation time.
//
// # Accessing language support
//
//   - [AVMutableMovieTrack.SetLanguageCode]: The language code of the track.
//   - [AVMutableMovieTrack.SetExtendedLanguageTag]: The language tag of the track.
//
// # Accessing visual characteristics
//
//   - [AVMutableMovieTrack.SetNaturalSize]: The dimensions used to display the visual media data for the track.
//   - [AVMutableMovieTrack.SetPreferredTransform]: The transform performed on the visual media data of the track for display purposes.
//   - [AVMutableMovieTrack.Layer]: The layer level for the visual media of the track.
//   - [AVMutableMovieTrack.SetLayer]
//   - [AVMutableMovieTrack.CleanApertureDimensions]: The clean aperture dimension of the track.
//   - [AVMutableMovieTrack.SetCleanApertureDimensions]
//   - [AVMutableMovieTrack.ProductionApertureDimensions]: The production aperture dimensions of the track.
//   - [AVMutableMovieTrack.SetProductionApertureDimensions]
//   - [AVMutableMovieTrack.EncodedPixelsDimensions]: The encoded pixels dimensions of the track.
//   - [AVMutableMovieTrack.SetEncodedPixelsDimensions]
//
// # Accessing audible characteristics
//
//   - [AVMutableMovieTrack.SetPreferredVolume]: The preferred volume for the audible medata data of the track.
//
// # Accessing metadata
//
//   - [AVMutableMovieTrack.SetMetadata]: An array of metadata stored by the track.
//   - [AVMutableMovieTrack.MetadataForFormat]: Returns metadata items that a track contains for the specified format.
//
// # Accessing track segments
//
//   - [AVMutableMovieTrack.SegmentForTrackTime]: Returns a segment whose target time range contains, or is closest to, the specified track time.
//
// # Managing track associations
//
//   - [AVMutableMovieTrack.AssociatedTracksOfType]: Returns an array of associated tracks that have the specified association type.
//   - [AVMutableMovieTrack.AddTrackAssociationToTrackType]: Creates a specific type of track association between two tracks.
//   - [AVMutableMovieTrack.RemoveTrackAssociationToTrackType]: Removes a specific type of track association between two tracks.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack
type AVMutableMovieTrack struct {
	AVMovieTrack
}

// AVMutableMovieTrackFromID constructs a [AVMutableMovieTrack] from an objc.ID.
//
// A mutable track that conforms to the QuickTime or ISO base media file
// format.
func AVMutableMovieTrackFromID(id objc.ID) AVMutableMovieTrack {
	return AVMutableMovieTrack{AVMovieTrack: AVMovieTrackFromID(id)}
}

// NOTE: AVMutableMovieTrack adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableMovieTrack] class.
//
// # Managing time ranges
//
//   - [IAVMutableMovieTrack.InsertTimeRangeOfTrackAtTimeCopySampleDataError]: Inserts a portion of an asset track into the target movie.
//   - [IAVMutableMovieTrack.InsertEmptyTimeRange]: Adds an empty time range to a track.
//   - [IAVMutableMovieTrack.RemoveTimeRange]: Removes the specified time range from a track.
//   - [IAVMutableMovieTrack.ScaleTimeRangeToDuration]: Changes the duration of a time range in a track.
//
// # Appending sample data
//
//   - [IAVMutableMovieTrack.InsertMediaTimeRangeIntoTimeRange]: Inserts a reference to a media time range into a track.
//
// # Accessing media chunks
//
//   - [IAVMutableMovieTrack.PreferredMediaChunkAlignment]: The boundary for media chunk alignment for file types that support media chunk alignment.
//   - [IAVMutableMovieTrack.SetPreferredMediaChunkAlignment]
//   - [IAVMutableMovieTrack.PreferredMediaChunkDuration]: The maximum duration to use for each chunk of sample data written to the file for file types that support media chunk duration.
//   - [IAVMutableMovieTrack.SetPreferredMediaChunkDuration]
//   - [IAVMutableMovieTrack.PreferredMediaChunkSize]: The maximum size to use for each chunk of sample data written to the file for file types that support media chunk duration.
//   - [IAVMutableMovieTrack.SetPreferredMediaChunkSize]
//
// # Changing format descriptions
//
//   - [IAVMutableMovieTrack.ReplaceFormatDescriptionWithFormatDescription]: Replaces the track’s format description with a new format description.
//
// # Configuring track information
//
//   - [IAVMutableMovieTrack.IsModified]: A Boolean value that indicates whether a track is in a modified state.
//   - [IAVMutableMovieTrack.SetModified]
//   - [IAVMutableMovieTrack.SetAlternateGroupID]: A number that identifies the track as a member of a particular alternate group.
//   - [IAVMutableMovieTrack.SetMediaDataStorage]: A storage container for the media data to be added to a track.
//   - [IAVMutableMovieTrack.SampleReferenceBaseURL]: The base URL for sample references.
//   - [IAVMutableMovieTrack.SetSampleReferenceBaseURL]
//
// # Accessing track information
//
//   - [IAVMutableMovieTrack.IsPlayable]: A Boolean value that indicates whether the track is playable in the current environment.
//   - [IAVMutableMovieTrack.IsDecodable]: A Boolean value that indicates whether the track is decodable in the current environment.
//   - [IAVMutableMovieTrack.SetEnabled]: A Boolean value that indicates whether the track’s container enables it.
//   - [IAVMutableMovieTrack.IsSelfContained]: A Boolean value that indicates whether this track references sample data only within its container file.
//   - [IAVMutableMovieTrack.HasProtectedContent]: A Boolean value that indicates whether a track contains protected content.
//   - [IAVMutableMovieTrack.HasMediaCharacteristic]: Returns a Boolean value that indicates whether the track references media with the specified media characteristic.
//
// # Accessing temporal information
//
//   - [IAVMutableMovieTrack.Timescale]: The time scale for tracks that contain the `moov` atom.
//   - [IAVMutableMovieTrack.SetTimescale]
//   - [IAVMutableMovieTrack.SamplePresentationTimeForTrackTime]: Maps the specified track time through the appropriate time mapping and returns the resulting sample presentation time.
//
// # Accessing language support
//
//   - [IAVMutableMovieTrack.SetLanguageCode]: The language code of the track.
//   - [IAVMutableMovieTrack.SetExtendedLanguageTag]: The language tag of the track.
//
// # Accessing visual characteristics
//
//   - [IAVMutableMovieTrack.SetNaturalSize]: The dimensions used to display the visual media data for the track.
//   - [IAVMutableMovieTrack.SetPreferredTransform]: The transform performed on the visual media data of the track for display purposes.
//   - [IAVMutableMovieTrack.Layer]: The layer level for the visual media of the track.
//   - [IAVMutableMovieTrack.SetLayer]
//   - [IAVMutableMovieTrack.CleanApertureDimensions]: The clean aperture dimension of the track.
//   - [IAVMutableMovieTrack.SetCleanApertureDimensions]
//   - [IAVMutableMovieTrack.ProductionApertureDimensions]: The production aperture dimensions of the track.
//   - [IAVMutableMovieTrack.SetProductionApertureDimensions]
//   - [IAVMutableMovieTrack.EncodedPixelsDimensions]: The encoded pixels dimensions of the track.
//   - [IAVMutableMovieTrack.SetEncodedPixelsDimensions]
//
// # Accessing audible characteristics
//
//   - [IAVMutableMovieTrack.SetPreferredVolume]: The preferred volume for the audible medata data of the track.
//
// # Accessing metadata
//
//   - [IAVMutableMovieTrack.SetMetadata]: An array of metadata stored by the track.
//   - [IAVMutableMovieTrack.MetadataForFormat]: Returns metadata items that a track contains for the specified format.
//
// # Accessing track segments
//
//   - [IAVMutableMovieTrack.SegmentForTrackTime]: Returns a segment whose target time range contains, or is closest to, the specified track time.
//
// # Managing track associations
//
//   - [IAVMutableMovieTrack.AssociatedTracksOfType]: Returns an array of associated tracks that have the specified association type.
//   - [IAVMutableMovieTrack.AddTrackAssociationToTrackType]: Creates a specific type of track association between two tracks.
//   - [IAVMutableMovieTrack.RemoveTrackAssociationToTrackType]: Removes a specific type of track association between two tracks.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack
type IAVMutableMovieTrack interface {
	IAVMovieTrack

	// Topic: Managing time ranges

	// Inserts a portion of an asset track into the target movie.
	InsertTimeRangeOfTrackAtTimeCopySampleDataError(timeRange coremedia.CMTimeRange, track IAVAssetTrack, startTime coremedia.CMTime, copySampleData bool) (bool, error)
	// Adds an empty time range to a track.
	InsertEmptyTimeRange(timeRange coremedia.CMTimeRange)
	// Removes the specified time range from a track.
	RemoveTimeRange(timeRange coremedia.CMTimeRange)
	// Changes the duration of a time range in a track.
	ScaleTimeRangeToDuration(timeRange coremedia.CMTimeRange, duration coremedia.CMTime)

	// Topic: Appending sample data

	// Inserts a reference to a media time range into a track.
	InsertMediaTimeRangeIntoTimeRange(mediaTimeRange coremedia.CMTimeRange, trackTimeRange coremedia.CMTimeRange) bool

	// Topic: Accessing media chunks

	// The boundary for media chunk alignment for file types that support media chunk alignment.
	PreferredMediaChunkAlignment() int
	SetPreferredMediaChunkAlignment(value int)
	// The maximum duration to use for each chunk of sample data written to the file for file types that support media chunk duration.
	PreferredMediaChunkDuration() coremedia.CMTime
	SetPreferredMediaChunkDuration(value coremedia.CMTime)
	// The maximum size to use for each chunk of sample data written to the file for file types that support media chunk duration.
	PreferredMediaChunkSize() int
	SetPreferredMediaChunkSize(value int)

	// Topic: Changing format descriptions

	// Replaces the track’s format description with a new format description.
	ReplaceFormatDescriptionWithFormatDescription(formatDescription coremedia.CMFormatDescriptionRef, newFormatDescription coremedia.CMFormatDescriptionRef)

	// Topic: Configuring track information

	// A Boolean value that indicates whether a track is in a modified state.
	IsModified() bool
	SetModified(value bool)
	// A number that identifies the track as a member of a particular alternate group.
	SetAlternateGroupID(value int)
	// A storage container for the media data to be added to a track.
	SetMediaDataStorage(value IAVMediaDataStorage)
	// The base URL for sample references.
	SampleReferenceBaseURL() foundation.NSURL
	SetSampleReferenceBaseURL(value foundation.NSURL)

	// Topic: Accessing track information

	// A Boolean value that indicates whether the track is playable in the current environment.
	IsPlayable() bool
	// A Boolean value that indicates whether the track is decodable in the current environment.
	IsDecodable() bool
	// A Boolean value that indicates whether the track’s container enables it.
	SetEnabled(value bool)
	// A Boolean value that indicates whether this track references sample data only within its container file.
	IsSelfContained() bool
	// A Boolean value that indicates whether a track contains protected content.
	HasProtectedContent() bool
	// Returns a Boolean value that indicates whether the track references media with the specified media characteristic.
	HasMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) bool

	// Topic: Accessing temporal information

	// The time scale for tracks that contain the `moov` atom.
	Timescale() coremedia.CMTimeScale
	SetTimescale(value coremedia.CMTimeScale)
	// Maps the specified track time through the appropriate time mapping and returns the resulting sample presentation time.
	SamplePresentationTimeForTrackTime(trackTime coremedia.CMTime) coremedia.CMTime

	// Topic: Accessing language support

	// The language code of the track.
	SetLanguageCode(value string)
	// The language tag of the track.
	SetExtendedLanguageTag(value string)

	// Topic: Accessing visual characteristics

	// The dimensions used to display the visual media data for the track.
	SetNaturalSize(value corefoundation.CGSize)
	// The transform performed on the visual media data of the track for display purposes.
	SetPreferredTransform(value corefoundation.CGAffineTransform)
	// The layer level for the visual media of the track.
	Layer() int
	SetLayer(value int)
	// The clean aperture dimension of the track.
	CleanApertureDimensions() corefoundation.CGSize
	SetCleanApertureDimensions(value corefoundation.CGSize)
	// The production aperture dimensions of the track.
	ProductionApertureDimensions() corefoundation.CGSize
	SetProductionApertureDimensions(value corefoundation.CGSize)
	// The encoded pixels dimensions of the track.
	EncodedPixelsDimensions() corefoundation.CGSize
	SetEncodedPixelsDimensions(value corefoundation.CGSize)

	// Topic: Accessing audible characteristics

	// The preferred volume for the audible medata data of the track.
	SetPreferredVolume(value float32)

	// Topic: Accessing metadata

	// An array of metadata stored by the track.
	SetMetadata(value []AVMetadataItem)
	// Returns metadata items that a track contains for the specified format.
	MetadataForFormat(format AVMetadataFormat) []AVMetadataItem

	// Topic: Accessing track segments

	// Returns a segment whose target time range contains, or is closest to, the specified track time.
	SegmentForTrackTime(trackTime coremedia.CMTime) IAVAssetTrackSegment

	// Topic: Managing track associations

	// Returns an array of associated tracks that have the specified association type.
	AssociatedTracksOfType(trackAssociationType AVTrackAssociationType) []AVAssetTrack
	// Creates a specific type of track association between two tracks.
	AddTrackAssociationToTrackType(movieTrack IAVMovieTrack, trackAssociationType AVTrackAssociationType)
	// Removes a specific type of track association between two tracks.
	RemoveTrackAssociationToTrackType(movieTrack IAVMovieTrack, trackAssociationType AVTrackAssociationType)
}

// Init initializes the instance.
func (m AVMutableMovieTrack) Init() AVMutableMovieTrack {
	rv := objc.Send[AVMutableMovieTrack](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableMovieTrack) Autorelease() AVMutableMovieTrack {
	rv := objc.Send[AVMutableMovieTrack](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableMovieTrack creates a new AVMutableMovieTrack instance.
func NewAVMutableMovieTrack() AVMutableMovieTrack {
	class := getAVMutableMovieTrackClass()
	rv := objc.Send[AVMutableMovieTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVMutableMovieTrack] instead.
//
//go:fix inline
func NewMutableMovieTrack() AVMutableMovieTrack {
	return NewAVMutableMovieTrack()
}

// Inserts a portion of an asset track into the target movie.
//
// timeRange: The time range of the track to insert.
//
// track: An [AVAssetTrack] object indicating the source of the inserted media. This
// value can’t be `nil`.
//
// startTime: The time in the target track at which the media is to be inserted.
//
// copySampleData: A Boolean value that indicates whether sample data is to be copied from the
// source to the destination during edits. If [YES], the sample data is
// written to the location specified by the track property `mediaDataStorage`
// if non-nil, or else by the movie property `defaultMediaDataStorage` if
// non-nil; if both are nil, the method fails and returns [NO]. If [NO],
// sample data isn’t written and sample references to the samples in their
// original container are added as necessary.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/insertTimeRange(_:of:at:copySampleData:)
func (m AVMutableMovieTrack) InsertTimeRangeOfTrackAtTimeCopySampleDataError(timeRange coremedia.CMTimeRange, track IAVAssetTrack, startTime coremedia.CMTime, copySampleData bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](m.ID, objc.Sel("insertTimeRange:ofTrack:atTime:copySampleData:error:"), timeRange, track, startTime, copySampleData, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("insertTimeRange:ofTrack:atTime:copySampleData:error: returned NO with nil NSError")
	}
	return rv, nil

}

// Adds an empty time range to a track.
//
// timeRange: A time range to insert.
//
// # Discussion
//
// You can’t add empty time ranges to the end of a track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/insertEmptyTimeRange(_:)
func (m AVMutableMovieTrack) InsertEmptyTimeRange(timeRange coremedia.CMTimeRange) {
	objc.Send[struct{}](m.ID, objc.Sel("insertEmptyTimeRange:"), timeRange)
}

// Removes the specified time range from a track.
//
// timeRange: The time range to remove.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/removeTimeRange(_:)
func (m AVMutableMovieTrack) RemoveTimeRange(timeRange coremedia.CMTimeRange) {
	objc.Send[struct{}](m.ID, objc.Sel("removeTimeRange:"), timeRange)
}

// Changes the duration of a time range in a track.
//
// timeRange: The time range to change.
//
// duration: The new duration for the time range.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/scaleTimeRange(_:toDuration:)
func (m AVMutableMovieTrack) ScaleTimeRangeToDuration(timeRange coremedia.CMTimeRange, duration coremedia.CMTime) {
	objc.Send[struct{}](m.ID, objc.Sel("scaleTimeRange:toDuration:"), timeRange, duration)
}

// Inserts a reference to a media time range into a track.
//
// mediaTimeRange: The presentation time range of the media to be inserted.
//
// trackTimeRange: The time range of the track into which the media is to be inserted.
//
// # Return Value
//
// A Boolean value that indicates whether the insertion was successful.
//
// # Discussion
//
// Use this method after appending samples or sample references to a track’s
// media. To specify that the media time range be played at its natural rate,
// pass `mediaTimeRange.Duration() == trackTimeRange.Duration()`; otherwise,
// the ratio between these is used to determine the playback rate. Pass
// [invalid] for `trackTimeRange.Start()` to indicate that the segment should
// be appended to the end of the track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/insertMediaTimeRange(_:into:)
//
// [invalid]: https://developer.apple.com/documentation/CoreMedia/CMTime/invalid
func (m AVMutableMovieTrack) InsertMediaTimeRangeIntoTimeRange(mediaTimeRange coremedia.CMTimeRange, trackTimeRange coremedia.CMTimeRange) bool {
	rv := objc.Send[bool](m.ID, objc.Sel("insertMediaTimeRange:intoTimeRange:"), mediaTimeRange, trackTimeRange)
	return rv
}

// Replaces the track’s format description with a new format description.
//
// formatDescription: The [CMFormatDescription] object to be replaced.
//
// newFormatDescription: The [CMFormatDescription] object to replacing the specified format
// description.
//
// # Discussion
//
// Use this method to change a track’s format descriptions, such as adding
// format description extensions to a format description or changing the audio
// channel layout of an audio track. Format description can have extensions of
// type [kCMFormatDescriptionExtension_VerbatimSampleDescription] and
// [kCMFormatDescriptionExtension_VerbatimISOSampleEntry]. If you modify a
// copy of a format description, delete those extensions from the copy or your
// changes might be ignored.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/replaceFormatDescription(_:with:)
//
// [CMFormatDescription]: https://developer.apple.com/documentation/CoreMedia/CMFormatDescription
// [kCMFormatDescriptionExtension_VerbatimISOSampleEntry]: https://developer.apple.com/documentation/CoreMedia/kCMFormatDescriptionExtension_VerbatimISOSampleEntry
// [kCMFormatDescriptionExtension_VerbatimSampleDescription]: https://developer.apple.com/documentation/CoreMedia/kCMFormatDescriptionExtension_VerbatimSampleDescription
//
// [CMFormatDescription]: https://developer.apple.com/documentation/CoreMedia/CMFormatDescription
func (m AVMutableMovieTrack) ReplaceFormatDescriptionWithFormatDescription(formatDescription coremedia.CMFormatDescriptionRef, newFormatDescription coremedia.CMFormatDescriptionRef) {
	objc.Send[struct{}](m.ID, objc.Sel("replaceFormatDescription:withFormatDescription:"), formatDescription, newFormatDescription)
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/hasMediaCharacteristic(_:)
func (m AVMutableMovieTrack) HasMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) bool {
	rv := objc.Send[bool](m.ID, objc.Sel("hasMediaCharacteristic:"), objc.String(string(mediaCharacteristic)))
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/samplePresentationTime(forTrackTime:)
//
// [invalid]: https://developer.apple.com/documentation/CoreMedia/CMTime/invalid
func (m AVMutableMovieTrack) SamplePresentationTimeForTrackTime(trackTime coremedia.CMTime) coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](m.ID, objc.Sel("samplePresentationTimeForTrackTime:"), trackTime)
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/metadata(forFormat:)
func (m AVMutableMovieTrack) MetadataForFormat(format AVMetadataFormat) []AVMetadataItem {
	rv := objc.Send[[]objc.ID](m.ID, objc.Sel("metadataForFormat:"), objc.String(string(format)))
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/segment(forTrackTime:)
func (m AVMutableMovieTrack) SegmentForTrackTime(trackTime coremedia.CMTime) IAVAssetTrackSegment {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("segmentForTrackTime:"), trackTime)
	return AVAssetTrackSegmentFromID(rv)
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/associatedTracks(ofType:)
func (m AVMutableMovieTrack) AssociatedTracksOfType(trackAssociationType AVTrackAssociationType) []AVAssetTrack {
	rv := objc.Send[[]objc.ID](m.ID, objc.Sel("associatedTracksOfType:"), objc.String(string(trackAssociationType)))
	return objc.ConvertSlice(rv, func(id objc.ID) AVAssetTrack {
		return AVAssetTrackFromID(id)
	})
}

// Creates a specific type of track association between two tracks.
//
// movieTrack: The AVMovieTrack object to be associated with the receiver.
//
// trackAssociationType: The type of track association to add between the receiver and the specified
// movie track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/addTrackAssociation(to:type:)
func (m AVMutableMovieTrack) AddTrackAssociationToTrackType(movieTrack IAVMovieTrack, trackAssociationType AVTrackAssociationType) {
	objc.Send[struct{}](m.ID, objc.Sel("addTrackAssociationToTrack:type:"), movieTrack, objc.String(string(trackAssociationType)))
}

// Removes a specific type of track association between two tracks.
//
// movieTrack: The AVMovieTrack object that is associated with the receiver.
//
// trackAssociationType: The type of track association to remove between the receiver and the
// specified movie track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/removeTrackAssociation(to:type:)
func (m AVMutableMovieTrack) RemoveTrackAssociationToTrackType(movieTrack IAVMovieTrack, trackAssociationType AVTrackAssociationType) {
	objc.Send[struct{}](m.ID, objc.Sel("removeTrackAssociationToTrack:type:"), movieTrack, objc.String(string(trackAssociationType)))
}

// The boundary for media chunk alignment for file types that support media
// chunk alignment.
//
// # Discussion
//
// The default value is `0`, which indicates to use no padding should to
// achieve chunk alignment. Setting a negative chunk alignment value causes an
// error.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/preferredMediaChunkAlignment
func (m AVMutableMovieTrack) PreferredMediaChunkAlignment() int {
	rv := objc.Send[int](m.ID, objc.Sel("preferredMediaChunkAlignment"))
	return rv
}
func (m AVMutableMovieTrack) SetPreferredMediaChunkAlignment(value int) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredMediaChunkAlignment:"), value)
}

// The maximum duration to use for each chunk of sample data written to the
// file for file types that support media chunk duration.
//
// # Discussion
//
// The total duration of the samples in a chunk can be no greater than the
// preferred chunk duration, or the duration of a single sample if the single
// sample’s duration is greater than the preferred chunk duration. The
// default media chunk duration is `1.0` second. Setting a negative or
// non-numeric value for the chunk duration will cause an error.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/preferredMediaChunkDuration
func (m AVMutableMovieTrack) PreferredMediaChunkDuration() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](m.ID, objc.Sel("preferredMediaChunkDuration"))
	return coremedia.CMTime(rv)
}
func (m AVMutableMovieTrack) SetPreferredMediaChunkDuration(value coremedia.CMTime) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredMediaChunkDuration:"), value)
}

// The maximum size to use for each chunk of sample data written to the file
// for file types that support media chunk duration.
//
// # Discussion
//
// The total size of the samples in a chunk can be no greater than the
// preferred chunk size, or the size of a single sample if the single
// sample’s size is greater than the preferred chunk size. The default media
// chunk duration is `1024 * 1024` bytes. Setting a negative value for the
// chunk duration will cause an error.
//
// A larger chunk size can result in fewer reads from the storage container,
// at the potential expense of a larger memory footprint.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/preferredMediaChunkSize
func (m AVMutableMovieTrack) PreferredMediaChunkSize() int {
	rv := objc.Send[int](m.ID, objc.Sel("preferredMediaChunkSize"))
	return rv
}
func (m AVMutableMovieTrack) SetPreferredMediaChunkSize(value int) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredMediaChunkSize:"), value)
}

// A Boolean value that indicates whether a track is in a modified state.
//
// # Discussion
//
// This property is [YES] when the [AVMutableMovieTrack] object has been
// modified since it was created, was last written, or had its modified state
// cleared.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/isModified
func (m AVMutableMovieTrack) IsModified() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isModified"))
	return rv
}
func (m AVMutableMovieTrack) SetModified(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setModified:"), value)
}

// SetAlternateGroupID sets the alternateGroupID property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/alternateGroupID
func (m AVMutableMovieTrack) SetAlternateGroupID(value int) {
	objc.Send[struct{}](m.ID, objc.Sel("setAlternateGroupID:"), value)
}

// SetMediaDataStorage sets the mediaDataStorage property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/mediaDataStorage
func (m AVMutableMovieTrack) SetMediaDataStorage(value IAVMediaDataStorage) {
	objc.Send[struct{}](m.ID, objc.Sel("setMediaDataStorage:"), value)
}

// The base URL for sample references.
//
// # Discussion
//
// When this property is an absolute URL, the sample locations written to the
// file when appending sample references to this track are relative to this
// URL. The URL must point to a location contained by any common parent
// directory of the locations that will be referenced. For example, setting
// the this property to `file:///Users/johnappleseed/Movies/` and appending
// sample buffers that refer to
// `file:///Users/johnappleseed/Movies/data/movie1.mov` will cause the sample
// reference `data/movie1.mov` to be written to the movie file.
//
// If this property can’t be resolved as an absolute URL or if it points to
// a location that isn’t contained by any common parent directory of the
// locations referenced, the unmodified location is written. The default value
// is `nil`, indicating that the unmodified location will be written.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/sampleReferenceBaseURL
func (m AVMutableMovieTrack) SampleReferenceBaseURL() foundation.NSURL {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("sampleReferenceBaseURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (m AVMutableMovieTrack) SetSampleReferenceBaseURL(value foundation.NSURL) {
	objc.Send[struct{}](m.ID, objc.Sel("setSampleReferenceBaseURL:"), value)
}

// A Boolean value that indicates whether the track is playable in the current
// environment.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/isPlayable
func (m AVMutableMovieTrack) IsPlayable() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isPlayable"))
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/isDecodable
func (m AVMutableMovieTrack) IsDecodable() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isDecodable"))
	return rv
}

// SetEnabled sets the enabled property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/isEnabled
func (m AVMutableMovieTrack) SetEnabled(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setEnabled:"), value)
}

// A Boolean value that indicates whether this track references sample data
// only within its container file.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/isSelfContained
func (m AVMutableMovieTrack) IsSelfContained() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isSelfContained"))
	return rv
}

// A Boolean value that indicates whether a track contains protected content.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/hasProtectedContent
func (m AVMutableMovieTrack) HasProtectedContent() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("hasProtectedContent"))
	return rv
}

// The time scale for tracks that contain the `moov` atom.
//
// # Discussion
//
// The default media time is `0`. Set this property on any new, empty tracks
// before any edits are performed on the track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/timescale
func (m AVMutableMovieTrack) Timescale() coremedia.CMTimeScale {
	rv := objc.Send[coremedia.CMTimeScale](m.ID, objc.Sel("timescale"))
	return coremedia.CMTimeScale(rv)
}
func (m AVMutableMovieTrack) SetTimescale(value coremedia.CMTimeScale) {
	objc.Send[struct{}](m.ID, objc.Sel("setTimescale:"), value)
}

// SetLanguageCode sets the languageCode property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/languageCode
func (m AVMutableMovieTrack) SetLanguageCode(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setLanguageCode:"), objc.String(value))
}

// SetExtendedLanguageTag sets the extendedLanguageTag property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/extendedLanguageTag
func (m AVMutableMovieTrack) SetExtendedLanguageTag(value string) {
	objc.Send[struct{}](m.ID, objc.Sel("setExtendedLanguageTag:"), objc.String(value))
}

// SetNaturalSize sets the naturalSize property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/naturalSize
func (m AVMutableMovieTrack) SetNaturalSize(value corefoundation.CGSize) {
	objc.Send[struct{}](m.ID, objc.Sel("setNaturalSize:"), value)
}

// SetPreferredTransform sets the preferredTransform property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/preferredTransform
func (m AVMutableMovieTrack) SetPreferredTransform(value corefoundation.CGAffineTransform) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredTransform:"), value)
}

// The layer level for the visual media of the track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/layer
func (m AVMutableMovieTrack) Layer() int {
	rv := objc.Send[int](m.ID, objc.Sel("layer"))
	return rv
}
func (m AVMutableMovieTrack) SetLayer(value int) {
	objc.Send[struct{}](m.ID, objc.Sel("setLayer:"), value)
}

// The clean aperture dimension of the track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/cleanApertureDimensions
func (m AVMutableMovieTrack) CleanApertureDimensions() corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](m.ID, objc.Sel("cleanApertureDimensions"))
	return corefoundation.CGSize(rv)
}
func (m AVMutableMovieTrack) SetCleanApertureDimensions(value corefoundation.CGSize) {
	objc.Send[struct{}](m.ID, objc.Sel("setCleanApertureDimensions:"), value)
}

// The production aperture dimensions of the track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/productionApertureDimensions
func (m AVMutableMovieTrack) ProductionApertureDimensions() corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](m.ID, objc.Sel("productionApertureDimensions"))
	return corefoundation.CGSize(rv)
}
func (m AVMutableMovieTrack) SetProductionApertureDimensions(value corefoundation.CGSize) {
	objc.Send[struct{}](m.ID, objc.Sel("setProductionApertureDimensions:"), value)
}

// The encoded pixels dimensions of the track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/encodedPixelsDimensions
func (m AVMutableMovieTrack) EncodedPixelsDimensions() corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](m.ID, objc.Sel("encodedPixelsDimensions"))
	return corefoundation.CGSize(rv)
}
func (m AVMutableMovieTrack) SetEncodedPixelsDimensions(value corefoundation.CGSize) {
	objc.Send[struct{}](m.ID, objc.Sel("setEncodedPixelsDimensions:"), value)
}

// SetPreferredVolume sets the preferredVolume property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/preferredVolume
func (m AVMutableMovieTrack) SetPreferredVolume(value float32) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredVolume:"), value)
}

// SetMetadata sets the metadata property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack/metadata
func (m AVMutableMovieTrack) SetMetadata(value []AVMetadataItem) {
	objc.Send[struct{}](m.ID, objc.Sel("setMetadata:"), objectivec.IObjectSliceToNSArray(value))
}

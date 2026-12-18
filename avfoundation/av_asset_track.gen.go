// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetTrack] class.
var (
	_AVAssetTrackClass     AVAssetTrackClass
	_AVAssetTrackClassOnce sync.Once
)

func getAVAssetTrackClass() AVAssetTrackClass {
	_AVAssetTrackClassOnce.Do(func() {
		_AVAssetTrackClass = AVAssetTrackClass{class: objc.GetClass("AVAssetTrack")}
	})
	return _AVAssetTrackClass
}

// GetAVAssetTrackClass returns the class object for AVAssetTrack.
func GetAVAssetTrackClass() AVAssetTrackClass {
	return getAVAssetTrackClass()
}

type AVAssetTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetTrackClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetTrackClass) Alloc() AVAssetTrack {
	rv := objc.Send[AVAssetTrack](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that models a track of media that an asset contains.
//
// # Overview
//
// An asset contains one or more tracks of media that the framework models
// using the [AVAssetTrack] class. A track object holds the uniformly typed
// media that an asset provides such as audio, video, or closed captions.
//
// A track, like its containing [AVAsset], doesn’t load all of its media
// upon creation. Instead, it defers loading its data until you perform an
// operation that requires it. Because loading the data can take time, an
// asset track adopts the [AVAsynchronousKeyValueLoading] protocol so you can
// load its property values asynchronously by calling the [load(_:isolation:)]
// method.
//
// # Identifying an asset track
//
//   - [AVAssetTrack.TrackID]: The persistent unique identifier for this track.
//   - [AVAssetTrack.MediaType]: The type of media that a track presents.
//   - [AVAssetTrack.Asset]: The asset object that contains this track.
//
// # Loading metadata
//
//   - [AVAssetTrack.LoadMetadataForFormatCompletionHandler]: Loads metadata items that a track contains for the specified format.
//
// # Loading track segments
//
//   - [AVAssetTrack.LoadSegmentForTrackTimeCompletionHandler]: Loads a segment with a target time range that contains, or is closest to, the specified track time.
//
// # Loading track associations
//
//   - [AVAssetTrack.LoadAssociatedTracksOfTypeCompletionHandler]: Loads associated tracks that have the specified association type.
//
// # Creating sample cursors
//
//   - [AVAssetTrack.MakeSampleCursorWithPresentationTimeStamp]: Creates a sample cursor and positions it at or near the specified presentation timestamp.
//   - [AVAssetTrack.MakeSampleCursorAtFirstSampleInDecodeOrder]: Creates a sample cursor and positions it at the track’s first media sample in decode order.
//   - [AVAssetTrack.MakeSampleCursorAtLastSampleInDecodeOrder]: Creates a sample cursor and positions it at the track’s last media sample in decode order.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack
//
// [load(_:isolation:)]: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousKeyValueLoading/load(_:isolation:)
type AVAssetTrack struct {
	objectivec.Object
}

// AVAssetTrackFromID constructs a [AVAssetTrack] from an objc.ID.
//
// An object that models a track of media that an asset contains.
func AVAssetTrackFromID(id objc.ID) AVAssetTrack {
	return AVAssetTrack{objectivec.Object{ID: id}}
}

// NOTE: AVAssetTrack adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetTrack] class.
//
// # Identifying an asset track
//
//   - [IAVAssetTrack.TrackID]: The persistent unique identifier for this track.
//   - [IAVAssetTrack.MediaType]: The type of media that a track presents.
//   - [IAVAssetTrack.Asset]: The asset object that contains this track.
//
// # Loading metadata
//
//   - [IAVAssetTrack.LoadMetadataForFormatCompletionHandler]: Loads metadata items that a track contains for the specified format.
//
// # Loading track segments
//
//   - [IAVAssetTrack.LoadSegmentForTrackTimeCompletionHandler]: Loads a segment with a target time range that contains, or is closest to, the specified track time.
//
// # Loading track associations
//
//   - [IAVAssetTrack.LoadAssociatedTracksOfTypeCompletionHandler]: Loads associated tracks that have the specified association type.
//
// # Creating sample cursors
//
//   - [IAVAssetTrack.MakeSampleCursorWithPresentationTimeStamp]: Creates a sample cursor and positions it at or near the specified presentation timestamp.
//   - [IAVAssetTrack.MakeSampleCursorAtFirstSampleInDecodeOrder]: Creates a sample cursor and positions it at the track’s first media sample in decode order.
//   - [IAVAssetTrack.MakeSampleCursorAtLastSampleInDecodeOrder]: Creates a sample cursor and positions it at the track’s last media sample in decode order.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack
type IAVAssetTrack interface {
	objectivec.IObject

	// Topic: Identifying an asset track

	// The persistent unique identifier for this track.
	TrackID() coremedia.CMPersistentTrackID
	// The type of media that a track presents.
	MediaType() AVMediaType
	// The asset object that contains this track.
	Asset() IAVAsset

	// Topic: Loading metadata

	// Loads metadata items that a track contains for the specified format.
	LoadMetadataForFormatCompletionHandler(format AVMetadataFormat, completionHandler AVMetadataItemArrayErrorHandler)

	// Topic: Loading track segments

	// Loads a segment with a target time range that contains, or is closest to, the specified track time.
	LoadSegmentForTrackTimeCompletionHandler(trackTime coremedia.CMTime, completionHandler AVAssetTrackSegmentErrorHandler)

	// Topic: Loading track associations

	// Loads associated tracks that have the specified association type.
	LoadAssociatedTracksOfTypeCompletionHandler(trackAssociationType AVTrackAssociationType, completionHandler AVAssetTrackArrayErrorHandler)

	// Topic: Creating sample cursors

	// Creates a sample cursor and positions it at or near the specified presentation timestamp.
	MakeSampleCursorWithPresentationTimeStamp(presentationTimeStamp coremedia.CMTime) IAVSampleCursor
	// Creates a sample cursor and positions it at the track’s first media sample in decode order.
	MakeSampleCursorAtFirstSampleInDecodeOrder() IAVSampleCursor
	// Creates a sample cursor and positions it at the track’s last media sample in decode order.
	MakeSampleCursorAtLastSampleInDecodeOrder() IAVSampleCursor

	// An array of metadata formats available for the track.
	AvailableMetadataFormats() []string
	// An array of association types that the track uses to associate with other tracks.
	AvailableTrackAssociationTypes() []string
	// A Boolean value that indicates whether the track can provide instances of sample cursors to traverse its media samples and discover information.
	CanProvideSampleCursors() bool
	// An array of metadata items for all common metadata keys that have a value.
	CommonMetadata() []AVMetadataItem
	// A Boolean value that indicates whether the track is decodable in the current environment.
	IsDecodable() bool
	// A Boolean value that indicates whether the track’s container enables it.
	IsEnabled() bool
	// The estimated data rate, in bits per second, of the media that the track references.
	EstimatedDataRate() float32
	// The language tag of the track.
	ExtendedLanguageTag() string
	// The format descriptions of the media samples that a track references.
	FormatDescriptions() foundation.INSArray
	// A Boolean value that indicates whether the track has sample dependencies.
	HasAudioSampleDependencies() bool
	// The language code of the track.
	LanguageCode() string
	// An array of metadata items for all metadata identifiers that have a value.
	Metadata() []AVMetadataItem
	// The minimum duration of the track’s frames.
	MinFrameDuration() coremedia.CMTime
	// The natural dimensions of the media data that the track references.
	NaturalSize() corefoundation.CGSize
	// The natural time scale of the media that a track references.
	NaturalTimeScale() coremedia.CMTimeScale
	// The frame rate of the track, in frames per second.
	NominalFrameRate() float32
	// A Boolean value that indicates whether the track is playable in the current environment.
	IsPlayable() bool
	// The track’s transform preference to apply to its visual content during presentation or processing.
	PreferredTransform() corefoundation.CGAffineTransform
	// The track’s volume preference for playing its audible media.
	PreferredVolume() float32
	// A Boolean value that indicates whether samples in the track may have different presentation and decode timestamps.
	RequiresFrameReordering() bool
	// The time mappings from the track’s media samples to its timeline.
	Segments() []AVAssetTrackSegment
	// A Boolean value that indicates whether this track references sample data only within its container file.
	IsSelfContained() bool
	// The time range of the track within the overall timeline of the asset.
	TimeRange() coremedia.CMTimeRange
	// The total number of bytes of sample data the track requires.
	TotalSampleDataLength() int64
}

// Init initializes the instance.
func (a AVAssetTrack) Init() AVAssetTrack {
	rv := objc.Send[AVAssetTrack](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetTrack) Autorelease() AVAssetTrack {
	rv := objc.Send[AVAssetTrack](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetTrack creates a new AVAssetTrack instance.
func NewAVAssetTrack() AVAssetTrack {
	class := getAVAssetTrackClass()
	rv := objc.Send[AVAssetTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetTrack] instead.
//
//go:fix inline
func NewAssetTrack() AVAssetTrack {
	return NewAVAssetTrack()
}

// Loads metadata items that a track contains for the specified format.
//
// format: The format of the metadata items to load.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// metadata: The loaded metadata, or an empty array if no metadata items for
// the specified format exist. The value is `nil` if an error occurs. error:
// An error object if the request fails; otherwise, nil.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/loadMetadata(for:completionHandler:)
func (a AVAssetTrack) LoadMetadataForFormatCompletionHandler(format AVMetadataFormat, completionHandler AVMetadataItemArrayErrorHandler) {
	_block1, _cleanup1 := NewAVMetadataItemArrayErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadMetadataForFormat:completionHandler:"), format, _block1)
}

// Loads a segment with a target time range that contains, or is closest to,
// the specified track time.
//
// trackTime: The track time of the segment to load.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// segment: The loaded track segment, or `nil` if an error occurs. error: An
// error object if the request fails; otherwise, `nil`.
//
// # Discussion
//
// If the specified track time doesn’t map to a sample presentation time,
// the system returns the segment with the closest matching time.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/loadSegment(forTrackTime:completionHandler:)
func (a AVAssetTrack) LoadSegmentForTrackTimeCompletionHandler(trackTime coremedia.CMTime, completionHandler AVAssetTrackSegmentErrorHandler) {
	_block1, _cleanup1 := NewAVAssetTrackSegmentErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadSegmentForTrackTime:completionHandler:"), trackTime, _block1)
}

// Loads associated tracks that have the specified association type.
//
// trackAssociationType: The track association type to load tracks for.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// tracks: The array of associated tracks, which may be empty if there are no
// tracks for the specified association type. The value is `nil` if an error
// occurs. error: An error object if the request fails; otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/loadAssociatedTracks(ofType:completionHandler:)
func (a AVAssetTrack) LoadAssociatedTracksOfTypeCompletionHandler(trackAssociationType AVTrackAssociationType, completionHandler AVAssetTrackArrayErrorHandler) {
	_block1, _cleanup1 := NewAVAssetTrackArrayErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadAssociatedTracksOfType:completionHandler:"), trackAssociationType, _block1)
}

// Creates a sample cursor and positions it at or near the specified
// presentation timestamp.
//
// presentationTimeStamp: The initial presentation timestamp of the sample cursor.
//
// # Return Value
//
// An instance of [AVSampleCursor].
//
// # Discussion
//
// If the track’s [AVAssetTrack.Asset] property value for
// [AVAsset.ProvidesPreciseDurationAndTiming] is true, the sample cursor is
// accurately positioned at the track’slast media sample with a presentation
// timestamp less than or equal to the desired timestamp, or, if there are no
// such samples, the first sample in presentation order.
//
// If the track’s [AVAssetTrack.Asset] property value for
// [AVAsset.ProvidesPreciseDurationAndTiming] is false, and it’s
// prohibitively expensive to locate the precise sample at the desired
// timestamp, the sample cursor may be approximately positioned.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/makeSampleCursor(presentationTimeStamp:)
func (a AVAssetTrack) MakeSampleCursorWithPresentationTimeStamp(presentationTimeStamp coremedia.CMTime) IAVSampleCursor {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("makeSampleCursorWithPresentationTimeStamp:"), presentationTimeStamp)
	return AVSampleCursorFromID(rv)
}

// Creates a sample cursor and positions it at the track’s first media
// sample in decode order.
//
// # Return Value
//
// An instance of [AVSampleCursor].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/makeSampleCursorAtFirstSampleInDecodeOrder()
func (a AVAssetTrack) MakeSampleCursorAtFirstSampleInDecodeOrder() IAVSampleCursor {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("makeSampleCursorAtFirstSampleInDecodeOrder"))
	return AVSampleCursorFromID(rv)
}

// Creates a sample cursor and positions it at the track’s last media sample
// in decode order.
//
// # Return Value
//
// An instance of [AVSampleCursor].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/makeSampleCursorAtLastSampleInDecodeOrder()
func (a AVAssetTrack) MakeSampleCursorAtLastSampleInDecodeOrder() IAVSampleCursor {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("makeSampleCursorAtLastSampleInDecodeOrder"))
	return AVSampleCursorFromID(rv)
}

// The persistent unique identifier for this track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/trackID
func (a AVAssetTrack) TrackID() coremedia.CMPersistentTrackID {
	rv := objc.Send[coremedia.CMPersistentTrackID](a.ID, objc.Sel("trackID"))
	return coremedia.CMPersistentTrackID(rv)
}

// The type of media that a track presents.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/mediaType
func (a AVAssetTrack) MediaType() AVMediaType {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("mediaType"))
	return AVMediaType(foundation.NSStringFromID(rv).String())
}

// The asset object that contains this track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/asset
func (a AVAssetTrack) Asset() IAVAsset {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("asset"))
	return AVAssetFromID(objc.ID(rv))
}

// An array of metadata formats available for the track.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/availableMetadataFormats
func (a AVAssetTrack) AvailableMetadataFormats() []string {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("availableMetadataFormats"))
	return objc.ConvertSliceToStrings(rv)
}

// An array of association types that the track uses to associate with other
// tracks.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/availableTrackAssociationTypes
func (a AVAssetTrack) AvailableTrackAssociationTypes() []string {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("availableTrackAssociationTypes"))
	return objc.ConvertSliceToStrings(rv)
}

// A Boolean value that indicates whether the track can provide instances of
// sample cursors to traverse its media samples and discover information.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/canProvideSampleCursors
func (a AVAssetTrack) CanProvideSampleCursors() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("canProvideSampleCursors"))
	return rv
}

// An array of metadata items for all common metadata keys that have a value.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/commonMetadata
func (a AVAssetTrack) CommonMetadata() []AVMetadataItem {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("commonMetadata"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVMetadataItem {
		return AVMetadataItemFromID(id)
	})
}

// A Boolean value that indicates whether the track is decodable in the
// current environment.
//
// # Discussion
//
// When this property is true, the system can decode the track, even if
// decoding may be too slow for real-time playback.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/isDecodable
func (a AVAssetTrack) IsDecodable() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isDecodable"))
	return rv
}

// A Boolean value that indicates whether the track’s container enables it.
//
// # Discussion
//
// For file-based media, you can change its [AVPlayerItemTrack.Enabled]
// presentation state using [AVPlayerItemTrack].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/isEnabled
func (a AVAssetTrack) IsEnabled() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isEnabled"))
	return rv
}

// The estimated data rate, in bits per second, of the media that the track
// references.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/estimatedDataRate
func (a AVAssetTrack) EstimatedDataRate() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("estimatedDataRate"))
	return rv
}

// The language tag of the track.
//
// # Discussion
//
// The value is a [BCP-47] language tag, or `nil` if the track doesn’t
// specify a language tag.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/extendedLanguageTag
//
// [BCP-47]: https://tools.ietf.org/html/bcp47
func (a AVAssetTrack) ExtendedLanguageTag() string {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("extendedLanguageTag"))
	return foundation.NSStringFromID(rv).String()
}

// The format descriptions of the media samples that a track references.
//
// # Discussion
//
// The array contains [CMFormatDescription] objects that indicate the format
// of media samples the track references.
//
// Asset tracks typically present uniform media (for example, media that uses
// the same encoding settings) and contain a single format description.
// However, in some cases, an asset track may contain multiple format
// descriptions. For example, an H.264-encoded video track may have some
// segments that use the Main profile and others that use the High profile.
// Also, an individual [AVCompositionTrack], which subclasses [AVAssetTrack],
// may contain audio or video segments using different codecs.
//
// You can use [CMFormatDescription] to access low-level details about the
// media the track references. For example, you can retrieve the details of
// track’s media type and subtype as the code below shows:
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/formatDescriptions
//
// [CMFormatDescription]: https://developer.apple.com/documentation/CoreMedia/CMFormatDescription
func (a AVAssetTrack) FormatDescriptions() foundation.INSArray {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("formatDescriptions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// A Boolean value that indicates whether the track has sample dependencies.
//
// # Discussion
//
// The value is always false for nonaudible media.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/hasAudioSampleDependencies
func (a AVAssetTrack) HasAudioSampleDependencies() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("hasAudioSampleDependencies"))
	return rv
}

// The language code of the track.
//
// # Discussion
//
// The value is an ISO 639-2/T language code, or `nil` if the track doesn’t
// specify a language code.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/languageCode
func (a AVAssetTrack) LanguageCode() string {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("languageCode"))
	return foundation.NSStringFromID(rv).String()
}

// An array of metadata items for all metadata identifiers that have a value.
//
// # Discussion
//
// You can filter the array of metadata items according to language using the
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredAndSortedAccordingToPreferredLanguages]
// method. Filter the results by identifier using the
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredByIdentifier] method.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/metadata
func (a AVAssetTrack) Metadata() []AVMetadataItem {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("metadata"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVMetadataItem {
		return AVMetadataItemFromID(id)
	})
}

// The minimum duration of the track’s frames.
//
// # Discussion
//
// A track’s minimum frame duration is the reciprocal of its maximum frame
// rate. For example, a video track with a maximum frame rate of 30 frames per
// second has a minimum frame duration of 1/30, or 0.033 seconds.
//
// The value of this property is [invalid] if the track can’t calculate its
// minimum frame duration, or if it’s unknown.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/minFrameDuration
//
// [invalid]: https://developer.apple.com/documentation/CoreMedia/CMTime/invalid
func (a AVAssetTrack) MinFrameDuration() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](a.ID, objc.Sel("minFrameDuration"))
	return coremedia.CMTime(rv)
}

// The natural dimensions of the media data that the track references.
//
// # Discussion
//
// For visual tracks, like video or subtitle tracks, this property value is
// the natural size of the media. For nonvisual tracks, like audio or chapter
// tracks, the value is [zero].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/naturalSize
//
// [zero]: https://developer.apple.com/documentation/CoreFoundation/CGSize/zero
func (a AVAssetTrack) NaturalSize() corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](a.ID, objc.Sel("naturalSize"))
	return corefoundation.CGSize(rv)
}

// The natural time scale of the media that a track references.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/naturalTimeScale
func (a AVAssetTrack) NaturalTimeScale() coremedia.CMTimeScale {
	rv := objc.Send[coremedia.CMTimeScale](a.ID, objc.Sel("naturalTimeScale"))
	return coremedia.CMTimeScale(rv)
}

// The frame rate of the track, in frames per second.
//
// # Discussion
//
// The nominal frame rate indicates the number of frames per second for tracks
// that contain a full frame per media sample. For field-based (interlaced)
// video tracks, the value of this property indicates the field rate, not the
// frame rate.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/nominalFrameRate
func (a AVAssetTrack) NominalFrameRate() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("nominalFrameRate"))
	return rv
}

// A Boolean value that indicates whether the track is playable in the current
// environment.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/isPlayable
func (a AVAssetTrack) IsPlayable() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isPlayable"))
	return rv
}

// The track’s transform preference to apply to its visual content during
// presentation or processing.
//
// # Discussion
//
// The value of this property is typically, but not always,
// [CGAffineTransformIdentity].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/preferredTransform
//
// [CGAffineTransformIdentity]: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformIdentity
func (a AVAssetTrack) PreferredTransform() corefoundation.CGAffineTransform {
	rv := objc.Send[corefoundation.CGAffineTransform](a.ID, objc.Sel("preferredTransform"))
	return corefoundation.CGAffineTransform(rv)
}

// The track’s volume preference for playing its audible media.
//
// # Discussion
//
// The preferred volume for an audio track is typically, but not always,
// `1.0`. For non-audible tracks, the value is `0.0`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/preferredVolume
func (a AVAssetTrack) PreferredVolume() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("preferredVolume"))
	return rv
}

// A Boolean value that indicates whether samples in the track may have
// different presentation and decode timestamps.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/requiresFrameReordering
func (a AVAssetTrack) RequiresFrameReordering() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("requiresFrameReordering"))
	return rv
}

// The time mappings from the track’s media samples to its timeline.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/segments
func (a AVAssetTrack) Segments() []AVAssetTrackSegment {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("segments"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVAssetTrackSegment {
		return AVAssetTrackSegmentFromID(id)
	})
}

// A Boolean value that indicates whether this track references sample data
// only within its container file.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/isSelfContained
func (a AVAssetTrack) IsSelfContained() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isSelfContained"))
	return rv
}

// The time range of the track within the overall timeline of the asset.
//
// # Discussion
//
// If the start of the time range is greater than [zero], the track doesn’t
// initially have media data to present. This condition may occur when the
// media delays an audio track to align the start of audio with a specific
// video frame. You can test for this as the example below shows:
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/timeRange
//
// [zero]: https://developer.apple.com/documentation/CoreMedia/CMTime/zero
func (a AVAssetTrack) TimeRange() coremedia.CMTimeRange {
	rv := objc.Send[coremedia.CMTimeRange](a.ID, objc.Sel("timeRange"))
	return coremedia.CMTimeRange(rv)
}

// The total number of bytes of sample data the track requires.
//
// # Discussion
//
// The value may be `0` if the framework can’t determine the total sample
// data length.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetTrack/totalSampleDataLength
func (a AVAssetTrack) TotalSampleDataLength() int64 {
	rv := objc.Send[int64](a.ID, objc.Sel("totalSampleDataLength"))
	return rv
}

// Protocol methods for AVAsynchronousKeyValueLoading

// LoadMetadataForFormat is a synchronous wrapper around [AVAssetTrack.LoadMetadataForFormatCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAssetTrack) LoadMetadataForFormat(ctx context.Context, format AVMetadataFormat) ([]AVMetadataItem, error) {
	type result struct {
		val []AVMetadataItem
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	a.LoadMetadataForFormatCompletionHandler(format, func(val *[]AVMetadataItem, err error) {
		var out []AVMetadataItem
		if val != nil {
			out = append(out, (*val)...)
		}
		done.Deliver(&result{out, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

// LoadSegmentForTrackTime is a synchronous wrapper around [AVAssetTrack.LoadSegmentForTrackTimeCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAssetTrack) LoadSegmentForTrackTime(ctx context.Context, trackTime coremedia.CMTime) (*AVAssetTrackSegment, error) {
	type result struct {
		val *AVAssetTrackSegment
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.val != nil {
			if rel, ok := any(r.val).(interface{ Release() }); ok {
				rel.Release()
			}
		}
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	a.LoadSegmentForTrackTimeCompletionHandler(trackTime, func(val *AVAssetTrackSegment, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

// LoadAssociatedTracksOfType is a synchronous wrapper around [AVAssetTrack.LoadAssociatedTracksOfTypeCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAssetTrack) LoadAssociatedTracksOfType(ctx context.Context, trackAssociationType AVTrackAssociationType) ([]AVAssetTrack, error) {
	type result struct {
		val []AVAssetTrack
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	a.LoadAssociatedTracksOfTypeCompletionHandler(trackAssociationType, func(val *[]AVAssetTrack, err error) {
		var out []AVAssetTrack
		if val != nil {
			out = append(out, (*val)...)
		}
		done.Deliver(&result{out, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

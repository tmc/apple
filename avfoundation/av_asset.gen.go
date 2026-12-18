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

// The class instance for the [AVAsset] class.
var (
	_AVAssetClass     AVAssetClass
	_AVAssetClassOnce sync.Once
)

func getAVAssetClass() AVAssetClass {
	_AVAssetClassOnce.Do(func() {
		_AVAssetClass = AVAssetClass{class: objc.GetClass("AVAsset")}
	})
	return _AVAssetClass
}

// GetAVAssetClass returns the class object for AVAsset.
func GetAVAssetClass() AVAssetClass {
	return getAVAssetClass()
}

type AVAssetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetClass) Alloc() AVAsset {
	rv := objc.Send[AVAsset](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that models timed audiovisual media.
//
// # Overview
//
// An asset models file-based media like a QuickTime movie or an MP3 audio
// file, and also media streamed using HTTP Live Streaming (HLS). An asset is
// a container object for one or more instances of [AVAssetTrack] that model
// the uniformly typed tracks of media. The most commonly used track types are
// audio and video, but assets may also contain supplementary tracks, like
// closed captions, subtitles, and timed metadata.
//
// [media-3845943]
//
// You load the tracks for an asset by asynchronously loading its [tracks]
// property. In some cases, you may want to perform operations on a subset of
// an asset’s tracks rather than on its complete collection. For those
// situations, an asset provides methods to retrieve subsets of tracks
// according to particular criteria, such as identifier, media type, or
// characteristic.
//
// # Loading tracks
//
//   - [AVAsset.LoadTrackWithTrackIDCompletionHandler]: Loads a track that contains the specified identifier.
//   - [AVAsset.LoadTracksWithMediaTypeCompletionHandler]: Loads tracks that contain media of a specified type.
//   - [AVAsset.LoadTracksWithMediaCharacteristicCompletionHandler]: Loads tracks that contain media of a specified characteristic.
//   - [AVAsset.FindUnusedTrackIDWithCompletionHandler]: Loads an identifier that no other track in the asset uses.
//
// # Loading metadata
//
//   - [AVAsset.LoadMetadataForFormatCompletionHandler]: Loads an array of metadata items that the asset contains for the specified format.
//
// # Loading media selections
//
//   - [AVAsset.LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler]: Loads a media selection group that contains one or more options with the specified media characteristic.
//
// # Loading chapter metadata
//
//   - [AVAsset.LoadChapterMetadataGroupsBestMatchingPreferredLanguagesCompletionHandler]: Loads chapter metadata with a locale that best matches the list of preferred languages.
//
// # Canceling property loading
//
//   - [AVAsset.CancelLoading]: Cancels all pending requests to asynchronously load property values.
//
// # Retrieving reference restrictions
//
//   - [AVAsset.ReferenceRestrictions]: The restrictions that an asset places on how it resolves references to external media.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset
//
// [tracks]: https://developer.apple.com/documentation/AVFoundation/AVPartialAsyncProperty/tracks-48zyw
type AVAsset struct {
	objectivec.Object
}

// AVAssetFromID constructs a [AVAsset] from an objc.ID.
//
// An object that models timed audiovisual media.
func AVAssetFromID(id objc.ID) AVAsset {
	return AVAsset{objectivec.Object{ID: id}}
}

// NOTE: AVAsset adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAsset] class.
//
// # Loading tracks
//
//   - [IAVAsset.LoadTrackWithTrackIDCompletionHandler]: Loads a track that contains the specified identifier.
//   - [IAVAsset.LoadTracksWithMediaTypeCompletionHandler]: Loads tracks that contain media of a specified type.
//   - [IAVAsset.LoadTracksWithMediaCharacteristicCompletionHandler]: Loads tracks that contain media of a specified characteristic.
//   - [IAVAsset.FindUnusedTrackIDWithCompletionHandler]: Loads an identifier that no other track in the asset uses.
//
// # Loading metadata
//
//   - [IAVAsset.LoadMetadataForFormatCompletionHandler]: Loads an array of metadata items that the asset contains for the specified format.
//
// # Loading media selections
//
//   - [IAVAsset.LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler]: Loads a media selection group that contains one or more options with the specified media characteristic.
//
// # Loading chapter metadata
//
//   - [IAVAsset.LoadChapterMetadataGroupsBestMatchingPreferredLanguagesCompletionHandler]: Loads chapter metadata with a locale that best matches the list of preferred languages.
//
// # Canceling property loading
//
//   - [IAVAsset.CancelLoading]: Cancels all pending requests to asynchronously load property values.
//
// # Retrieving reference restrictions
//
//   - [IAVAsset.ReferenceRestrictions]: The restrictions that an asset places on how it resolves references to external media.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset
type IAVAsset interface {
	objectivec.IObject

	// Topic: Loading tracks

	// Loads a track that contains the specified identifier.
	LoadTrackWithTrackIDCompletionHandler(trackID coremedia.CMPersistentTrackID, completionHandler AVAssetTrackErrorHandler)
	// Loads tracks that contain media of a specified type.
	LoadTracksWithMediaTypeCompletionHandler(mediaType AVMediaType, completionHandler AVAssetTrackArrayErrorHandler)
	// Loads tracks that contain media of a specified characteristic.
	LoadTracksWithMediaCharacteristicCompletionHandler(mediaCharacteristic AVMediaCharacteristic, completionHandler AVAssetTrackArrayErrorHandler)
	// Loads an identifier that no other track in the asset uses.
	FindUnusedTrackIDWithCompletionHandler(completionHandler CMPersistentTrackIDErrorHandler)

	// Topic: Loading metadata

	// Loads an array of metadata items that the asset contains for the specified format.
	LoadMetadataForFormatCompletionHandler(format AVMetadataFormat, completionHandler AVMetadataItemArrayErrorHandler)

	// Topic: Loading media selections

	// Loads a media selection group that contains one or more options with the specified media characteristic.
	LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler(mediaCharacteristic AVMediaCharacteristic, completionHandler AVMediaSelectionGroupErrorHandler)

	// Topic: Loading chapter metadata

	// Loads chapter metadata with a locale that best matches the list of preferred languages.
	LoadChapterMetadataGroupsBestMatchingPreferredLanguagesCompletionHandler(preferredLanguages []string, completionHandler AVTimedMetadataGroupArrayErrorHandler)

	// Topic: Canceling property loading

	// Cancels all pending requests to asynchronously load property values.
	CancelLoading()

	// Topic: Retrieving reference restrictions

	// The restrictions that an asset places on how it resolves references to external media.
	ReferenceRestrictions() AVAssetReferenceRestrictions

	// The array of available media selections for this asset.
	AllMediaSelections() []AVMediaSelection
	// The locales of the asset’s chapter metadata.
	AvailableChapterLocales() []foundation.NSLocale
	// An array of media characteristics for which a media selection option is available.
	AvailableMediaCharacteristicsWithMediaSelectionOptions() []string
	// The metadata formats this asset contains.
	AvailableMetadataFormats() []string
	// A Boolean value that indicates whether you can extend the asset by fragments.
	CanContainFragments() bool
	// The metadata items an asset contains for common metadata identifiers that provide a value.
	CommonMetadata() []AVMetadataItem
	// A Boolean value that indicates whether the asset is compatible with AirPlay Video.
	IsCompatibleWithAirPlayVideo() bool
	// A Boolean value that indicates whether you can use the asset as a segment of a composition track.
	IsComposable() bool
	// A Boolean value that indicates whether at least one movie fragment extends the asset.
	ContainsFragments() bool
	// A metadata item that indicates the asset’s creation date.
	CreationDate() IAVMetadataItem
	// A time value that indicates the asset’s duration.
	Duration() coremedia.CMTime
	// A Boolean value that indicates whether you can export this asset using an export session.
	IsExportable() bool
	// A Boolean value that indicates whether the asset contains protected content.
	HasProtectedContent() bool
	// The lyrics of the asset in a language suitable for the current locale.
	Lyrics() string
	// An array of metadata items for all metadata identifiers for which a value is available.
	Metadata() []AVMetadataItem
	// A time value that indicates how closely playback follows the latest live stream content.
	MinimumTimeOffsetFromLive() coremedia.CMTime
	// The total duration of fragments that currently exist, or may exist in the future.
	OverallDurationHint() coremedia.CMTime
	// A Boolean value that indicates whether the asset has playable content.
	IsPlayable() bool
	// The default media selections for this asset’s media selection groups.
	PreferredMediaSelection() IAVMediaSelection
	// The asset’s rate preference for playing its media.
	PreferredRate() float32
	// The asset’s transform preference to apply to its visual content during presentation or processing.
	PreferredTransform() corefoundation.CGAffineTransform
	// The asset’s volume preference for playing its audible media.
	PreferredVolume() float32
	// A Boolean value that indicates whether the asset provides precise duration and timing.
	ProvidesPreciseDurationAndTiming() bool
	// A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
	IsReadable() bool
	// The track groups an asset contains.
	TrackGroups() []AVAssetTrackGroup
	// The tracks an asset contains.
	Tracks() []AVAssetTrack
	// Loads chapter metadata that contains the specified title locale and common keys.
	LoadChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeysCompletionHandler(locale foundation.NSLocale, commonKeys []string, completionHandler AVTimedMetadataGroupArrayErrorHandler)
}

// Init initializes the instance.
func (a AVAsset) Init() AVAsset {
	rv := objc.Send[AVAsset](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAsset) Autorelease() AVAsset {
	rv := objc.Send[AVAsset](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAsset creates a new AVAsset instance.
func NewAVAsset() AVAsset {
	class := getAVAssetClass()
	rv := objc.Send[AVAsset](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAsset] instead.
//
//go:fix inline
func NewAsset() AVAsset {
	return NewAVAsset()
}

// Creates an asset that models the media at the specified URL.
//
// URL: A URL to a local, remote, or HTTP Live Streaming media resource.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/init(url:)
func NewAVAssetWithURL(URL foundation.NSURL) AVAsset {
	rv := objc.Send[objc.ID](objc.ID(getAVAssetClass().class), objc.Sel("assetWithURL:"), URL)
	return AVAssetFromID(rv)
}

// Deprecated: Use [NewAVAssetWithURL] instead.
//
//go:fix inline
func NewAssetWithURL(URL foundation.NSURL) AVAsset {
	return NewAVAssetWithURL(URL)
}

// Loads a track that contains the specified identifier.
//
// trackID: The identifier of the track to load.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// track: The loaded track, or `nil` if no track with the specified identifier
// exists or if an error occurs. error: An error object if the request fails;
// otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/loadTrack(withTrackID:completionHandler:)
func (a AVAsset) LoadTrackWithTrackIDCompletionHandler(trackID coremedia.CMPersistentTrackID, completionHandler AVAssetTrackErrorHandler) {
	_block1, _cleanup1 := NewAVAssetTrackErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadTrackWithTrackID:completionHandler:"), trackID, _block1)
}

// Loads tracks that contain media of a specified type.
//
// mediaType: The media type of the tracks to load.
//
// completionHandler: A callback that the system invokes after it finishes the loading operation.
// It passes the completion handler the following parameters:
//
// tracks: An array of tracks, which may be empty if no tracks with the
// specified media type exist. The value is `nil` if an error occurs. error:
// An error object if the request fails; otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/loadTracks(withMediaType:completionHandler:)
func (a AVAsset) LoadTracksWithMediaTypeCompletionHandler(mediaType AVMediaType, completionHandler AVAssetTrackArrayErrorHandler) {
	_block1, _cleanup1 := NewAVAssetTrackArrayErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadTracksWithMediaType:completionHandler:"), mediaType, _block1)
}

// Loads tracks that contain media of a specified characteristic.
//
// mediaCharacteristic: The media characteristic of the tracks to load.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// tracks: An array of tracks, which may be empty if no tracks with the
// specified media characteristic exist. The value is `nil` if an error
// occurs. error: An error object if the request fails; otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/loadTracks(withMediaCharacteristic:completionHandler:)
func (a AVAsset) LoadTracksWithMediaCharacteristicCompletionHandler(mediaCharacteristic AVMediaCharacteristic, completionHandler AVAssetTrackArrayErrorHandler) {
	_block1, _cleanup1 := NewAVAssetTrackArrayErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadTracksWithMediaCharacteristic:completionHandler:"), mediaCharacteristic, _block1)
}

// Loads an identifier that no other track in the asset uses.
//
// completionHandler: A completion handler the system calls after it finishes the request.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/findUnusedTrackID(completionHandler:)
func (a AVAsset) FindUnusedTrackIDWithCompletionHandler(completionHandler CMPersistentTrackIDErrorHandler) {
	_block0, _cleanup0 := NewCMPersistentTrackIDErrorBlock(completionHandler)
	defer _cleanup0()
	objc.Send[struct{}](a.ID, objc.Sel("findUnusedTrackIDWithCompletionHandler:"), _block0)
}

// Loads an array of metadata items that the asset contains for the specified
// format.
//
// format: The format of the metadata items to load.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// metadata: An array of metadata items, which may be empty if there are no
// items of the specified format. The value is `nil` if an error occurs.
// error: An error object if the request fails; otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/loadMetadata(for:completionHandler:)
func (a AVAsset) LoadMetadataForFormatCompletionHandler(format AVMetadataFormat, completionHandler AVMetadataItemArrayErrorHandler) {
	_block1, _cleanup1 := NewAVMetadataItemArrayErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadMetadataForFormat:completionHandler:"), format, _block1)
}

// Loads a media selection group that contains one or more options with the
// specified media characteristic.
//
// mediaCharacteristic: A media characteristic to load the available media selection options for.
// The supported characterisics are:
//
// - [audible] to return the group of available options for audio media in
// various languages and for various purposes, such as descriptive audio -
// [legible] to return the group of available options for subtitles in various
// languages and for various purposes - [visual] to return the group of
// available options for video media
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// mediaSelectionGroup: The loaded media selection group, or `nil` if no group
// is available or if an error occurs. error: An error object if the request
// fails; otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/loadMediaSelectionGroup(for:completionHandler:)
//
// [audible]: https://developer.apple.com/documentation/AVFoundation/AVMediaCharacteristic/audible
// [legible]: https://developer.apple.com/documentation/AVFoundation/AVMediaCharacteristic/legible
// [visual]: https://developer.apple.com/documentation/AVFoundation/AVMediaCharacteristic/visual
func (a AVAsset) LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler(mediaCharacteristic AVMediaCharacteristic, completionHandler AVMediaSelectionGroupErrorHandler) {
	_block1, _cleanup1 := NewAVMediaSelectionGroupErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadMediaSelectionGroupForMediaCharacteristic:completionHandler:"), mediaCharacteristic, _block1)
}

// Loads chapter metadata with a locale that best matches the list of
// preferred languages.
//
// preferredLanguages: An array of language identifiers in order of preference, each of which is
// an IETF BCP 47 (RFC 4646) language identifier. Call [preferredLanguages] to
// retrieve the list of languates the user prefers.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// metadataGroups: An array of metadata groups, which may be empty if no
// groups exist for the specified languages. The value is `nil` if an error
// occurs. error: An error object if the request fails; otherwise, `nil`.
//
// # Discussion
//
// This method returns an array of [AVTimedMetadataGroup] objects
// asynchronously. Each object in the array contains an [AVMetadataItem] that
// represents the chapter’s title, and the metadata group’s
// [AVTimedMetadataGroup.TimeRange] value equals the time range of the chapter
// title item.
//
// The metadata group contains all chapter metadata, including items with the
// common key [commonKeyArtwork], if such items are present. The system adds
// an [AVMetadataItem] with the specified common key to an existing
// [AVTimedMetadataGroup] object if the time range (timestamp and duration) of
// the metadata item and the metadata group overlap. The locales of such items
// don’t need to match the locale of the chapter titles.
//
// You can use the
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredAndSortedAccordingToPreferredLanguages]
// method to further filter the metadata items in each group. You can also
// filter the returned items based on locale using the
// [AVMetadataItemClass.MetadataItemsFromArrayWithLocale] method.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/loadChapterMetadataGroups(bestMatchingPreferredLanguages:completionHandler:)
//
// [preferredLanguages]: https://developer.apple.com/documentation/Foundation/Locale/preferredLanguages
// [commonKeyArtwork]: https://developer.apple.com/documentation/AVFoundation/AVMetadataKey/commonKeyArtwork
func (a AVAsset) LoadChapterMetadataGroupsBestMatchingPreferredLanguagesCompletionHandler(preferredLanguages []string, completionHandler AVTimedMetadataGroupArrayErrorHandler) {
	_block1, _cleanup1 := NewAVTimedMetadataGroupArrayErrorBlock(completionHandler)
	defer _cleanup1()
	objc.Send[struct{}](a.ID, objc.Sel("loadChapterMetadataGroupsBestMatchingPreferredLanguages:completionHandler:"), preferredLanguages, _block1)
}

// Cancels all pending requests to asynchronously load property values.
//
// # Discussion
//
// Calling this method cancels pending requests to load an asset’s property
// values. Call this method only when you’re done using an asset and you
// want to cancel any outstanding requests. Deallocating an asset implicitly
// calls this method if loading requests are still pending.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/cancelLoading()
func (a AVAsset) CancelLoading() {
	objc.Send[struct{}](a.ID, objc.Sel("cancelLoading"))
}

// Loads chapter metadata that contains the specified title locale and common
// keys.
//
// locale: The locale of the chapter metadata to load.
//
// commonKeys: An array of common keys of [AVMetadataItem] to include in the returned
// array. The framework currently only supports the [commonKeyArtwork] key.
//
// completionHandler: A callback that the system invokes after it finishes the loading request.
// It passes the completion handler the following parameters:
//
// metadataGroups: An array of metadata groups, which may be empty if no
// groups exist for the locale. The value is `nil` if an error occurs. error:
// An error object if the request fails; otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/loadChapterMetadataGroupsWithTitleLocale:containingItemsWithCommonKeys:completionHandler:
//
// [commonKeyArtwork]: https://developer.apple.com/documentation/AVFoundation/AVMetadataKey/commonKeyArtwork
func (a AVAsset) LoadChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeysCompletionHandler(locale foundation.NSLocale, commonKeys []string, completionHandler AVTimedMetadataGroupArrayErrorHandler) {
	_block2, _cleanup2 := NewAVTimedMetadataGroupArrayErrorBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](a.ID, objc.Sel("loadChapterMetadataGroupsWithTitleLocale:containingItemsWithCommonKeys:completionHandler:"), locale, commonKeys, _block2)
}

// The restrictions that an asset places on how it resolves references to
// external media.
//
// # Discussion
//
// For [AVURLAsset], this property reflects the value passed in for
// [AVURLAssetReferenceRestrictionsKey], if any.
//
// The default value for this property is
// [AVAssetReferenceRestrictionDefaultPolicy]. See
// [AVURLAssetReferenceRestrictionsKey] for more information about reference
// restrictions.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/referenceRestrictions
//
// [AVURLAssetReferenceRestrictionsKey]: https://developer.apple.com/documentation/AVFoundation/AVURLAssetReferenceRestrictionsKey
func (a AVAsset) ReferenceRestrictions() AVAssetReferenceRestrictions {
	rv := objc.Send[AVAssetReferenceRestrictions](a.ID, objc.Sel("referenceRestrictions"))
	return AVAssetReferenceRestrictions(rv)
}

// The array of available media selections for this asset.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/allMediaSelections
func (a AVAsset) AllMediaSelections() []AVMediaSelection {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("allMediaSelections"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVMediaSelection {
		return AVMediaSelectionFromID(id)
	})
}

// The locales of the asset’s chapter metadata.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/availableChapterLocales
func (a AVAsset) AvailableChapterLocales() []foundation.NSLocale {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("availableChapterLocales"))
	return objc.ConvertSlice(rv, func(id objc.ID) foundation.NSLocale {
		return foundation.NSLocaleFromID(id)
	})
}

// An array of media characteristics for which a media selection option is
// available.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/availableMediaCharacteristicsWithMediaSelectionOptions
func (a AVAsset) AvailableMediaCharacteristicsWithMediaSelectionOptions() []string {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("availableMediaCharacteristicsWithMediaSelectionOptions"))
	return objc.ConvertSliceToStrings(rv)
}

// The metadata formats this asset contains.
//
// # Discussion
//
// Metadata formats may include ID3, iTunes metadata, and so on.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/availableMetadataFormats
func (a AVAsset) AvailableMetadataFormats() []string {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("availableMetadataFormats"))
	return objc.ConvertSliceToStrings(rv)
}

// A Boolean value that indicates whether you can extend the asset by
// fragments.
//
// # Discussion
//
// For QuickTime movie files and MPEG-4 files, the value is true if an `mvex`
// box is present in the `moov` box. For those types, the `mvex` box signals
// the possible presence of later `moof` boxes.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/canContainFragments
func (a AVAsset) CanContainFragments() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("canContainFragments"))
	return rv
}

// The metadata items an asset contains for common metadata identifiers that
// provide a value.
//
// # Discussion
//
// This property value is an array of metadata items, one for each metadata
// key from the common key space for which the asset has an available value.
// You can use the various class methods provided by [AVMetadataItem], such as
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredByIdentifier] or
// [AVMetadataItemClass.MetadataItemsFromArrayWithLocale] to filter the array
// to the specific items of interest.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/commonMetadata
func (a AVAsset) CommonMetadata() []AVMetadataItem {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("commonMetadata"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVMetadataItem {
		return AVMetadataItemFromID(id)
	})
}

// A Boolean value that indicates whether the asset is compatible with AirPlay
// Video.
//
// # Discussion
//
// This property value is true if you can play this asset’s content to an
// external AirPlay device, like an Apple TV.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/isCompatibleWithAirPlayVideo
func (a AVAsset) IsCompatibleWithAirPlayVideo() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isCompatibleWithAirPlayVideo"))
	return rv
}

// A Boolean value that indicates whether you can use the asset as a segment
// of a composition track.
//
// # Discussion
//
// This property value is true you can use the asset as a segment within an
// [AVCompositionTrack] object.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/isComposable
func (a AVAsset) IsComposable() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isComposable"))
	return rv
}

// A Boolean value that indicates whether at least one movie fragment extends
// the asset.
//
// # Discussion
//
// For QuickTime movie files and MPEG-4 files, the value is true if
// [AVAsset.CanContainFragments] is true and at least one `moof` box is
// present after the `moov` box.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/containsFragments
func (a AVAsset) ContainsFragments() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("containsFragments"))
	return rv
}

// A metadata item that indicates the asset’s creation date.
//
// # Discussion
//
// If the asset contains metadata that the framework can convert to an
// [NSDate], you can retrieve it from the metadata item using its
// [AVMetadataItem.DateValue] property. Otherwise, you retrieve it as a string
// by using the metadata item’s [AVMetadataItem.StringValue] property.
//
// This property value is `nil` if no creation date metadata exists.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/creationDate
//
// [NSDate]: https://developer.apple.com/documentation/Foundation/NSDate
func (a AVAsset) CreationDate() IAVMetadataItem {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("creationDate"))
	return AVMetadataItemFromID(objc.ID(rv))
}

// A time value that indicates the asset’s duration.
//
// # Discussion
//
// If you initialized the asset by passing the
// [AVURLAssetPreferPreciseDurationAndTimingKey] initialization option, this
// property value provides the asset’s precise duration; otherwise, it
// provides a best-available estimate. You can determine the value’s
// accuracy by querying the asset’s
// [AVAsset.ProvidesPreciseDurationAndTiming] property.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/duration
//
// [AVURLAssetPreferPreciseDurationAndTimingKey]: https://developer.apple.com/documentation/AVFoundation/AVURLAssetPreferPreciseDurationAndTimingKey
func (a AVAsset) Duration() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](a.ID, objc.Sel("duration"))
	return coremedia.CMTime(rv)
}

// A Boolean value that indicates whether you can export this asset using an
// export session.
//
// # Discussion
//
// This property value is true if you can export the asset using
// [AVAssetExportSession].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/isExportable
func (a AVAsset) IsExportable() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isExportable"))
	return rv
}

// A Boolean value that indicates whether the asset contains protected
// content.
//
// # Discussion
//
// Assets that contain protected content may not be playable without
// successful authorization, even if the value of its [AVAsset.Playable]
// property is true.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/hasProtectedContent
func (a AVAsset) HasProtectedContent() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("hasProtectedContent"))
	return rv
}

// The lyrics of the asset in a language suitable for the current locale.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/lyrics
func (a AVAsset) Lyrics() string {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("lyrics"))
	return foundation.NSStringFromID(rv).String()
}

// An array of metadata items for all metadata identifiers for which a value
// is available.
//
// # Discussion
//
// You can filter the metadata items by language using the
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredAndSortedAccordingToPreferredLanguages]
// method, or by identifier with the
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredByIdentifier] method.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/metadata
func (a AVAsset) Metadata() []AVMetadataItem {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("metadata"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVMetadataItem {
		return AVMetadataItemFromID(id)
	})
}

// A time value that indicates how closely playback follows the latest live
// stream content.
//
// # Discussion
//
// This property value is only valid when working with live streaming content.
// For non-live assets, this property value is [invalid].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/minimumTimeOffsetFromLive
//
// [invalid]: https://developer.apple.com/documentation/CoreMedia/CMTime/invalid
func (a AVAsset) MinimumTimeOffsetFromLive() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](a.ID, objc.Sel("minimumTimeOffsetFromLive"))
	return coremedia.CMTime(rv)
}

// The total duration of fragments that currently exist, or may exist in the
// future.
//
// # Discussion
//
// For QuickTime movie files and MPEG-4 files, the asset retrieves this value
// from the `mehd` box of the `mvex` box, if present. If no total fragment
// duration hint is available, the value of this property is [invalid].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/overallDurationHint
//
// [invalid]: https://developer.apple.com/documentation/CoreMedia/CMTime/invalid
func (a AVAsset) OverallDurationHint() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](a.ID, objc.Sel("overallDurationHint"))
	return coremedia.CMTime(rv)
}

// A Boolean value that indicates whether the asset has playable content.
//
// # Discussion
//
// This property value is true if you can use the asset to create an
// [AVPlayerItem].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/isPlayable
func (a AVAsset) IsPlayable() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isPlayable"))
	return rv
}

// The default media selections for this asset’s media selection groups.
//
// # Discussion
//
// Provides an instance of [AVMediaSelection] with the default selections for
// each of the assets media selection groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/preferredMediaSelection
func (a AVAsset) PreferredMediaSelection() IAVMediaSelection {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("preferredMediaSelection"))
	return AVMediaSelectionFromID(objc.ID(rv))
}

// The asset’s rate preference for playing its media.
//
// # Discussion
//
// This value is typically, but not always, 1.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/preferredRate
func (a AVAsset) PreferredRate() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("preferredRate"))
	return rv
}

// The asset’s transform preference to apply to its visual content during
// presentation or processing.
//
// # Discussion
//
// The value is typically, but not always, the identity transform.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/preferredTransform
func (a AVAsset) PreferredTransform() corefoundation.CGAffineTransform {
	rv := objc.Send[corefoundation.CGAffineTransform](a.ID, objc.Sel("preferredTransform"))
	return corefoundation.CGAffineTransform(rv)
}

// The asset’s volume preference for playing its audible media.
//
// # Discussion
//
// This value is typically, but not always, 1.0.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/preferredVolume
func (a AVAsset) PreferredVolume() float32 {
	rv := objc.Send[float32](a.ID, objc.Sel("preferredVolume"))
	return rv
}

// A Boolean value that indicates whether the asset provides precise duration
// and timing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/providesPreciseDurationAndTiming
func (a AVAsset) ProvidesPreciseDurationAndTiming() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("providesPreciseDurationAndTiming"))
	return rv
}

// A Boolean value that indicates whether you can extract the asset’s media
// data using an asset reader.
//
// # Discussion
//
// This property value is true if you can use [AVAssetReader] to extract the
// asset’s media data.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/isReadable
func (a AVAsset) IsReadable() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isReadable"))
	return rv
}

// The track groups an asset contains.
//
// # Discussion
//
// This value is an empty array if the asset has no track groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/trackGroups
func (a AVAsset) TrackGroups() []AVAssetTrackGroup {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("trackGroups"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVAssetTrackGroup {
		return AVAssetTrackGroupFromID(id)
	})
}

// The tracks an asset contains.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/tracks
func (a AVAsset) Tracks() []AVAssetTrack {
	rv := objc.Send[[]objc.ID](a.ID, objc.Sel("tracks"))
	return objc.ConvertSlice(rv, func(id objc.ID) AVAssetTrack {
		return AVAssetTrackFromID(id)
	})
}

// Protocol methods for AVAsynchronousKeyValueLoading

// LoadTrackWithTrackID is a synchronous wrapper around [AVAsset.LoadTrackWithTrackIDCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAsset) LoadTrackWithTrackID(ctx context.Context, trackID coremedia.CMPersistentTrackID) (*AVAssetTrack, error) {
	type result struct {
		val *AVAssetTrack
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
	a.LoadTrackWithTrackIDCompletionHandler(trackID, func(val *AVAssetTrack, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

// LoadTracksWithMediaType is a synchronous wrapper around [AVAsset.LoadTracksWithMediaTypeCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAsset) LoadTracksWithMediaType(ctx context.Context, mediaType AVMediaType) ([]AVAssetTrack, error) {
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
	a.LoadTracksWithMediaTypeCompletionHandler(mediaType, func(val *[]AVAssetTrack, err error) {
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

// LoadTracksWithMediaCharacteristic is a synchronous wrapper around [AVAsset.LoadTracksWithMediaCharacteristicCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAsset) LoadTracksWithMediaCharacteristic(ctx context.Context, mediaCharacteristic AVMediaCharacteristic) ([]AVAssetTrack, error) {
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
	a.LoadTracksWithMediaCharacteristicCompletionHandler(mediaCharacteristic, func(val *[]AVAssetTrack, err error) {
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

// FindUnusedTrackID is a synchronous wrapper around [AVAsset.FindUnusedTrackIDWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAsset) FindUnusedTrackID(ctx context.Context) (coremedia.CMPersistentTrackID, error) {
	type result struct {
		val coremedia.CMPersistentTrackID
		err error
	}
	done := objcresult.New(func(r *result) {
		if rel, ok := any(r.val).(interface{ Release() }); ok {
			rel.Release()
		}
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	a.FindUnusedTrackIDWithCompletionHandler(func(val coremedia.CMPersistentTrackID, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return *new(coremedia.CMPersistentTrackID), _err
	}
	return _res.val, _res.err
}

// LoadMetadataForFormat is a synchronous wrapper around [AVAsset.LoadMetadataForFormatCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAsset) LoadMetadataForFormat(ctx context.Context, format AVMetadataFormat) ([]AVMetadataItem, error) {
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

// LoadMediaSelectionGroupForMediaCharacteristic is a synchronous wrapper around [AVAsset.LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAsset) LoadMediaSelectionGroupForMediaCharacteristic(ctx context.Context, mediaCharacteristic AVMediaCharacteristic) (*AVMediaSelectionGroup, error) {
	type result struct {
		val *AVMediaSelectionGroup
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
	a.LoadMediaSelectionGroupForMediaCharacteristicCompletionHandler(mediaCharacteristic, func(val *AVMediaSelectionGroup, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

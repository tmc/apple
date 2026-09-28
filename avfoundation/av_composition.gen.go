// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVComposition] class.
var (
	_AVCompositionClass     AVCompositionClass
	_AVCompositionClassOnce sync.Once
)

func getAVCompositionClass() AVCompositionClass {
	_AVCompositionClassOnce.Do(func() {
		_AVCompositionClass = AVCompositionClass{class: objc.GetClass("AVComposition")}
	})
	return _AVCompositionClass
}

// GetAVCompositionClass returns the class object for AVComposition.
func GetAVCompositionClass() AVCompositionClass {
	return getAVCompositionClass()
}

type AVCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVCompositionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVCompositionClass) Alloc() AVComposition {
	rv := objc.Send[AVComposition](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that combines and arranges media from multiple assets into a
// single composite asset that you can play or process.
//
// # Overview
//
// A composition is a container for one or more tracks of media. Its tracks
// are instances of [AVCompositionTrack] that present media of a uniform type
// like audio or video. A track itself is a container for one or more segments
// of media, which are instances of [AVCompositionTrackSegment], a type that
// represents a region of media in the source track.
//
// # Accessing tracks
//
//   - [AVComposition.TrackWithTrackID]: Returns a track that contains the specified identifier.
//   - [AVComposition.TracksWithMediaType]: Returns tracks that contain media of a specified type.
//   - [AVComposition.TracksWithMediaCharacteristic]: Returns tracks that contain media of a specified characteristic.
//   - [AVComposition.UnusedTrackID]: Returns an identifier that no other tracks in the asset use.
//
// # Accessing metadata
//
//   - [AVComposition.MetadataForFormat]: Returns an array of metadata items from the container with the specified format.
//
// # Determining suitability
//
//   - [AVComposition.IsPlayable]: A Boolean value that indicates whether the asset has playable content.
//   - [AVComposition.IsReadable]: A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
//   - [AVComposition.IsExportable]: A Boolean value that indicates whether you can export this asset using an export session.
//   - [AVComposition.IsComposable]: A Boolean value that indicates whether you can use the asset as a segment of a composition track.
//   - [AVComposition.IsCompatibleWithAirPlayVideo]: A Boolean value that indicates whether the asset is compatible with AirPlay Video.
//
// # Accessing media selections
//
//   - [AVComposition.MediaSelectionGroupForMediaCharacteristic]: Returns a media selection group that contains one or more options with the specified media characteristic.
//
// # Accessing chapter metadata
//
//   - [AVComposition.ChapterMetadataGroupsBestMatchingPreferredLanguages]: Returns an array of chapters with a locale that best matches the list of preferred languages.
//   - [AVComposition.ChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeys]: Returns an array of chapters that contain the specified title locale and common keys.
//
// # Accessing initialization options
//
//   - [AVComposition.URLAssetInitializationOptions]: The options you used to create a composition.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition
type AVComposition struct {
	AVAsset
}

// AVCompositionFromID constructs a [AVComposition] from an objc.ID.
//
// An object that combines and arranges media from multiple assets into a
// single composite asset that you can play or process.
func AVCompositionFromID(id objc.ID) AVComposition {
	return AVComposition{AVAsset: AVAssetFromID(id)}
}

// NOTE: AVComposition adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVComposition] class.
//
// # Accessing tracks
//
//   - [IAVComposition.TrackWithTrackID]: Returns a track that contains the specified identifier.
//   - [IAVComposition.TracksWithMediaType]: Returns tracks that contain media of a specified type.
//   - [IAVComposition.TracksWithMediaCharacteristic]: Returns tracks that contain media of a specified characteristic.
//   - [IAVComposition.UnusedTrackID]: Returns an identifier that no other tracks in the asset use.
//
// # Accessing metadata
//
//   - [IAVComposition.MetadataForFormat]: Returns an array of metadata items from the container with the specified format.
//
// # Determining suitability
//
//   - [IAVComposition.IsPlayable]: A Boolean value that indicates whether the asset has playable content.
//   - [IAVComposition.IsReadable]: A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
//   - [IAVComposition.IsExportable]: A Boolean value that indicates whether you can export this asset using an export session.
//   - [IAVComposition.IsComposable]: A Boolean value that indicates whether you can use the asset as a segment of a composition track.
//   - [IAVComposition.IsCompatibleWithAirPlayVideo]: A Boolean value that indicates whether the asset is compatible with AirPlay Video.
//
// # Accessing media selections
//
//   - [IAVComposition.MediaSelectionGroupForMediaCharacteristic]: Returns a media selection group that contains one or more options with the specified media characteristic.
//
// # Accessing chapter metadata
//
//   - [IAVComposition.ChapterMetadataGroupsBestMatchingPreferredLanguages]: Returns an array of chapters with a locale that best matches the list of preferred languages.
//   - [IAVComposition.ChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeys]: Returns an array of chapters that contain the specified title locale and common keys.
//
// # Accessing initialization options
//
//   - [IAVComposition.URLAssetInitializationOptions]: The options you used to create a composition.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition
type IAVComposition interface {
	IAVAsset

	// Topic: Accessing tracks

	// Returns a track that contains the specified identifier.
	TrackWithTrackID(trackID coremedia.CMPersistentTrackID) IAVCompositionTrack
	// Returns tracks that contain media of a specified type.
	TracksWithMediaType(mediaType AVMediaType) []AVCompositionTrack
	// Returns tracks that contain media of a specified characteristic.
	TracksWithMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) []AVCompositionTrack
	// Returns an identifier that no other tracks in the asset use.
	UnusedTrackID() coremedia.CMPersistentTrackID

	// Topic: Accessing metadata

	// Returns an array of metadata items from the container with the specified format.
	MetadataForFormat(format AVMetadataFormat) []AVMetadataItem

	// Topic: Determining suitability

	// A Boolean value that indicates whether the asset has playable content.
	IsPlayable() bool
	// A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
	IsReadable() bool
	// A Boolean value that indicates whether you can export this asset using an export session.
	IsExportable() bool
	// A Boolean value that indicates whether you can use the asset as a segment of a composition track.
	IsComposable() bool
	// A Boolean value that indicates whether the asset is compatible with AirPlay Video.
	IsCompatibleWithAirPlayVideo() bool

	// Topic: Accessing media selections

	// Returns a media selection group that contains one or more options with the specified media characteristic.
	MediaSelectionGroupForMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) IAVMediaSelectionGroup

	// Topic: Accessing chapter metadata

	// Returns an array of chapters with a locale that best matches the list of preferred languages.
	ChapterMetadataGroupsBestMatchingPreferredLanguages(preferredLanguages []string) []AVTimedMetadataGroup
	// Returns an array of chapters that contain the specified title locale and common keys.
	ChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeys(locale foundation.NSLocale, commonKeys []string) []AVTimedMetadataGroup

	// Topic: Accessing initialization options

	// The options you used to create a composition.
	URLAssetInitializationOptions() foundation.INSDictionary
}

// Init initializes the instance.
func (c AVComposition) Init() AVComposition {
	rv := objc.Send[AVComposition](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c AVComposition) Autorelease() AVComposition {
	rv := objc.Send[AVComposition](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVComposition creates a new AVComposition instance.
func NewAVComposition() AVComposition {
	class := getAVCompositionClass()
	rv := objc.Send[AVComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVComposition] instead.
//
//go:fix inline
func NewComposition() AVComposition {
	return NewAVComposition()
}

// Creates an asset that models the media at the specified URL.
//
// URL: A URL to a local, remote, or HTTP Live Streaming media resource.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/init(url:)
func NewAVCompositionAssetWithURL(URL foundation.NSURL) AVComposition {
	rv := objc.Send[objc.ID](objc.ID(getAVCompositionClass().class), objc.Sel("assetWithURL:"), URL)
	return AVCompositionFromID(rv)
}

// Deprecated: Use [NewAVCompositionAssetWithURL] instead.
//
//go:fix inline
func NewCompositionAssetWithURL(URL foundation.NSURL) AVComposition {
	return NewAVCompositionAssetWithURL(URL)
}

// Returns a track that contains the specified identifier.
//
// trackID: The identifier of the track to retrieve.
//
// # Return Value
//
// A composition track, or `nil` if no track with the identifier exists.
//
// # Discussion
//
// Apple discourages using this method in iOS 15, tvOS 15, macOS 12, and
// watchOS 8 or later. Load a track asynchronously using
// [AVComposition.LoadTrackWithTrackIDCompletionHandler] instead.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/track(withTrackID:)
func (c AVComposition) TrackWithTrackID(trackID coremedia.CMPersistentTrackID) IAVCompositionTrack {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("trackWithTrackID:"), trackID)
	return AVCompositionTrackFromID(rv)
}

// Returns tracks that contain media of a specified type.
//
// mediaType: The media type of the tracks to return.
//
// # Return Value
//
// An array of tracks, which is empty if no tracks with the media type exist.
//
// # Discussion
//
// Apple discourages using this method in iOS 15, tvOS 15, macOS 12, and
// watchOS 8 or later. Load tracks asynchronously using
// [AVComposition.LoadTracksWithMediaTypeCompletionHandler] instead.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/tracks(withMediaType:)
func (c AVComposition) TracksWithMediaType(mediaType AVMediaType) []AVCompositionTrack {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("tracksWithMediaType:"), objc.String(string(mediaType)))
	return objc.ConvertSlice(rv, func(id objc.ID) AVCompositionTrack {
		return AVCompositionTrackFromID(id)
	})
}

// Returns tracks that contain media of a specified characteristic.
//
// mediaCharacteristic: The media characteristic of the tracks to return.
//
// # Return Value
//
// An array of tracks, which is empty if no tracks with the media
// characteristic exist.
//
// # Discussion
//
// Apple discourages using this method in iOS 15, tvOS 15, macOS 12, and
// watchOS 8 or later. Load tracks asynchronously using
// [AVComposition.LoadTracksWithMediaCharacteristicCompletionHandler] instead.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/tracks(withMediaCharacteristic:)
func (c AVComposition) TracksWithMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) []AVCompositionTrack {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("tracksWithMediaCharacteristic:"), objc.String(string(mediaCharacteristic)))
	return objc.ConvertSlice(rv, func(id objc.ID) AVCompositionTrack {
		return AVCompositionTrackFromID(id)
	})
}

// Returns an identifier that no other tracks in the asset use.
//
// # Return Value
//
// An unused [CMPersistentTrackID] value.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/unusedTrackID()
//
// [CMPersistentTrackID]: https://developer.apple.com/documentation/CoreMedia/CMPersistentTrackID
func (c AVComposition) UnusedTrackID() coremedia.CMPersistentTrackID {
	rv := objc.Send[coremedia.CMPersistentTrackID](c.ID, objc.Sel("unusedTrackID"))
	return coremedia.CMPersistentTrackID(rv)
}

// Returns an array of metadata items from the container with the specified
// format.
//
// format: The metadata format for which you want items.
//
// # Return Value
//
// An array of [AVMetadataItem] objects, one for each metadata item in the
// container of the specified format, or an empty array if there is no
// metadata for the specified format.
//
// # Discussion
//
// You can filter the array to the specific items of interest using the class
// methods provided by [AVMetadataItem], like
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredByIdentifier] or
// [AVMetadataItemClass.MetadataItemsFromArrayWithLocale].
//
// You can call this method without blocking the current thread after you’ve
// asynchronously loaded the [AVAsset.AvailableMetadataFormats] property.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/metadata(forFormat:)
func (c AVComposition) MetadataForFormat(format AVMetadataFormat) []AVMetadataItem {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("metadataForFormat:"), objc.String(string(format)))
	return objc.ConvertSlice(rv, func(id objc.ID) AVMetadataItem {
		return AVMetadataItemFromID(id)
	})
}

// Returns a media selection group that contains one or more options with the
// specified media characteristic.
//
// mediaCharacteristic: A media characteristic for which to obtain the available media selection
// options.
//
// Only [audible], [visual], and [legible] are currently supported.
//
// - Pass [audible] to return the group of available options for audio media
// in various languages and for various purposes, such as descriptive audio. -
// Pass [legible] to return the group of available options for subtitles in
// various languages and for various purposes. - Pass [visual] to return the
// group of available options for video media.
//
// # Return Value
//
// An [AVMediaSelectionGroup] that contains one or more options with the
// specified media characteristic, or `nil` if none could be found.
//
// # Discussion
//
// Use the filtering methods [AVMediaSelectionGroup] defines to filter the
// group’s options according to playability, locale, and additional media
// characteristics.
//
// You can call this method without blocking the current thread after you’ve
// asynchronously loaded the
// [AVAsset.AvailableMediaCharacteristicsWithMediaSelectionOptions] property.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/mediaSelectionGroup(forMediaCharacteristic:)
//
// [audible]: https://developer.apple.com/documentation/AVFoundation/AVMediaCharacteristic/audible
// [legible]: https://developer.apple.com/documentation/AVFoundation/AVMediaCharacteristic/legible
// [visual]: https://developer.apple.com/documentation/AVFoundation/AVMediaCharacteristic/visual
func (c AVComposition) MediaSelectionGroupForMediaCharacteristic(mediaCharacteristic AVMediaCharacteristic) IAVMediaSelectionGroup {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("mediaSelectionGroupForMediaCharacteristic:"), objc.String(string(mediaCharacteristic)))
	return AVMediaSelectionGroupFromID(rv)
}

// Returns an array of chapters with a locale that best matches the list of
// preferred languages.
//
// preferredLanguages: An array of BCP 47 language identifier strings. The order of the
// identifiers in the array reflects the preferred language order, with the
// most preferred language being first in the array. Typically, you pass the
// user’s preferred languages by retrieving this array from the
// [preferredLanguages] class method of [NSLocale].
//
// # Return Value
//
// An array of [AVTimedMetadataGroup] objects.
//
// # Discussion
//
// Each object in the returned array contains an [AVMetadataItem] object
// representing the chapter title. The time range property of the
// [AVTimedMetadataGroup] object is equal to the time range of the chapter
// title item.
//
// The metadata group contains all chapter metadata, including items with the
// common key [commonKeyArtwork], if such items are present. The system adds
// an [AVMetadataItem] with the specified common key to an existing
// [AVTimedMetadataGroup] object if the time range (timestamp and duration) of
// the metadata item and the metadata group overlap. The locale of such items
// don’t need to match the locale of the chapter titles.
//
// You can use the
// [AVMetadataItemClass.MetadataItemsFromArrayFilteredAndSortedAccordingToPreferredLanguages]
// method to further filter the metadata items in each group. You can also
// filter the returned items based on locale using the
// [AVMetadataItemClass.MetadataItemsFromArrayWithLocale] method.
//
// This method is callable without blocking the current thread after you’ve
// asynchronously loaded the [AVAsset.AvailableChapterLocales] property.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/chapterMetadataGroups(bestMatchingPreferredLanguages:)
//
// [NSLocale]: https://developer.apple.com/documentation/Foundation/NSLocale
// [preferredLanguages]: https://developer.apple.com/documentation/Foundation/NSLocale/preferredLanguages
// [commonKeyArtwork]: https://developer.apple.com/documentation/AVFoundation/AVMetadataKey/commonKeyArtwork
func (c AVComposition) ChapterMetadataGroupsBestMatchingPreferredLanguages(preferredLanguages []string) []AVTimedMetadataGroup {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("chapterMetadataGroupsBestMatchingPreferredLanguages:"), objectivec.StringSliceToNSArray(preferredLanguages))
	return objc.ConvertSlice(rv, func(id objc.ID) AVTimedMetadataGroup {
		return AVTimedMetadataGroupFromID(id)
	})
}

// Returns an array of chapters that contain the specified title locale and
// common keys.
//
// locale: The locale of the metadata items carrying chapter titles.
//
// commonKeys: An array of common keys of [AVMetadataItem] to include in the returned
// array. The framework currently only supports the [commonKeyArtwork] key.
//
// # Return Value
//
// An array of [AVTimedMetadataGroup] objects.
//
// # Discussion
//
// A metadata group contains an [AVMetadataItem] object that represents the
// chapter title, and a time range equal to the time range of the chapter
// title item.
//
// The system adds a metadata item with the specified common key to an
// existing [AVTimedMetadataGroup] object if the time range (timestamp and
// duration) of the metadata item and the metadata group overlap.
//
// The locale of items that don’t contain chapter titles doesn’t need to
// match the specified locale parameter. You can filter the returned items
// based on locale using
// [AVMetadataItemClass.MetadataItemsFromArrayWithLocale].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/chapterMetadataGroups(withTitleLocale:containingItemsWithCommonKeys:)
//
// [commonKeyArtwork]: https://developer.apple.com/documentation/AVFoundation/AVMetadataKey/commonKeyArtwork
func (c AVComposition) ChapterMetadataGroupsWithTitleLocaleContainingItemsWithCommonKeys(locale foundation.NSLocale, commonKeys []string) []AVTimedMetadataGroup {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("chapterMetadataGroupsWithTitleLocale:containingItemsWithCommonKeys:"), locale, objectivec.StringSliceToNSArray(commonKeys))
	return objc.ConvertSlice(rv, func(id objc.ID) AVTimedMetadataGroup {
		return AVTimedMetadataGroupFromID(id)
	})
}

// A Boolean value that indicates whether the asset has playable content.
//
// # Discussion
//
// This property value is true if you can use the composition to create an
// [AVPlayerItem].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/isPlayable
func (c AVComposition) IsPlayable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isPlayable"))
	return rv
}

// A Boolean value that indicates whether you can extract the asset’s media
// data using an asset reader.
//
// # Discussion
//
// This property value is true if you can use [AVAssetReader] to extract the
// composition’s media data.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/isReadable
func (c AVComposition) IsReadable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isReadable"))
	return rv
}

// A Boolean value that indicates whether you can export this asset using an
// export session.
//
// # Discussion
//
// This property value is true if you can export the composition using
// [AVAssetExportSession].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/isExportable
func (c AVComposition) IsExportable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isExportable"))
	return rv
}

// A Boolean value that indicates whether you can use the asset as a segment
// of a composition track.
//
// # Discussion
//
// This property value is true if you can use the composition as a segment
// within an [AVCompositionTrack] object.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/isComposable
func (c AVComposition) IsComposable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isComposable"))
	return rv
}

// A Boolean value that indicates whether the asset is compatible with AirPlay
// Video.
//
// # Discussion
//
// This property value is true if you can play this composition’s content to
// an external AirPlay device, like an Apple TV.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/isCompatibleWithAirPlayVideo
func (c AVComposition) IsCompatibleWithAirPlayVideo() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isCompatibleWithAirPlayVideo"))
	return rv
}

// The options you used to create a composition.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition/urlAssetInitializationOptions
func (c AVComposition) URLAssetInitializationOptions() foundation.INSDictionary {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("URLAssetInitializationOptions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

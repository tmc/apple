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

// The class instance for the [AVMutableMovie] class.
var (
	_AVMutableMovieClass     AVMutableMovieClass
	_AVMutableMovieClassOnce sync.Once
)

func getAVMutableMovieClass() AVMutableMovieClass {
	_AVMutableMovieClassOnce.Do(func() {
		_AVMutableMovieClass = AVMutableMovieClass{class: objc.GetClass("AVMutableMovie")}
	})
	return _AVMutableMovieClass
}

// GetAVMutableMovieClass returns the class object for AVMutableMovie.
func GetAVMutableMovieClass() AVMutableMovieClass {
	return getAVMutableMovieClass()
}

type AVMutableMovieClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableMovieClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableMovieClass) Alloc() AVMutableMovie {
	rv := objc.Send[AVMutableMovie](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable object that represents an audiovisual container that conforms to
// the QuickTime movie file format or a related format like MPEG-4.
//
// # Overview
//
// This class is a mutable subclass of [AVMovie] that provides methods that
// support movie editing. For example, you can use a mutable movie to copy
// media data from one track and paste it into another. You can also use this
// object to create track references from one track to another (for example,
// to set one track as a chapter track of another track). To perform editing
// operations on individual tracks, use the associated classes [AVMovieTrack]
// and [AVMutableMovieTrack].
//
// You use movie objects only when operating on format-specific features of a
// QuickTime or ISO base media file. You typically don’t use these classes
// to open and play QuickTime movie files or ISO base media files. Instead,
// you use [AVURLAsset] and [AVPlayerItem].
//
// When performing media insertions, a movie interleaves media data from
// tracks in the source asset to optimize the movie file for playback.
// However, performing a series of media insertions may result in a movie file
// that’s not optimally interleaved. You can optimize a movie file for
// playback by exporting it with an [AVAssetExportSession] object using the
// export preset [AVAssetExportPresetPassthrough], and setting the
// [AVAssetExportSession.ShouldOptimizeForNetworkUse] property value to true.
//
// # Creating a movie
//
//   - [AVMutableMovie.InitWithURLOptionsError]: Creates a mutable movie object from a movie header stored in a QuickTime movie file of ISO base media file.
//   - [AVMutableMovie.InitWithDataOptionsError]: Creates a mutable movie object from a movie stored in a data object.
//   - [AVMutableMovie.InitWithSettingsFromMovieOptionsError]: Creates a mutable movie object without tracks.
//
// # Configuring a movie
//
//   - [AVMutableMovie.IsModified]: A Boolean value that indicates whether the movie is in a modified state.
//   - [AVMutableMovie.SetModified]
//   - [AVMutableMovie.Timescale]: The time scale of the movie.
//   - [AVMutableMovie.SetTimescale]
//   - [AVMutableMovie.InterleavingPeriod]: A time period indicating the duration for interleaving runs of samples for each track.
//   - [AVMutableMovie.SetInterleavingPeriod]
//   - [AVMutableMovie.SetDefaultMediaDataStorage]: The default storage container for media data that you add to a movie.
//
// # Managing tracks
//
//   - [AVMutableMovie.MutableTrackCompatibleWithTrack]: Provides a reference to a track from a mutable movie into which you can insert any time range.
//   - [AVMutableMovie.AddMutableTrackWithMediaTypeCopySettingsFromTrackOptions]: Adds an empty track to the target movie.
//   - [AVMutableMovie.AddMutableTracksCopyingSettingsFromTracksOptions]: Adds one or more empty tracks to the target movie and copies the track settings from the source tracks.
//   - [AVMutableMovie.RemoveTrack]: Removes the specified track from the target movie.
//
// # Managing time ranges
//
//   - [AVMutableMovie.InsertEmptyTimeRange]: Adds an empty time range to a movie.
//   - [AVMutableMovie.InsertTimeRangeOfAssetAtTimeCopySampleDataError]: Inserts all of the tracks in a specified time range of an asset into a movie.
//   - [AVMutableMovie.ScaleTimeRangeToDuration]: Changes the duration of a time range in a movie.
//   - [AVMutableMovie.RemoveTimeRange]: Removes the specified time range from a movie.
//
// # Accessing metadata
//
//   - [AVMutableMovie.SetMetadata]: An array of metadata items for all metadata identifiers for which a value is available.
//
// # Determining suitability
//
//   - [AVMutableMovie.IsPlayable]: A Boolean value that indicates whether the asset has playable content.
//   - [AVMutableMovie.IsReadable]: A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
//   - [AVMutableMovie.IsExportable]: A Boolean value that indicates whether you can export this asset using an export session.
//   - [AVMutableMovie.IsComposable]: A Boolean value that indicates whether you can use the asset as a segment of a composition track.
//   - [AVMutableMovie.IsCompatibleWithAirPlayVideo]: A Boolean value that indicates whether the asset is compatible with AirPlay Video.
//
// # Inspecting preferences
//
//   - [AVMutableMovie.SetPreferredRate]: The asset’s rate preference for playing its media.
//   - [AVMutableMovie.SetPreferredVolume]: The asset’s volume preference for playing its audible media.
//   - [AVMutableMovie.SetPreferredTransform]: The asset’s transform preference to apply to its visual content during presentation or processing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie
//
// [AVAssetExportPresetPassthrough]: https://developer.apple.com/documentation/AVFoundation/AVAssetExportPresetPassthrough
type AVMutableMovie struct {
	AVMovie
}

// AVMutableMovieFromID constructs a [AVMutableMovie] from an objc.ID.
//
// A mutable object that represents an audiovisual container that conforms to
// the QuickTime movie file format or a related format like MPEG-4.
func AVMutableMovieFromID(id objc.ID) AVMutableMovie {
	return AVMutableMovie{AVMovie: AVMovieFromID(id)}
}

// NOTE: AVMutableMovie adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableMovie] class.
//
// # Creating a movie
//
//   - [IAVMutableMovie.InitWithURLOptionsError]: Creates a mutable movie object from a movie header stored in a QuickTime movie file of ISO base media file.
//   - [IAVMutableMovie.InitWithDataOptionsError]: Creates a mutable movie object from a movie stored in a data object.
//   - [IAVMutableMovie.InitWithSettingsFromMovieOptionsError]: Creates a mutable movie object without tracks.
//
// # Configuring a movie
//
//   - [IAVMutableMovie.IsModified]: A Boolean value that indicates whether the movie is in a modified state.
//   - [IAVMutableMovie.SetModified]
//   - [IAVMutableMovie.Timescale]: The time scale of the movie.
//   - [IAVMutableMovie.SetTimescale]
//   - [IAVMutableMovie.InterleavingPeriod]: A time period indicating the duration for interleaving runs of samples for each track.
//   - [IAVMutableMovie.SetInterleavingPeriod]
//   - [IAVMutableMovie.SetDefaultMediaDataStorage]: The default storage container for media data that you add to a movie.
//
// # Managing tracks
//
//   - [IAVMutableMovie.MutableTrackCompatibleWithTrack]: Provides a reference to a track from a mutable movie into which you can insert any time range.
//   - [IAVMutableMovie.AddMutableTrackWithMediaTypeCopySettingsFromTrackOptions]: Adds an empty track to the target movie.
//   - [IAVMutableMovie.AddMutableTracksCopyingSettingsFromTracksOptions]: Adds one or more empty tracks to the target movie and copies the track settings from the source tracks.
//   - [IAVMutableMovie.RemoveTrack]: Removes the specified track from the target movie.
//
// # Managing time ranges
//
//   - [IAVMutableMovie.InsertEmptyTimeRange]: Adds an empty time range to a movie.
//   - [IAVMutableMovie.InsertTimeRangeOfAssetAtTimeCopySampleDataError]: Inserts all of the tracks in a specified time range of an asset into a movie.
//   - [IAVMutableMovie.ScaleTimeRangeToDuration]: Changes the duration of a time range in a movie.
//   - [IAVMutableMovie.RemoveTimeRange]: Removes the specified time range from a movie.
//
// # Accessing metadata
//
//   - [IAVMutableMovie.SetMetadata]: An array of metadata items for all metadata identifiers for which a value is available.
//
// # Determining suitability
//
//   - [IAVMutableMovie.IsPlayable]: A Boolean value that indicates whether the asset has playable content.
//   - [IAVMutableMovie.IsReadable]: A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
//   - [IAVMutableMovie.IsExportable]: A Boolean value that indicates whether you can export this asset using an export session.
//   - [IAVMutableMovie.IsComposable]: A Boolean value that indicates whether you can use the asset as a segment of a composition track.
//   - [IAVMutableMovie.IsCompatibleWithAirPlayVideo]: A Boolean value that indicates whether the asset is compatible with AirPlay Video.
//
// # Inspecting preferences
//
//   - [IAVMutableMovie.SetPreferredRate]: The asset’s rate preference for playing its media.
//   - [IAVMutableMovie.SetPreferredVolume]: The asset’s volume preference for playing its audible media.
//   - [IAVMutableMovie.SetPreferredTransform]: The asset’s transform preference to apply to its visual content during presentation or processing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie
type IAVMutableMovie interface {
	IAVMovie

	// Topic: Creating a movie

	// Creates a mutable movie object from a movie header stored in a QuickTime movie file of ISO base media file.
	InitWithURLOptionsError(URL foundation.NSURL, options foundation.INSDictionary) (AVMutableMovie, error)
	// Creates a mutable movie object from a movie stored in a data object.
	InitWithDataOptionsError(data foundation.NSData, options foundation.INSDictionary) (AVMutableMovie, error)
	// Creates a mutable movie object without tracks.
	InitWithSettingsFromMovieOptionsError(movie IAVMovie, options foundation.INSDictionary) (AVMutableMovie, error)

	// Topic: Configuring a movie

	// A Boolean value that indicates whether the movie is in a modified state.
	IsModified() bool
	SetModified(value bool)
	// The time scale of the movie.
	Timescale() coremedia.CMTimeScale
	SetTimescale(value coremedia.CMTimeScale)
	// A time period indicating the duration for interleaving runs of samples for each track.
	InterleavingPeriod() coremedia.CMTime
	SetInterleavingPeriod(value coremedia.CMTime)
	// The default storage container for media data that you add to a movie.
	SetDefaultMediaDataStorage(value IAVMediaDataStorage)

	// Topic: Managing tracks

	// Provides a reference to a track from a mutable movie into which you can insert any time range.
	MutableTrackCompatibleWithTrack(track IAVAssetTrack) IAVMutableMovieTrack
	// Adds an empty track to the target movie.
	AddMutableTrackWithMediaTypeCopySettingsFromTrackOptions(mediaType AVMediaType, track IAVAssetTrack, options foundation.INSDictionary) IAVMutableMovieTrack
	// Adds one or more empty tracks to the target movie and copies the track settings from the source tracks.
	AddMutableTracksCopyingSettingsFromTracksOptions(existingTracks []AVAssetTrack, options foundation.INSDictionary) []AVMutableMovieTrack
	// Removes the specified track from the target movie.
	RemoveTrack(track IAVMovieTrack)

	// Topic: Managing time ranges

	// Adds an empty time range to a movie.
	InsertEmptyTimeRange(timeRange coremedia.CMTimeRange)
	// Inserts all of the tracks in a specified time range of an asset into a movie.
	InsertTimeRangeOfAssetAtTimeCopySampleDataError(timeRange coremedia.CMTimeRange, asset IAVAsset, startTime coremedia.CMTime, copySampleData bool) (bool, error)
	// Changes the duration of a time range in a movie.
	ScaleTimeRangeToDuration(timeRange coremedia.CMTimeRange, duration coremedia.CMTime)
	// Removes the specified time range from a movie.
	RemoveTimeRange(timeRange coremedia.CMTimeRange)

	// Topic: Accessing metadata

	// An array of metadata items for all metadata identifiers for which a value is available.
	SetMetadata(value []AVMetadataItem)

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

	// Topic: Inspecting preferences

	// The asset’s rate preference for playing its media.
	SetPreferredRate(value float32)
	// The asset’s volume preference for playing its audible media.
	SetPreferredVolume(value float32)
	// The asset’s transform preference to apply to its visual content during presentation or processing.
	SetPreferredTransform(value corefoundation.CGAffineTransform)
}

// Init initializes the instance.
func (m AVMutableMovie) Init() AVMutableMovie {
	rv := objc.Send[AVMutableMovie](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableMovie) Autorelease() AVMutableMovie {
	rv := objc.Send[AVMutableMovie](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableMovie creates a new AVMutableMovie instance.
func NewAVMutableMovie() AVMutableMovie {
	class := getAVMutableMovieClass()
	rv := objc.Send[AVMutableMovie](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVMutableMovie instead.
var NewMutableMovie = NewAVMutableMovie

// Creates an asset that models the media at the specified URL.
//
// URL: A URL to a local, remote, or HTTP Live Streaming media resource.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/init(url:)
func NewAVMutableMovieAssetWithURL(URL foundation.NSURL) AVMutableMovie {
	rv := objc.Send[objc.ID](objc.ID(getAVMutableMovieClass().class), objc.Sel("assetWithURL:"), URL)
	return AVMutableMovieFromID(rv)
}

// Deprecated: use NewAVMutableMovieAssetWithURL instead.
var NewMutableMovieAssetWithURL = NewAVMutableMovieAssetWithURL

// Creates a movie object from a movie file’s data.
//
// data: A data object that contains a movie header.
//
// options: A dictionary of options to use to initialize the movie.
//
// # Discussion
//
// Use this method to create movies from movie headers that aren’t stored in
// files, which can include movies that the pasteboard contains.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMovie/init(data:options:)
func NewAVMutableMovieWithDataOptions(data foundation.NSData, options foundation.INSDictionary) AVMutableMovie {
	instance := getAVMutableMovieClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:options:"), data, options)
	return AVMutableMovieFromID(rv)
}

// Deprecated: use NewAVMutableMovieWithDataOptions instead.
var NewMutableMovieWithDataOptions = NewAVMutableMovieWithDataOptions

// Creates a mutable movie object from a movie stored in a data object.
//
// data: An [NSData] object that contains a movie header.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// Use this method to create movies from movie headers that are not stored in
// files, which can include movies on the pasteboard.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/init(data:options:error:)
func NewAVMutableMovieWithDataOptionsError(data foundation.NSData, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	instance := getAVMutableMovieClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:options:error:"), data, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AVMutableMovie{}, objc.ErrInitFailed
	}
	return AVMutableMovieFromID(rv), nil
}

// Deprecated: use NewAVMutableMovieWithDataOptionsError instead.
var NewMutableMovieWithDataOptionsError = NewAVMutableMovieWithDataOptionsError

// Creates a mutable movie object without tracks.
//
// movie: A movie object that contains settings from an existing movie.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/init(settingsFrom:options:)
func NewAVMutableMovieWithSettingsFromMovieOptionsError(movie IAVMovie, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	instance := getAVMutableMovieClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSettingsFromMovie:options:error:"), movie, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AVMutableMovie{}, objc.ErrInitFailed
	}
	return AVMutableMovieFromID(rv), nil
}

// Deprecated: use NewAVMutableMovieWithSettingsFromMovieOptionsError instead.
var NewMutableMovieWithSettingsFromMovieOptionsError = NewAVMutableMovieWithSettingsFromMovieOptionsError

// Creates a movie object from a movie header stored in a QuickTime movie file
// of ISO base media file.
//
// URL: A URL that points to a file containing a movie header.
//
// options: A dictionary of options to use to initialize the movie.
//
// # Discussion
//
// Upon creation, the values of the [AVMovie.DefaultMediaDataStorage] property
// and any associated [AVMovieTrack.MediaDataStorage] properties are `nil`.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMovie/init(url:options:)
func NewAVMutableMovieWithURLOptions(URL foundation.NSURL, options foundation.INSDictionary) AVMutableMovie {
	instance := getAVMutableMovieClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURL:options:"), URL, options)
	return AVMutableMovieFromID(rv)
}

// Deprecated: use NewAVMutableMovieWithURLOptions instead.
var NewMutableMovieWithURLOptions = NewAVMutableMovieWithURLOptions

// Creates a mutable movie object from a movie header stored in a QuickTime
// movie file of ISO base media file.
//
// URL: The URL that points to a file containing a movie header.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/init(url:options:error:)
func NewAVMutableMovieWithURLOptionsError(URL foundation.NSURL, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	instance := getAVMutableMovieClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURL:options:error:"), URL, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AVMutableMovie{}, objc.ErrInitFailed
	}
	return AVMutableMovieFromID(rv), nil
}

// Deprecated: use NewAVMutableMovieWithURLOptionsError instead.
var NewMutableMovieWithURLOptionsError = NewAVMutableMovieWithURLOptionsError

// Creates a mutable movie object from a movie header stored in a QuickTime
// movie file of ISO base media file.
//
// URL: The URL that points to a file containing a movie header.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/init(url:options:error:)
func (m AVMutableMovie) InitWithURLOptionsError(URL foundation.NSURL, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](m.ID, objc.Sel("initWithURL:options:error:"), URL, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVMutableMovieFromID(rv), nil

}

// Creates a mutable movie object from a movie stored in a data object.
//
// data: An [NSData] object that contains a movie header.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// Use this method to create movies from movie headers that are not stored in
// files, which can include movies on the pasteboard.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/init(data:options:error:)
func (m AVMutableMovie) InitWithDataOptionsError(data foundation.NSData, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](m.ID, objc.Sel("initWithData:options:error:"), data, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVMutableMovieFromID(rv), nil

}

// Creates a mutable movie object without tracks.
//
// movie: A movie object that contains settings from an existing movie.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/init(settingsFrom:options:)
func (m AVMutableMovie) InitWithSettingsFromMovieOptionsError(movie IAVMovie, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](m.ID, objc.Sel("initWithSettingsFromMovie:options:error:"), movie, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVMutableMovieFromID(rv), nil

}

// Provides a reference to a track from a mutable movie into which you can
// insert any time range.
//
// track: The [AVAssetTrack] containing the desired time range.
//
// # Return Value
//
// An [AVMutableMovieTrack] object that can accommodate the time range
// insertion. Returns nil when no track is available.
//
// # Discussion
//
// Keep the number of tracks in a movie to a minimum, corresponding to the
// number of tracks for which media data must be presented in parallel. If
// media data of the same type is presented serially, even from multiple
// assets, a single track of that media type should be used. This method can
// help the client to identify an existing target track for an insertion.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/mutableTrack(compatibleWith:)
func (m AVMutableMovie) MutableTrackCompatibleWithTrack(track IAVAssetTrack) IAVMutableMovieTrack {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("mutableTrackCompatibleWithTrack:"), track)
	return AVMutableMovieTrackFromID(rv)
}

// Adds an empty track to the target movie.
//
// mediaType: The media type for the new track.
//
// track: An [AVAssetTrack] containing the desired track settings to be transferred.
// Set to `nil` to create a track with default settings.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An [AVMutableMovieTrack] object.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/addMutableTrack(withMediaType:copySettingsFrom:options:)
func (m AVMutableMovie) AddMutableTrackWithMediaTypeCopySettingsFromTrackOptions(mediaType AVMediaType, track IAVAssetTrack, options foundation.INSDictionary) IAVMutableMovieTrack {
	rv := objc.Send[objc.ID](m.ID, objc.Sel("addMutableTrackWithMediaType:copySettingsFromTrack:options:"), objc.String(string(mediaType)), track, options)
	return AVMutableMovieTrackFromID(rv)
}

// Adds one or more empty tracks to the target movie and copies the track
// settings from the source tracks.
//
// existingTracks: An array of asset tracks to be added.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// # Return Value
//
// An array of [AVMutableMovieTrack] objects. The index of a track in this
// array is the same as the index of its source track in the `existingTracks`
// array.
//
// # Discussion
//
// Properties involving pairs of tracks,such as track references, are copied
// from the source tracks to the target tracks.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/addMutableTracksCopyingSettings(from:options:)
func (m AVMutableMovie) AddMutableTracksCopyingSettingsFromTracksOptions(existingTracks []AVAssetTrack, options foundation.INSDictionary) []AVMutableMovieTrack {
	rv := objc.Send[[]objc.ID](m.ID, objc.Sel("addMutableTracksCopyingSettingsFromTracks:options:"), objectivec.IObjectSliceToNSArray(existingTracks), options)
	return objc.ConvertSlice(rv, func(id objc.ID) AVMutableMovieTrack {
		return AVMutableMovieTrackFromID(id)
	})
}

// Removes the specified track from the target movie.
//
// track: The movie to be removed.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/removeTrack(_:)
func (m AVMutableMovie) RemoveTrack(track IAVMovieTrack) {
	objc.Send[struct{}](m.ID, objc.Sel("removeTrack:"), track)
}

// Adds an empty time range to a movie.
//
// timeRange: The time range to be made empty.
//
// # Discussion
//
// You can’t add empty time ranges to the end of a movie.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/insertEmptyTimeRange(_:)
func (m AVMutableMovie) InsertEmptyTimeRange(timeRange coremedia.CMTimeRange) {
	objc.Send[struct{}](m.ID, objc.Sel("insertEmptyTimeRange:"), timeRange)
}

// Inserts all of the tracks in a specified time range of an asset into a
// movie.
//
// timeRange: The time range of the asset to be inserted.
//
// asset: An [AVAsset] object indicating the source of the inserted media. This value
// can’t be `nil`.
//
// startTime: The time in the target movie at which the media is to be inserted.
//
// copySampleData: A Boolean value that indicates whether sample data is to be copied from the
// source to the destination during edits.
//
// # Discussion
//
// This method may add new tracks to the target movie to ensure that all
// tracks of the asset are represented in the inserted time range.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/insertTimeRange(_:of:at:copySampleData:)
func (m AVMutableMovie) InsertTimeRangeOfAssetAtTimeCopySampleDataError(timeRange coremedia.CMTimeRange, asset IAVAsset, startTime coremedia.CMTime, copySampleData bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](m.ID, objc.Sel("insertTimeRange:ofAsset:atTime:copySampleData:error:"), timeRange, asset, startTime, copySampleData, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("insertTimeRange:ofAsset:atTime:copySampleData:error: returned NO with nil NSError")
	}
	return rv, nil

}

// Changes the duration of a time range in a movie.
//
// timeRange: The time range to be changed.
//
// duration: The new duration for the time range.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/scale(_:toDuration:)
func (m AVMutableMovie) ScaleTimeRangeToDuration(timeRange coremedia.CMTimeRange, duration coremedia.CMTime) {
	objc.Send[struct{}](m.ID, objc.Sel("scaleTimeRange:toDuration:"), timeRange, duration)
}

// Removes the specified time range from a movie.
//
// timeRange: The time range to be removed.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/removeTimeRange(_:)
func (m AVMutableMovie) RemoveTimeRange(timeRange coremedia.CMTimeRange) {
	objc.Send[struct{}](m.ID, objc.Sel("removeTimeRange:"), timeRange)
}

// Returns a new mutable movie object from a movie stored in a data object.
//
// data: An [NSData] object that contains a movie header.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// outError: A description of the error that occurred. Default value is `nil`.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// Use this method to create movies from movie headers that are not stored in
// files, which can include movies on the pasteboard.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/movieWithData:options:error:
func (_AVMutableMovieClass AVMutableMovieClass) MovieWithDataOptionsError(data foundation.NSData, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_AVMutableMovieClass.class), objc.Sel("movieWithData:options:error:"), data, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVMutableMovieFromID(rv), nil

}

// Returns a new mutable movie object without tracks.
//
// movie: An [AVMovie] object containing settings from an existing movie.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// outError: A description of the error that occurred. Default value is `nil`.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/movieWithSettingsFromMovie:options:error:
func (_AVMutableMovieClass AVMutableMovieClass) MovieWithSettingsFromMovieOptionsError(movie IAVMovie, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_AVMutableMovieClass.class), objc.Sel("movieWithSettingsFromMovie:options:error:"), movie, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVMutableMovieFromID(rv), nil

}

// Returns a new mutable movie object from a movie header stored in a
// QuickTime movie file of ISO base media file.
//
// URL: The URL that points to a file containing a movie header.
//
// options: A dictionary that contains key for specifying the movie object
// initialization. Currently, no keys are defined.
//
// outError: A description of the error that occurred. Default value is `nil`.
//
// # Return Value
//
// An [AVMutableMovie] object.
//
// # Discussion
//
// On initialization, the [AVMutableMovie.DefaultMediaDataStorage] property
// and any associated [AVMutableMovieTrack.MediaDataStorage] properties are
// set to `nil`. To create an [AVMutableMovie] from a file and then append
// sample buffers to any of its tracks, you must first set one of these
// properties to indicate where the sample data should be written.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/movieWithURL:options:error:
func (_AVMutableMovieClass AVMutableMovieClass) MovieWithURLOptionsError(URL foundation.NSURL, options foundation.INSDictionary) (AVMutableMovie, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(_AVMutableMovieClass.class), objc.Sel("movieWithURL:options:error:"), URL, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AVMutableMovie{}, foundation.NSErrorFrom(errorPtr)
	}
	return AVMutableMovieFromID(rv), nil

}

// A Boolean value that indicates whether the movie is in a modified state.
//
// # Discussion
//
// The value is true if you’ve modified the movie since you created it,
// saved it, or had its modified state cleared.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/isModified
func (m AVMutableMovie) IsModified() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isModified"))
	return rv
}
func (m AVMutableMovie) SetModified(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setModified:"), value)
}

// The time scale of the movie.
//
// # Discussion
//
// The default movie time scale is `600`. In certain cases, you may want to
// set this to a different value. For example, a movie that contains a single
// audio track should set the movie time scale to the media time scale of that
// track. Set the value of this property on a new empty movie before you
// perform any edits on it.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/timescale
func (m AVMutableMovie) Timescale() coremedia.CMTimeScale {
	rv := objc.Send[coremedia.CMTimeScale](m.ID, objc.Sel("timescale"))
	return coremedia.CMTimeScale(rv)
}
func (m AVMutableMovie) SetTimescale(value coremedia.CMTimeScale) {
	objc.Send[struct{}](m.ID, objc.Sel("setTimescale:"), value)
}

// A time period indicating the duration for interleaving runs of samples for
// each track.
//
// # Discussion
//
// Default value is `0.5` seconds.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/interleavingPeriod
func (m AVMutableMovie) InterleavingPeriod() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](m.ID, objc.Sel("interleavingPeriod"))
	return coremedia.CMTime(rv)
}
func (m AVMutableMovie) SetInterleavingPeriod(value coremedia.CMTime) {
	objc.Send[struct{}](m.ID, objc.Sel("setInterleavingPeriod:"), value)
}

// SetDefaultMediaDataStorage sets the defaultMediaDataStorage property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/defaultMediaDataStorage
func (m AVMutableMovie) SetDefaultMediaDataStorage(value IAVMediaDataStorage) {
	objc.Send[struct{}](m.ID, objc.Sel("setDefaultMediaDataStorage:"), value)
}

// SetMetadata sets the metadata property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/metadata
func (m AVMutableMovie) SetMetadata(value []AVMetadataItem) {
	objc.Send[struct{}](m.ID, objc.Sel("setMetadata:"), objectivec.IObjectSliceToNSArray(value))
}

// A Boolean value that indicates whether the asset has playable content.
//
// # Discussion
//
// This property value is true if you can use the movie to create an
// [AVPlayerItem].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/isPlayable
func (m AVMutableMovie) IsPlayable() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isPlayable"))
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/isReadable
func (m AVMutableMovie) IsReadable() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isReadable"))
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/isExportable
func (m AVMutableMovie) IsExportable() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isExportable"))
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/isComposable
func (m AVMutableMovie) IsComposable() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isComposable"))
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
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/isCompatibleWithAirPlayVideo
func (m AVMutableMovie) IsCompatibleWithAirPlayVideo() bool {
	rv := objc.Send[bool](m.ID, objc.Sel("isCompatibleWithAirPlayVideo"))
	return rv
}

// SetPreferredRate sets the preferredRate property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/preferredRate
func (m AVMutableMovie) SetPreferredRate(value float32) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredRate:"), value)
}

// SetPreferredVolume sets the preferredVolume property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/preferredVolume
func (m AVMutableMovie) SetPreferredVolume(value float32) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredVolume:"), value)
}

// SetPreferredTransform sets the preferredTransform property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovie/preferredTransform
func (m AVMutableMovie) SetPreferredTransform(value corefoundation.CGAffineTransform) {
	objc.Send[struct{}](m.ID, objc.Sel("setPreferredTransform:"), value)
}

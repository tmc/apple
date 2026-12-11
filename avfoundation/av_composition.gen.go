// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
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
// # Determining suitability
//
//   - [AVComposition.IsPlayable]: A Boolean value that indicates whether the asset has playable content.
//   - [AVComposition.IsReadable]: A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
//   - [AVComposition.IsExportable]: A Boolean value that indicates whether you can export this asset using an export session.
//   - [AVComposition.IsComposable]: A Boolean value that indicates whether you can use the asset as a segment of a composition track.
//   - [AVComposition.IsCompatibleWithAirPlayVideo]: A Boolean value that indicates whether the asset is compatible with AirPlay Video.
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
// # Determining suitability
//
//   - [IAVComposition.IsPlayable]: A Boolean value that indicates whether the asset has playable content.
//   - [IAVComposition.IsReadable]: A Boolean value that indicates whether you can extract the asset’s media data using an asset reader.
//   - [IAVComposition.IsExportable]: A Boolean value that indicates whether you can export this asset using an export session.
//   - [IAVComposition.IsComposable]: A Boolean value that indicates whether you can use the asset as a segment of a composition track.
//   - [IAVComposition.IsCompatibleWithAirPlayVideo]: A Boolean value that indicates whether the asset is compatible with AirPlay Video.
//
// # Accessing initialization options
//
//   - [IAVComposition.URLAssetInitializationOptions]: The options you used to create a composition.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVComposition
type IAVComposition interface {
	IAVAsset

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

// Deprecated: use NewAVComposition instead.
var NewComposition = NewAVComposition

// Creates an asset that models the media at the specified URL.
//
// URL: A URL to a local, remote, or HTTP Live Streaming media resource.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsset/init(url:)
func NewAVCompositionAssetWithURL(URL foundation.NSURL) AVComposition {
	rv := objc.Send[objc.ID](objc.ID(getAVCompositionClass().class), objc.Sel("assetWithURL:"), URL)
	return AVCompositionFromID(rv)
}

// Deprecated: use NewAVCompositionAssetWithURL instead.
var NewCompositionAssetWithURL = NewAVCompositionAssetWithURL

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

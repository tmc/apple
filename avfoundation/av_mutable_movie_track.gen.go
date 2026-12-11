// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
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
// # Accessing media chunks
//
//   - [AVMutableMovieTrack.PreferredMediaChunkAlignment]: The boundary for media chunk alignment for file types that support media chunk alignment.
//   - [AVMutableMovieTrack.SetPreferredMediaChunkAlignment]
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
//   - [AVMutableMovieTrack.SampleReferenceBaseURL]: The base URL for sample references.
//   - [AVMutableMovieTrack.SetSampleReferenceBaseURL]
//
// # Accessing track information
//
//   - [AVMutableMovieTrack.IsPlayable]: A Boolean value that indicates whether the track is playable in the current environment.
//   - [AVMutableMovieTrack.IsDecodable]: A Boolean value that indicates whether the track is decodable in the current environment.
//   - [AVMutableMovieTrack.IsSelfContained]: A Boolean value that indicates whether this track references sample data only within its container file.
//   - [AVMutableMovieTrack.HasProtectedContent]: A Boolean value that indicates whether a track contains protected content.
//
// # Accessing temporal information
//
//   - [AVMutableMovieTrack.Timescale]: The time scale for tracks that contain the `moov` atom.
//   - [AVMutableMovieTrack.SetTimescale]
//
// # Accessing visual characteristics
//
//   - [AVMutableMovieTrack.Layer]: The layer level for the visual media of the track.
//   - [AVMutableMovieTrack.SetLayer]
//   - [AVMutableMovieTrack.CleanApertureDimensions]: The clean aperture dimension of the track.
//   - [AVMutableMovieTrack.SetCleanApertureDimensions]
//   - [AVMutableMovieTrack.ProductionApertureDimensions]: The production aperture dimensions of the track.
//   - [AVMutableMovieTrack.SetProductionApertureDimensions]
//   - [AVMutableMovieTrack.EncodedPixelsDimensions]: The encoded pixels dimensions of the track.
//   - [AVMutableMovieTrack.SetEncodedPixelsDimensions]
//
// # Managing track associations
//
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
// # Accessing media chunks
//
//   - [IAVMutableMovieTrack.PreferredMediaChunkAlignment]: The boundary for media chunk alignment for file types that support media chunk alignment.
//   - [IAVMutableMovieTrack.SetPreferredMediaChunkAlignment]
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
//   - [IAVMutableMovieTrack.SampleReferenceBaseURL]: The base URL for sample references.
//   - [IAVMutableMovieTrack.SetSampleReferenceBaseURL]
//
// # Accessing track information
//
//   - [IAVMutableMovieTrack.IsPlayable]: A Boolean value that indicates whether the track is playable in the current environment.
//   - [IAVMutableMovieTrack.IsDecodable]: A Boolean value that indicates whether the track is decodable in the current environment.
//   - [IAVMutableMovieTrack.IsSelfContained]: A Boolean value that indicates whether this track references sample data only within its container file.
//   - [IAVMutableMovieTrack.HasProtectedContent]: A Boolean value that indicates whether a track contains protected content.
//
// # Accessing temporal information
//
//   - [IAVMutableMovieTrack.Timescale]: The time scale for tracks that contain the `moov` atom.
//   - [IAVMutableMovieTrack.SetTimescale]
//
// # Accessing visual characteristics
//
//   - [IAVMutableMovieTrack.Layer]: The layer level for the visual media of the track.
//   - [IAVMutableMovieTrack.SetLayer]
//   - [IAVMutableMovieTrack.CleanApertureDimensions]: The clean aperture dimension of the track.
//   - [IAVMutableMovieTrack.SetCleanApertureDimensions]
//   - [IAVMutableMovieTrack.ProductionApertureDimensions]: The production aperture dimensions of the track.
//   - [IAVMutableMovieTrack.SetProductionApertureDimensions]
//   - [IAVMutableMovieTrack.EncodedPixelsDimensions]: The encoded pixels dimensions of the track.
//   - [IAVMutableMovieTrack.SetEncodedPixelsDimensions]
//
// # Managing track associations
//
//   - [IAVMutableMovieTrack.AddTrackAssociationToTrackType]: Creates a specific type of track association between two tracks.
//   - [IAVMutableMovieTrack.RemoveTrackAssociationToTrackType]: Removes a specific type of track association between two tracks.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableMovieTrack
type IAVMutableMovieTrack interface {
	IAVMovieTrack

	// Topic: Accessing media chunks

	// The boundary for media chunk alignment for file types that support media chunk alignment.
	PreferredMediaChunkAlignment() int
	SetPreferredMediaChunkAlignment(value int)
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
	// The base URL for sample references.
	SampleReferenceBaseURL() foundation.NSURL
	SetSampleReferenceBaseURL(value foundation.NSURL)

	// Topic: Accessing track information

	// A Boolean value that indicates whether the track is playable in the current environment.
	IsPlayable() bool
	// A Boolean value that indicates whether the track is decodable in the current environment.
	IsDecodable() bool
	// A Boolean value that indicates whether this track references sample data only within its container file.
	IsSelfContained() bool
	// A Boolean value that indicates whether a track contains protected content.
	HasProtectedContent() bool

	// Topic: Accessing temporal information

	// The time scale for tracks that contain the `moov` atom.
	Timescale() coremedia.CMTimeScale
	SetTimescale(value coremedia.CMTimeScale)

	// Topic: Accessing visual characteristics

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

	// Topic: Managing track associations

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

// Deprecated: use NewAVMutableMovieTrack instead.
var NewMutableMovieTrack = NewAVMutableMovieTrack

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

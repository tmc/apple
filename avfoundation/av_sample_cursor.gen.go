// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVSampleCursor] class.
var (
	_AVSampleCursorClass     AVSampleCursorClass
	_AVSampleCursorClassOnce sync.Once
)

func getAVSampleCursorClass() AVSampleCursorClass {
	_AVSampleCursorClassOnce.Do(func() {
		_AVSampleCursorClass = AVSampleCursorClass{class: objc.GetClass("AVSampleCursor")}
	})
	return _AVSampleCursorClass
}

// GetAVSampleCursorClass returns the class object for AVSampleCursor.
func GetAVSampleCursorClass() AVSampleCursorClass {
	return getAVSampleCursorClass()
}

type AVSampleCursorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVSampleCursorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVSampleCursorClass) Alloc() AVSampleCursor {
	rv := objc.Send[AVSampleCursor](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that provides information about the media sample at the
// cursor’s current position.
//
// # Overview
//
// You position a sample cursor at a specific media sample in a sequence of
// samples contained in a higher-level object, like an [AVAssetTrack]. You can
// move it to a new position in that sequence either backwards or forwards,
// either in decode order or in presentation order. You can also request
// moving it according to a count of samples or a delta in time.
//
// Use a sample cursor to get information about the media sample such as its
// duration, timestamps, dependency information, and so on. You can also use
// them to synchronously to perform I/O in order to load media data of one or
// more media samples into memory.
//
// # Navigating samples
//
//   - [AVSampleCursor.StepInDecodeOrderByCount]: Moves the cursor a given number of samples in decode order.
//   - [AVSampleCursor.StepInPresentationOrderByCount]: Moves the cursor a given number of samples in presentation order.
//
// # Getting sample information
//
//   - [AVSampleCursor.CurrentChunkStorageURL]: The URL of the storage container of the current sample and other samples to load in the same operation as a chunk.
//   - [AVSampleCursor.CurrentSampleIndexInChunk]: The index of the current sample within the chunk to which it belongs.
//   - [AVSampleCursor.CopyCurrentSampleFormatDescription]: Returns the format description of the sample at the cursor’s current position.
//   - [AVSampleCursor.CurrentSampleDependencyAttachments]: A dictionary of dependency-related sample buffer attachments.
//
// # Accessing samples
//
//   - [AVSampleCursor.SamplesWithEarlierDecodeTimeStampsMayHaveLaterPresentationTimeStampsThanCursor]: Determines whether a sample earlier in decode order can have a presentation timestamp later than that of the specified sample cursor.
//   - [AVSampleCursor.SamplesWithLaterDecodeTimeStampsMayHaveEarlierPresentationTimeStampsThanCursor]: Determines whether a sample later in decode order can have a presentation timestamp earlier than that of the specified sample cursor.
//   - [AVSampleCursor.SamplesRequiredForDecoderRefresh]: The number of samples prior to the current sample, in decode order, the decoder requires to achieve a coherent output at the current decode time.
//
// # Comparing sample cursors
//
//   - [AVSampleCursor.ComparePositionInDecodeOrderWithPositionOfCursor]: Compares the relative positions of two sample cursors and returns their relative positions.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor
type AVSampleCursor struct {
	objectivec.Object
}

// AVSampleCursorFromID constructs a [AVSampleCursor] from an objc.ID.
//
// An object that provides information about the media sample at the
// cursor’s current position.
func AVSampleCursorFromID(id objc.ID) AVSampleCursor {
	return AVSampleCursor{objectivec.Object{ID: id}}
}

// NOTE: AVSampleCursor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVSampleCursor] class.
//
// # Navigating samples
//
//   - [IAVSampleCursor.StepInDecodeOrderByCount]: Moves the cursor a given number of samples in decode order.
//   - [IAVSampleCursor.StepInPresentationOrderByCount]: Moves the cursor a given number of samples in presentation order.
//
// # Getting sample information
//
//   - [IAVSampleCursor.CurrentChunkStorageURL]: The URL of the storage container of the current sample and other samples to load in the same operation as a chunk.
//   - [IAVSampleCursor.CurrentSampleIndexInChunk]: The index of the current sample within the chunk to which it belongs.
//   - [IAVSampleCursor.CopyCurrentSampleFormatDescription]: Returns the format description of the sample at the cursor’s current position.
//   - [IAVSampleCursor.CurrentSampleDependencyAttachments]: A dictionary of dependency-related sample buffer attachments.
//
// # Accessing samples
//
//   - [IAVSampleCursor.SamplesWithEarlierDecodeTimeStampsMayHaveLaterPresentationTimeStampsThanCursor]: Determines whether a sample earlier in decode order can have a presentation timestamp later than that of the specified sample cursor.
//   - [IAVSampleCursor.SamplesWithLaterDecodeTimeStampsMayHaveEarlierPresentationTimeStampsThanCursor]: Determines whether a sample later in decode order can have a presentation timestamp earlier than that of the specified sample cursor.
//   - [IAVSampleCursor.SamplesRequiredForDecoderRefresh]: The number of samples prior to the current sample, in decode order, the decoder requires to achieve a coherent output at the current decode time.
//
// # Comparing sample cursors
//
//   - [IAVSampleCursor.ComparePositionInDecodeOrderWithPositionOfCursor]: Compares the relative positions of two sample cursors and returns their relative positions.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor
type IAVSampleCursor interface {
	objectivec.IObject

	// Topic: Navigating samples

	// Moves the cursor a given number of samples in decode order.
	StepInDecodeOrderByCount(stepCount int64) int64
	// Moves the cursor a given number of samples in presentation order.
	StepInPresentationOrderByCount(stepCount int64) int64

	// Topic: Getting sample information

	// The URL of the storage container of the current sample and other samples to load in the same operation as a chunk.
	CurrentChunkStorageURL() foundation.NSURL
	// The index of the current sample within the chunk to which it belongs.
	CurrentSampleIndexInChunk() int64
	// Returns the format description of the sample at the cursor’s current position.
	CopyCurrentSampleFormatDescription() coremedia.CMFormatDescriptionRef
	// A dictionary of dependency-related sample buffer attachments.
	CurrentSampleDependencyAttachments() foundation.INSDictionary

	// Topic: Accessing samples

	// Determines whether a sample earlier in decode order can have a presentation timestamp later than that of the specified sample cursor.
	SamplesWithEarlierDecodeTimeStampsMayHaveLaterPresentationTimeStampsThanCursor(cursor IAVSampleCursor) bool
	// Determines whether a sample later in decode order can have a presentation timestamp earlier than that of the specified sample cursor.
	SamplesWithLaterDecodeTimeStampsMayHaveEarlierPresentationTimeStampsThanCursor(cursor IAVSampleCursor) bool
	// The number of samples prior to the current sample, in decode order, the decoder requires to achieve a coherent output at the current decode time.
	SamplesRequiredForDecoderRefresh() int

	// Topic: Comparing sample cursors

	// Compares the relative positions of two sample cursors and returns their relative positions.
	ComparePositionInDecodeOrderWithPositionOfCursor(cursor IAVSampleCursor) foundation.ComparisonResult
}

// Init initializes the instance.
func (s AVSampleCursor) Init() AVSampleCursor {
	rv := objc.Send[AVSampleCursor](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s AVSampleCursor) Autorelease() AVSampleCursor {
	rv := objc.Send[AVSampleCursor](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVSampleCursor creates a new AVSampleCursor instance.
func NewAVSampleCursor() AVSampleCursor {
	class := getAVSampleCursorClass()
	rv := objc.Send[AVSampleCursor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVSampleCursor instead.
var NewSampleCursor = NewAVSampleCursor

// Moves the cursor a given number of samples in decode order.
//
// stepCount: The number of samples to move across. If positive, step forward this many
// samples. If negative, step backward this many samples.
//
// # Return Value
//
// The number of samples the cursor traversed. If the cursor reaches the
// beginning or the end of the sample sequence before the requested number of
// samples was traversed, the absolute value of the result will be less than
// the absolute value of the specified step count.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/stepInDecodeOrder(byCount:)
func (s AVSampleCursor) StepInDecodeOrderByCount(stepCount int64) int64 {
	rv := objc.Send[int64](s.ID, objc.Sel("stepInDecodeOrderByCount:"), stepCount)
	return rv
}

// Moves the cursor a given number of samples in presentation order.
//
// stepCount: The number of samples to move across. If positive, step forward this many
// samples. If negative, step backward this many samples.
//
// # Return Value
//
// The number of samples the cursor traversed. If the cursor reaches the
// beginning or the end of the sample sequence before the requested number of
// samples was traversed, the absolute value of the result will be less than
// the absolute value of the specified step count.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/stepInPresentationOrder(byCount:)
func (s AVSampleCursor) StepInPresentationOrderByCount(stepCount int64) int64 {
	rv := objc.Send[int64](s.ID, objc.Sel("stepInPresentationOrderByCount:"), stepCount)
	return rv
}

// Returns the format description of the sample at the cursor’s current
// position.
//
// # Return Value
//
// The current sample’s format description.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/copyCurrentSampleFormatDescription()
func (s AVSampleCursor) CopyCurrentSampleFormatDescription() coremedia.CMFormatDescriptionRef {
	rv := objc.Send[coremedia.CMFormatDescriptionRef](s.ID, objc.Sel("copyCurrentSampleFormatDescription"))
	return coremedia.CMFormatDescriptionRef(rv)
}

// Determines whether a sample earlier in decode order can have a presentation
// timestamp later than that of the specified sample cursor.
//
// cursor: An instance of [AVSampleCursor] with which to test the sample reordering
// boundary.
//
// # Return Value
//
// true if it’s possible for any sample earlier in decode order than the
// sample at the position of the receiver can have a presentation timestamp
// later than that of the specified sample cursor; otherwise, false.
//
// # Discussion
//
// Undefined results occur if this cursor and the passed in cursor reference
// different sequences of samples, such as when they’re created by different
// instances of [AVAssetTrack].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/maySamplesWithEarlierDecodeTimeStampsHavePresentationTimeStamps(laterThan:)
func (s AVSampleCursor) SamplesWithEarlierDecodeTimeStampsMayHaveLaterPresentationTimeStampsThanCursor(cursor IAVSampleCursor) bool {
	rv := objc.Send[bool](s.ID, objc.Sel("samplesWithEarlierDecodeTimeStampsMayHaveLaterPresentationTimeStampsThanCursor:"), cursor)
	return rv
}

// Determines whether a sample later in decode order can have a presentation
// timestamp earlier than that of the specified sample cursor.
//
// cursor: An instance of [AVSampleCursor] with which to test the sample reordering
// boundary.
//
// # Return Value
//
// true if it’s possible for any sample later in decode order than the
// sample at the position of the receiver can have a presentation timestamp
// earlier than that of the specified sample cursor; otherwise, false.
//
// # Discussion
//
// Undefined results occur if this cursor and the passed in cursor reference
// different sequences of samples, such as when they’re created by different
// instances of [AVAssetTrack].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/maySamplesWithLaterDecodeTimeStampsHavePresentationTimeStamps(earlierThan:)
func (s AVSampleCursor) SamplesWithLaterDecodeTimeStampsMayHaveEarlierPresentationTimeStampsThanCursor(cursor IAVSampleCursor) bool {
	rv := objc.Send[bool](s.ID, objc.Sel("samplesWithLaterDecodeTimeStampsMayHaveEarlierPresentationTimeStampsThanCursor:"), cursor)
	return rv
}

// Compares the relative positions of two sample cursors and returns their
// relative positions.
//
// cursor: An instance of [AVSampleCursor] with which to compare positions.
//
// # Return Value
//
// Returns a comparison result that indicates of this cursor points at a
// sample before, the same as, or after the sample pointed to by the specified
// cursor.
//
// # Discussion
//
// Undefined results occur if this cursor and the passed in cursor reference
// different sequences of samples, such as when they’re created by different
// instances of [AVAssetTrack].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/comparePositionInDecodeOrder(withPositionOf:)
func (s AVSampleCursor) ComparePositionInDecodeOrderWithPositionOfCursor(cursor IAVSampleCursor) foundation.ComparisonResult {
	rv := objc.Send[foundation.NSComparisonResult](s.ID, objc.Sel("comparePositionInDecodeOrderWithPositionOfCursor:"), cursor)
	return foundation.ComparisonResult(rv)
}

// The URL of the storage container of the current sample and other samples to
// load in the same operation as a chunk.
//
// # Discussion
//
// When this property is `nil`, the storage location of the chunk is the URL
// of the sample cursor’s track’s asset, if it has one.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/currentChunkStorageURL
func (s AVSampleCursor) CurrentChunkStorageURL() foundation.NSURL {
	rv := objc.Send[objc.ID](s.ID, objc.Sel("currentChunkStorageURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// The index of the current sample within the chunk to which it belongs.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/currentSampleIndexInChunk
func (s AVSampleCursor) CurrentSampleIndexInChunk() int64 {
	rv := objc.Send[int64](s.ID, objc.Sel("currentSampleIndexInChunk"))
	return rv
}

// A dictionary of dependency-related sample buffer attachments.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/currentSampleDependencyAttachments
func (s AVSampleCursor) CurrentSampleDependencyAttachments() foundation.INSDictionary {
	rv := objc.Send[objc.ID](s.ID, objc.Sel("currentSampleDependencyAttachments"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// The number of samples prior to the current sample, in decode order, the
// decoder requires to achieve a coherent output at the current decode time.
//
// # Discussion
//
// This property value is 0 when the decoder doesn’t require samples for
// refresh or when the track doesn’t contain this information.
//
// Some sample sequences don’t indicate sample dependencies and instead
// indicate to decode a specific sample with all available accuracy. The
// system must decode samples in decode order before decoding the specific
// sample.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVSampleCursor/samplesRequiredForDecoderRefresh
func (s AVSampleCursor) SamplesRequiredForDecoderRefresh() int {
	rv := objc.Send[int](s.ID, objc.Sel("samplesRequiredForDecoderRefresh"))
	return rv
}

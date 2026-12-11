// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVTimedMetadataGroup] class.
var (
	_AVTimedMetadataGroupClass     AVTimedMetadataGroupClass
	_AVTimedMetadataGroupClassOnce sync.Once
)

func getAVTimedMetadataGroupClass() AVTimedMetadataGroupClass {
	_AVTimedMetadataGroupClassOnce.Do(func() {
		_AVTimedMetadataGroupClass = AVTimedMetadataGroupClass{class: objc.GetClass("AVTimedMetadataGroup")}
	})
	return _AVTimedMetadataGroupClass
}

// GetAVTimedMetadataGroupClass returns the class object for AVTimedMetadataGroup.
func GetAVTimedMetadataGroupClass() AVTimedMetadataGroupClass {
	return getAVTimedMetadataGroupClass()
}

type AVTimedMetadataGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVTimedMetadataGroupClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVTimedMetadataGroupClass) Alloc() AVTimedMetadataGroup {
	rv := objc.Send[AVTimedMetadataGroup](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A collection of metadata items that are valid for use during a specific
// time range.
//
// # Overview
//
// For example, [AVTimedMetadataGroups] are used to represent chapters,
// optionally containing metadata items for chapter titles and chapter images.
//
// # Creating a format description
//
//   - [AVTimedMetadataGroup.CopyFormatDescription]: Creates a format description based on the receiver’s items.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVTimedMetadataGroup
type AVTimedMetadataGroup struct {
	AVMetadataGroup
}

// AVTimedMetadataGroupFromID constructs a [AVTimedMetadataGroup] from an objc.ID.
//
// A collection of metadata items that are valid for use during a specific
// time range.
func AVTimedMetadataGroupFromID(id objc.ID) AVTimedMetadataGroup {
	return AVTimedMetadataGroup{AVMetadataGroup: AVMetadataGroupFromID(id)}
}

// NOTE: AVTimedMetadataGroup adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVTimedMetadataGroup] class.
//
// # Creating a format description
//
//   - [IAVTimedMetadataGroup.CopyFormatDescription]: Creates a format description based on the receiver’s items.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVTimedMetadataGroup
type IAVTimedMetadataGroup interface {
	IAVMetadataGroup

	// Topic: Creating a format description

	// Creates a format description based on the receiver’s items.
	CopyFormatDescription() coremedia.CMMetadataFormatDescriptionRef
}

// Init initializes the instance.
func (t AVTimedMetadataGroup) Init() AVTimedMetadataGroup {
	rv := objc.Send[AVTimedMetadataGroup](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t AVTimedMetadataGroup) Autorelease() AVTimedMetadataGroup {
	rv := objc.Send[AVTimedMetadataGroup](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVTimedMetadataGroup creates a new AVTimedMetadataGroup instance.
func NewAVTimedMetadataGroup() AVTimedMetadataGroup {
	class := getAVTimedMetadataGroupClass()
	rv := objc.Send[AVTimedMetadataGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVTimedMetadataGroup instead.
var NewTimedMetadataGroup = NewAVTimedMetadataGroup

// sampleBuffer: A CMSampleBuffer with media type kCMMediaType_Metadata.
//
// # Return Value
//
// An instance of AVTimedMetadataGroup.
//
// # Discussion
//
// Initializes an instance of AVTimedMetadataGroup with a sample buffer.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVTimedMetadataGroup/init(sampleBuffer:)-bjuo
func NewAVTimedMetadataGroupWithSampleBuffer(sampleBuffer coremedia.CMSampleBufferRef) AVTimedMetadataGroup {
	instance := getAVTimedMetadataGroupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSampleBuffer:"), sampleBuffer)
	return AVTimedMetadataGroupFromID(rv)
}

// Deprecated: use NewAVTimedMetadataGroupWithSampleBuffer instead.
var NewTimedMetadataGroupWithSampleBuffer = NewAVTimedMetadataGroupWithSampleBuffer

// Creates a format description based on the receiver’s items.
//
// # Return Value
//
// An instance of [CMMetadataFormatDescription] sufficient to describe the
// contents of all the items referenced by the object.
//
// # Discussion
//
// The returned format description is suitable for use as the format hint
// parameter when creating an instance of [AVAssetWriterInput].
//
// Each item referenced by the receiver must carry a non-`nil` value for its
// `dataType` property. An exception will be thrown if any item does not have
// a data type.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVTimedMetadataGroup/copyFormatDescription()
//
// [CMMetadataFormatDescription]: https://developer.apple.com/documentation/CoreMedia/CMMetadataFormatDescription
func (t AVTimedMetadataGroup) CopyFormatDescription() coremedia.CMMetadataFormatDescriptionRef {
	rv := objc.Send[coremedia.CMMetadataFormatDescriptionRef](t.ID, objc.Sel("copyFormatDescription"))
	return coremedia.CMMetadataFormatDescriptionRef(rv)
}

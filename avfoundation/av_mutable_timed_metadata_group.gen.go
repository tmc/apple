// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVMutableTimedMetadataGroup] class.
var (
	_AVMutableTimedMetadataGroupClass     AVMutableTimedMetadataGroupClass
	_AVMutableTimedMetadataGroupClassOnce sync.Once
)

func getAVMutableTimedMetadataGroupClass() AVMutableTimedMetadataGroupClass {
	_AVMutableTimedMetadataGroupClassOnce.Do(func() {
		_AVMutableTimedMetadataGroupClass = AVMutableTimedMetadataGroupClass{class: objc.GetClass("AVMutableTimedMetadataGroup")}
	})
	return _AVMutableTimedMetadataGroupClass
}

// GetAVMutableTimedMetadataGroupClass returns the class object for AVMutableTimedMetadataGroup.
func GetAVMutableTimedMetadataGroupClass() AVMutableTimedMetadataGroupClass {
	return getAVMutableTimedMetadataGroupClass()
}

type AVMutableTimedMetadataGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVMutableTimedMetadataGroupClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVMutableTimedMetadataGroupClass) Alloc() AVMutableTimedMetadataGroup {
	rv := objc.Send[AVMutableTimedMetadataGroup](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A mutable collection of metadata items that are valid for use during a
// specific time range.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableTimedMetadataGroup
type AVMutableTimedMetadataGroup struct {
	AVTimedMetadataGroup
}

// AVMutableTimedMetadataGroupFromID constructs a [AVMutableTimedMetadataGroup] from an objc.ID.
//
// A mutable collection of metadata items that are valid for use during a
// specific time range.
func AVMutableTimedMetadataGroupFromID(id objc.ID) AVMutableTimedMetadataGroup {
	return AVMutableTimedMetadataGroup{AVTimedMetadataGroup: AVTimedMetadataGroupFromID(id)}
}

// NOTE: AVMutableTimedMetadataGroup adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVMutableTimedMetadataGroup] class.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMutableTimedMetadataGroup
type IAVMutableTimedMetadataGroup interface {
	IAVTimedMetadataGroup
}

// Init initializes the instance.
func (m AVMutableTimedMetadataGroup) Init() AVMutableTimedMetadataGroup {
	rv := objc.Send[AVMutableTimedMetadataGroup](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m AVMutableTimedMetadataGroup) Autorelease() AVMutableTimedMetadataGroup {
	rv := objc.Send[AVMutableTimedMetadataGroup](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVMutableTimedMetadataGroup creates a new AVMutableTimedMetadataGroup instance.
func NewAVMutableTimedMetadataGroup() AVMutableTimedMetadataGroup {
	class := getAVMutableTimedMetadataGroupClass()
	rv := objc.Send[AVMutableTimedMetadataGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVMutableTimedMetadataGroup instead.
var NewMutableTimedMetadataGroup = NewAVMutableTimedMetadataGroup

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
func NewAVMutableTimedMetadataGroupWithSampleBuffer(sampleBuffer coremedia.CMSampleBufferRef) AVMutableTimedMetadataGroup {
	instance := getAVMutableTimedMetadataGroupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSampleBuffer:"), sampleBuffer)
	return AVMutableTimedMetadataGroupFromID(rv)
}

// Deprecated: use NewAVMutableTimedMetadataGroupWithSampleBuffer instead.
var NewMutableTimedMetadataGroupWithSampleBuffer = NewAVMutableTimedMetadataGroupWithSampleBuffer

// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVPlannedSegmentConfiguration] class.
var (
	_AVPlannedSegmentConfigurationClass     AVPlannedSegmentConfigurationClass
	_AVPlannedSegmentConfigurationClassOnce sync.Once
)

func getAVPlannedSegmentConfigurationClass() AVPlannedSegmentConfigurationClass {
	_AVPlannedSegmentConfigurationClassOnce.Do(func() {
		_AVPlannedSegmentConfigurationClass = AVPlannedSegmentConfigurationClass{class: objc.GetClass("AVPlannedSegmentConfiguration")}
	})
	return _AVPlannedSegmentConfigurationClass
}

// GetAVPlannedSegmentConfigurationClass returns the class object for AVPlannedSegmentConfiguration.
func GetAVPlannedSegmentConfigurationClass() AVPlannedSegmentConfigurationClass {
	return getAVPlannedSegmentConfigurationClass()
}

type AVPlannedSegmentConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVPlannedSegmentConfigurationClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVPlannedSegmentConfigurationClass) Alloc() AVPlannedSegmentConfiguration {
	rv := objc.Send[AVPlannedSegmentConfiguration](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// AVPlannedSegmentConfiguration describes the requirements for a planned
// segment in an incremental writing session executed by the
// AVAssetWritingPlanner. Subclasses of this type that are used from Swift
// must fulfill the requirements of a Sendable type.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlannedSegmentConfiguration
type AVPlannedSegmentConfiguration struct {
	objectivec.Object
}

// AVPlannedSegmentConfigurationFromID constructs a [AVPlannedSegmentConfiguration] from an objc.ID.
//
// AVPlannedSegmentConfiguration describes the requirements for a planned
// segment in an incremental writing session executed by the
// AVAssetWritingPlanner. Subclasses of this type that are used from Swift
// must fulfill the requirements of a Sendable type.
func AVPlannedSegmentConfigurationFromID(id objc.ID) AVPlannedSegmentConfiguration {
	return AVPlannedSegmentConfiguration{objectivec.Object{ID: id}}
}

// NOTE: AVPlannedSegmentConfiguration adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVPlannedSegmentConfiguration] class.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVPlannedSegmentConfiguration
type IAVPlannedSegmentConfiguration interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p AVPlannedSegmentConfiguration) Init() AVPlannedSegmentConfiguration {
	rv := objc.Send[AVPlannedSegmentConfiguration](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p AVPlannedSegmentConfiguration) Autorelease() AVPlannedSegmentConfiguration {
	rv := objc.Send[AVPlannedSegmentConfiguration](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVPlannedSegmentConfiguration creates a new AVPlannedSegmentConfiguration instance.
func NewAVPlannedSegmentConfiguration() AVPlannedSegmentConfiguration {
	class := getAVPlannedSegmentConfigurationClass()
	rv := objc.Send[AVPlannedSegmentConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewAVPlannedSegmentConfiguration instead.
var NewPlannedSegmentConfiguration = NewAVPlannedSegmentConfiguration

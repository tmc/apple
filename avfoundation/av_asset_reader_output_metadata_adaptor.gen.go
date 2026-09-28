// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetReaderOutputMetadataAdaptor] class.
var (
	_AVAssetReaderOutputMetadataAdaptorClass     AVAssetReaderOutputMetadataAdaptorClass
	_AVAssetReaderOutputMetadataAdaptorClassOnce sync.Once
)

func getAVAssetReaderOutputMetadataAdaptorClass() AVAssetReaderOutputMetadataAdaptorClass {
	_AVAssetReaderOutputMetadataAdaptorClassOnce.Do(func() {
		_AVAssetReaderOutputMetadataAdaptorClass = AVAssetReaderOutputMetadataAdaptorClass{class: objc.GetClass("AVAssetReaderOutputMetadataAdaptor")}
	})
	return _AVAssetReaderOutputMetadataAdaptorClass
}

// GetAVAssetReaderOutputMetadataAdaptorClass returns the class object for AVAssetReaderOutputMetadataAdaptor.
func GetAVAssetReaderOutputMetadataAdaptorClass() AVAssetReaderOutputMetadataAdaptorClass {
	return getAVAssetReaderOutputMetadataAdaptorClass()
}

type AVAssetReaderOutputMetadataAdaptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetReaderOutputMetadataAdaptorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetReaderOutputMetadataAdaptorClass) Alloc() AVAssetReaderOutputMetadataAdaptor {
	rv := objc.Send[AVAssetReaderOutputMetadataAdaptor](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that creates timed metadata group objects for an asset track.
//
// # Inspecting the track output
//
//   - [AVAssetReaderOutputMetadataAdaptor.AssetReaderTrackOutput]: The asset reader track output that provides the timed metadata groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputMetadataAdaptor
type AVAssetReaderOutputMetadataAdaptor struct {
	objectivec.Object
}

// AVAssetReaderOutputMetadataAdaptorFromID constructs a [AVAssetReaderOutputMetadataAdaptor] from an objc.ID.
//
// An object that creates timed metadata group objects for an asset track.
func AVAssetReaderOutputMetadataAdaptorFromID(id objc.ID) AVAssetReaderOutputMetadataAdaptor {
	return AVAssetReaderOutputMetadataAdaptor{objectivec.Object{ID: id}}
}

// NOTE: AVAssetReaderOutputMetadataAdaptor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetReaderOutputMetadataAdaptor] class.
//
// # Inspecting the track output
//
//   - [IAVAssetReaderOutputMetadataAdaptor.AssetReaderTrackOutput]: The asset reader track output that provides the timed metadata groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputMetadataAdaptor
type IAVAssetReaderOutputMetadataAdaptor interface {
	objectivec.IObject

	// Topic: Inspecting the track output

	// The asset reader track output that provides the timed metadata groups.
	AssetReaderTrackOutput() IAVAssetReaderTrackOutput
}

// Init initializes the instance.
func (a AVAssetReaderOutputMetadataAdaptor) Init() AVAssetReaderOutputMetadataAdaptor {
	rv := objc.Send[AVAssetReaderOutputMetadataAdaptor](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetReaderOutputMetadataAdaptor) Autorelease() AVAssetReaderOutputMetadataAdaptor {
	rv := objc.Send[AVAssetReaderOutputMetadataAdaptor](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetReaderOutputMetadataAdaptor creates a new AVAssetReaderOutputMetadataAdaptor instance.
func NewAVAssetReaderOutputMetadataAdaptor() AVAssetReaderOutputMetadataAdaptor {
	class := getAVAssetReaderOutputMetadataAdaptorClass()
	rv := objc.Send[AVAssetReaderOutputMetadataAdaptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetReaderOutputMetadataAdaptor] instead.
//
//go:fix inline
func NewAssetReaderOutputMetadataAdaptor() AVAssetReaderOutputMetadataAdaptor {
	return NewAVAssetReaderOutputMetadataAdaptor()
}

// Creates an object that reads timed metadata groups from an asset reader
// output.
//
// trackOutput: A track output that vends sample buffers that contain metadata.
//
// # Discussion
//
// You can only create an adaptor with a track output that vends metadata, and
// that isn’t associated with another adaptor instance. Likewise, you can
// only create an adaptor with a track output whose asset reader hasn’t
// started reading.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputMetadataAdaptor/init(assetReaderTrackOutput:)
func NewAVAssetReaderOutputMetadataAdaptorWithAssetReaderTrackOutput(trackOutput IAVAssetReaderTrackOutput) AVAssetReaderOutputMetadataAdaptor {
	instance := getAVAssetReaderOutputMetadataAdaptorClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithAssetReaderTrackOutput:"), trackOutput)
	return AVAssetReaderOutputMetadataAdaptorFromID(rv)
}

// Deprecated: Use [NewAVAssetReaderOutputMetadataAdaptorWithAssetReaderTrackOutput] instead.
//
//go:fix inline
func NewAssetReaderOutputMetadataAdaptorWithAssetReaderTrackOutput(trackOutput IAVAssetReaderTrackOutput) AVAssetReaderOutputMetadataAdaptor {
	return NewAVAssetReaderOutputMetadataAdaptorWithAssetReaderTrackOutput(trackOutput)
}

// Returns a new object that reads timed metadata groups from an asset reader
// output.
//
// trackOutput: A track output that vends sample buffers that contain metadata.
//
// # Return Value
//
// A metadata adaptor object.
//
// # Discussion
//
// You can only create an adaptor with a track output that vends metadata and
// isn’t associated with another adaptor instance. Likewise, you can only
// create an adaptor with a track output whose asset reader hasn’t started
// reading.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputMetadataAdaptor/assetReaderOutputMetadataAdaptorWithAssetReaderTrackOutput:
func (_AVAssetReaderOutputMetadataAdaptorClass AVAssetReaderOutputMetadataAdaptorClass) AssetReaderOutputMetadataAdaptorWithAssetReaderTrackOutput(trackOutput IAVAssetReaderTrackOutput) AVAssetReaderOutputMetadataAdaptor {
	rv := objc.Send[objc.ID](objc.ID(_AVAssetReaderOutputMetadataAdaptorClass.class), objc.Sel("assetReaderOutputMetadataAdaptorWithAssetReaderTrackOutput:"), trackOutput)
	return AVAssetReaderOutputMetadataAdaptorFromID(rv)
}

// The asset reader track output that provides the timed metadata groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputMetadataAdaptor/assetReaderTrackOutput
func (a AVAssetReaderOutputMetadataAdaptor) AssetReaderTrackOutput() IAVAssetReaderTrackOutput {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("assetReaderTrackOutput"))
	return AVAssetReaderTrackOutputFromID(objc.ID(rv))
}

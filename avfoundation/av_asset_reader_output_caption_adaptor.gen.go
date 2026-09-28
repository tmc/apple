// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetReaderOutputCaptionAdaptor] class.
var (
	_AVAssetReaderOutputCaptionAdaptorClass     AVAssetReaderOutputCaptionAdaptorClass
	_AVAssetReaderOutputCaptionAdaptorClassOnce sync.Once
)

func getAVAssetReaderOutputCaptionAdaptorClass() AVAssetReaderOutputCaptionAdaptorClass {
	_AVAssetReaderOutputCaptionAdaptorClassOnce.Do(func() {
		_AVAssetReaderOutputCaptionAdaptorClass = AVAssetReaderOutputCaptionAdaptorClass{class: objc.GetClass("AVAssetReaderOutputCaptionAdaptor")}
	})
	return _AVAssetReaderOutputCaptionAdaptorClass
}

// GetAVAssetReaderOutputCaptionAdaptorClass returns the class object for AVAssetReaderOutputCaptionAdaptor.
func GetAVAssetReaderOutputCaptionAdaptorClass() AVAssetReaderOutputCaptionAdaptorClass {
	return getAVAssetReaderOutputCaptionAdaptorClass()
}

type AVAssetReaderOutputCaptionAdaptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetReaderOutputCaptionAdaptorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetReaderOutputCaptionAdaptorClass) Alloc() AVAssetReaderOutputCaptionAdaptor {
	rv := objc.Send[AVAssetReaderOutputCaptionAdaptor](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that reads caption group objects from an asset track that
// contains timed text.
//
// # Accessing the track output
//
//   - [AVAssetReaderOutputCaptionAdaptor.AssetReaderTrackOutput]: The associated asset reader track output.
//
// # Managing the validation delegate
//
//   - [AVAssetReaderOutputCaptionAdaptor.ValidationDelegate]: A delegate object that handles callbacks to the caption adaptor.
//   - [AVAssetReaderOutputCaptionAdaptor.SetValidationDelegate]
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputCaptionAdaptor
type AVAssetReaderOutputCaptionAdaptor struct {
	objectivec.Object
}

// AVAssetReaderOutputCaptionAdaptorFromID constructs a [AVAssetReaderOutputCaptionAdaptor] from an objc.ID.
//
// An object that reads caption group objects from an asset track that
// contains timed text.
func AVAssetReaderOutputCaptionAdaptorFromID(id objc.ID) AVAssetReaderOutputCaptionAdaptor {
	return AVAssetReaderOutputCaptionAdaptor{objectivec.Object{ID: id}}
}

// NOTE: AVAssetReaderOutputCaptionAdaptor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetReaderOutputCaptionAdaptor] class.
//
// # Accessing the track output
//
//   - [IAVAssetReaderOutputCaptionAdaptor.AssetReaderTrackOutput]: The associated asset reader track output.
//
// # Managing the validation delegate
//
//   - [IAVAssetReaderOutputCaptionAdaptor.ValidationDelegate]: A delegate object that handles callbacks to the caption adaptor.
//   - [IAVAssetReaderOutputCaptionAdaptor.SetValidationDelegate]
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputCaptionAdaptor
type IAVAssetReaderOutputCaptionAdaptor interface {
	objectivec.IObject

	// Topic: Accessing the track output

	// The associated asset reader track output.
	AssetReaderTrackOutput() IAVAssetReaderTrackOutput

	// Topic: Managing the validation delegate

	// A delegate object that handles callbacks to the caption adaptor.
	ValidationDelegate() AVAssetReaderCaptionValidationHandling
	SetValidationDelegate(value AVAssetReaderCaptionValidationHandling)
}

// Init initializes the instance.
func (a AVAssetReaderOutputCaptionAdaptor) Init() AVAssetReaderOutputCaptionAdaptor {
	rv := objc.Send[AVAssetReaderOutputCaptionAdaptor](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetReaderOutputCaptionAdaptor) Autorelease() AVAssetReaderOutputCaptionAdaptor {
	rv := objc.Send[AVAssetReaderOutputCaptionAdaptor](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetReaderOutputCaptionAdaptor creates a new AVAssetReaderOutputCaptionAdaptor instance.
func NewAVAssetReaderOutputCaptionAdaptor() AVAssetReaderOutputCaptionAdaptor {
	class := getAVAssetReaderOutputCaptionAdaptorClass()
	rv := objc.Send[AVAssetReaderOutputCaptionAdaptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetReaderOutputCaptionAdaptor] instead.
//
//go:fix inline
func NewAssetReaderOutputCaptionAdaptor() AVAssetReaderOutputCaptionAdaptor {
	return NewAVAssetReaderOutputCaptionAdaptor()
}

// Creates a caption adaptor that reads from a track output.
//
// trackOutput: The track output from which the system reads captions.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputCaptionAdaptor/init(assetReaderTrackOutput:)
func NewAVAssetReaderOutputCaptionAdaptorWithAssetReaderTrackOutput(trackOutput IAVAssetReaderTrackOutput) AVAssetReaderOutputCaptionAdaptor {
	instance := getAVAssetReaderOutputCaptionAdaptorClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithAssetReaderTrackOutput:"), trackOutput)
	return AVAssetReaderOutputCaptionAdaptorFromID(rv)
}

// Deprecated: Use [NewAVAssetReaderOutputCaptionAdaptorWithAssetReaderTrackOutput] instead.
//
//go:fix inline
func NewAssetReaderOutputCaptionAdaptorWithAssetReaderTrackOutput(trackOutput IAVAssetReaderTrackOutput) AVAssetReaderOutputCaptionAdaptor {
	return NewAVAssetReaderOutputCaptionAdaptorWithAssetReaderTrackOutput(trackOutput)
}

// A class method that creates a caption adaptor that reads from a track
// output.
//
// trackOutput: The track output from which to read captions.
//
// # Return Value
//
// A new instance of [AVAssetReaderOutputCaptionAdaptor].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputCaptionAdaptor/assetReaderOutputCaptionAdaptorWithAssetReaderTrackOutput:
func (_AVAssetReaderOutputCaptionAdaptorClass AVAssetReaderOutputCaptionAdaptorClass) AssetReaderOutputCaptionAdaptorWithAssetReaderTrackOutput(trackOutput IAVAssetReaderTrackOutput) AVAssetReaderOutputCaptionAdaptor {
	rv := objc.Send[objc.ID](objc.ID(_AVAssetReaderOutputCaptionAdaptorClass.class), objc.Sel("assetReaderOutputCaptionAdaptorWithAssetReaderTrackOutput:"), trackOutput)
	return AVAssetReaderOutputCaptionAdaptorFromID(rv)
}

// The associated asset reader track output.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputCaptionAdaptor/assetReaderTrackOutput
func (a AVAssetReaderOutputCaptionAdaptor) AssetReaderTrackOutput() IAVAssetReaderTrackOutput {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("assetReaderTrackOutput"))
	return AVAssetReaderTrackOutputFromID(objc.ID(rv))
}

// A delegate object that handles callbacks to the caption adaptor.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutputCaptionAdaptor/validationDelegate
func (a AVAssetReaderOutputCaptionAdaptor) ValidationDelegate() AVAssetReaderCaptionValidationHandling {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("validationDelegate"))
	return AVAssetReaderCaptionValidationHandlingObjectFromID(rv)
}
func (a AVAssetReaderOutputCaptionAdaptor) SetValidationDelegate(value AVAssetReaderCaptionValidationHandling) {
	objc.Send[struct{}](a.ID, objc.Sel("setValidationDelegate:"), value)
}

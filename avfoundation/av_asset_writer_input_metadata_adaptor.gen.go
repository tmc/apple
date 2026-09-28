// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetWriterInputMetadataAdaptor] class.
var (
	_AVAssetWriterInputMetadataAdaptorClass     AVAssetWriterInputMetadataAdaptorClass
	_AVAssetWriterInputMetadataAdaptorClassOnce sync.Once
)

func getAVAssetWriterInputMetadataAdaptorClass() AVAssetWriterInputMetadataAdaptorClass {
	_AVAssetWriterInputMetadataAdaptorClassOnce.Do(func() {
		_AVAssetWriterInputMetadataAdaptorClass = AVAssetWriterInputMetadataAdaptorClass{class: objc.GetClass("AVAssetWriterInputMetadataAdaptor")}
	})
	return _AVAssetWriterInputMetadataAdaptorClass
}

// GetAVAssetWriterInputMetadataAdaptorClass returns the class object for AVAssetWriterInputMetadataAdaptor.
func GetAVAssetWriterInputMetadataAdaptorClass() AVAssetWriterInputMetadataAdaptorClass {
	return getAVAssetWriterInputMetadataAdaptorClass()
}

type AVAssetWriterInputMetadataAdaptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetWriterInputMetadataAdaptorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetWriterInputMetadataAdaptorClass) Alloc() AVAssetWriterInputMetadataAdaptor {
	rv := objc.Send[AVAssetWriterInputMetadataAdaptor](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that appends timed metadata groups to an asset writer input.
//
// # Overview
//
// Use a metadata adaptor to append track-level metadata, packaged as
// instances of [AVTimedMetadataGroup], to an asset writer input.
//
// # Accessing the input
//
//   - [AVAssetWriterInputMetadataAdaptor.AssetWriterInput]: The input for the metadata adaptor.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputMetadataAdaptor
type AVAssetWriterInputMetadataAdaptor struct {
	objectivec.Object
}

// AVAssetWriterInputMetadataAdaptorFromID constructs a [AVAssetWriterInputMetadataAdaptor] from an objc.ID.
//
// An object that appends timed metadata groups to an asset writer input.
func AVAssetWriterInputMetadataAdaptorFromID(id objc.ID) AVAssetWriterInputMetadataAdaptor {
	return AVAssetWriterInputMetadataAdaptor{objectivec.Object{ID: id}}
}

// NOTE: AVAssetWriterInputMetadataAdaptor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetWriterInputMetadataAdaptor] class.
//
// # Accessing the input
//
//   - [IAVAssetWriterInputMetadataAdaptor.AssetWriterInput]: The input for the metadata adaptor.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputMetadataAdaptor
type IAVAssetWriterInputMetadataAdaptor interface {
	objectivec.IObject

	// Topic: Accessing the input

	// The input for the metadata adaptor.
	AssetWriterInput() IAVAssetWriterInput
}

// Init initializes the instance.
func (a AVAssetWriterInputMetadataAdaptor) Init() AVAssetWriterInputMetadataAdaptor {
	rv := objc.Send[AVAssetWriterInputMetadataAdaptor](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetWriterInputMetadataAdaptor) Autorelease() AVAssetWriterInputMetadataAdaptor {
	rv := objc.Send[AVAssetWriterInputMetadataAdaptor](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetWriterInputMetadataAdaptor creates a new AVAssetWriterInputMetadataAdaptor instance.
func NewAVAssetWriterInputMetadataAdaptor() AVAssetWriterInputMetadataAdaptor {
	class := getAVAssetWriterInputMetadataAdaptorClass()
	rv := objc.Send[AVAssetWriterInputMetadataAdaptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetWriterInputMetadataAdaptor] instead.
//
//go:fix inline
func NewAssetWriterInputMetadataAdaptor() AVAssetWriterInputMetadataAdaptor {
	return NewAVAssetWriterInputMetadataAdaptor()
}

// Creates a metadata group adaptor to append timed metadata groups to write
// to an output file.
//
// input: The metadata input to which to append groups of timed metadata.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputMetadataAdaptor/init(assetWriterInput:)
func NewAVAssetWriterInputMetadataAdaptorWithAssetWriterInput(input IAVAssetWriterInput) AVAssetWriterInputMetadataAdaptor {
	instance := getAVAssetWriterInputMetadataAdaptorClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithAssetWriterInput:"), input)
	return AVAssetWriterInputMetadataAdaptorFromID(rv)
}

// Deprecated: Use [NewAVAssetWriterInputMetadataAdaptorWithAssetWriterInput] instead.
//
//go:fix inline
func NewAssetWriterInputMetadataAdaptorWithAssetWriterInput(input IAVAssetWriterInput) AVAssetWriterInputMetadataAdaptor {
	return NewAVAssetWriterInputMetadataAdaptorWithAssetWriterInput(input)
}

// Returns a new metadata adaptor to append timed metadata groups to write to
// an output file.
//
// input: The metadata input to which to append groups of timed metadata.
//
// # Return Value
//
// An input metadata adaptor.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputMetadataAdaptor/assetWriterInputMetadataAdaptorWithAssetWriterInput:
func (_AVAssetWriterInputMetadataAdaptorClass AVAssetWriterInputMetadataAdaptorClass) AssetWriterInputMetadataAdaptorWithAssetWriterInput(input IAVAssetWriterInput) AVAssetWriterInputMetadataAdaptor {
	rv := objc.Send[objc.ID](objc.ID(_AVAssetWriterInputMetadataAdaptorClass.class), objc.Sel("assetWriterInputMetadataAdaptorWithAssetWriterInput:"), input)
	return AVAssetWriterInputMetadataAdaptorFromID(rv)
}

// The input for the metadata adaptor.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputMetadataAdaptor/assetWriterInput
func (a AVAssetWriterInputMetadataAdaptor) AssetWriterInput() IAVAssetWriterInput {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("assetWriterInput"))
	return AVAssetWriterInputFromID(objc.ID(rv))
}

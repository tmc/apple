// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetReaderOutput] class.
var (
	_AVAssetReaderOutputClass     AVAssetReaderOutputClass
	_AVAssetReaderOutputClassOnce sync.Once
)

func getAVAssetReaderOutputClass() AVAssetReaderOutputClass {
	_AVAssetReaderOutputClassOnce.Do(func() {
		_AVAssetReaderOutputClass = AVAssetReaderOutputClass{class: objc.GetClass("AVAssetReaderOutput")}
	})
	return _AVAssetReaderOutputClass
}

// GetAVAssetReaderOutputClass returns the class object for AVAssetReaderOutput.
func GetAVAssetReaderOutputClass() AVAssetReaderOutputClass {
	return getAVAssetReaderOutputClass()
}

type AVAssetReaderOutputClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetReaderOutputClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetReaderOutputClass) Alloc() AVAssetReaderOutput {
	rv := objc.Send[AVAssetReaderOutput](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An abstract class that defines the interface to read media samples from an
// asset reader.
//
// # Overview
//
// You add concrete output instances, such as [AVAssetReaderTrackOutput] or
// [AVAssetReaderVideoCompositionOutput], to an asset reader to perform
// specific tasks.
//
// # Configuring reading
//
//   - [AVAssetReaderOutput.AlwaysCopiesSampleData]: A Boolean value that indicates whether the output vends copied sample data.
//   - [AVAssetReaderOutput.SetAlwaysCopiesSampleData]
//   - [AVAssetReaderOutput.SupportsRandomAccess]: A Boolean value that indicates whether the output supports reconfiguring the time ranges it reads.
//   - [AVAssetReaderOutput.SetSupportsRandomAccess]
//
// # Inspecting the media type
//
//   - [AVAssetReaderOutput.MediaType]: The media type of samples that the output reads.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutput
type AVAssetReaderOutput struct {
	objectivec.Object
}

// AVAssetReaderOutputFromID constructs a [AVAssetReaderOutput] from an objc.ID.
//
// An abstract class that defines the interface to read media samples from an
// asset reader.
func AVAssetReaderOutputFromID(id objc.ID) AVAssetReaderOutput {
	return AVAssetReaderOutput{objectivec.Object{ID: id}}
}

// NOTE: AVAssetReaderOutput adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetReaderOutput] class.
//
// # Configuring reading
//
//   - [IAVAssetReaderOutput.AlwaysCopiesSampleData]: A Boolean value that indicates whether the output vends copied sample data.
//   - [IAVAssetReaderOutput.SetAlwaysCopiesSampleData]
//   - [IAVAssetReaderOutput.SupportsRandomAccess]: A Boolean value that indicates whether the output supports reconfiguring the time ranges it reads.
//   - [IAVAssetReaderOutput.SetSupportsRandomAccess]
//
// # Inspecting the media type
//
//   - [IAVAssetReaderOutput.MediaType]: The media type of samples that the output reads.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutput
type IAVAssetReaderOutput interface {
	objectivec.IObject

	// Topic: Configuring reading

	// A Boolean value that indicates whether the output vends copied sample data.
	AlwaysCopiesSampleData() bool
	SetAlwaysCopiesSampleData(value bool)
	// A Boolean value that indicates whether the output supports reconfiguring the time ranges it reads.
	SupportsRandomAccess() bool
	SetSupportsRandomAccess(value bool)

	// Topic: Inspecting the media type

	// The media type of samples that the output reads.
	MediaType() AVMediaType
}

// Init initializes the instance.
func (a AVAssetReaderOutput) Init() AVAssetReaderOutput {
	rv := objc.Send[AVAssetReaderOutput](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetReaderOutput) Autorelease() AVAssetReaderOutput {
	rv := objc.Send[AVAssetReaderOutput](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetReaderOutput creates a new AVAssetReaderOutput instance.
func NewAVAssetReaderOutput() AVAssetReaderOutput {
	class := getAVAssetReaderOutputClass()
	rv := objc.Send[AVAssetReaderOutput](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetReaderOutput] instead.
//
//go:fix inline
func NewAssetReaderOutput() AVAssetReaderOutput {
	return NewAVAssetReaderOutput()
}

// A Boolean value that indicates whether the output vends copied sample data.
//
// # Discussion
//
// The default value is true, which indicates that the output always provides
// copies of sample data to your app. This is the appropriate property value
// if you intend to modify the sample data it returns.
//
// You can disable the default behavior by setting the value to false, which
// causes the output to vend buffers that may not be copies. Your app can
// reference these buffers, but it can’t modify them because the result of
// modifying a shared buffer isn’t defined. If you don’t need to modify
// the sample data, disabling copying may lead to performance improvements.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutput/alwaysCopiesSampleData
func (a AVAssetReaderOutput) AlwaysCopiesSampleData() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("alwaysCopiesSampleData"))
	return rv
}
func (a AVAssetReaderOutput) SetAlwaysCopiesSampleData(value bool) {
	objc.Send[struct{}](a.ID, objc.Sel("setAlwaysCopiesSampleData:"), value)
}

// A Boolean value that indicates whether the output supports reconfiguring
// the time ranges it reads.
//
// # Discussion
//
// The default value is false, which means you can’t reconfigure the output
// after reading begins. This setting may result in more efficient reading,
// particularly when you’re using multiple asset reader outputs.
//
// A value of true indicates that you can reconfigure the output’s time
// ranges after reading begins by calling the [reset(forReadingTimeRanges:)]
// method. This setting also prevents the asset reader from progressing to a
// completed state until you call the [markConfigurationAsFinal()] method.
//
// You can’t set this value after you call [startReading()] on the asset
// reader.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutput/supportsRandomAccess
//
// [markConfigurationAsFinal()]: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutput/markConfigurationAsFinal()
// [reset(forReadingTimeRanges:)]: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutput/reset(forReadingTimeRanges:)
// [startReading()]: https://developer.apple.com/documentation/AVFoundation/AVAssetReader/startReading()
func (a AVAssetReaderOutput) SupportsRandomAccess() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("supportsRandomAccess"))
	return rv
}
func (a AVAssetReaderOutput) SetSupportsRandomAccess(value bool) {
	objc.Send[struct{}](a.ID, objc.Sel("setSupportsRandomAccess:"), value)
}

// The media type of samples that the output reads.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetReaderOutput/mediaType
func (a AVAssetReaderOutput) MediaType() AVMediaType {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("mediaType"))
	return AVMediaType(foundation.NSStringFromID(rv).String())
}

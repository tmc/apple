// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetWriterInputTaggedPixelBufferGroupAdaptor] class.
var (
	_AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass     AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass
	_AVAssetWriterInputTaggedPixelBufferGroupAdaptorClassOnce sync.Once
)

func getAVAssetWriterInputTaggedPixelBufferGroupAdaptorClass() AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass {
	_AVAssetWriterInputTaggedPixelBufferGroupAdaptorClassOnce.Do(func() {
		_AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass = AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass{class: objc.GetClass("AVAssetWriterInputTaggedPixelBufferGroupAdaptor")}
	})
	return _AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass
}

// GetAVAssetWriterInputTaggedPixelBufferGroupAdaptorClass returns the class object for AVAssetWriterInputTaggedPixelBufferGroupAdaptor.
func GetAVAssetWriterInputTaggedPixelBufferGroupAdaptorClass() AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass {
	return getAVAssetWriterInputTaggedPixelBufferGroupAdaptorClass()
}

type AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass) Alloc() AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	rv := objc.Send[AVAssetWriterInputTaggedPixelBufferGroupAdaptor](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that appends tagged buffer groups to an asset writer input.
//
// # Overview
//
// This class provides a [CVPixelBufferPool] to use for allocating the pixel
// buffers of tagged buffer groups to write to the output file. Using the
// provided pixel buffer pool for buffer allocation is typically more
// efficient than appending pixel buffers allocated using a separate pool.
//
// # Configuring the buffer pool
//
//   - [AVAssetWriterInputTaggedPixelBufferGroupAdaptor.SourcePixelBufferAttributes]: The attributes of buffers that the adaptor’s pixel buffer pool vends.
//   - [AVAssetWriterInputTaggedPixelBufferGroupAdaptor.PixelBufferPool]: A pixel buffer pool that vends and efficiently recycles the pixel buffers of tagged buffer groups.
//
// # Accessing the writer input
//
//   - [AVAssetWriterInputTaggedPixelBufferGroupAdaptor.AssetWriterInput]: The asset writer input to which the adaptor appends tagged buffer groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputTaggedPixelBufferGroupAdaptor
//
// [CVPixelBufferPool]: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPool-77o
type AVAssetWriterInputTaggedPixelBufferGroupAdaptor struct {
	objectivec.Object
}

// AVAssetWriterInputTaggedPixelBufferGroupAdaptorFromID constructs a [AVAssetWriterInputTaggedPixelBufferGroupAdaptor] from an objc.ID.
//
// An object that appends tagged buffer groups to an asset writer input.
func AVAssetWriterInputTaggedPixelBufferGroupAdaptorFromID(id objc.ID) AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	return AVAssetWriterInputTaggedPixelBufferGroupAdaptor{objectivec.Object{ID: id}}
}

// NOTE: AVAssetWriterInputTaggedPixelBufferGroupAdaptor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetWriterInputTaggedPixelBufferGroupAdaptor] class.
//
// # Configuring the buffer pool
//
//   - [IAVAssetWriterInputTaggedPixelBufferGroupAdaptor.SourcePixelBufferAttributes]: The attributes of buffers that the adaptor’s pixel buffer pool vends.
//   - [IAVAssetWriterInputTaggedPixelBufferGroupAdaptor.PixelBufferPool]: A pixel buffer pool that vends and efficiently recycles the pixel buffers of tagged buffer groups.
//
// # Accessing the writer input
//
//   - [IAVAssetWriterInputTaggedPixelBufferGroupAdaptor.AssetWriterInput]: The asset writer input to which the adaptor appends tagged buffer groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputTaggedPixelBufferGroupAdaptor
type IAVAssetWriterInputTaggedPixelBufferGroupAdaptor interface {
	objectivec.IObject

	// Topic: Configuring the buffer pool

	// The attributes of buffers that the adaptor’s pixel buffer pool vends.
	SourcePixelBufferAttributes() foundation.INSDictionary
	// A pixel buffer pool that vends and efficiently recycles the pixel buffers of tagged buffer groups.
	PixelBufferPool() corevideo.CVImageBufferRef

	// Topic: Accessing the writer input

	// The asset writer input to which the adaptor appends tagged buffer groups.
	AssetWriterInput() IAVAssetWriterInput
}

// Init initializes the instance.
func (a AVAssetWriterInputTaggedPixelBufferGroupAdaptor) Init() AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	rv := objc.Send[AVAssetWriterInputTaggedPixelBufferGroupAdaptor](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetWriterInputTaggedPixelBufferGroupAdaptor) Autorelease() AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	rv := objc.Send[AVAssetWriterInputTaggedPixelBufferGroupAdaptor](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetWriterInputTaggedPixelBufferGroupAdaptor creates a new AVAssetWriterInputTaggedPixelBufferGroupAdaptor instance.
func NewAVAssetWriterInputTaggedPixelBufferGroupAdaptor() AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	class := getAVAssetWriterInputTaggedPixelBufferGroupAdaptorClass()
	rv := objc.Send[AVAssetWriterInputTaggedPixelBufferGroupAdaptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetWriterInputTaggedPixelBufferGroupAdaptor] instead.
//
//go:fix inline
func NewAssetWriterInputTaggedPixelBufferGroupAdaptor() AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	return NewAVAssetWriterInputTaggedPixelBufferGroupAdaptor()
}

// Creates an object that appends tagged buffer groups to an asset writer
// input.
//
// input: An asset writer input, that handles media data of type [video], to use for
// appending tagged buffer groups.
//
// It’s an error to initialize an adaptor with an asset writer input that is
// already attached to another instance of tagged pixel buffer group adaptor,
// or to one th that progresses beyond its [AVAssetWriterStatusUnknown] state.
//
// sourcePixelBufferAttributes: Specifies the attributes of pixel buffers that the adaptor’s pixel buffer
// pool vends. If your app doesn’t require a pixel buffer pool, this this
// value to `nil`.
//
// # Discussion
//
// To take advantage of the improved efficiency of appending buffers created
// from the adaptor’s pixel buffer pool, specify pixel buffer attributes
// that most closely accommodate the source format of the video frames of
// tagged buffer groups to append.
//
// Pixel buffer attributes keys for the pixel buffer pool are defined in “.
// To specify the pixel format type, the pixel buffer attributes dictionary
// should contain a value for [kCVPixelBufferPixelFormatTypeKey]. For example,
// specify a format of [kCVPixelFormatType_32BGRA] for 8-bit-per-channel BGRA.
// See [append(_:withPresentationTime:)] in
// [AVAssetWriterInputPixelBufferAdaptor] for more information on choosing a
// pixel format.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputTaggedPixelBufferGroupAdaptor/init(assetWriterInput:sourcePixelBufferAttributes:)
//
// [video]: https://developer.apple.com/documentation/AVFoundation/AVMediaType/video
// [append(_:withPresentationTime:)]: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/append(_:withPresentationTime:)
// [kCVPixelBufferPixelFormatTypeKey]: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPixelFormatTypeKey
// [kCVPixelFormatType_32BGRA]: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatType_32BGRA
func NewAVAssetWriterInputTaggedPixelBufferGroupAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input IAVAssetWriterInput, sourcePixelBufferAttributes foundation.INSDictionary) AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	instance := getAVAssetWriterInputTaggedPixelBufferGroupAdaptorClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithAssetWriterInput:sourcePixelBufferAttributes:"), input, sourcePixelBufferAttributes)
	return AVAssetWriterInputTaggedPixelBufferGroupAdaptorFromID(rv)
}

// Deprecated: Use [NewAVAssetWriterInputTaggedPixelBufferGroupAdaptorWithAssetWriterInputSourcePixelBufferAttributes] instead.
//
//go:fix inline
func NewAssetWriterInputTaggedPixelBufferGroupAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input IAVAssetWriterInput, sourcePixelBufferAttributes foundation.INSDictionary) AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	return NewAVAssetWriterInputTaggedPixelBufferGroupAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input, sourcePixelBufferAttributes)
}

// Returns a new object that appends tagged buffer groups to an asset writer
// input.
//
// input: An asset writer input, that handles media data of type [video], to use for
// appending tagged buffer groups.
//
// It’s an error to initialize an adaptor with an asset writer input that is
// already attached to another instance of tagged pixel buffer group adaptor,
// or to one th that progresses beyond its [AVAssetWriterStatusUnknown] state.
//
// sourcePixelBufferAttributes: Specifies the attributes of pixel buffers that the adaptor’s pixel buffer
// pool vends. If your app doesn’t require a pixel buffer pool, this this
// value to `nil`.
//
// # Return Value
//
// A new adaptor instance.
//
// # Discussion
//
// To take advantage of the improved efficiency of appending buffers created
// from the adaptor’s pixel buffer pool, specify pixel buffer attributes
// that most closely accommodate the source format of the video frames of
// tagged buffer groups to append.
//
// Pixel buffer attributes keys for the pixel buffer pool are defined in “.
// To specify the pixel format type, the pixel buffer attributes dictionary
// should contain a value for [kCVPixelBufferPixelFormatTypeKey]. For example,
// specify a format of [kCVPixelFormatType_32BGRA] for 8-bit-per-channel BGRA.
// See [append(_:withPresentationTime:)] in
// [AVAssetWriterInputPixelBufferAdaptor] for more information on choosing a
// pixel format.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputTaggedPixelBufferGroupAdaptor/assetWriterInputTaggedPixelBufferGroupAdaptorWithAssetWriterInput:sourcePixelBufferAttributes:
//
// [video]: https://developer.apple.com/documentation/AVFoundation/AVMediaType/video
// [append(_:withPresentationTime:)]: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/append(_:withPresentationTime:)
// [kCVPixelBufferPixelFormatTypeKey]: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPixelFormatTypeKey
// [kCVPixelFormatType_32BGRA]: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatType_32BGRA
func (_AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass) AssetWriterInputTaggedPixelBufferGroupAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input IAVAssetWriterInput, sourcePixelBufferAttributes foundation.INSDictionary) AVAssetWriterInputTaggedPixelBufferGroupAdaptor {
	rv := objc.Send[objc.ID](objc.ID(_AVAssetWriterInputTaggedPixelBufferGroupAdaptorClass.class), objc.Sel("assetWriterInputTaggedPixelBufferGroupAdaptorWithAssetWriterInput:sourcePixelBufferAttributes:"), input, sourcePixelBufferAttributes)
	return AVAssetWriterInputTaggedPixelBufferGroupAdaptorFromID(rv)
}

// The attributes of buffers that the adaptor’s pixel buffer pool vends.
//
// # Discussion
//
// The value of this property is a dictionary containing pixel buffer
// attribute keys defined in “.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputTaggedPixelBufferGroupAdaptor/sourcePixelBufferAttributes
func (a AVAssetWriterInputTaggedPixelBufferGroupAdaptor) SourcePixelBufferAttributes() foundation.INSDictionary {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("sourcePixelBufferAttributes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// A pixel buffer pool that vends and efficiently recycles the pixel buffers
// of tagged buffer groups.
//
// # Discussion
//
// For maximum efficiency, create the pixel buffers of tagged buffer groups
// using this pool with the [CVPixelBufferPoolCreatePixelBuffer(_:_:_:)]
// function.
//
// The value of this property is `nil` before you call [startWriting()] on the
// associated [AVAssetWriter] object. Query this property after writing starts
// to retrieve a `non-nil` value.
//
// This property is not key value observable.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputTaggedPixelBufferGroupAdaptor/pixelBufferPool
//
// [CVPixelBufferPoolCreatePixelBuffer(_:_:_:)]: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolCreatePixelBuffer(_:_:_:)
// [startWriting()]: https://developer.apple.com/documentation/AVFoundation/AVAssetWriter/startWriting()
func (a AVAssetWriterInputTaggedPixelBufferGroupAdaptor) PixelBufferPool() corevideo.CVImageBufferRef {
	rv := objc.Send[corevideo.CVImageBufferRef](a.ID, objc.Sel("pixelBufferPool"))
	return corevideo.CVImageBufferRef(rv)
}

// The asset writer input to which the adaptor appends tagged buffer groups.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputTaggedPixelBufferGroupAdaptor/assetWriterInput
func (a AVAssetWriterInputTaggedPixelBufferGroupAdaptor) AssetWriterInput() IAVAssetWriterInput {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("assetWriterInput"))
	return AVAssetWriterInputFromID(objc.ID(rv))
}

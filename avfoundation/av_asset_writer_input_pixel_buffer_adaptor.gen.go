// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAssetWriterInputPixelBufferAdaptor] class.
var (
	_AVAssetWriterInputPixelBufferAdaptorClass     AVAssetWriterInputPixelBufferAdaptorClass
	_AVAssetWriterInputPixelBufferAdaptorClassOnce sync.Once
)

func getAVAssetWriterInputPixelBufferAdaptorClass() AVAssetWriterInputPixelBufferAdaptorClass {
	_AVAssetWriterInputPixelBufferAdaptorClassOnce.Do(func() {
		_AVAssetWriterInputPixelBufferAdaptorClass = AVAssetWriterInputPixelBufferAdaptorClass{class: objc.GetClass("AVAssetWriterInputPixelBufferAdaptor")}
	})
	return _AVAssetWriterInputPixelBufferAdaptorClass
}

// GetAVAssetWriterInputPixelBufferAdaptorClass returns the class object for AVAssetWriterInputPixelBufferAdaptor.
func GetAVAssetWriterInputPixelBufferAdaptorClass() AVAssetWriterInputPixelBufferAdaptorClass {
	return getAVAssetWriterInputPixelBufferAdaptorClass()
}

type AVAssetWriterInputPixelBufferAdaptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAssetWriterInputPixelBufferAdaptorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAssetWriterInputPixelBufferAdaptorClass) Alloc() AVAssetWriterInputPixelBufferAdaptor {
	rv := objc.Send[AVAssetWriterInputPixelBufferAdaptor](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that appends video samples to an asset writer input.
//
// # Overview
//
// A pixel buffer adaptor provides a pixel buffer pool that you use to
// allocate pixel buffers to the output file. Using the provided pool for
// buffer allocation is typically more efficient than managing your own pool.
//
// # Accessing the pool
//
//   - [AVAssetWriterInputPixelBufferAdaptor.PixelBufferPool]: A pool of pixel buffers to append to the adaptor’s input.
//   - [AVAssetWriterInputPixelBufferAdaptor.SourcePixelBufferAttributes]: The attributes of the pixel buffers that the pool contains.
//
// # Inspecting a pixel buffer adaptor
//
//   - [AVAssetWriterInputPixelBufferAdaptor.AssetWriterInput]: The asset writer input to which the adaptor appends pixel buffers.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor
type AVAssetWriterInputPixelBufferAdaptor struct {
	objectivec.Object
}

// AVAssetWriterInputPixelBufferAdaptorFromID constructs a [AVAssetWriterInputPixelBufferAdaptor] from an objc.ID.
//
// An object that appends video samples to an asset writer input.
func AVAssetWriterInputPixelBufferAdaptorFromID(id objc.ID) AVAssetWriterInputPixelBufferAdaptor {
	return AVAssetWriterInputPixelBufferAdaptor{objectivec.Object{ID: id}}
}

// NOTE: AVAssetWriterInputPixelBufferAdaptor adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAssetWriterInputPixelBufferAdaptor] class.
//
// # Accessing the pool
//
//   - [IAVAssetWriterInputPixelBufferAdaptor.PixelBufferPool]: A pool of pixel buffers to append to the adaptor’s input.
//   - [IAVAssetWriterInputPixelBufferAdaptor.SourcePixelBufferAttributes]: The attributes of the pixel buffers that the pool contains.
//
// # Inspecting a pixel buffer adaptor
//
//   - [IAVAssetWriterInputPixelBufferAdaptor.AssetWriterInput]: The asset writer input to which the adaptor appends pixel buffers.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor
type IAVAssetWriterInputPixelBufferAdaptor interface {
	objectivec.IObject

	// Topic: Accessing the pool

	// A pool of pixel buffers to append to the adaptor’s input.
	PixelBufferPool() corevideo.CVImageBufferRef
	// The attributes of the pixel buffers that the pool contains.
	SourcePixelBufferAttributes() foundation.INSDictionary

	// Topic: Inspecting a pixel buffer adaptor

	// The asset writer input to which the adaptor appends pixel buffers.
	AssetWriterInput() IAVAssetWriterInput
}

// Init initializes the instance.
func (a AVAssetWriterInputPixelBufferAdaptor) Init() AVAssetWriterInputPixelBufferAdaptor {
	rv := objc.Send[AVAssetWriterInputPixelBufferAdaptor](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAssetWriterInputPixelBufferAdaptor) Autorelease() AVAssetWriterInputPixelBufferAdaptor {
	rv := objc.Send[AVAssetWriterInputPixelBufferAdaptor](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAssetWriterInputPixelBufferAdaptor creates a new AVAssetWriterInputPixelBufferAdaptor instance.
func NewAVAssetWriterInputPixelBufferAdaptor() AVAssetWriterInputPixelBufferAdaptor {
	class := getAVAssetWriterInputPixelBufferAdaptorClass()
	rv := objc.Send[AVAssetWriterInputPixelBufferAdaptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAssetWriterInputPixelBufferAdaptor] instead.
//
//go:fix inline
func NewAssetWriterInputPixelBufferAdaptor() AVAssetWriterInputPixelBufferAdaptor {
	return NewAVAssetWriterInputPixelBufferAdaptor()
}

// Creates a new pixel buffer adaptor to receive pixel buffers for writing to
// the output file.
//
// input: An asset writer input that accepts [video] as its media type.
//
// The system raises an error if you specify an input that’s already
// connected to a pixel buffer adaptor.
//
// sourcePixelBufferAttributes: A dictionary that describes the attributes of pixel buffers that the
// input’s pixel buffer pool vends. If your app doesn’t need a pixel
// buffer pool for allocating buffers, set this value to `nil`.
//
// # Discussion
//
// To take advantage of the efficiency of appending buffers created from the
// adaptor’s pixel buffer pool, specify pixel buffer attributes that most
// closely accommodate the format of the buffers you append.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/init(assetWriterInput:sourcePixelBufferAttributes:)
//
// [video]: https://developer.apple.com/documentation/AVFoundation/AVMediaType/video
func NewAVAssetWriterInputPixelBufferAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input IAVAssetWriterInput, sourcePixelBufferAttributes foundation.INSDictionary) AVAssetWriterInputPixelBufferAdaptor {
	instance := getAVAssetWriterInputPixelBufferAdaptorClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithAssetWriterInput:sourcePixelBufferAttributes:"), input, sourcePixelBufferAttributes)
	return AVAssetWriterInputPixelBufferAdaptorFromID(rv)
}

// Deprecated: Use [NewAVAssetWriterInputPixelBufferAdaptorWithAssetWriterInputSourcePixelBufferAttributes] instead.
//
//go:fix inline
func NewAssetWriterInputPixelBufferAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input IAVAssetWriterInput, sourcePixelBufferAttributes foundation.INSDictionary) AVAssetWriterInputPixelBufferAdaptor {
	return NewAVAssetWriterInputPixelBufferAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input, sourcePixelBufferAttributes)
}

// Returns a new pixel buffer adaptor that appends pixel buffers to write to
// the output file.
//
// input: An asset writer input that accepts [video] as its media type.
//
// The system raises an error if you specify an input that’s already
// connected to a pixel buffer adaptor.
//
// sourcePixelBufferAttributes: A dictionary that describes the attributes of pixel buffers that the
// input’s pixel buffer pool vends. If your app doesn’t need a pixel
// buffer pool for allocating buffers, set this value to `nil`.
//
// # Return Value
//
// A new pixel buffer adaptor to receive pixel buffers for writing to the
// output file.
//
// # Discussion
//
// To take advantage of the efficiency of appending buffers created from the
// adaptor’s pixel buffer pool, specify pixel buffer attributes that most
// closely accommodate the format of the buffers you append.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/assetWriterInputPixelBufferAdaptorWithAssetWriterInput:sourcePixelBufferAttributes:
//
// [video]: https://developer.apple.com/documentation/AVFoundation/AVMediaType/video
func (_AVAssetWriterInputPixelBufferAdaptorClass AVAssetWriterInputPixelBufferAdaptorClass) AssetWriterInputPixelBufferAdaptorWithAssetWriterInputSourcePixelBufferAttributes(input IAVAssetWriterInput, sourcePixelBufferAttributes foundation.INSDictionary) AVAssetWriterInputPixelBufferAdaptor {
	rv := objc.Send[objc.ID](objc.ID(_AVAssetWriterInputPixelBufferAdaptorClass.class), objc.Sel("assetWriterInputPixelBufferAdaptorWithAssetWriterInput:sourcePixelBufferAttributes:"), input, sourcePixelBufferAttributes)
	return AVAssetWriterInputPixelBufferAdaptorFromID(rv)
}

// A pool of pixel buffers to append to the adaptor’s input.
//
// # Discussion
//
// For maximum efficiency, you should create [CVPixelBuffer] objects for
// [append(_:withPresentationTime:)] by using this pool with the
// [CVPixelBufferPoolCreatePixelBuffer(_:_:_:)] function.
//
// This value is `nil` prior to calling
// [AVAssetWriter.StartSessionAtSourceTime]on the associated [AVAssetWriter]
// object.
//
// This property is key-value observable.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/pixelBufferPool
//
// [CVPixelBufferPoolCreatePixelBuffer(_:_:_:)]: https://developer.apple.com/documentation/CoreVideo/CVPixelBufferPoolCreatePixelBuffer(_:_:_:)
// [CVPixelBuffer]: https://developer.apple.com/documentation/CoreVideo/cvpixelbuffer-q2e
// [append(_:withPresentationTime:)]: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/append(_:withPresentationTime:)
func (a AVAssetWriterInputPixelBufferAdaptor) PixelBufferPool() corevideo.CVImageBufferRef {
	rv := objc.Send[corevideo.CVImageBufferRef](a.ID, objc.Sel("pixelBufferPool"))
	return corevideo.CVImageBufferRef(rv)
}

// The attributes of the pixel buffers that the pool contains.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/sourcePixelBufferAttributes
func (a AVAssetWriterInputPixelBufferAdaptor) SourcePixelBufferAttributes() foundation.INSDictionary {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("sourcePixelBufferAttributes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// The asset writer input to which the adaptor appends pixel buffers.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAssetWriterInputPixelBufferAdaptor/assetWriterInput
func (a AVAssetWriterInputPixelBufferAdaptor) AssetWriterInput() IAVAssetWriterInput {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("assetWriterInput"))
	return AVAssetWriterInputFromID(objc.ID(rv))
}

// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AVCaptureStillImageOutput] class.
var (
	_AVCaptureStillImageOutputClass     AVCaptureStillImageOutputClass
	_AVCaptureStillImageOutputClassOnce sync.Once
)

func getAVCaptureStillImageOutputClass() AVCaptureStillImageOutputClass {
	_AVCaptureStillImageOutputClassOnce.Do(func() {
		_AVCaptureStillImageOutputClass = AVCaptureStillImageOutputClass{class: objc.GetClass("AVCaptureStillImageOutput")}
	})
	return _AVCaptureStillImageOutputClass
}

// GetAVCaptureStillImageOutputClass returns the class object for AVCaptureStillImageOutput.
func GetAVCaptureStillImageOutputClass() AVCaptureStillImageOutputClass {
	return getAVCaptureStillImageOutputClass()
}

type AVCaptureStillImageOutputClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVCaptureStillImageOutputClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVCaptureStillImageOutputClass) Alloc() AVCaptureStillImageOutput {
	rv := objc.Send[AVCaptureStillImageOutput](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// A capture output for capturing still photos.
//
// # Capturing an image
//
//   - [AVCaptureStillImageOutput.IsCapturingStillImage]: Indicates whether a still image is being captured.
//
// # Configuring image settings
//
//   - [AVCaptureStillImageOutput.IsHighResolutionStillImageOutputEnabled]: A Boolean value that indicates whether the receiver should emit still images at the highest resolution supported by its source [AVCaptureDevice] objects `activeFormat` property.
//   - [AVCaptureStillImageOutput.SetHighResolutionStillImageOutputEnabled]
//   - [AVCaptureStillImageOutput.AvailableImageDataCVPixelFormatTypes]: The supported image pixel formats that can be specified as output settings.
//   - [AVCaptureStillImageOutput.AvailableImageDataCodecTypes]: The supported image codec formats that can be specified as output settings.
//   - [AVCaptureStillImageOutput.OutputSettings]: The compression settings for the output.
//   - [AVCaptureStillImageOutput.SetOutputSettings]
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput
type AVCaptureStillImageOutput struct {
	AVCaptureOutput
}

// AVCaptureStillImageOutputFromID constructs a [AVCaptureStillImageOutput] from an objc.ID.
//
// A capture output for capturing still photos.
func AVCaptureStillImageOutputFromID(id objc.ID) AVCaptureStillImageOutput {
	return AVCaptureStillImageOutput{AVCaptureOutput: AVCaptureOutputFromID(id)}
}

// NOTE: AVCaptureStillImageOutput adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVCaptureStillImageOutput] class.
//
// # Capturing an image
//
//   - [IAVCaptureStillImageOutput.IsCapturingStillImage]: Indicates whether a still image is being captured.
//
// # Configuring image settings
//
//   - [IAVCaptureStillImageOutput.IsHighResolutionStillImageOutputEnabled]: A Boolean value that indicates whether the receiver should emit still images at the highest resolution supported by its source [AVCaptureDevice] objects `activeFormat` property.
//   - [IAVCaptureStillImageOutput.SetHighResolutionStillImageOutputEnabled]
//   - [IAVCaptureStillImageOutput.AvailableImageDataCVPixelFormatTypes]: The supported image pixel formats that can be specified as output settings.
//   - [IAVCaptureStillImageOutput.AvailableImageDataCodecTypes]: The supported image codec formats that can be specified as output settings.
//   - [IAVCaptureStillImageOutput.OutputSettings]: The compression settings for the output.
//   - [IAVCaptureStillImageOutput.SetOutputSettings]
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput
type IAVCaptureStillImageOutput interface {
	IAVCaptureOutput

	// Topic: Capturing an image

	// Indicates whether a still image is being captured.
	IsCapturingStillImage() bool

	// Topic: Configuring image settings

	// A Boolean value that indicates whether the receiver should emit still images at the highest resolution supported by its source [AVCaptureDevice] objects `activeFormat` property.
	IsHighResolutionStillImageOutputEnabled() bool
	SetHighResolutionStillImageOutputEnabled(value bool)
	// The supported image pixel formats that can be specified as output settings.
	AvailableImageDataCVPixelFormatTypes() []foundation.NSNumber
	// The supported image codec formats that can be specified as output settings.
	AvailableImageDataCodecTypes() []string
	// The compression settings for the output.
	OutputSettings() foundation.INSDictionary
	SetOutputSettings(value foundation.INSDictionary)
}

// Init initializes the instance.
func (c AVCaptureStillImageOutput) Init() AVCaptureStillImageOutput {
	rv := objc.Send[AVCaptureStillImageOutput](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c AVCaptureStillImageOutput) Autorelease() AVCaptureStillImageOutput {
	rv := objc.Send[AVCaptureStillImageOutput](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVCaptureStillImageOutput creates a new AVCaptureStillImageOutput instance.
func NewAVCaptureStillImageOutput() AVCaptureStillImageOutput {
	class := getAVCaptureStillImageOutputClass()
	rv := objc.Send[AVCaptureStillImageOutput](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVCaptureStillImageOutput] instead.
//
//go:fix inline
func NewCaptureStillImageOutput() AVCaptureStillImageOutput {
	return NewAVCaptureStillImageOutput()
}

// Indicates whether a still image is being captured.
//
// # Discussion
//
// The value of this property is true when a still image is being captured,
// and false when no still image capture is underway.
//
// This property supports key-value observing.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isCapturingStillImage
func (c AVCaptureStillImageOutput) IsCapturingStillImage() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isCapturingStillImage"))
	return rv
}

// A Boolean value that indicates whether the receiver should emit still
// images at the highest resolution supported by its source [AVCaptureDevice]
// objects `activeFormat` property.
//
// # Discussion
//
// By default, [AVCaptureStillImageOutput] emits images with the same
// dimensions as its source [AVCaptureDevice] instance’s
// `activeFormat.FormatDescription()`. However, if you set this property to
// true, the receiver emits still images at the capture device’s
// [AVCaptureDeviceFormat.HighResolutionStillImageDimensions] value.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/isHighResolutionStillImageOutputEnabled
func (c AVCaptureStillImageOutput) IsHighResolutionStillImageOutputEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isHighResolutionStillImageOutputEnabled"))
	return rv
}
func (c AVCaptureStillImageOutput) SetHighResolutionStillImageOutputEnabled(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setHighResolutionStillImageOutputEnabled:"), value)
}

// The supported image pixel formats that can be specified as output settings.
//
// # Discussion
//
// The value of this property is an array of [NSNumber] objects that you can
// use as values for the [kCVPixelBufferPixelFormatTypeKey] in the
// [AVCaptureStillImageOutput.OutputSettings] property.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/availableImageDataCVPixelFormatTypes
//
// [kCVPixelBufferPixelFormatTypeKey]: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPixelFormatTypeKey
func (c AVCaptureStillImageOutput) AvailableImageDataCVPixelFormatTypes() []foundation.NSNumber {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("availableImageDataCVPixelFormatTypes"))
	return objc.ConvertSlice(rv, func(id objc.ID) foundation.NSNumber {
		return foundation.NSNumberFromID(id)
	})
}

// The supported image codec formats that can be specified as output settings.
//
// # Discussion
//
// The value of this property is an array of [NSString] objects that you can
// use as values for the [AVVideoCodecKey] in the
// [AVCaptureStillImageOutput.OutputSettings] property.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/availableImageDataCodecTypes
//
// [AVVideoCodecKey]: https://developer.apple.com/documentation/AVFoundation/AVVideoCodecKey
func (c AVCaptureStillImageOutput) AvailableImageDataCodecTypes() []string {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("availableImageDataCodecTypes"))
	return objc.ConvertSliceToStrings(rv)
}

// The compression settings for the output.
//
// # Discussion
//
// Use [AVCaptureStillImageOutput.AvailableImageDataCVPixelFormatTypes] and
// [AVCaptureStillImageOutput.AvailableImageDataCodecTypes] to determine what
// codec keys and pixel formats are supported.
//
// In iOS, the only currently supported keys are [AVVideoCodecKey] and
// [kCVPixelBufferPixelFormatTypeKey]. These keys are mutually
// exclusive—only one may be present. The recommended values are
// [kCMVideoCodecType_JPEG] for [AVVideoCodecKey] and
// [kCVPixelFormatType_420YpCbCr8BiPlanarFullRange] and
// [kCVPixelFormatType_32BGRA] for [kCVPixelBufferPixelFormatTypeKey].
//
// In iOS 6.0 and later, the [AVVideoQualityKey] is supported, and may only be
// used when [AVVideoCodecKey] is set to [AVVideoCodecJPEG].
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCaptureStillImageOutput/outputSettings
//
// [AVVideoCodecJPEG]: https://developer.apple.com/documentation/AVFoundation/AVVideoCodecJPEG
// [AVVideoCodecKey]: https://developer.apple.com/documentation/AVFoundation/AVVideoCodecKey
// [AVVideoQualityKey]: https://developer.apple.com/documentation/AVFoundation/AVVideoQualityKey
// [kCMVideoCodecType_JPEG]: https://developer.apple.com/documentation/CoreMedia/kCMVideoCodecType_JPEG
// [kCVPixelBufferPixelFormatTypeKey]: https://developer.apple.com/documentation/CoreVideo/kCVPixelBufferPixelFormatTypeKey
// [kCVPixelFormatType_32BGRA]: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatType_32BGRA
// [kCVPixelFormatType_420YpCbCr8BiPlanarFullRange]: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatType_420YpCbCr8BiPlanarFullRange
func (c AVCaptureStillImageOutput) OutputSettings() foundation.INSDictionary {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("outputSettings"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (c AVCaptureStillImageOutput) SetOutputSettings(value foundation.INSDictionary) {
	objc.Send[struct{}](c.ID, objc.Sel("setOutputSettings:"), value)
}

// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"context"
	"sync"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coreimage"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/imageio"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VNTargetedImageRequest] class.
var (
	_VNTargetedImageRequestClass     VNTargetedImageRequestClass
	_VNTargetedImageRequestClassOnce sync.Once
)

func getVNTargetedImageRequestClass() VNTargetedImageRequestClass {
	_VNTargetedImageRequestClassOnce.Do(func() {
		_VNTargetedImageRequestClass = VNTargetedImageRequestClass{class: objc.GetClass("VNTargetedImageRequest")}
	})
	return _VNTargetedImageRequestClass
}

// GetVNTargetedImageRequestClass returns the class object for VNTargetedImageRequest.
func GetVNTargetedImageRequestClass() VNTargetedImageRequestClass {
	return getVNTargetedImageRequestClass()
}

type VNTargetedImageRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNTargetedImageRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNTargetedImageRequestClass) Alloc() VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// The abstract superclass for image analysis requests that operate on both
// the processed image and a secondary image.
//
// # Overview
//
// Other Vision request handlers that operate on both the processed image and
// a secondary image inherit from this abstract base class. Instantiate one of
// its subclasses to perform image analysis, and pass in auxiliary image data
// by filling in the `options` dictionary at initialization.
//
// # Creating a Request
//
//   - [VNTargetedImageRequest.InitWithTargetedCGImageOptionsCompletionHandler]: Creates a new request targeting a Core Graphics image, executing the completion handler when done.
//   - [VNTargetedImageRequest.InitWithTargetedCGImageOrientationOptionsCompletionHandler]: Creates a new request targeting a Core Graphics image of known orientation, executing the completion handler when done.
//   - [VNTargetedImageRequest.InitWithTargetedCIImageOptionsCompletionHandler]: Creates a new request targeting a Core Image image.
//   - [VNTargetedImageRequest.InitWithTargetedCIImageOrientationOptionsCompletionHandler]: Creates a new request targeting a Core Image image of known orientation, executing the completion handler when done.
//   - [VNTargetedImageRequest.InitWithTargetedCVPixelBufferOptionsCompletionHandler]: Creates a new request targeting an image in a pixel buffer.
//   - [VNTargetedImageRequest.InitWithTargetedCVPixelBufferOrientationOptionsCompletionHandler]: Creates a new request targeting an image in a pixel buffer of known orientation.
//   - [VNTargetedImageRequest.InitWithTargetedCMSampleBufferOptionsCompletionHandler]: Creates a new request with a completion handler that targets an image in a sample buffer.
//   - [VNTargetedImageRequest.InitWithTargetedCMSampleBufferOrientationOptionsCompletionHandler]: Creates a new request with a completion handler that targets an image of a known orientation in a sample buffer.
//   - [VNTargetedImageRequest.InitWithTargetedImageDataOptionsCompletionHandler]: Creates a new request targeting an image as raw data, executing the completion handler when done.
//   - [VNTargetedImageRequest.InitWithTargetedImageDataOrientationOptionsCompletionHandler]: Creates a new request targeting a raw data image of known orientation, executing the completion handler when done.
//   - [VNTargetedImageRequest.InitWithTargetedImageURLOptionsCompletionHandler]: Creates a new request targeting an image at the specified URL, executing the completion handler when done.
//   - [VNTargetedImageRequest.InitWithTargetedImageURLOrientationOptionsCompletionHandler]: Creates a new request targeting an image of known orientation, at the specified URL, executing the completion handler when done.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest
type VNTargetedImageRequest struct {
	VNImageBasedRequest
}

// VNTargetedImageRequestFromID constructs a [VNTargetedImageRequest] from an objc.ID.
//
// The abstract superclass for image analysis requests that operate on both
// the processed image and a secondary image.
func VNTargetedImageRequestFromID(id objc.ID) VNTargetedImageRequest {
	return VNTargetedImageRequest{VNImageBasedRequest: VNImageBasedRequestFromID(id)}
}

// NOTE: VNTargetedImageRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNTargetedImageRequest] class.
//
// # Creating a Request
//
//   - [IVNTargetedImageRequest.InitWithTargetedCGImageOptionsCompletionHandler]: Creates a new request targeting a Core Graphics image, executing the completion handler when done.
//   - [IVNTargetedImageRequest.InitWithTargetedCGImageOrientationOptionsCompletionHandler]: Creates a new request targeting a Core Graphics image of known orientation, executing the completion handler when done.
//   - [IVNTargetedImageRequest.InitWithTargetedCIImageOptionsCompletionHandler]: Creates a new request targeting a Core Image image.
//   - [IVNTargetedImageRequest.InitWithTargetedCIImageOrientationOptionsCompletionHandler]: Creates a new request targeting a Core Image image of known orientation, executing the completion handler when done.
//   - [IVNTargetedImageRequest.InitWithTargetedCVPixelBufferOptionsCompletionHandler]: Creates a new request targeting an image in a pixel buffer.
//   - [IVNTargetedImageRequest.InitWithTargetedCVPixelBufferOrientationOptionsCompletionHandler]: Creates a new request targeting an image in a pixel buffer of known orientation.
//   - [IVNTargetedImageRequest.InitWithTargetedCMSampleBufferOptionsCompletionHandler]: Creates a new request with a completion handler that targets an image in a sample buffer.
//   - [IVNTargetedImageRequest.InitWithTargetedCMSampleBufferOrientationOptionsCompletionHandler]: Creates a new request with a completion handler that targets an image of a known orientation in a sample buffer.
//   - [IVNTargetedImageRequest.InitWithTargetedImageDataOptionsCompletionHandler]: Creates a new request targeting an image as raw data, executing the completion handler when done.
//   - [IVNTargetedImageRequest.InitWithTargetedImageDataOrientationOptionsCompletionHandler]: Creates a new request targeting a raw data image of known orientation, executing the completion handler when done.
//   - [IVNTargetedImageRequest.InitWithTargetedImageURLOptionsCompletionHandler]: Creates a new request targeting an image at the specified URL, executing the completion handler when done.
//   - [IVNTargetedImageRequest.InitWithTargetedImageURLOrientationOptionsCompletionHandler]: Creates a new request targeting an image of known orientation, at the specified URL, executing the completion handler when done.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest
type IVNTargetedImageRequest interface {
	IVNImageBasedRequest

	// Topic: Creating a Request

	// Creates a new request targeting a Core Graphics image, executing the completion handler when done.
	InitWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting a Core Graphics image of known orientation, executing the completion handler when done.
	InitWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting a Core Image image.
	InitWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting a Core Image image of known orientation, executing the completion handler when done.
	InitWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting an image in a pixel buffer.
	InitWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting an image in a pixel buffer of known orientation.
	InitWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request with a completion handler that targets an image in a sample buffer.
	InitWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request with a completion handler that targets an image of a known orientation in a sample buffer.
	InitWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting an image as raw data, executing the completion handler when done.
	InitWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting a raw data image of known orientation, executing the completion handler when done.
	InitWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting an image at the specified URL, executing the completion handler when done.
	InitWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest
	// Creates a new request targeting an image of known orientation, at the specified URL, executing the completion handler when done.
	InitWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest

	// Creates a new request targeting a Core Graphics image.
	InitWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting a Core Graphics image of known orientation.
	InitWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting a Core Image image.
	InitWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting a Core Image image of known orientation.
	InitWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request that targets an image in a sample buffer.
	InitWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request that targets an image of a known orientation in a sample buffer.
	InitWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting an image in a pixel buffer.
	InitWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting an image in a pixel buffer of known orientation.
	InitWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting an image as raw data.
	InitWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting a raw data image of known orientation.
	InitWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting an image at the specified URL.
	InitWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNTargetedImageRequest
	// Creates a new request targeting an image of known orientation, at the specified URL.
	InitWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest
}

// Init initializes the instance.
func (t VNTargetedImageRequest) Init() VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t VNTargetedImageRequest) Autorelease() VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNTargetedImageRequest creates a new VNTargetedImageRequest instance.
func NewVNTargetedImageRequest() VNTargetedImageRequest {
	class := getVNTargetedImageRequestClass()
	rv := objc.Send[VNTargetedImageRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNTargetedImageRequest] instead.
//
//go:fix inline
func NewTargetedImageRequest() VNTargetedImageRequest {
	return NewVNTargetedImageRequest()
}

// Creates a new Vision request with an optional completion handler.
//
// completionHandler: The block to invoke after the request finishes processing.
//
// # Discussion
//
// Vision executes the completion handler on the same queue that it executes
// the request; however, this queue differs from the one where you called
// [VNImageRequestHandler.PerformRequestsError].
//
// See: https://developer.apple.com/documentation/Vision/VNRequest/init(completionHandler:)
func NewVNTargetedImageRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithCompletionHandler(completionHandler)
}

// Creates a new request targeting a Core Graphics image.
//
// cgImage: The targeted Core Graphics image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCGImage:options:
func NewVNTargetedImageRequestWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:"), cgImage, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCGImageOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCGImageOptions(cgImage, options)
}

// Creates a new request targeting a Core Graphics image, executing the
// completion handler when done.
//
// cgImage: The targeted Core Graphics image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCGImage:options:completionHandler:)
func NewVNTargetedImageRequestWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:completionHandler:"), cgImage, options, _block2)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCGImageOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCGImageOptionsCompletionHandler(cgImage, options, completionHandler)
}

// Creates a new request targeting a Core Graphics image of known orientation.
//
// cgImage: The targeted Core Graphics image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCGImage:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:"), cgImage, orientation, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCGImageOrientationOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCGImageOrientationOptions(cgImage, orientation, options)
}

// Creates a new request targeting a Core Graphics image of known orientation,
// executing the completion handler when done.
//
// cgImage: The targeted Core Graphics image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCGImage:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:completionHandler:"), cgImage, orientation, options, _block3)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCGImageOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage, orientation, options, completionHandler)
}

// Creates a new request targeting a Core Image image.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCIImage:options:
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
func NewVNTargetedImageRequestWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:"), ciImage.ID, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCIImageOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCIImageOptions(ciImage, options)
}

// Creates a new request targeting a Core Image image.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCIImage:options:completionHandler:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
func NewVNTargetedImageRequestWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:completionHandler:"), ciImage, options, _block2)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCIImageOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCIImageOptionsCompletionHandler(ciImage, options, completionHandler)
}

// Creates a new request targeting a Core Image image of known orientation.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCIImage:orientation:options:
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:"), ciImage.ID, orientation, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCIImageOrientationOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCIImageOrientationOptions(ciImage, orientation, options)
}

// Creates a new request targeting a Core Image image of known orientation,
// executing the completion handler when done.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCIImage:orientation:options:completionHandler:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:completionHandler:"), ciImage, orientation, options, _block3)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCIImageOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage, orientation, options, completionHandler)
}

// Creates a new request that targets an image in a sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCMSampleBuffer:options:
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
func NewVNTargetedImageRequestWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:"), sampleBuffer, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCMSampleBufferOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCMSampleBufferOptions(sampleBuffer, options)
}

// Creates a new request with a completion handler that targets an image in a
// sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The callback the system invokes when the request finishes executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCMSampleBuffer:options:completionHandler:)
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
func NewVNTargetedImageRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:completionHandler:"), sampleBuffer, options, _block2)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCMSampleBufferOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer, options, completionHandler)
}

// Creates a new request that targets an image of a known orientation in a
// sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// orientation: The EXIF orientation of the image. See [CGImagePropertyOrientation] for
// supported orientation values.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCMSampleBuffer:orientation:options:
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
// [CGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/CGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:"), sampleBuffer, orientation, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCMSampleBufferOrientationOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer, orientation, options)
}

// Creates a new request with a completion handler that targets an image of a
// known orientation in a sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// orientation: The EXIF orientation of the image. See [CGImagePropertyOrientation] for
// supported orientations.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The callback the system invokes when the request finishes executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCMSampleBuffer:orientation:options:completionHandler:)
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
// [CGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/CGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:completionHandler:"), sampleBuffer, orientation, options, _block3)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer, orientation, options, completionHandler)
}

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCVPixelBuffer:options:
func NewVNTargetedImageRequestWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:"), pixelBuffer, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCVPixelBufferOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCVPixelBufferOptions(pixelBuffer, options)
}

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCVPixelBuffer:options:completionHandler:)
func NewVNTargetedImageRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:completionHandler:"), pixelBuffer, options, _block2)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCVPixelBufferOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer, options, completionHandler)
}

// Creates a new request targeting an image in a pixel buffer of known
// orientation.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCVPixelBuffer:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:"), pixelBuffer, orientation, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCVPixelBufferOrientationOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer, orientation, options)
}

// Creates a new request targeting an image in a pixel buffer of known
// orientation.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCVPixelBuffer:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:completionHandler:"), pixelBuffer, orientation, options, _block3)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer, orientation, options, completionHandler)
}

// Creates a new request targeting an image as raw data.
//
// imageData: The data containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageData:options:
func NewVNTargetedImageRequestWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:"), imageData, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageDataOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageDataOptions(imageData, options)
}

// Creates a new request targeting an image as raw data, executing the
// completion handler when done.
//
// imageData: The data containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageData:options:completionHandler:)
func NewVNTargetedImageRequestWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:completionHandler:"), imageData, options, _block2)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageDataOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageDataOptionsCompletionHandler(imageData, options, completionHandler)
}

// Creates a new request targeting a raw data image of known orientation.
//
// imageData: The data containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageData:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:"), imageData, orientation, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageDataOrientationOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageDataOrientationOptions(imageData, orientation, options)
}

// Creates a new request targeting a raw data image of known orientation,
// executing the completion handler when done.
//
// imageData: The data containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageData:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:completionHandler:"), imageData, orientation, options, _block3)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageDataOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData, orientation, options, completionHandler)
}

// Creates a new request targeting an image at the specified URL.
//
// imageURL: The URL of the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageURL:options:
func NewVNTargetedImageRequestWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:"), imageURL, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageURLOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageURLOptions(imageURL, options)
}

// Creates a new request targeting an image at the specified URL, executing
// the completion handler when done.
//
// imageURL: The URL of the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageURL:options:completionHandler:)
func NewVNTargetedImageRequestWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:completionHandler:"), imageURL, options, _block2)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageURLOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageURLOptionsCompletionHandler(imageURL, options, completionHandler)
}

// Creates a new request targeting an image of known orientation, at the
// specified URL.
//
// imageURL: The URL of the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageURL:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:"), imageURL, orientation, options)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageURLOrientationOptions] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageURLOrientationOptions(imageURL, orientation, options)
}

// Creates a new request targeting an image of known orientation, at the
// specified URL, executing the completion handler when done.
//
// imageURL: The URL of the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageURL:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func NewVNTargetedImageRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNTargetedImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:completionHandler:"), imageURL, orientation, options, _block3)
	return VNTargetedImageRequestFromID(rv)
}

// Deprecated: Use [NewVNTargetedImageRequestWithTargetedImageURLOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewTargetedImageRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	return NewVNTargetedImageRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL, orientation, options, completionHandler)
}

// Creates a new request targeting a Core Graphics image, executing the
// completion handler when done.
//
// cgImage: The targeted Core Graphics image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCGImage:options:completionHandler:)
func (t VNTargetedImageRequest) InitWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCGImage:options:completionHandler:"), cgImage, options, _block2)
	return rv
}

// Creates a new request targeting a Core Graphics image of known orientation,
// executing the completion handler when done.
//
// cgImage: The targeted Core Graphics image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCGImage:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCGImage:orientation:options:completionHandler:"), cgImage, orientation, options, _block3)
	return rv
}

// Creates a new request targeting a Core Image image.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCIImage:options:completionHandler:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
func (t VNTargetedImageRequest) InitWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCIImage:options:completionHandler:"), ciImage, options, _block2)
	return rv
}

// Creates a new request targeting a Core Image image of known orientation,
// executing the completion handler when done.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCIImage:orientation:options:completionHandler:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCIImage:orientation:options:completionHandler:"), ciImage, orientation, options, _block3)
	return rv
}

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCVPixelBuffer:options:completionHandler:)
func (t VNTargetedImageRequest) InitWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:completionHandler:"), pixelBuffer, options, _block2)
	return rv
}

// Creates a new request targeting an image in a pixel buffer of known
// orientation.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCVPixelBuffer:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:completionHandler:"), pixelBuffer, orientation, options, _block3)
	return rv
}

// Creates a new request with a completion handler that targets an image in a
// sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The callback the system invokes when the request finishes executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCMSampleBuffer:options:completionHandler:)
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
func (t VNTargetedImageRequest) InitWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:completionHandler:"), sampleBuffer, options, _block2)
	return rv
}

// Creates a new request with a completion handler that targets an image of a
// known orientation in a sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// orientation: The EXIF orientation of the image. See [CGImagePropertyOrientation] for
// supported orientations.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The callback the system invokes when the request finishes executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCMSampleBuffer:orientation:options:completionHandler:)
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
// [CGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/CGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:completionHandler:"), sampleBuffer, orientation, options, _block3)
	return rv
}

// Creates a new request targeting an image as raw data, executing the
// completion handler when done.
//
// imageData: The data containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageData:options:completionHandler:)
func (t VNTargetedImageRequest) InitWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageData:options:completionHandler:"), imageData, options, _block2)
	return rv
}

// Creates a new request targeting a raw data image of known orientation,
// executing the completion handler when done.
//
// imageData: The data containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageData:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageData:orientation:options:completionHandler:"), imageData, orientation, options, _block3)
	return rv
}

// Creates a new request targeting an image at the specified URL, executing
// the completion handler when done.
//
// imageURL: The URL of the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageURL:options:completionHandler:)
func (t VNTargetedImageRequest) InitWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageURL:options:completionHandler:"), imageURL, options, _block2)
	return rv
}

// Creates a new request targeting an image of known orientation, at the
// specified URL, executing the completion handler when done.
//
// imageURL: The URL of the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedImageURL:orientation:options:completionHandler:)
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNTargetedImageRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageURL:orientation:options:completionHandler:"), imageURL, orientation, options, _block3)
	return rv
}

// Creates a new request targeting a Core Graphics image.
//
// cgImage: The targeted Core Graphics image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCGImage:options:
func (t VNTargetedImageRequest) InitWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCGImage:options:"), cgImage, options)
	return rv
}

// Creates a new request targeting a Core Graphics image of known orientation.
//
// cgImage: The targeted Core Graphics image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCGImage:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCGImage:orientation:options:"), cgImage, orientation, options)
	return rv
}

// Creates a new request targeting a Core Image image.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCIImage:options:
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
func (t VNTargetedImageRequest) InitWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCIImage:options:"), ciImage.ID, options)
	return rv
}

// Creates a new request targeting a Core Image image of known orientation.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCIImage:orientation:options:
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCIImage:orientation:options:"), ciImage.ID, orientation, options)
	return rv
}

// Creates a new request that targets an image in a sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCMSampleBuffer:options:
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
func (t VNTargetedImageRequest) InitWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:"), sampleBuffer, options)
	return rv
}

// Creates a new request that targets an image of a known orientation in a
// sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// orientation: The EXIF orientation of the image. See [CGImagePropertyOrientation] for
// supported orientation values.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCMSampleBuffer:orientation:options:
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
// [CGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/CGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:"), sampleBuffer, orientation, options)
	return rv
}

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCVPixelBuffer:options:
func (t VNTargetedImageRequest) InitWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:"), pixelBuffer, options)
	return rv
}

// Creates a new request targeting an image in a pixel buffer of known
// orientation.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCVPixelBuffer:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:"), pixelBuffer, orientation, options)
	return rv
}

// Creates a new request targeting an image as raw data.
//
// imageData: The data containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageData:options:
func (t VNTargetedImageRequest) InitWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageData:options:"), imageData, options)
	return rv
}

// Creates a new request targeting a raw data image of known orientation.
//
// imageData: The data containing the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageData:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageData:orientation:options:"), imageData, orientation, options)
	return rv
}

// Creates a new request targeting an image at the specified URL.
//
// imageURL: The URL of the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageURL:options:
func (t VNTargetedImageRequest) InitWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageURL:options:"), imageURL, options)
	return rv
}

// Creates a new request targeting an image of known orientation, at the
// specified URL.
//
// imageURL: The URL of the targeted image.
//
// orientation: The orientation of the image buffer, based on EXIF specification and
// superseding other orientation information. The value must be an integer
// from `1` to `8`; see [kCGImagePropertyOrientation] for details.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageURL:orientation:options:
//
// [kCGImagePropertyOrientation]: https://developer.apple.com/documentation/ImageIO/kCGImagePropertyOrientation
func (t VNTargetedImageRequest) InitWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNTargetedImageRequest {
	rv := objc.Send[VNTargetedImageRequest](t.ID, objc.Sel("initWithTargetedImageURL:orientation:options:"), imageURL, orientation, options)
	return rv
}

// InitWithTargetedCGImageOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCGImageOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCGImageOptionsSync(ctx context.Context, cgImage coregraphics.CGImageRef, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCGImageOptionsCompletionHandler(cgImage, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedCGImageOrientationOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCGImageOrientationOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCGImageOrientationOptionsSync(ctx context.Context, cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage, orientation, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedCIImageOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCIImageOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCIImageOptionsSync(ctx context.Context, ciImage *coreimage.CIImage, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCIImageOptionsCompletionHandler(ciImage, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedCIImageOrientationOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCIImageOrientationOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCIImageOrientationOptionsSync(ctx context.Context, ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage, orientation, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedCVPixelBufferOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCVPixelBufferOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCVPixelBufferOptionsSync(ctx context.Context, pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedCVPixelBufferOrientationOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCVPixelBufferOrientationOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCVPixelBufferOrientationOptionsSync(ctx context.Context, pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer, orientation, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedCMSampleBufferOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCMSampleBufferOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCMSampleBufferOptionsSync(ctx context.Context, sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedCMSampleBufferOrientationOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedCMSampleBufferOrientationOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedCMSampleBufferOrientationOptionsSync(ctx context.Context, sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer, orientation, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedImageDataOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedImageDataOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedImageDataOptionsSync(ctx context.Context, imageData foundation.NSData, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedImageDataOptionsCompletionHandler(imageData, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedImageDataOrientationOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedImageDataOrientationOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedImageDataOrientationOptionsSync(ctx context.Context, imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedImageDataOrientationOptionsCompletionHandler(imageData, orientation, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedImageURLOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedImageURLOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedImageURLOptionsSync(ctx context.Context, imageURL foundation.NSURL, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedImageURLOptionsCompletionHandler(imageURL, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// InitWithTargetedImageURLOrientationOptionsSync is a synchronous wrapper around [VNTargetedImageRequest.InitWithTargetedImageURLOrientationOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t VNTargetedImageRequest) InitWithTargetedImageURLOrientationOptionsSync(ctx context.Context, imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	t.InitWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL, orientation, options, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

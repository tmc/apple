// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coreimage"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/imageio"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VNHomographicImageRegistrationRequest] class.
var (
	_VNHomographicImageRegistrationRequestClass     VNHomographicImageRegistrationRequestClass
	_VNHomographicImageRegistrationRequestClassOnce sync.Once
)

func getVNHomographicImageRegistrationRequestClass() VNHomographicImageRegistrationRequestClass {
	_VNHomographicImageRegistrationRequestClassOnce.Do(func() {
		_VNHomographicImageRegistrationRequestClass = VNHomographicImageRegistrationRequestClass{class: objc.GetClass("VNHomographicImageRegistrationRequest")}
	})
	return _VNHomographicImageRegistrationRequestClass
}

// GetVNHomographicImageRegistrationRequestClass returns the class object for VNHomographicImageRegistrationRequest.
func GetVNHomographicImageRegistrationRequestClass() VNHomographicImageRegistrationRequestClass {
	return getVNHomographicImageRegistrationRequestClass()
}

type VNHomographicImageRegistrationRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNHomographicImageRegistrationRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNHomographicImageRegistrationRequestClass) Alloc() VNHomographicImageRegistrationRequest {
	rv := objc.Send[VNHomographicImageRegistrationRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// An image-analysis request that determines the perspective warp matrix
// necessary to align the content of two images.
//
// # Overview
//
// Create and perform a homographic image registration request to align
// content in two images through a homography. A homography is an isomorphism
// of projected spaces, a bijection that maps lines to lines.
//
// See: https://developer.apple.com/documentation/Vision/VNHomographicImageRegistrationRequest
type VNHomographicImageRegistrationRequest struct {
	VNImageRegistrationRequest
}

// VNHomographicImageRegistrationRequestFromID constructs a [VNHomographicImageRegistrationRequest] from an objc.ID.
//
// An image-analysis request that determines the perspective warp matrix
// necessary to align the content of two images.
func VNHomographicImageRegistrationRequestFromID(id objc.ID) VNHomographicImageRegistrationRequest {
	return VNHomographicImageRegistrationRequest{VNImageRegistrationRequest: VNImageRegistrationRequestFromID(id)}
}

// NOTE: VNHomographicImageRegistrationRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNHomographicImageRegistrationRequest] class.
//
// See: https://developer.apple.com/documentation/Vision/VNHomographicImageRegistrationRequest
type IVNHomographicImageRegistrationRequest interface {
	IVNImageRegistrationRequest
}

// Init initializes the instance.
func (h VNHomographicImageRegistrationRequest) Init() VNHomographicImageRegistrationRequest {
	rv := objc.Send[VNHomographicImageRegistrationRequest](h.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (h VNHomographicImageRegistrationRequest) Autorelease() VNHomographicImageRegistrationRequest {
	rv := objc.Send[VNHomographicImageRegistrationRequest](h.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNHomographicImageRegistrationRequest creates a new VNHomographicImageRegistrationRequest instance.
func NewVNHomographicImageRegistrationRequest() VNHomographicImageRegistrationRequest {
	class := getVNHomographicImageRegistrationRequestClass()
	rv := objc.Send[VNHomographicImageRegistrationRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequest] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequest() VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequest()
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
func NewVNHomographicImageRegistrationRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithCompletionHandler(completionHandler)
}

// Creates a new request targeting a Core Graphics image.
//
// cgImage: The targeted Core Graphics image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCGImage:options:
func NewVNHomographicImageRegistrationRequestWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:"), cgImage, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCGImageOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCGImageOptions(cgImage, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:completionHandler:"), cgImage, options, _block2)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler(cgImage, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:"), cgImage, orientation, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptions(cgImage, orientation, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:completionHandler:"), cgImage, orientation, options, _block3)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage, orientation, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:"), ciImage.ID, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCIImageOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCIImageOptions(ciImage, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:completionHandler:"), ciImage, options, _block2)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler(ciImage, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:"), ciImage.ID, orientation, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptions(ciImage, orientation, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:completionHandler:"), ciImage, orientation, options, _block3)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage, orientation, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:"), sampleBuffer, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptions(sampleBuffer, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:completionHandler:"), sampleBuffer, options, _block2)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:"), sampleBuffer, orientation, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer, orientation, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:completionHandler:"), sampleBuffer, orientation, options, _block3)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer, orientation, options, completionHandler)
}

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCVPixelBuffer:options:
func NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:"), pixelBuffer, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptions(pixelBuffer, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:completionHandler:"), pixelBuffer, options, _block2)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:"), pixelBuffer, orientation, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer, orientation, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:completionHandler:"), pixelBuffer, orientation, options, _block3)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer, orientation, options, completionHandler)
}

// Creates a new request targeting an image as raw data.
//
// imageData: The data containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageData:options:
func NewVNHomographicImageRegistrationRequestWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:"), imageData, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageDataOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageDataOptions(imageData, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:completionHandler:"), imageData, options, _block2)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler(imageData, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:"), imageData, orientation, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptions(imageData, orientation, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:completionHandler:"), imageData, orientation, options, _block3)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData, orientation, options, completionHandler)
}

// Creates a new request targeting an image at the specified URL.
//
// imageURL: The URL of the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageURL:options:
func NewVNHomographicImageRegistrationRequestWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:"), imageURL, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageURLOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageURLOptions(imageURL, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:completionHandler:"), imageURL, options, _block2)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler(imageURL, options, completionHandler)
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
func NewVNHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:"), imageURL, orientation, options)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptions] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptions(imageURL, orientation, options)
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
func NewVNHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:completionHandler:"), imageURL, orientation, options, _block3)
	return VNHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNHomographicImageRegistrationRequest {
	return NewVNHomographicImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL, orientation, options, completionHandler)
}

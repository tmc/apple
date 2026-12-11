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

// The class instance for the [VNImageRegistrationRequest] class.
var (
	_VNImageRegistrationRequestClass     VNImageRegistrationRequestClass
	_VNImageRegistrationRequestClassOnce sync.Once
)

func getVNImageRegistrationRequestClass() VNImageRegistrationRequestClass {
	_VNImageRegistrationRequestClassOnce.Do(func() {
		_VNImageRegistrationRequestClass = VNImageRegistrationRequestClass{class: objc.GetClass("VNImageRegistrationRequest")}
	})
	return _VNImageRegistrationRequestClass
}

// GetVNImageRegistrationRequestClass returns the class object for VNImageRegistrationRequest.
func GetVNImageRegistrationRequestClass() VNImageRegistrationRequestClass {
	return getVNImageRegistrationRequestClass()
}

type VNImageRegistrationRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNImageRegistrationRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNImageRegistrationRequestClass) Alloc() VNImageRegistrationRequest {
	rv := objc.Send[VNImageRegistrationRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// The abstract superclass for image-analysis requests that align images
// according to their content.
//
// # Overview
//
// This abstract superclass forms the basis of image alignment or registration
// requests. Make specific requests through one of its subclasses,
// [VNTranslationalImageRegistrationRequest] or
// [VNHomographicImageRegistrationRequest]. Don’t create an instance of this
// superclass yourself.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRegistrationRequest
type VNImageRegistrationRequest struct {
	VNTargetedImageRequest
}

// VNImageRegistrationRequestFromID constructs a [VNImageRegistrationRequest] from an objc.ID.
//
// The abstract superclass for image-analysis requests that align images
// according to their content.
func VNImageRegistrationRequestFromID(id objc.ID) VNImageRegistrationRequest {
	return VNImageRegistrationRequest{VNTargetedImageRequest: VNTargetedImageRequestFromID(id)}
}

// NOTE: VNImageRegistrationRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNImageRegistrationRequest] class.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRegistrationRequest
type IVNImageRegistrationRequest interface {
	IVNTargetedImageRequest
}

// Init initializes the instance.
func (i VNImageRegistrationRequest) Init() VNImageRegistrationRequest {
	rv := objc.Send[VNImageRegistrationRequest](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i VNImageRegistrationRequest) Autorelease() VNImageRegistrationRequest {
	rv := objc.Send[VNImageRegistrationRequest](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNImageRegistrationRequest creates a new VNImageRegistrationRequest instance.
func NewVNImageRegistrationRequest() VNImageRegistrationRequest {
	class := getVNImageRegistrationRequestClass()
	rv := objc.Send[VNImageRegistrationRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNImageRegistrationRequest] instead.
//
//go:fix inline
func NewImageRegistrationRequest() VNImageRegistrationRequest {
	return NewVNImageRegistrationRequest()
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
func NewVNImageRegistrationRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithCompletionHandler(completionHandler)
}

// Creates a new request targeting a Core Graphics image.
//
// cgImage: The targeted Core Graphics image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCGImage:options:
func NewVNImageRegistrationRequestWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:"), cgImage, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCGImageOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCGImageOptions(cgImage, options)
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
func NewVNImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:completionHandler:"), cgImage, options, _block2)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler(cgImage, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:"), cgImage, orientation, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptions(cgImage, orientation, options)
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
func NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:completionHandler:"), cgImage, orientation, options, _block3)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage, orientation, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:"), ciImage.ID, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCIImageOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCIImageOptions(ciImage, options)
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
func NewVNImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:completionHandler:"), ciImage, options, _block2)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler(ciImage, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:"), ciImage.ID, orientation, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptions(ciImage, orientation, options)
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
func NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:completionHandler:"), ciImage, orientation, options, _block3)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage, orientation, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:"), sampleBuffer, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptions(sampleBuffer, options)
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
func NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:completionHandler:"), sampleBuffer, options, _block2)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:"), sampleBuffer, orientation, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer, orientation, options)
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
func NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:completionHandler:"), sampleBuffer, orientation, options, _block3)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer, orientation, options, completionHandler)
}

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCVPixelBuffer:options:
func NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:"), pixelBuffer, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptions(pixelBuffer, options)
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
func NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:completionHandler:"), pixelBuffer, options, _block2)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:"), pixelBuffer, orientation, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer, orientation, options)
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
func NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:completionHandler:"), pixelBuffer, orientation, options, _block3)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer, orientation, options, completionHandler)
}

// Creates a new request targeting an image as raw data.
//
// imageData: The data containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageData:options:
func NewVNImageRegistrationRequestWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:"), imageData, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageDataOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageDataOptions(imageData, options)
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
func NewVNImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:completionHandler:"), imageData, options, _block2)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler(imageData, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:"), imageData, orientation, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptions(imageData, orientation, options)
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
func NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:completionHandler:"), imageData, orientation, options, _block3)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData, orientation, options, completionHandler)
}

// Creates a new request targeting an image at the specified URL.
//
// imageURL: The URL of the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageURL:options:
func NewVNImageRegistrationRequestWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:"), imageURL, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageURLOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageURLOptions(imageURL, options)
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
func NewVNImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:completionHandler:"), imageURL, options, _block2)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler(imageURL, options, completionHandler)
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
func NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:"), imageURL, orientation, options)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptions] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptions(imageURL, orientation, options)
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
func NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:completionHandler:"), imageURL, orientation, options, _block3)
	return VNImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler] instead.
//
//go:fix inline
func NewImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNImageRegistrationRequest {
	return NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL, orientation, options, completionHandler)
}

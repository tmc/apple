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

// Deprecated: use NewVNImageRegistrationRequest instead.
var NewImageRegistrationRequest = NewVNImageRegistrationRequest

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

// Deprecated: use NewVNImageRegistrationRequestWithCompletionHandler instead.
var NewImageRegistrationRequestWithCompletionHandler = NewVNImageRegistrationRequestWithCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCGImageOptions instead.
var NewImageRegistrationRequestWithTargetedCGImageOptions = NewVNImageRegistrationRequestWithTargetedCGImageOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCGImageOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptions instead.
var NewImageRegistrationRequestWithTargetedCGImageOrientationOptions = NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCGImageOrientationOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCIImageOptions instead.
var NewImageRegistrationRequestWithTargetedCIImageOptions = NewVNImageRegistrationRequestWithTargetedCIImageOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCIImageOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptions instead.
var NewImageRegistrationRequestWithTargetedCIImageOrientationOptions = NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCIImageOrientationOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptions instead.
var NewImageRegistrationRequestWithTargetedCMSampleBufferOptions = NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCMSampleBufferOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions instead.
var NewImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions = NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptions instead.
var NewImageRegistrationRequestWithTargetedCVPixelBufferOptions = NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCVPixelBufferOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions instead.
var NewImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions = NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageDataOptions instead.
var NewImageRegistrationRequestWithTargetedImageDataOptions = NewVNImageRegistrationRequestWithTargetedImageDataOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedImageDataOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptions instead.
var NewImageRegistrationRequestWithTargetedImageDataOrientationOptions = NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedImageDataOrientationOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageURLOptions instead.
var NewImageRegistrationRequestWithTargetedImageURLOptions = NewVNImageRegistrationRequestWithTargetedImageURLOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedImageURLOptionsCompletionHandler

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptions instead.
var NewImageRegistrationRequestWithTargetedImageURLOrientationOptions = NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptions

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

// Deprecated: use NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler instead.
var NewImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler = NewVNImageRegistrationRequestWithTargetedImageURLOrientationOptionsCompletionHandler

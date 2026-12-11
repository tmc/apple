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

// The class instance for the [VNGenerateOpticalFlowRequest] class.
var (
	_VNGenerateOpticalFlowRequestClass     VNGenerateOpticalFlowRequestClass
	_VNGenerateOpticalFlowRequestClassOnce sync.Once
)

func getVNGenerateOpticalFlowRequestClass() VNGenerateOpticalFlowRequestClass {
	_VNGenerateOpticalFlowRequestClassOnce.Do(func() {
		_VNGenerateOpticalFlowRequestClass = VNGenerateOpticalFlowRequestClass{class: objc.GetClass("VNGenerateOpticalFlowRequest")}
	})
	return _VNGenerateOpticalFlowRequestClass
}

// GetVNGenerateOpticalFlowRequestClass returns the class object for VNGenerateOpticalFlowRequest.
func GetVNGenerateOpticalFlowRequestClass() VNGenerateOpticalFlowRequestClass {
	return getVNGenerateOpticalFlowRequestClass()
}

type VNGenerateOpticalFlowRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNGenerateOpticalFlowRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNGenerateOpticalFlowRequestClass) Alloc() VNGenerateOpticalFlowRequest {
	rv := objc.Send[VNGenerateOpticalFlowRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// An object that generates directional change vectors for each pixel in the
// targeted image.
//
// # Overview
//
// This request operates at a pixel level, so both images need to have the
// same dimensions to successfully perform the analysis. Setting a region of
// interest limits the region in which the analysis occurs. However, the
// system reports the resulting observation at full resolution.
//
// Optical flow requests are resource-intensive, so create only one request at
// a time, and release it immediately after generating optical flows.
//
// # Configuring the Request
//
//   - [VNGenerateOpticalFlowRequest.ComputationAccuracy]: The accuracy level for computing optical flow.
//   - [VNGenerateOpticalFlowRequest.SetComputationAccuracy]
//   - [VNGenerateOpticalFlowRequest.OutputPixelFormat]: The output buffer’s pixel format.
//   - [VNGenerateOpticalFlowRequest.SetOutputPixelFormat]
//   - [VNGenerateOpticalFlowRequest.KeepNetworkOutput]: A Boolean value that indicates whether to keep the raw pixel buffer coming from the machine learning network.
//   - [VNGenerateOpticalFlowRequest.SetKeepNetworkOutput]
//
// See: https://developer.apple.com/documentation/Vision/VNGenerateOpticalFlowRequest
type VNGenerateOpticalFlowRequest struct {
	VNTargetedImageRequest
}

// VNGenerateOpticalFlowRequestFromID constructs a [VNGenerateOpticalFlowRequest] from an objc.ID.
//
// An object that generates directional change vectors for each pixel in the
// targeted image.
func VNGenerateOpticalFlowRequestFromID(id objc.ID) VNGenerateOpticalFlowRequest {
	return VNGenerateOpticalFlowRequest{VNTargetedImageRequest: VNTargetedImageRequestFromID(id)}
}

// NOTE: VNGenerateOpticalFlowRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNGenerateOpticalFlowRequest] class.
//
// # Configuring the Request
//
//   - [IVNGenerateOpticalFlowRequest.ComputationAccuracy]: The accuracy level for computing optical flow.
//   - [IVNGenerateOpticalFlowRequest.SetComputationAccuracy]
//   - [IVNGenerateOpticalFlowRequest.OutputPixelFormat]: The output buffer’s pixel format.
//   - [IVNGenerateOpticalFlowRequest.SetOutputPixelFormat]
//   - [IVNGenerateOpticalFlowRequest.KeepNetworkOutput]: A Boolean value that indicates whether to keep the raw pixel buffer coming from the machine learning network.
//   - [IVNGenerateOpticalFlowRequest.SetKeepNetworkOutput]
//
// See: https://developer.apple.com/documentation/Vision/VNGenerateOpticalFlowRequest
type IVNGenerateOpticalFlowRequest interface {
	IVNTargetedImageRequest

	// Topic: Configuring the Request

	// The accuracy level for computing optical flow.
	ComputationAccuracy() VNGenerateOpticalFlowRequestComputationAccuracy
	SetComputationAccuracy(value VNGenerateOpticalFlowRequestComputationAccuracy)
	// The output buffer’s pixel format.
	OutputPixelFormat() uint32
	SetOutputPixelFormat(value uint32)
	// A Boolean value that indicates whether to keep the raw pixel buffer coming from the machine learning network.
	KeepNetworkOutput() bool
	SetKeepNetworkOutput(value bool)
}

// Init initializes the instance.
func (g VNGenerateOpticalFlowRequest) Init() VNGenerateOpticalFlowRequest {
	rv := objc.Send[VNGenerateOpticalFlowRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g VNGenerateOpticalFlowRequest) Autorelease() VNGenerateOpticalFlowRequest {
	rv := objc.Send[VNGenerateOpticalFlowRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNGenerateOpticalFlowRequest creates a new VNGenerateOpticalFlowRequest instance.
func NewVNGenerateOpticalFlowRequest() VNGenerateOpticalFlowRequest {
	class := getVNGenerateOpticalFlowRequestClass()
	rv := objc.Send[VNGenerateOpticalFlowRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewVNGenerateOpticalFlowRequest instead.
var NewGenerateOpticalFlowRequest = NewVNGenerateOpticalFlowRequest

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
func NewVNGenerateOpticalFlowRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithCompletionHandler = NewVNGenerateOpticalFlowRequestWithCompletionHandler

// Creates a new request targeting a Core Graphics image.
//
// cgImage: The targeted Core Graphics image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCGImage:options:
func NewVNGenerateOpticalFlowRequestWithTargetedCGImageOptions(cgImage coregraphics.CGImageRef, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:"), cgImage, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCGImageOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCGImageOptions = NewVNGenerateOpticalFlowRequestWithTargetedCGImageOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedCGImageOptionsCompletionHandler(cgImage coregraphics.CGImageRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:options:completionHandler:"), cgImage, options, _block2)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCGImageOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCGImageOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCGImageOptionsCompletionHandler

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
func NewVNGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptions(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:"), cgImage, orientation, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptions = NewVNGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptionsCompletionHandler(cgImage coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCGImage:orientation:options:completionHandler:"), cgImage, orientation, options, _block3)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCGImageOrientationOptionsCompletionHandler

// Creates a new request targeting a Core Image image.
//
// ciImage: The [CIImage] encapsulating the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCIImage:options:
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
func NewVNGenerateOpticalFlowRequestWithTargetedCIImageOptions(ciImage *coreimage.CIImage, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:"), ciImage.ID, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCIImageOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCIImageOptions = NewVNGenerateOpticalFlowRequestWithTargetedCIImageOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedCIImageOptionsCompletionHandler(ciImage *coreimage.CIImage, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:options:completionHandler:"), ciImage, options, _block2)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCIImageOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCIImageOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCIImageOptionsCompletionHandler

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
func NewVNGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptions(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:"), ciImage.ID, orientation, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptions = NewVNGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptionsCompletionHandler(ciImage *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCIImage:orientation:options:completionHandler:"), ciImage, orientation, options, _block3)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCIImageOrientationOptionsCompletionHandler

// Creates a new request that targets an image in a sample buffer.
//
// sampleBuffer: A sample buffer containing a valid [imageBuffer].
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCMSampleBuffer:options:
//
// [imageBuffer]: https://developer.apple.com/documentation/CoreMedia/CMSampleBuffer/imageBuffer
func NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:"), sampleBuffer, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptions = NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:options:completionHandler:"), sampleBuffer, options, _block2)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOptionsCompletionHandler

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
func NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:"), sampleBuffer, orientation, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptions = NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCMSampleBuffer:orientation:options:completionHandler:"), sampleBuffer, orientation, options, _block3)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCMSampleBufferOrientationOptionsCompletionHandler

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedCVPixelBuffer:options:
func NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:"), pixelBuffer, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptions = NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptions

// Creates a new request targeting an image in a pixel buffer.
//
// pixelBuffer: The pixel buffer containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// completionHandler: The block to invoke when the request has finished executing.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/init(targetedCVPixelBuffer:options:completionHandler:)
func NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:options:completionHandler:"), pixelBuffer, options, _block2)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOptionsCompletionHandler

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
func NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:"), pixelBuffer, orientation, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptions = NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedCVPixelBuffer:orientation:options:completionHandler:"), pixelBuffer, orientation, options, _block3)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedCVPixelBufferOrientationOptionsCompletionHandler

// Creates a new request targeting an image as raw data.
//
// imageData: The data containing the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageData:options:
func NewVNGenerateOpticalFlowRequestWithTargetedImageDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:"), imageData, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageDataOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedImageDataOptions = NewVNGenerateOpticalFlowRequestWithTargetedImageDataOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedImageDataOptionsCompletionHandler(imageData foundation.NSData, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:options:completionHandler:"), imageData, options, _block2)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageDataOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedImageDataOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedImageDataOptionsCompletionHandler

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
func NewVNGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:"), imageData, orientation, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptions = NewVNGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptionsCompletionHandler(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageData:orientation:options:completionHandler:"), imageData, orientation, options, _block3)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedImageDataOrientationOptionsCompletionHandler

// Creates a new request targeting an image at the specified URL.
//
// imageURL: The URL of the targeted image.
//
// options: A dictionary with options specifying auxiliary information for the image.
//
// See: https://developer.apple.com/documentation/Vision/VNTargetedImageRequest/initWithTargetedImageURL:options:
func NewVNGenerateOpticalFlowRequestWithTargetedImageURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:"), imageURL, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageURLOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedImageURLOptions = NewVNGenerateOpticalFlowRequestWithTargetedImageURLOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedImageURLOptionsCompletionHandler(imageURL foundation.NSURL, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:options:completionHandler:"), imageURL, options, _block2)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageURLOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedImageURLOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedImageURLOptionsCompletionHandler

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
func NewVNGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNGenerateOpticalFlowRequest {
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:"), imageURL, orientation, options)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptions instead.
var NewGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptions = NewVNGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptions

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
func NewVNGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptionsCompletionHandler(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary, completionHandler VNRequestErrorHandler) VNGenerateOpticalFlowRequest {
	_block3, _cleanup3 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup3()
	instance := getVNGenerateOpticalFlowRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithTargetedImageURL:orientation:options:completionHandler:"), imageURL, orientation, options, _block3)
	return VNGenerateOpticalFlowRequestFromID(rv)
}

// Deprecated: use NewVNGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptionsCompletionHandler instead.
var NewGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptionsCompletionHandler = NewVNGenerateOpticalFlowRequestWithTargetedImageURLOrientationOptionsCompletionHandler

// The accuracy level for computing optical flow.
//
// See: https://developer.apple.com/documentation/Vision/VNGenerateOpticalFlowRequest/computationAccuracy-swift.property
func (g VNGenerateOpticalFlowRequest) ComputationAccuracy() VNGenerateOpticalFlowRequestComputationAccuracy {
	rv := objc.Send[VNGenerateOpticalFlowRequestComputationAccuracy](g.ID, objc.Sel("computationAccuracy"))
	return VNGenerateOpticalFlowRequestComputationAccuracy(rv)
}
func (g VNGenerateOpticalFlowRequest) SetComputationAccuracy(value VNGenerateOpticalFlowRequestComputationAccuracy) {
	objc.Send[struct{}](g.ID, objc.Sel("setComputationAccuracy:"), value)
}

// The output buffer’s pixel format.
//
// See: https://developer.apple.com/documentation/Vision/VNGenerateOpticalFlowRequest/outputPixelFormat
func (g VNGenerateOpticalFlowRequest) OutputPixelFormat() uint32 {
	rv := objc.Send[uint32](g.ID, objc.Sel("outputPixelFormat"))
	return rv
}
func (g VNGenerateOpticalFlowRequest) SetOutputPixelFormat(value uint32) {
	objc.Send[struct{}](g.ID, objc.Sel("setOutputPixelFormat:"), value)
}

// A Boolean value that indicates whether to keep the raw pixel buffer coming
// from the machine learning network.
//
// # Discussion
//
// The default is false. When you set this to true, the system ignores
// [VNGenerateOpticalFlowRequest.OutputPixelFormat]. Setting this for revision
// 1 has no effect because it’s not machine learning-based.
//
// See: https://developer.apple.com/documentation/Vision/VNGenerateOpticalFlowRequest/keepNetworkOutput
func (g VNGenerateOpticalFlowRequest) KeepNetworkOutput() bool {
	rv := objc.Send[bool](g.ID, objc.Sel("keepNetworkOutput"))
	return rv
}
func (g VNGenerateOpticalFlowRequest) SetKeepNetworkOutput(value bool) {
	objc.Send[struct{}](g.ID, objc.Sel("setKeepNetworkOutput:"), value)
}

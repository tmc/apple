// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/avfoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/coreimage"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/imageio"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VNImageRequestHandler] class.
var (
	_VNImageRequestHandlerClass     VNImageRequestHandlerClass
	_VNImageRequestHandlerClassOnce sync.Once
)

func getVNImageRequestHandlerClass() VNImageRequestHandlerClass {
	_VNImageRequestHandlerClassOnce.Do(func() {
		_VNImageRequestHandlerClass = VNImageRequestHandlerClass{class: objc.GetClass("VNImageRequestHandler")}
	})
	return _VNImageRequestHandlerClass
}

// GetVNImageRequestHandlerClass returns the class object for VNImageRequestHandler.
func GetVNImageRequestHandlerClass() VNImageRequestHandlerClass {
	return getVNImageRequestHandlerClass()
}

type VNImageRequestHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNImageRequestHandlerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNImageRequestHandlerClass) Alloc() VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// An object that processes one or more image-analysis request pertaining to a
// single image.
//
// # Overview
//
// Instantiate this handler to perform Vision requests on a single image. You
// specify the image and, optionally, a completion handler at the time of
// creation, and call [VNImageRequestHandler.PerformRequestsError] to begin
// executing the request.
//
// # Creating a Request Handler
//
//   - [VNImageRequestHandler.InitWithCGImageOptions]: Creates a handler to be used for performing requests on Core Graphics images.
//   - [VNImageRequestHandler.InitWithCGImageOrientationOptions]: Creates a handler to be used for performing requests on a Core Graphics image with known orientation.
//   - [VNImageRequestHandler.InitWithCIImageOptions]: Creates a handler to use for performing requests on Core Image image data.
//   - [VNImageRequestHandler.InitWithCIImageOrientationOptions]: Creates a handler to be used for performing requests on Core Image image data of a known orientation.
//   - [VNImageRequestHandler.InitWithCVPixelBufferOptions]: Creates a handler for performing requests on a Core Video pixel buffer.
//   - [VNImageRequestHandler.InitWithCVPixelBufferOrientationOptions]: Creates a handler for performing requests on a Core Video pixel buffer of a known orientation.
//   - [VNImageRequestHandler.InitWithCVPixelBufferDepthDataOrientationOptions]
//   - [VNImageRequestHandler.InitWithCMSampleBufferOptions]: Creates a request handler that performs requests on an image contained within a sample buffer.
//   - [VNImageRequestHandler.InitWithCMSampleBufferOrientationOptions]: Creates a request handler that performs requests on an image of a specified orientation contained within a sample buffer.
//   - [VNImageRequestHandler.InitWithCMSampleBufferDepthDataOrientationOptions]: Creates a request handler that performs requests on an image in a sample buffer that contains depth data.
//   - [VNImageRequestHandler.InitWithDataOptions]: Creates a handler to use for performing requests on an image in a data object.
//   - [VNImageRequestHandler.InitWithDataOrientationOptions]: Creates a handler to use for performing requests on an image of known orientation.
//   - [VNImageRequestHandler.InitWithURLOptions]: Creates a handler to be used for performing requests on an image at the specified URL.
//   - [VNImageRequestHandler.InitWithURLOrientationOptions]: Creates a handler to be used for performing requests on an image with known orientation, at the specified URL.
//
// # Executing a Request Handler
//
//   - [VNImageRequestHandler.PerformRequestsError]: Schedules Vision requests to perform.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler
type VNImageRequestHandler struct {
	objectivec.Object
}

// VNImageRequestHandlerFromID constructs a [VNImageRequestHandler] from an objc.ID.
//
// An object that processes one or more image-analysis request pertaining to a
// single image.
func VNImageRequestHandlerFromID(id objc.ID) VNImageRequestHandler {
	return VNImageRequestHandler{objectivec.Object{ID: id}}
}

// NOTE: VNImageRequestHandler adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNImageRequestHandler] class.
//
// # Creating a Request Handler
//
//   - [IVNImageRequestHandler.InitWithCGImageOptions]: Creates a handler to be used for performing requests on Core Graphics images.
//   - [IVNImageRequestHandler.InitWithCGImageOrientationOptions]: Creates a handler to be used for performing requests on a Core Graphics image with known orientation.
//   - [IVNImageRequestHandler.InitWithCIImageOptions]: Creates a handler to use for performing requests on Core Image image data.
//   - [IVNImageRequestHandler.InitWithCIImageOrientationOptions]: Creates a handler to be used for performing requests on Core Image image data of a known orientation.
//   - [IVNImageRequestHandler.InitWithCVPixelBufferOptions]: Creates a handler for performing requests on a Core Video pixel buffer.
//   - [IVNImageRequestHandler.InitWithCVPixelBufferOrientationOptions]: Creates a handler for performing requests on a Core Video pixel buffer of a known orientation.
//   - [IVNImageRequestHandler.InitWithCVPixelBufferDepthDataOrientationOptions]
//   - [IVNImageRequestHandler.InitWithCMSampleBufferOptions]: Creates a request handler that performs requests on an image contained within a sample buffer.
//   - [IVNImageRequestHandler.InitWithCMSampleBufferOrientationOptions]: Creates a request handler that performs requests on an image of a specified orientation contained within a sample buffer.
//   - [IVNImageRequestHandler.InitWithCMSampleBufferDepthDataOrientationOptions]: Creates a request handler that performs requests on an image in a sample buffer that contains depth data.
//   - [IVNImageRequestHandler.InitWithDataOptions]: Creates a handler to use for performing requests on an image in a data object.
//   - [IVNImageRequestHandler.InitWithDataOrientationOptions]: Creates a handler to use for performing requests on an image of known orientation.
//   - [IVNImageRequestHandler.InitWithURLOptions]: Creates a handler to be used for performing requests on an image at the specified URL.
//   - [IVNImageRequestHandler.InitWithURLOrientationOptions]: Creates a handler to be used for performing requests on an image with known orientation, at the specified URL.
//
// # Executing a Request Handler
//
//   - [IVNImageRequestHandler.PerformRequestsError]: Schedules Vision requests to perform.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler
type IVNImageRequestHandler interface {
	objectivec.IObject

	// Topic: Creating a Request Handler

	// Creates a handler to be used for performing requests on Core Graphics images.
	InitWithCGImageOptions(image coregraphics.CGImageRef, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler to be used for performing requests on a Core Graphics image with known orientation.
	InitWithCGImageOrientationOptions(image coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler to use for performing requests on Core Image image data.
	InitWithCIImageOptions(image *coreimage.CIImage, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler to be used for performing requests on Core Image image data of a known orientation.
	InitWithCIImageOrientationOptions(image *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler for performing requests on a Core Video pixel buffer.
	InitWithCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler for performing requests on a Core Video pixel buffer of a known orientation.
	InitWithCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler
	InitWithCVPixelBufferDepthDataOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a request handler that performs requests on an image contained within a sample buffer.
	InitWithCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a request handler that performs requests on an image of a specified orientation contained within a sample buffer.
	InitWithCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a request handler that performs requests on an image in a sample buffer that contains depth data.
	InitWithCMSampleBufferDepthDataOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler to use for performing requests on an image in a data object.
	InitWithDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler to use for performing requests on an image of known orientation.
	InitWithDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler to be used for performing requests on an image at the specified URL.
	InitWithURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNImageRequestHandler
	// Creates a handler to be used for performing requests on an image with known orientation, at the specified URL.
	InitWithURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler

	// Topic: Executing a Request Handler

	// Schedules Vision requests to perform.
	PerformRequestsError(requests []VNRequest) (bool, error)
}

// Init initializes the instance.
func (i VNImageRequestHandler) Init() VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i VNImageRequestHandler) Autorelease() VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNImageRequestHandler creates a new VNImageRequestHandler instance.
func NewVNImageRequestHandler() VNImageRequestHandler {
	class := getVNImageRequestHandlerClass()
	rv := objc.Send[VNImageRequestHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNImageRequestHandler] instead.
//
//go:fix inline
func NewImageRequestHandler() VNImageRequestHandler {
	return NewVNImageRequestHandler()
}

// Creates a handler to be used for performing requests on Core Graphics
// images.
//
// image: A [CGImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cgImage:options:)
//
// [CGImage]: https://developer.apple.com/documentation/CoreGraphics/CGImage
func NewVNImageRequestHandlerWithCGImageOptions(image coregraphics.CGImageRef, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCGImage:options:"), image, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCGImageOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCGImageOptions(image coregraphics.CGImageRef, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCGImageOptions(image, options)
}

// Creates a handler to be used for performing requests on a Core Graphics
// image with known orientation.
//
// image: A [CGImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cgImage:orientation:options:)
//
// [CGImage]: https://developer.apple.com/documentation/CoreGraphics/CGImage
func NewVNImageRequestHandlerWithCGImageOrientationOptions(image coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCGImage:orientation:options:"), image, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCGImageOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCGImageOrientationOptions(image coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCGImageOrientationOptions(image, orientation, options)
}

// Creates a handler to use for performing requests on Core Image image data.
//
// image: A [CIImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// options: An optional dictionary containing [properties] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(ciImage:options:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [properties]: https://developer.apple.com/documentation/Vision/VNImageOption/properties
func NewVNImageRequestHandlerWithCIImageOptions(image *coreimage.CIImage, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCIImage:options:"), image.ID, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCIImageOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCIImageOptions(image *coreimage.CIImage, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCIImageOptions(image, options)
}

// Creates a handler to be used for performing requests on Core Image image
// data of a known orientation.
//
// image: A [CIImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(ciImage:orientation:options:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
func NewVNImageRequestHandlerWithCIImageOrientationOptions(image *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCIImage:orientation:options:"), image.ID, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCIImageOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCIImageOrientationOptions(image *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCIImageOrientationOptions(image, orientation, options)
}

// Creates a request handler that performs requests on an image in a sample
// buffer that contains depth data.
//
// sampleBuffer: The sample buffer that contains the image to analyze. If the sample buffer
// doesn’t contain an image buffer with image data, the system raises an
// error.
//
// depthData: The depth data to associate with the image.
//
// orientation: The EXIF orientation of the image.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// # Discussion
//
// Sample buffers may contain metadata, like the camera intrinsics. Vision
// algorithms that support this metadata use it in their analysis, unless
// overwritten by the options you specify.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cmSampleBuffer:depthData:orientation:options:)
func NewVNImageRequestHandlerWithCMSampleBufferDepthDataOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCMSampleBuffer:depthData:orientation:options:"), sampleBuffer, depthData, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCMSampleBufferDepthDataOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCMSampleBufferDepthDataOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCMSampleBufferDepthDataOrientationOptions(sampleBuffer, depthData, orientation, options)
}

// Creates a request handler that performs requests on an image contained
// within a sample buffer.
//
// sampleBuffer: The sample buffer that contains the image to analyze. If the sample buffer
// doesn’t contain an image buffer with image data, the system raises an
// error.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// # Discussion
//
// Sample buffers may contain metadata, like the camera intrinsics. Vision
// algorithms that support this metadata use it in their analysis, unless
// overwritten by the options you specify.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cmSampleBuffer:options:)
func NewVNImageRequestHandlerWithCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCMSampleBuffer:options:"), sampleBuffer, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCMSampleBufferOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCMSampleBufferOptions(sampleBuffer, options)
}

// Creates a request handler that performs requests on an image of a specified
// orientation contained within a sample buffer.
//
// sampleBuffer: The sample buffer that contains the image to analyze. If the sample buffer
// doesn’t contain an image buffer with image data, the system raises an
// error.
//
// orientation: The EXIF orientation of the image.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// # Discussion
//
// Sample buffers may contain metadata, like the camera intrinsics. Vision
// algorithms that support this metadata use it in their analysis, unless
// overwritten by the options you specify.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cmSampleBuffer:orientation:options:)
func NewVNImageRequestHandlerWithCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCMSampleBuffer:orientation:options:"), sampleBuffer, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCMSampleBufferOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCMSampleBufferOrientationOptions(sampleBuffer, orientation, options)
}

// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(CVPixelBuffer:depthData:orientation:options:)-3u960
func NewVNImageRequestHandlerWithCVPixelBufferDepthDataOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCVPixelBuffer:depthData:orientation:options:"), pixelBuffer, depthData, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCVPixelBufferDepthDataOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCVPixelBufferDepthDataOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCVPixelBufferDepthDataOrientationOptions(pixelBuffer, depthData, orientation, options)
}

// Creates a handler for performing requests on a Core Video pixel buffer.
//
// pixelBuffer: A pixel buffer that contains the image to use for performing the requests.
// The contents can’t change for the lifetime of the request handler.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cvPixelBuffer:options:)
func NewVNImageRequestHandlerWithCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCVPixelBuffer:options:"), pixelBuffer, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCVPixelBufferOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCVPixelBufferOptions(pixelBuffer, options)
}

// Creates a handler for performing requests on a Core Video pixel buffer of a
// known orientation.
//
// pixelBuffer: A pixel buffer that contains the image to use for performing the requests.
// The contents can’t change for the lifetime of the request handler.
//
// orientation: The orientation of the input image.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cvPixelBuffer:orientation:options:)
func NewVNImageRequestHandlerWithCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCVPixelBuffer:orientation:options:"), pixelBuffer, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithCVPixelBufferOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithCVPixelBufferOrientationOptions(pixelBuffer, orientation, options)
}

// Creates a handler to use for performing requests on an image in a data
// object.
//
// imageData: Data containing the image to be used for performing the requests. Image
// content is immutable.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// # Discussion
//
// The intended use cases of this type of initializer include compressed
// images and network downloads, where a client may receive a JPEG from a
// website or the cloud.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(data:options:)
func NewVNImageRequestHandlerWithDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:options:"), imageData, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithDataOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithDataOptions(imageData, options)
}

// Creates a handler to use for performing requests on an image of known
// orientation.
//
// imageData: Data containing the image to be used for performing the requests. Image
// content is immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// # Discussion
//
// The intended use cases of this type of initializer include compressed
// images and network downloads, where a client may receive a JPEG from a
// website or the cloud.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(data:orientation:options:)
func NewVNImageRequestHandlerWithDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithData:orientation:options:"), imageData, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithDataOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithDataOrientationOptions(imageData, orientation, options)
}

// Creates a handler to be used for performing requests on an image at the
// specified URL.
//
// imageURL: A URL pointing to the image to be used for performing the requests. The
// image must be in a format supported by [Image I/O]. Image content is
// immutable.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(url:options:)
//
// [Image I/O]: https://developer.apple.com/documentation/ImageIO
func NewVNImageRequestHandlerWithURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURL:options:"), imageURL, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithURLOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithURLOptions(imageURL, options)
}

// Creates a handler to be used for performing requests on an image with known
// orientation, at the specified URL.
//
// imageURL: A URL pointing to the image to be used for performing the requests. The
// image must be in a format supported by [Image I/O]. Image content is
// immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(url:orientation:options:)
//
// [Image I/O]: https://developer.apple.com/documentation/ImageIO
func NewVNImageRequestHandlerWithURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	instance := getVNImageRequestHandlerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURL:orientation:options:"), imageURL, orientation, options)
	return VNImageRequestHandlerFromID(rv)
}

// Deprecated: Use [NewVNImageRequestHandlerWithURLOrientationOptions] instead.
//
//go:fix inline
func NewImageRequestHandlerWithURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	return NewVNImageRequestHandlerWithURLOrientationOptions(imageURL, orientation, options)
}

// Creates a handler to be used for performing requests on Core Graphics
// images.
//
// image: A [CGImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cgImage:options:)
//
// [CGImage]: https://developer.apple.com/documentation/CoreGraphics/CGImage
func (i VNImageRequestHandler) InitWithCGImageOptions(image coregraphics.CGImageRef, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCGImage:options:"), image, options)
	return rv
}

// Creates a handler to be used for performing requests on a Core Graphics
// image with known orientation.
//
// image: A [CGImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cgImage:orientation:options:)
//
// [CGImage]: https://developer.apple.com/documentation/CoreGraphics/CGImage
func (i VNImageRequestHandler) InitWithCGImageOrientationOptions(image coregraphics.CGImageRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCGImage:orientation:options:"), image, orientation, options)
	return rv
}

// Creates a handler to use for performing requests on Core Image image data.
//
// image: A [CIImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// options: An optional dictionary containing [properties] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(ciImage:options:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [properties]: https://developer.apple.com/documentation/Vision/VNImageOption/properties
func (i VNImageRequestHandler) InitWithCIImageOptions(image *coreimage.CIImage, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCIImage:options:"), image.ID, options)
	return rv
}

// Creates a handler to be used for performing requests on Core Image image
// data of a known orientation.
//
// image: A [CIImage] containing the image to be used for performing the requests.
// Image content is immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(ciImage:orientation:options:)
//
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
func (i VNImageRequestHandler) InitWithCIImageOrientationOptions(image *coreimage.CIImage, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCIImage:orientation:options:"), image.ID, orientation, options)
	return rv
}

// Creates a handler for performing requests on a Core Video pixel buffer.
//
// pixelBuffer: A pixel buffer that contains the image to use for performing the requests.
// The contents can’t change for the lifetime of the request handler.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cvPixelBuffer:options:)
func (i VNImageRequestHandler) InitWithCVPixelBufferOptions(pixelBuffer corevideo.CVImageBufferRef, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCVPixelBuffer:options:"), pixelBuffer, options)
	return rv
}

// Creates a handler for performing requests on a Core Video pixel buffer of a
// known orientation.
//
// pixelBuffer: A pixel buffer that contains the image to use for performing the requests.
// The contents can’t change for the lifetime of the request handler.
//
// orientation: The orientation of the input image.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cvPixelBuffer:orientation:options:)
func (i VNImageRequestHandler) InitWithCVPixelBufferOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCVPixelBuffer:orientation:options:"), pixelBuffer, orientation, options)
	return rv
}

// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(CVPixelBuffer:depthData:orientation:options:)-3u960
func (i VNImageRequestHandler) InitWithCVPixelBufferDepthDataOrientationOptions(pixelBuffer corevideo.CVImageBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCVPixelBuffer:depthData:orientation:options:"), pixelBuffer, depthData, orientation, options)
	return rv
}

// Creates a request handler that performs requests on an image contained
// within a sample buffer.
//
// sampleBuffer: The sample buffer that contains the image to analyze. If the sample buffer
// doesn’t contain an image buffer with image data, the system raises an
// error.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// # Discussion
//
// Sample buffers may contain metadata, like the camera intrinsics. Vision
// algorithms that support this metadata use it in their analysis, unless
// overwritten by the options you specify.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cmSampleBuffer:options:)
func (i VNImageRequestHandler) InitWithCMSampleBufferOptions(sampleBuffer coremedia.CMSampleBufferRef, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCMSampleBuffer:options:"), sampleBuffer, options)
	return rv
}

// Creates a request handler that performs requests on an image of a specified
// orientation contained within a sample buffer.
//
// sampleBuffer: The sample buffer that contains the image to analyze. If the sample buffer
// doesn’t contain an image buffer with image data, the system raises an
// error.
//
// orientation: The EXIF orientation of the image.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// # Discussion
//
// Sample buffers may contain metadata, like the camera intrinsics. Vision
// algorithms that support this metadata use it in their analysis, unless
// overwritten by the options you specify.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cmSampleBuffer:orientation:options:)
func (i VNImageRequestHandler) InitWithCMSampleBufferOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCMSampleBuffer:orientation:options:"), sampleBuffer, orientation, options)
	return rv
}

// Creates a request handler that performs requests on an image in a sample
// buffer that contains depth data.
//
// sampleBuffer: The sample buffer that contains the image to analyze. If the sample buffer
// doesn’t contain an image buffer with image data, the system raises an
// error.
//
// depthData: The depth data to associate with the image.
//
// orientation: The EXIF orientation of the image.
//
// options: A dictionary that specifies auxiliary information about the image.
//
// # Discussion
//
// Sample buffers may contain metadata, like the camera intrinsics. Vision
// algorithms that support this metadata use it in their analysis, unless
// overwritten by the options you specify.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(cmSampleBuffer:depthData:orientation:options:)
func (i VNImageRequestHandler) InitWithCMSampleBufferDepthDataOrientationOptions(sampleBuffer coremedia.CMSampleBufferRef, depthData avfoundation.AVDepthData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithCMSampleBuffer:depthData:orientation:options:"), sampleBuffer, depthData, orientation, options)
	return rv
}

// Creates a handler to use for performing requests on an image in a data
// object.
//
// imageData: Data containing the image to be used for performing the requests. Image
// content is immutable.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// # Discussion
//
// The intended use cases of this type of initializer include compressed
// images and network downloads, where a client may receive a JPEG from a
// website or the cloud.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(data:options:)
func (i VNImageRequestHandler) InitWithDataOptions(imageData foundation.NSData, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithData:options:"), imageData, options)
	return rv
}

// Creates a handler to use for performing requests on an image of known
// orientation.
//
// imageData: Data containing the image to be used for performing the requests. Image
// content is immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// # Discussion
//
// The intended use cases of this type of initializer include compressed
// images and network downloads, where a client may receive a JPEG from a
// website or the cloud.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(data:orientation:options:)
func (i VNImageRequestHandler) InitWithDataOrientationOptions(imageData foundation.NSData, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithData:orientation:options:"), imageData, orientation, options)
	return rv
}

// Creates a handler to be used for performing requests on an image at the
// specified URL.
//
// imageURL: A URL pointing to the image to be used for performing the requests. The
// image must be in a format supported by [Image I/O]. Image content is
// immutable.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(url:options:)
//
// [Image I/O]: https://developer.apple.com/documentation/ImageIO
func (i VNImageRequestHandler) InitWithURLOptions(imageURL foundation.NSURL, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithURL:options:"), imageURL, options)
	return rv
}

// Creates a handler to be used for performing requests on an image with known
// orientation, at the specified URL.
//
// imageURL: A URL pointing to the image to be used for performing the requests. The
// image must be in a format supported by [Image I/O]. Image content is
// immutable.
//
// orientation: The orientation of the input `image`.
//
// options: An optional dictionary containing [VNImageOption] keys to auxiliary image
// data.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/init(url:orientation:options:)
//
// [Image I/O]: https://developer.apple.com/documentation/ImageIO
func (i VNImageRequestHandler) InitWithURLOrientationOptions(imageURL foundation.NSURL, orientation imageio.CGImagePropertyOrientation, options foundation.INSDictionary) VNImageRequestHandler {
	rv := objc.Send[VNImageRequestHandler](i.ID, objc.Sel("initWithURL:orientation:options:"), imageURL, orientation, options)
	return rv
}

// Schedules Vision requests to perform.
//
// requests: An array of Vision requests to perform.
//
// # Discussion
//
// The function returns after all requests have either completed or failed.
// Check individual requests and errors for their respective successes and
// failures.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRequestHandler/perform(_:)
func (i VNImageRequestHandler) PerformRequestsError(requests []VNRequest) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](i.ID, objc.Sel("performRequests:error:"), objectivec.IObjectSliceToNSArray(requests), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("performRequests:error: returned NO with nil NSError")
	}
	return rv, nil

}

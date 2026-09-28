// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coreimage"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAsynchronousCIImageFilteringRequest] class.
var (
	_AVAsynchronousCIImageFilteringRequestClass     AVAsynchronousCIImageFilteringRequestClass
	_AVAsynchronousCIImageFilteringRequestClassOnce sync.Once
)

func getAVAsynchronousCIImageFilteringRequestClass() AVAsynchronousCIImageFilteringRequestClass {
	_AVAsynchronousCIImageFilteringRequestClassOnce.Do(func() {
		_AVAsynchronousCIImageFilteringRequestClass = AVAsynchronousCIImageFilteringRequestClass{class: objc.GetClass("AVAsynchronousCIImageFilteringRequest")}
	})
	return _AVAsynchronousCIImageFilteringRequestClass
}

// GetAVAsynchronousCIImageFilteringRequestClass returns the class object for AVAsynchronousCIImageFilteringRequest.
func GetAVAsynchronousCIImageFilteringRequestClass() AVAsynchronousCIImageFilteringRequestClass {
	return getAVAsynchronousCIImageFilteringRequestClass()
}

type AVAsynchronousCIImageFilteringRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAsynchronousCIImageFilteringRequestClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAsynchronousCIImageFilteringRequestClass) Alloc() AVAsynchronousCIImageFilteringRequest {
	rv := objc.Send[AVAsynchronousCIImageFilteringRequest](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that supports using Core Image filters to process an individual
// video frame in a video composition.
//
// # Overview
//
// You use this class when creating a composition for Core Image filtering
// with the
// [AVVideoCompositionClass.VideoCompositionWithAssetApplyingCIFiltersWithHandler]
// method. In that method call, you provide a block to be called by
// AVFoundation as it processes each frame of video, and the block’s sole
// parameter is a [AVAsynchronousCIImageFilteringRequest] object. Use that
// object both to the video frame image to be filtered and allows you to
// return a filtered image to AVFoundation for display or export. The code
// listing below shows an example of applying a filter to an asset.
//
// # Getting the image to be filtered
//
//   - [AVAsynchronousCIImageFilteringRequest.SourceImage]: The current video frame image.
//
// # Getting contextual information for filtering
//
//   - [AVAsynchronousCIImageFilteringRequest.CompositionTime]: The time in the video composition corresponding to the frame being processed.
//   - [AVAsynchronousCIImageFilteringRequest.RenderSize]: The width and height, in pixels, of the frame being processed.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest
type AVAsynchronousCIImageFilteringRequest struct {
	objectivec.Object
}

// AVAsynchronousCIImageFilteringRequestFromID constructs a [AVAsynchronousCIImageFilteringRequest] from an objc.ID.
//
// An object that supports using Core Image filters to process an individual
// video frame in a video composition.
func AVAsynchronousCIImageFilteringRequestFromID(id objc.ID) AVAsynchronousCIImageFilteringRequest {
	return AVAsynchronousCIImageFilteringRequest{objectivec.Object{ID: id}}
}

// NOTE: AVAsynchronousCIImageFilteringRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AVAsynchronousCIImageFilteringRequest] class.
//
// # Getting the image to be filtered
//
//   - [IAVAsynchronousCIImageFilteringRequest.SourceImage]: The current video frame image.
//
// # Getting contextual information for filtering
//
//   - [IAVAsynchronousCIImageFilteringRequest.CompositionTime]: The time in the video composition corresponding to the frame being processed.
//   - [IAVAsynchronousCIImageFilteringRequest.RenderSize]: The width and height, in pixels, of the frame being processed.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest
type IAVAsynchronousCIImageFilteringRequest interface {
	objectivec.IObject

	// Topic: Getting the image to be filtered

	// The current video frame image.
	SourceImage() coreimage.CIImage

	// Topic: Getting contextual information for filtering

	// The time in the video composition corresponding to the frame being processed.
	CompositionTime() coremedia.CMTime
	// The width and height, in pixels, of the frame being processed.
	RenderSize() corefoundation.CGSize
}

// Init initializes the instance.
func (a AVAsynchronousCIImageFilteringRequest) Init() AVAsynchronousCIImageFilteringRequest {
	rv := objc.Send[AVAsynchronousCIImageFilteringRequest](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAsynchronousCIImageFilteringRequest) Autorelease() AVAsynchronousCIImageFilteringRequest {
	rv := objc.Send[AVAsynchronousCIImageFilteringRequest](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAsynchronousCIImageFilteringRequest creates a new AVAsynchronousCIImageFilteringRequest instance.
func NewAVAsynchronousCIImageFilteringRequest() AVAsynchronousCIImageFilteringRequest {
	class := getAVAsynchronousCIImageFilteringRequestClass()
	rv := objc.Send[AVAsynchronousCIImageFilteringRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewAVAsynchronousCIImageFilteringRequest] instead.
//
//go:fix inline
func NewAsynchronousCIImageFilteringRequest() AVAsynchronousCIImageFilteringRequest {
	return NewAVAsynchronousCIImageFilteringRequest()
}

// The current video frame image.
//
// # Discussion
//
// To apply a Core Image filter to this image, assign it to the `inputImage`
// parameter of a [CIFilter] object, or use a [CIImage] convenience method
// such as the [applyingFilter(_:parameters:)] method.
//
// The pixel format for this image is the [BGRA8] format (of the
// [kCVPixelFormatType_32BGRA] type). Unlike when processing video with the
// [AVAsynchronousVideoCompositionRequest] class, the
// [AVAsynchronousVideoCompositionRequest.RenderContext] object’s
// [AVVideoCompositionRenderContext.RenderTransform] property is already
// applied to this image.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest/sourceImage
//
// [BGRA8]: https://developer.apple.com/documentation/CoreImage/CIFormat/BGRA8
// [CIFilter]: https://developer.apple.com/documentation/CoreImage/CIFilter-swift.class
// [CIImage]: https://developer.apple.com/documentation/CoreImage/CIImage
// [applyingFilter(_:parameters:)]: https://developer.apple.com/documentation/CoreImage/CIImage/applyingFilter(_:parameters:)
// [kCVPixelFormatType_32BGRA]: https://developer.apple.com/documentation/CoreVideo/kCVPixelFormatType_32BGRA
func (a AVAsynchronousCIImageFilteringRequest) SourceImage() coreimage.CIImage {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("sourceImage"))
	return coreimage.CIImageFromID(objc.ID(rv))
}

// The time in the video composition corresponding to the frame being
// processed.
//
// # Discussion
//
// You can use this property to vary the parameters of a filter over time.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest/compositionTime
func (a AVAsynchronousCIImageFilteringRequest) CompositionTime() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](a.ID, objc.Sel("compositionTime"))
	return coremedia.CMTime(rv)
}

// The width and height, in pixels, of the frame being processed.
//
// # Discussion
//
// You can use this property if you need to work with Core Image filters that
// apply transforms to the image.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVAsynchronousCIImageFilteringRequest/renderSize
func (a AVAsynchronousCIImageFilteringRequest) RenderSize() corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](a.ID, objc.Sel("renderSize"))
	return corefoundation.CGSize(rv)
}

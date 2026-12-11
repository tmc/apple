// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VNCoreMLRequest] class.
var (
	_VNCoreMLRequestClass     VNCoreMLRequestClass
	_VNCoreMLRequestClassOnce sync.Once
)

func getVNCoreMLRequestClass() VNCoreMLRequestClass {
	_VNCoreMLRequestClassOnce.Do(func() {
		_VNCoreMLRequestClass = VNCoreMLRequestClass{class: objc.GetClass("VNCoreMLRequest")}
	})
	return _VNCoreMLRequestClass
}

// GetVNCoreMLRequestClass returns the class object for VNCoreMLRequest.
func GetVNCoreMLRequestClass() VNCoreMLRequestClass {
	return getVNCoreMLRequestClass()
}

type VNCoreMLRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNCoreMLRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNCoreMLRequestClass) Alloc() VNCoreMLRequest {
	rv := objc.Send[VNCoreMLRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// An image-analysis request that uses a Core ML model to process images.
//
// # Overview
//
// The results array of a Core ML-based image analysis request contains a
// different observation type, depending on the kind of [MLModel] object you
// use:
//
// - If the model predicts a single feature, the model’s [modelDescription]
// object has a non-`nil` value for [predictedFeatureName] and Vision treats
// the model as a classifier. The results are [VNClassificationObservation]
// objects. - If the model’s outputs include at least one output with a
// feature type of [MLFeatureType.image], Vision treats that model as an
// image-to-image model. The results are [VNPixelBufferObservation] objects. -
// Otherwise, Vision treats the model as a general predictor model. The
// results are [VNCoreMLFeatureValueObservation] objects.
//
// # Initializing with a Core ML Model
//
//   - [VNCoreMLRequest.InitWithModel]: Creates a model container to use with an image analysis request based on the model you provide.
//   - [VNCoreMLRequest.InitWithModelCompletionHandler]: Creates a model container to use with an image analysis request based on the model you provide, with an optional completion handler.
//   - [VNCoreMLRequest.Model]: The model to base the image analysis request on.
//
// # Configuring Image Options
//
//   - [VNCoreMLRequest.ImageCropAndScaleOption]: An optional setting that tells the Vision algorithm how to scale an input image.
//   - [VNCoreMLRequest.SetImageCropAndScaleOption]
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest
//
// [MLFeatureType.image]: https://developer.apple.com/documentation/CoreML/MLFeatureType/image
// [MLModel]: https://developer.apple.com/documentation/CoreML/MLModel
// [modelDescription]: https://developer.apple.com/documentation/CoreML/MLModel/modelDescription
// [predictedFeatureName]: https://developer.apple.com/documentation/CoreML/MLModelDescription/predictedFeatureName
type VNCoreMLRequest struct {
	VNImageBasedRequest
}

// VNCoreMLRequestFromID constructs a [VNCoreMLRequest] from an objc.ID.
//
// An image-analysis request that uses a Core ML model to process images.
func VNCoreMLRequestFromID(id objc.ID) VNCoreMLRequest {
	return VNCoreMLRequest{VNImageBasedRequest: VNImageBasedRequestFromID(id)}
}

// NOTE: VNCoreMLRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNCoreMLRequest] class.
//
// # Initializing with a Core ML Model
//
//   - [IVNCoreMLRequest.InitWithModel]: Creates a model container to use with an image analysis request based on the model you provide.
//   - [IVNCoreMLRequest.InitWithModelCompletionHandler]: Creates a model container to use with an image analysis request based on the model you provide, with an optional completion handler.
//   - [IVNCoreMLRequest.Model]: The model to base the image analysis request on.
//
// # Configuring Image Options
//
//   - [IVNCoreMLRequest.ImageCropAndScaleOption]: An optional setting that tells the Vision algorithm how to scale an input image.
//   - [IVNCoreMLRequest.SetImageCropAndScaleOption]
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest
type IVNCoreMLRequest interface {
	IVNImageBasedRequest

	// Topic: Initializing with a Core ML Model

	// Creates a model container to use with an image analysis request based on the model you provide.
	InitWithModel(model IVNCoreMLModel) VNCoreMLRequest
	// Creates a model container to use with an image analysis request based on the model you provide, with an optional completion handler.
	InitWithModelCompletionHandler(model IVNCoreMLModel, completionHandler VNRequestErrorHandler) VNCoreMLRequest
	// The model to base the image analysis request on.
	Model() IVNCoreMLModel

	// Topic: Configuring Image Options

	// An optional setting that tells the Vision algorithm how to scale an input image.
	ImageCropAndScaleOption() VNImageCropAndScaleOption
	SetImageCropAndScaleOption(value VNImageCropAndScaleOption)
}

// Init initializes the instance.
func (c VNCoreMLRequest) Init() VNCoreMLRequest {
	rv := objc.Send[VNCoreMLRequest](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c VNCoreMLRequest) Autorelease() VNCoreMLRequest {
	rv := objc.Send[VNCoreMLRequest](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNCoreMLRequest creates a new VNCoreMLRequest instance.
func NewVNCoreMLRequest() VNCoreMLRequest {
	class := getVNCoreMLRequestClass()
	rv := objc.Send[VNCoreMLRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNCoreMLRequest] instead.
//
//go:fix inline
func NewCoreMLRequest() VNCoreMLRequest {
	return NewVNCoreMLRequest()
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
func NewVNCoreMLRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNCoreMLRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNCoreMLRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNCoreMLRequestFromID(rv)
}

// Deprecated: Use [NewVNCoreMLRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewCoreMLRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNCoreMLRequest {
	return NewVNCoreMLRequestWithCompletionHandler(completionHandler)
}

// Creates a model container to use with an image analysis request based on
// the model you provide.
//
// model: The [Core ML] model on which to base the Vision request.
//
// # Discussion
//
// Initialization can fail if the [Core ML] model you provide isn’t
// supported in Vision, such as if the model doesn’t accept an image as
// input.
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest/init(model:)
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
func NewVNCoreMLRequestWithModel(model IVNCoreMLModel) VNCoreMLRequest {
	instance := getVNCoreMLRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithModel:"), model)
	return VNCoreMLRequestFromID(rv)
}

// Deprecated: Use [NewVNCoreMLRequestWithModel] instead.
//
//go:fix inline
func NewCoreMLRequestWithModel(model IVNCoreMLModel) VNCoreMLRequest {
	return NewVNCoreMLRequestWithModel(model)
}

// Creates a model container to use with an image analysis request based on
// the model you provide, with an optional completion handler.
//
// model: The [Core ML] model on which to base the Vision request.
//
// completionHandler: An optional block of code to execute after model initialization.
//
// # Discussion
//
// Initialization can fail if the [Core ML] model you provide isn’t
// supported in Vision, such as if the model doesn’t accept an image as
// input.
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest/init(model:completionHandler:)
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
func NewVNCoreMLRequestWithModelCompletionHandler(model IVNCoreMLModel, completionHandler VNRequestErrorHandler) VNCoreMLRequest {
	_block1, _cleanup1 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup1()
	instance := getVNCoreMLRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithModel:completionHandler:"), model, _block1)
	return VNCoreMLRequestFromID(rv)
}

// Deprecated: Use [NewVNCoreMLRequestWithModelCompletionHandler] instead.
//
//go:fix inline
func NewCoreMLRequestWithModelCompletionHandler(model IVNCoreMLModel, completionHandler VNRequestErrorHandler) VNCoreMLRequest {
	return NewVNCoreMLRequestWithModelCompletionHandler(model, completionHandler)
}

// Creates a model container to use with an image analysis request based on
// the model you provide.
//
// model: The [Core ML] model on which to base the Vision request.
//
// # Discussion
//
// Initialization can fail if the [Core ML] model you provide isn’t
// supported in Vision, such as if the model doesn’t accept an image as
// input.
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest/init(model:)
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
func (c VNCoreMLRequest) InitWithModel(model IVNCoreMLModel) VNCoreMLRequest {
	rv := objc.Send[VNCoreMLRequest](c.ID, objc.Sel("initWithModel:"), model)
	return rv
}

// Creates a model container to use with an image analysis request based on
// the model you provide, with an optional completion handler.
//
// model: The [Core ML] model on which to base the Vision request.
//
// completionHandler: An optional block of code to execute after model initialization.
//
// # Discussion
//
// Initialization can fail if the [Core ML] model you provide isn’t
// supported in Vision, such as if the model doesn’t accept an image as
// input.
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest/init(model:completionHandler:)
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
func (c VNCoreMLRequest) InitWithModelCompletionHandler(model IVNCoreMLModel, completionHandler VNRequestErrorHandler) VNCoreMLRequest {
	_block1, _cleanup1 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup1()
	rv := objc.Send[VNCoreMLRequest](c.ID, objc.Sel("initWithModel:completionHandler:"), model, _block1)
	return rv
}

// The model to base the image analysis request on.
//
// # Discussion
//
// This object wraps a [Core ML] model.
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest/model
//
// [Core ML]: https://developer.apple.com/documentation/CoreML
func (c VNCoreMLRequest) Model() IVNCoreMLModel {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("model"))
	return VNCoreMLModelFromID(objc.ID(rv))
}

// An optional setting that tells the Vision algorithm how to scale an input
// image.
//
// # Discussion
//
// Scaling an image ensures that the entire image fits into the algorithm’s
// input image dimensions, which may require a change in aspect ratio. Each
// crop-and-scale option transforms the input image in a different way.
//
// [scale-crop-options]
//
// See: https://developer.apple.com/documentation/Vision/VNCoreMLRequest/imageCropAndScaleOption
func (c VNCoreMLRequest) ImageCropAndScaleOption() VNImageCropAndScaleOption {
	rv := objc.Send[VNImageCropAndScaleOption](c.ID, objc.Sel("imageCropAndScaleOption"))
	return VNImageCropAndScaleOption(rv)
}
func (c VNCoreMLRequest) SetImageCropAndScaleOption(value VNImageCropAndScaleOption) {
	objc.Send[struct{}](c.ID, objc.Sel("setImageCropAndScaleOption:"), value)
}

// InitWithModelSync is a synchronous wrapper around [VNCoreMLRequest.InitWithModelCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c VNCoreMLRequest) InitWithModelSync(ctx context.Context, model IVNCoreMLModel) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	c.InitWithModelCompletionHandler(model, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

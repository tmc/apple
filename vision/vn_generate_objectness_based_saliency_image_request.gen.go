// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VNGenerateObjectnessBasedSaliencyImageRequest] class.
var (
	_VNGenerateObjectnessBasedSaliencyImageRequestClass     VNGenerateObjectnessBasedSaliencyImageRequestClass
	_VNGenerateObjectnessBasedSaliencyImageRequestClassOnce sync.Once
)

func getVNGenerateObjectnessBasedSaliencyImageRequestClass() VNGenerateObjectnessBasedSaliencyImageRequestClass {
	_VNGenerateObjectnessBasedSaliencyImageRequestClassOnce.Do(func() {
		_VNGenerateObjectnessBasedSaliencyImageRequestClass = VNGenerateObjectnessBasedSaliencyImageRequestClass{class: objc.GetClass("VNGenerateObjectnessBasedSaliencyImageRequest")}
	})
	return _VNGenerateObjectnessBasedSaliencyImageRequestClass
}

// GetVNGenerateObjectnessBasedSaliencyImageRequestClass returns the class object for VNGenerateObjectnessBasedSaliencyImageRequest.
func GetVNGenerateObjectnessBasedSaliencyImageRequestClass() VNGenerateObjectnessBasedSaliencyImageRequestClass {
	return getVNGenerateObjectnessBasedSaliencyImageRequestClass()
}

type VNGenerateObjectnessBasedSaliencyImageRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNGenerateObjectnessBasedSaliencyImageRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNGenerateObjectnessBasedSaliencyImageRequestClass) Alloc() VNGenerateObjectnessBasedSaliencyImageRequest {
	rv := objc.Send[VNGenerateObjectnessBasedSaliencyImageRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// A request that generates a heat map that identifies the parts of an image
// most likely to represent objects.
//
// # Overview
//
// The resulting observation, [VNSaliencyImageObservation], encodes this data
// as a heat map, which you can use to highlight regions of interest.
//
// See: https://developer.apple.com/documentation/Vision/VNGenerateObjectnessBasedSaliencyImageRequest
type VNGenerateObjectnessBasedSaliencyImageRequest struct {
	VNImageBasedRequest
}

// VNGenerateObjectnessBasedSaliencyImageRequestFromID constructs a [VNGenerateObjectnessBasedSaliencyImageRequest] from an objc.ID.
//
// A request that generates a heat map that identifies the parts of an image
// most likely to represent objects.
func VNGenerateObjectnessBasedSaliencyImageRequestFromID(id objc.ID) VNGenerateObjectnessBasedSaliencyImageRequest {
	return VNGenerateObjectnessBasedSaliencyImageRequest{VNImageBasedRequest: VNImageBasedRequestFromID(id)}
}

// NOTE: VNGenerateObjectnessBasedSaliencyImageRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNGenerateObjectnessBasedSaliencyImageRequest] class.
//
// See: https://developer.apple.com/documentation/Vision/VNGenerateObjectnessBasedSaliencyImageRequest
type IVNGenerateObjectnessBasedSaliencyImageRequest interface {
	IVNImageBasedRequest
}

// Init initializes the instance.
func (g VNGenerateObjectnessBasedSaliencyImageRequest) Init() VNGenerateObjectnessBasedSaliencyImageRequest {
	rv := objc.Send[VNGenerateObjectnessBasedSaliencyImageRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g VNGenerateObjectnessBasedSaliencyImageRequest) Autorelease() VNGenerateObjectnessBasedSaliencyImageRequest {
	rv := objc.Send[VNGenerateObjectnessBasedSaliencyImageRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNGenerateObjectnessBasedSaliencyImageRequest creates a new VNGenerateObjectnessBasedSaliencyImageRequest instance.
func NewVNGenerateObjectnessBasedSaliencyImageRequest() VNGenerateObjectnessBasedSaliencyImageRequest {
	class := getVNGenerateObjectnessBasedSaliencyImageRequestClass()
	rv := objc.Send[VNGenerateObjectnessBasedSaliencyImageRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNGenerateObjectnessBasedSaliencyImageRequest] instead.
//
//go:fix inline
func NewGenerateObjectnessBasedSaliencyImageRequest() VNGenerateObjectnessBasedSaliencyImageRequest {
	return NewVNGenerateObjectnessBasedSaliencyImageRequest()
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
func NewVNGenerateObjectnessBasedSaliencyImageRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNGenerateObjectnessBasedSaliencyImageRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNGenerateObjectnessBasedSaliencyImageRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNGenerateObjectnessBasedSaliencyImageRequestFromID(rv)
}

// Deprecated: Use [NewVNGenerateObjectnessBasedSaliencyImageRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewGenerateObjectnessBasedSaliencyImageRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNGenerateObjectnessBasedSaliencyImageRequest {
	return NewVNGenerateObjectnessBasedSaliencyImageRequestWithCompletionHandler(completionHandler)
}

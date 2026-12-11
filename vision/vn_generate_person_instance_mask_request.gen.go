// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VNGeneratePersonInstanceMaskRequest] class.
var (
	_VNGeneratePersonInstanceMaskRequestClass     VNGeneratePersonInstanceMaskRequestClass
	_VNGeneratePersonInstanceMaskRequestClassOnce sync.Once
)

func getVNGeneratePersonInstanceMaskRequestClass() VNGeneratePersonInstanceMaskRequestClass {
	_VNGeneratePersonInstanceMaskRequestClassOnce.Do(func() {
		_VNGeneratePersonInstanceMaskRequestClass = VNGeneratePersonInstanceMaskRequestClass{class: objc.GetClass("VNGeneratePersonInstanceMaskRequest")}
	})
	return _VNGeneratePersonInstanceMaskRequestClass
}

// GetVNGeneratePersonInstanceMaskRequestClass returns the class object for VNGeneratePersonInstanceMaskRequest.
func GetVNGeneratePersonInstanceMaskRequestClass() VNGeneratePersonInstanceMaskRequestClass {
	return getVNGeneratePersonInstanceMaskRequestClass()
}

type VNGeneratePersonInstanceMaskRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNGeneratePersonInstanceMaskRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNGeneratePersonInstanceMaskRequestClass) Alloc() VNGeneratePersonInstanceMaskRequest {
	rv := objc.Send[VNGeneratePersonInstanceMaskRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// An object that produces a mask of individual people it finds in the input
// image.
//
// See: https://developer.apple.com/documentation/Vision/VNGeneratePersonInstanceMaskRequest
type VNGeneratePersonInstanceMaskRequest struct {
	VNImageBasedRequest
}

// VNGeneratePersonInstanceMaskRequestFromID constructs a [VNGeneratePersonInstanceMaskRequest] from an objc.ID.
//
// An object that produces a mask of individual people it finds in the input
// image.
func VNGeneratePersonInstanceMaskRequestFromID(id objc.ID) VNGeneratePersonInstanceMaskRequest {
	return VNGeneratePersonInstanceMaskRequest{VNImageBasedRequest: VNImageBasedRequestFromID(id)}
}

// NOTE: VNGeneratePersonInstanceMaskRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNGeneratePersonInstanceMaskRequest] class.
//
// See: https://developer.apple.com/documentation/Vision/VNGeneratePersonInstanceMaskRequest
type IVNGeneratePersonInstanceMaskRequest interface {
	IVNImageBasedRequest
}

// Init initializes the instance.
func (g VNGeneratePersonInstanceMaskRequest) Init() VNGeneratePersonInstanceMaskRequest {
	rv := objc.Send[VNGeneratePersonInstanceMaskRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g VNGeneratePersonInstanceMaskRequest) Autorelease() VNGeneratePersonInstanceMaskRequest {
	rv := objc.Send[VNGeneratePersonInstanceMaskRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNGeneratePersonInstanceMaskRequest creates a new VNGeneratePersonInstanceMaskRequest instance.
func NewVNGeneratePersonInstanceMaskRequest() VNGeneratePersonInstanceMaskRequest {
	class := getVNGeneratePersonInstanceMaskRequestClass()
	rv := objc.Send[VNGeneratePersonInstanceMaskRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNGeneratePersonInstanceMaskRequest] instead.
//
//go:fix inline
func NewGeneratePersonInstanceMaskRequest() VNGeneratePersonInstanceMaskRequest {
	return NewVNGeneratePersonInstanceMaskRequest()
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
func NewVNGeneratePersonInstanceMaskRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNGeneratePersonInstanceMaskRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNGeneratePersonInstanceMaskRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNGeneratePersonInstanceMaskRequestFromID(rv)
}

// Deprecated: Use [NewVNGeneratePersonInstanceMaskRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewGeneratePersonInstanceMaskRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNGeneratePersonInstanceMaskRequest {
	return NewVNGeneratePersonInstanceMaskRequestWithCompletionHandler(completionHandler)
}

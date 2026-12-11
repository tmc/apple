// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VNDetectHumanRectanglesRequest] class.
var (
	_VNDetectHumanRectanglesRequestClass     VNDetectHumanRectanglesRequestClass
	_VNDetectHumanRectanglesRequestClassOnce sync.Once
)

func getVNDetectHumanRectanglesRequestClass() VNDetectHumanRectanglesRequestClass {
	_VNDetectHumanRectanglesRequestClassOnce.Do(func() {
		_VNDetectHumanRectanglesRequestClass = VNDetectHumanRectanglesRequestClass{class: objc.GetClass("VNDetectHumanRectanglesRequest")}
	})
	return _VNDetectHumanRectanglesRequestClass
}

// GetVNDetectHumanRectanglesRequestClass returns the class object for VNDetectHumanRectanglesRequest.
func GetVNDetectHumanRectanglesRequestClass() VNDetectHumanRectanglesRequestClass {
	return getVNDetectHumanRectanglesRequestClass()
}

type VNDetectHumanRectanglesRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNDetectHumanRectanglesRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNDetectHumanRectanglesRequestClass) Alloc() VNDetectHumanRectanglesRequest {
	rv := objc.Send[VNDetectHumanRectanglesRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// A request that finds rectangular regions that contain people in an image.
//
// # Configuring the Request
//
//   - [VNDetectHumanRectanglesRequest.UpperBodyOnly]: A Boolean value that indicates whether the request requires detecting a full body or upper body only to produce a result.
//   - [VNDetectHumanRectanglesRequest.SetUpperBodyOnly]
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanRectanglesRequest
type VNDetectHumanRectanglesRequest struct {
	VNImageBasedRequest
}

// VNDetectHumanRectanglesRequestFromID constructs a [VNDetectHumanRectanglesRequest] from an objc.ID.
//
// A request that finds rectangular regions that contain people in an image.
func VNDetectHumanRectanglesRequestFromID(id objc.ID) VNDetectHumanRectanglesRequest {
	return VNDetectHumanRectanglesRequest{VNImageBasedRequest: VNImageBasedRequestFromID(id)}
}

// NOTE: VNDetectHumanRectanglesRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNDetectHumanRectanglesRequest] class.
//
// # Configuring the Request
//
//   - [IVNDetectHumanRectanglesRequest.UpperBodyOnly]: A Boolean value that indicates whether the request requires detecting a full body or upper body only to produce a result.
//   - [IVNDetectHumanRectanglesRequest.SetUpperBodyOnly]
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanRectanglesRequest
type IVNDetectHumanRectanglesRequest interface {
	IVNImageBasedRequest

	// Topic: Configuring the Request

	// A Boolean value that indicates whether the request requires detecting a full body or upper body only to produce a result.
	UpperBodyOnly() bool
	SetUpperBodyOnly(value bool)
}

// Init initializes the instance.
func (d VNDetectHumanRectanglesRequest) Init() VNDetectHumanRectanglesRequest {
	rv := objc.Send[VNDetectHumanRectanglesRequest](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d VNDetectHumanRectanglesRequest) Autorelease() VNDetectHumanRectanglesRequest {
	rv := objc.Send[VNDetectHumanRectanglesRequest](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNDetectHumanRectanglesRequest creates a new VNDetectHumanRectanglesRequest instance.
func NewVNDetectHumanRectanglesRequest() VNDetectHumanRectanglesRequest {
	class := getVNDetectHumanRectanglesRequestClass()
	rv := objc.Send[VNDetectHumanRectanglesRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNDetectHumanRectanglesRequest] instead.
//
//go:fix inline
func NewDetectHumanRectanglesRequest() VNDetectHumanRectanglesRequest {
	return NewVNDetectHumanRectanglesRequest()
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
func NewVNDetectHumanRectanglesRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectHumanRectanglesRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNDetectHumanRectanglesRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNDetectHumanRectanglesRequestFromID(rv)
}

// Deprecated: Use [NewVNDetectHumanRectanglesRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewDetectHumanRectanglesRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectHumanRectanglesRequest {
	return NewVNDetectHumanRectanglesRequestWithCompletionHandler(completionHandler)
}

// A Boolean value that indicates whether the request requires detecting a
// full body or upper body only to produce a result.
//
// # Discussion
//
// The default value of true indicates that the request requires detecting a
// person’s upper body only to find the bound box around it.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanRectanglesRequest/upperBodyOnly
func (d VNDetectHumanRectanglesRequest) UpperBodyOnly() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("upperBodyOnly"))
	return rv
}
func (d VNDetectHumanRectanglesRequest) SetUpperBodyOnly(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setUpperBodyOnly:"), value)
}

// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VNDetectHumanHandPoseRequest] class.
var (
	_VNDetectHumanHandPoseRequestClass     VNDetectHumanHandPoseRequestClass
	_VNDetectHumanHandPoseRequestClassOnce sync.Once
)

func getVNDetectHumanHandPoseRequestClass() VNDetectHumanHandPoseRequestClass {
	_VNDetectHumanHandPoseRequestClassOnce.Do(func() {
		_VNDetectHumanHandPoseRequestClass = VNDetectHumanHandPoseRequestClass{class: objc.GetClass("VNDetectHumanHandPoseRequest")}
	})
	return _VNDetectHumanHandPoseRequestClass
}

// GetVNDetectHumanHandPoseRequestClass returns the class object for VNDetectHumanHandPoseRequest.
func GetVNDetectHumanHandPoseRequestClass() VNDetectHumanHandPoseRequestClass {
	return getVNDetectHumanHandPoseRequestClass()
}

type VNDetectHumanHandPoseRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNDetectHumanHandPoseRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNDetectHumanHandPoseRequestClass) Alloc() VNDetectHumanHandPoseRequest {
	rv := objc.Send[VNDetectHumanHandPoseRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// A request that detects a human hand pose.
//
// # Overview
//
// The framework provides the detected hand pose as a
// [VNIdentifiedPointsObservation].
//
// # Configuring the Request
//
//   - [VNDetectHumanHandPoseRequest.MaximumHandCount]: The maximum number of hands to detect in an image.
//   - [VNDetectHumanHandPoseRequest.SetMaximumHandCount]
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanHandPoseRequest
type VNDetectHumanHandPoseRequest struct {
	VNImageBasedRequest
}

// VNDetectHumanHandPoseRequestFromID constructs a [VNDetectHumanHandPoseRequest] from an objc.ID.
//
// A request that detects a human hand pose.
func VNDetectHumanHandPoseRequestFromID(id objc.ID) VNDetectHumanHandPoseRequest {
	return VNDetectHumanHandPoseRequest{VNImageBasedRequest: VNImageBasedRequestFromID(id)}
}

// NOTE: VNDetectHumanHandPoseRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNDetectHumanHandPoseRequest] class.
//
// # Configuring the Request
//
//   - [IVNDetectHumanHandPoseRequest.MaximumHandCount]: The maximum number of hands to detect in an image.
//   - [IVNDetectHumanHandPoseRequest.SetMaximumHandCount]
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanHandPoseRequest
type IVNDetectHumanHandPoseRequest interface {
	IVNImageBasedRequest

	// Topic: Configuring the Request

	// The maximum number of hands to detect in an image.
	MaximumHandCount() uint
	SetMaximumHandCount(value uint)

	// Retrieves the supported joint names.
	SupportedJointNamesAndReturnError() ([]string, error)
	// Retrieves the supported joint group names.
	SupportedJointsGroupNamesAndReturnError() ([]string, error)
}

// Init initializes the instance.
func (d VNDetectHumanHandPoseRequest) Init() VNDetectHumanHandPoseRequest {
	rv := objc.Send[VNDetectHumanHandPoseRequest](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d VNDetectHumanHandPoseRequest) Autorelease() VNDetectHumanHandPoseRequest {
	rv := objc.Send[VNDetectHumanHandPoseRequest](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNDetectHumanHandPoseRequest creates a new VNDetectHumanHandPoseRequest instance.
func NewVNDetectHumanHandPoseRequest() VNDetectHumanHandPoseRequest {
	class := getVNDetectHumanHandPoseRequestClass()
	rv := objc.Send[VNDetectHumanHandPoseRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNDetectHumanHandPoseRequest] instead.
//
//go:fix inline
func NewDetectHumanHandPoseRequest() VNDetectHumanHandPoseRequest {
	return NewVNDetectHumanHandPoseRequest()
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
func NewVNDetectHumanHandPoseRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectHumanHandPoseRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNDetectHumanHandPoseRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNDetectHumanHandPoseRequestFromID(rv)
}

// Deprecated: Use [NewVNDetectHumanHandPoseRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewDetectHumanHandPoseRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectHumanHandPoseRequest {
	return NewVNDetectHumanHandPoseRequestWithCompletionHandler(completionHandler)
}

// Retrieves the supported joint names.
//
// error: If an error occurs, an error object that describes the error; otherwise,
// `nil`.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanHandPoseRequest/supportedJointNamesAndReturnError:
func (d VNDetectHumanHandPoseRequest) SupportedJointNamesAndReturnError() ([]string, error) {
	var errorPtr objc.ID
	rv := objc.Send[[]objc.ID](d.ID, objc.Sel("supportedJointNamesAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objc.ConvertSliceToStrings(rv), nil

}

// Retrieves the supported joint group names.
//
// error: If an error occurs, an error object that describes the error; otherwise,
// `nil`.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanHandPoseRequest/supportedJointsGroupNamesAndReturnError:
func (d VNDetectHumanHandPoseRequest) SupportedJointsGroupNamesAndReturnError() ([]string, error) {
	var errorPtr objc.ID
	rv := objc.Send[[]objc.ID](d.ID, objc.Sel("supportedJointsGroupNamesAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objc.ConvertSliceToStrings(rv), nil

}

// The maximum number of hands to detect in an image.
//
// # Discussion
//
// The request orders detected hands by relative size, with only the largest
// ones having key points determined.
//
// The default value is 2.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanHandPoseRequest/maximumHandCount
func (d VNDetectHumanHandPoseRequest) MaximumHandCount() uint {
	rv := objc.Send[uint](d.ID, objc.Sel("maximumHandCount"))
	return rv
}
func (d VNDetectHumanHandPoseRequest) SetMaximumHandCount(value uint) {
	objc.Send[struct{}](d.ID, objc.Sel("setMaximumHandCount:"), value)
}

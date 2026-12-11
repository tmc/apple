// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VNDetectHumanBodyPose3DRequest] class.
var (
	_VNDetectHumanBodyPose3DRequestClass     VNDetectHumanBodyPose3DRequestClass
	_VNDetectHumanBodyPose3DRequestClassOnce sync.Once
)

func getVNDetectHumanBodyPose3DRequestClass() VNDetectHumanBodyPose3DRequestClass {
	_VNDetectHumanBodyPose3DRequestClassOnce.Do(func() {
		_VNDetectHumanBodyPose3DRequestClass = VNDetectHumanBodyPose3DRequestClass{class: objc.GetClass("VNDetectHumanBodyPose3DRequest")}
	})
	return _VNDetectHumanBodyPose3DRequestClass
}

// GetVNDetectHumanBodyPose3DRequestClass returns the class object for VNDetectHumanBodyPose3DRequest.
func GetVNDetectHumanBodyPose3DRequestClass() VNDetectHumanBodyPose3DRequestClass {
	return getVNDetectHumanBodyPose3DRequestClass()
}

type VNDetectHumanBodyPose3DRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNDetectHumanBodyPose3DRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNDetectHumanBodyPose3DRequestClass) Alloc() VNDetectHumanBodyPose3DRequest {
	rv := objc.Send[VNDetectHumanBodyPose3DRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// A request that detects points on human bodies in 3D space, relative to the
// camera.
//
// # Overview
//
// This request generates a collection of [VNHumanBodyPose3DObservation]
// objects that describe the position of each body the request detects. If the
// system allows it, the request uses [AVDepthData] information to improve the
// accuracy.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanBodyPose3DRequest
//
// [AVDepthData]: https://developer.apple.com/documentation/AVFoundation/AVDepthData
type VNDetectHumanBodyPose3DRequest struct {
	VNStatefulRequest
}

// VNDetectHumanBodyPose3DRequestFromID constructs a [VNDetectHumanBodyPose3DRequest] from an objc.ID.
//
// A request that detects points on human bodies in 3D space, relative to the
// camera.
func VNDetectHumanBodyPose3DRequestFromID(id objc.ID) VNDetectHumanBodyPose3DRequest {
	return VNDetectHumanBodyPose3DRequest{VNStatefulRequest: VNStatefulRequestFromID(id)}
}

// NOTE: VNDetectHumanBodyPose3DRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNDetectHumanBodyPose3DRequest] class.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanBodyPose3DRequest
type IVNDetectHumanBodyPose3DRequest interface {
	IVNStatefulRequest

	// Returns the joint names the request supports.
	SupportedJointNamesAndReturnError() ([]string, error)
	// Returns the joint group names the request supports.
	SupportedJointsGroupNamesAndReturnError() ([]string, error)
}

// Init initializes the instance.
func (d VNDetectHumanBodyPose3DRequest) Init() VNDetectHumanBodyPose3DRequest {
	rv := objc.Send[VNDetectHumanBodyPose3DRequest](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d VNDetectHumanBodyPose3DRequest) Autorelease() VNDetectHumanBodyPose3DRequest {
	rv := objc.Send[VNDetectHumanBodyPose3DRequest](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNDetectHumanBodyPose3DRequest creates a new VNDetectHumanBodyPose3DRequest instance.
func NewVNDetectHumanBodyPose3DRequest() VNDetectHumanBodyPose3DRequest {
	class := getVNDetectHumanBodyPose3DRequestClass()
	rv := objc.Send[VNDetectHumanBodyPose3DRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNDetectHumanBodyPose3DRequest] instead.
//
//go:fix inline
func NewDetectHumanBodyPose3DRequest() VNDetectHumanBodyPose3DRequest {
	return NewVNDetectHumanBodyPose3DRequest()
}

// Creates a new 3D body pose request with a completion handler.
//
// completionHandler: The block to invoke after the request finishes processing.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanBodyPose3DRequest/init(completionHandler:)
func NewVNDetectHumanBodyPose3DRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectHumanBodyPose3DRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNDetectHumanBodyPose3DRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNDetectHumanBodyPose3DRequestFromID(rv)
}

// Deprecated: Use [NewVNDetectHumanBodyPose3DRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewDetectHumanBodyPose3DRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectHumanBodyPose3DRequest {
	return NewVNDetectHumanBodyPose3DRequestWithCompletionHandler(completionHandler)
}

// Initializes a video-based request.
//
// frameAnalysisSpacing: A [CMTime] value that indicates the duration between analysis operations.
// Increase this value to reduce the number of frames analyzed on slower
// devices. Set this argument to [zero] to analyze all frames.
//
// completionHandler: A closure that’s invoked after the request has completed its processing.
// The system invokes the completion handler on the same dispatch queue as the
// request performs its processing.
//
// See: https://developer.apple.com/documentation/Vision/VNStatefulRequest/init(frameAnalysisSpacing:completionHandler:)
//
// [CMTime]: https://developer.apple.com/documentation/CoreMedia/CMTime
// [zero]: https://developer.apple.com/documentation/CoreMedia/CMTime/zero
func NewVNDetectHumanBodyPose3DRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing coremedia.CMTime, completionHandler VNRequestErrorHandler) VNDetectHumanBodyPose3DRequest {
	_block1, _cleanup1 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup1()
	instance := getVNDetectHumanBodyPose3DRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrameAnalysisSpacing:completionHandler:"), frameAnalysisSpacing, _block1)
	return VNDetectHumanBodyPose3DRequestFromID(rv)
}

// Deprecated: Use [NewVNDetectHumanBodyPose3DRequestWithFrameAnalysisSpacingCompletionHandler] instead.
//
//go:fix inline
func NewDetectHumanBodyPose3DRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing coremedia.CMTime, completionHandler VNRequestErrorHandler) VNDetectHumanBodyPose3DRequest {
	return NewVNDetectHumanBodyPose3DRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing, completionHandler)
}

// Returns the joint names the request supports.
//
// # Return Value
//
// The array of joint name objects.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanBodyPose3DRequest/supportedJointNamesAndReturnError:
func (d VNDetectHumanBodyPose3DRequest) SupportedJointNamesAndReturnError() ([]string, error) {
	var errorPtr objc.ID
	rv := objc.Send[[]objc.ID](d.ID, objc.Sel("supportedJointNamesAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objc.ConvertSliceToStrings(rv), nil

}

// Returns the joint group names the request supports.
//
// # Return Value
//
// The array of joint group name objects.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectHumanBodyPose3DRequest/supportedJointsGroupNamesAndReturnError:
func (d VNDetectHumanBodyPose3DRequest) SupportedJointsGroupNamesAndReturnError() ([]string, error) {
	var errorPtr objc.ID
	rv := objc.Send[[]objc.ID](d.ID, objc.Sel("supportedJointsGroupNamesAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objc.ConvertSliceToStrings(rv), nil

}

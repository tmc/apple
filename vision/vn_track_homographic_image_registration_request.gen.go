// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VNTrackHomographicImageRegistrationRequest] class.
var (
	_VNTrackHomographicImageRegistrationRequestClass     VNTrackHomographicImageRegistrationRequestClass
	_VNTrackHomographicImageRegistrationRequestClassOnce sync.Once
)

func getVNTrackHomographicImageRegistrationRequestClass() VNTrackHomographicImageRegistrationRequestClass {
	_VNTrackHomographicImageRegistrationRequestClassOnce.Do(func() {
		_VNTrackHomographicImageRegistrationRequestClass = VNTrackHomographicImageRegistrationRequestClass{class: objc.GetClass("VNTrackHomographicImageRegistrationRequest")}
	})
	return _VNTrackHomographicImageRegistrationRequestClass
}

// GetVNTrackHomographicImageRegistrationRequestClass returns the class object for VNTrackHomographicImageRegistrationRequest.
func GetVNTrackHomographicImageRegistrationRequestClass() VNTrackHomographicImageRegistrationRequestClass {
	return getVNTrackHomographicImageRegistrationRequestClass()
}

type VNTrackHomographicImageRegistrationRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNTrackHomographicImageRegistrationRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNTrackHomographicImageRegistrationRequestClass) Alloc() VNTrackHomographicImageRegistrationRequest {
	rv := objc.Send[VNTrackHomographicImageRegistrationRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// An image-analysis request, as a stateful request you track over time, that
// determines the perspective warp matrix necessary to align the content of
// two images.
//
// # Overview
//
// This request is similar to [VNHomographicImageRegistrationRequest].
// However, as a [VNStatefulRequest], it automatically computes the
// registration against the previous frame.
//
// See: https://developer.apple.com/documentation/Vision/VNTrackHomographicImageRegistrationRequest
type VNTrackHomographicImageRegistrationRequest struct {
	VNStatefulRequest
}

// VNTrackHomographicImageRegistrationRequestFromID constructs a [VNTrackHomographicImageRegistrationRequest] from an objc.ID.
//
// An image-analysis request, as a stateful request you track over time, that
// determines the perspective warp matrix necessary to align the content of
// two images.
func VNTrackHomographicImageRegistrationRequestFromID(id objc.ID) VNTrackHomographicImageRegistrationRequest {
	return VNTrackHomographicImageRegistrationRequest{VNStatefulRequest: VNStatefulRequestFromID(id)}
}

// NOTE: VNTrackHomographicImageRegistrationRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNTrackHomographicImageRegistrationRequest] class.
//
// See: https://developer.apple.com/documentation/Vision/VNTrackHomographicImageRegistrationRequest
type IVNTrackHomographicImageRegistrationRequest interface {
	IVNStatefulRequest
}

// Init initializes the instance.
func (t VNTrackHomographicImageRegistrationRequest) Init() VNTrackHomographicImageRegistrationRequest {
	rv := objc.Send[VNTrackHomographicImageRegistrationRequest](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t VNTrackHomographicImageRegistrationRequest) Autorelease() VNTrackHomographicImageRegistrationRequest {
	rv := objc.Send[VNTrackHomographicImageRegistrationRequest](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNTrackHomographicImageRegistrationRequest creates a new VNTrackHomographicImageRegistrationRequest instance.
func NewVNTrackHomographicImageRegistrationRequest() VNTrackHomographicImageRegistrationRequest {
	class := getVNTrackHomographicImageRegistrationRequestClass()
	rv := objc.Send[VNTrackHomographicImageRegistrationRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNTrackHomographicImageRegistrationRequest] instead.
//
//go:fix inline
func NewTrackHomographicImageRegistrationRequest() VNTrackHomographicImageRegistrationRequest {
	return NewVNTrackHomographicImageRegistrationRequest()
}

// Creates a new request that tracks the homographic transformation of two
// images, with a system callback on completion.
//
// completionHandler: The callback the system invokes when it completes the request.
//
// See: https://developer.apple.com/documentation/Vision/VNTrackHomographicImageRegistrationRequest/init(completionHandler:)
func NewVNTrackHomographicImageRegistrationRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNTrackHomographicImageRegistrationRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNTrackHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNTrackHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNTrackHomographicImageRegistrationRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewTrackHomographicImageRegistrationRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNTrackHomographicImageRegistrationRequest {
	return NewVNTrackHomographicImageRegistrationRequestWithCompletionHandler(completionHandler)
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
func NewVNTrackHomographicImageRegistrationRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing coremedia.CMTime, completionHandler VNRequestErrorHandler) VNTrackHomographicImageRegistrationRequest {
	_block1, _cleanup1 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup1()
	instance := getVNTrackHomographicImageRegistrationRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrameAnalysisSpacing:completionHandler:"), frameAnalysisSpacing, _block1)
	return VNTrackHomographicImageRegistrationRequestFromID(rv)
}

// Deprecated: Use [NewVNTrackHomographicImageRegistrationRequestWithFrameAnalysisSpacingCompletionHandler] instead.
//
//go:fix inline
func NewTrackHomographicImageRegistrationRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing coremedia.CMTime, completionHandler VNRequestErrorHandler) VNTrackHomographicImageRegistrationRequest {
	return NewVNTrackHomographicImageRegistrationRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing, completionHandler)
}

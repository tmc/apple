// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"context"
	"sync"

	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/objc"
)

// The class instance for the [VNDetectTrajectoriesRequest] class.
var (
	_VNDetectTrajectoriesRequestClass     VNDetectTrajectoriesRequestClass
	_VNDetectTrajectoriesRequestClassOnce sync.Once
)

func getVNDetectTrajectoriesRequestClass() VNDetectTrajectoriesRequestClass {
	_VNDetectTrajectoriesRequestClassOnce.Do(func() {
		_VNDetectTrajectoriesRequestClass = VNDetectTrajectoriesRequestClass{class: objc.GetClass("VNDetectTrajectoriesRequest")}
	})
	return _VNDetectTrajectoriesRequestClass
}

// GetVNDetectTrajectoriesRequestClass returns the class object for VNDetectTrajectoriesRequest.
func GetVNDetectTrajectoriesRequestClass() VNDetectTrajectoriesRequestClass {
	return getVNDetectTrajectoriesRequestClass()
}

type VNDetectTrajectoriesRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VNDetectTrajectoriesRequestClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VNDetectTrajectoriesRequestClass) Alloc() VNDetectTrajectoriesRequest {
	rv := objc.Send[VNDetectTrajectoriesRequest](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// A request that detects the trajectories of shapes moving along a parabolic
// path.
//
// # Overview
//
// After the request detects a trajectory, it produces an observation that
// contains the shape’s detected points and an equation describing the
// parabola.
//
// # Creating a Request
//
//   - [VNDetectTrajectoriesRequest.InitWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler]: Creates a new request to detect trajectories.
//
// # Configuring the Request
//
//   - [VNDetectTrajectoriesRequest.TargetFrameTime]: The requested target frame time for processing trajectory detection.
//   - [VNDetectTrajectoriesRequest.SetTargetFrameTime]
//   - [VNDetectTrajectoriesRequest.TrajectoryLength]: The number of points to detect before calculating a trajectory.
//   - [VNDetectTrajectoriesRequest.ObjectMinimumNormalizedRadius]: The minimum radius of the bounding circle of the object to track.
//   - [VNDetectTrajectoriesRequest.SetObjectMinimumNormalizedRadius]
//   - [VNDetectTrajectoriesRequest.ObjectMaximumNormalizedRadius]: The maximum radius of the bounding circle of the object to track.
//   - [VNDetectTrajectoriesRequest.SetObjectMaximumNormalizedRadius]
//   - [VNDetectTrajectoriesRequest.MinimumObjectSize]: The minimum radius of the tracked shape’s bounding circle.
//   - [VNDetectTrajectoriesRequest.SetMinimumObjectSize]
//   - [VNDetectTrajectoriesRequest.MaximumObjectSize]: The maximum radius of the tracked shape’s bounding circle.
//   - [VNDetectTrajectoriesRequest.SetMaximumObjectSize]
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest
type VNDetectTrajectoriesRequest struct {
	VNStatefulRequest
}

// VNDetectTrajectoriesRequestFromID constructs a [VNDetectTrajectoriesRequest] from an objc.ID.
//
// A request that detects the trajectories of shapes moving along a parabolic
// path.
func VNDetectTrajectoriesRequestFromID(id objc.ID) VNDetectTrajectoriesRequest {
	return VNDetectTrajectoriesRequest{VNStatefulRequest: VNStatefulRequestFromID(id)}
}

// NOTE: VNDetectTrajectoriesRequest adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [VNDetectTrajectoriesRequest] class.
//
// # Creating a Request
//
//   - [IVNDetectTrajectoriesRequest.InitWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler]: Creates a new request to detect trajectories.
//
// # Configuring the Request
//
//   - [IVNDetectTrajectoriesRequest.TargetFrameTime]: The requested target frame time for processing trajectory detection.
//   - [IVNDetectTrajectoriesRequest.SetTargetFrameTime]
//   - [IVNDetectTrajectoriesRequest.TrajectoryLength]: The number of points to detect before calculating a trajectory.
//   - [IVNDetectTrajectoriesRequest.ObjectMinimumNormalizedRadius]: The minimum radius of the bounding circle of the object to track.
//   - [IVNDetectTrajectoriesRequest.SetObjectMinimumNormalizedRadius]
//   - [IVNDetectTrajectoriesRequest.ObjectMaximumNormalizedRadius]: The maximum radius of the bounding circle of the object to track.
//   - [IVNDetectTrajectoriesRequest.SetObjectMaximumNormalizedRadius]
//   - [IVNDetectTrajectoriesRequest.MinimumObjectSize]: The minimum radius of the tracked shape’s bounding circle.
//   - [IVNDetectTrajectoriesRequest.SetMinimumObjectSize]
//   - [IVNDetectTrajectoriesRequest.MaximumObjectSize]: The maximum radius of the tracked shape’s bounding circle.
//   - [IVNDetectTrajectoriesRequest.SetMaximumObjectSize]
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest
type IVNDetectTrajectoriesRequest interface {
	IVNStatefulRequest

	// Topic: Creating a Request

	// Creates a new request to detect trajectories.
	InitWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler(frameAnalysisSpacing coremedia.CMTime, trajectoryLength int, completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest

	// Topic: Configuring the Request

	// The requested target frame time for processing trajectory detection.
	TargetFrameTime() coremedia.CMTime
	SetTargetFrameTime(value coremedia.CMTime)
	// The number of points to detect before calculating a trajectory.
	TrajectoryLength() int
	// The minimum radius of the bounding circle of the object to track.
	ObjectMinimumNormalizedRadius() float32
	SetObjectMinimumNormalizedRadius(value float32)
	// The maximum radius of the bounding circle of the object to track.
	ObjectMaximumNormalizedRadius() float32
	SetObjectMaximumNormalizedRadius(value float32)
	// The minimum radius of the tracked shape’s bounding circle.
	MinimumObjectSize() float32
	SetMinimumObjectSize(value float32)
	// The maximum radius of the tracked shape’s bounding circle.
	MaximumObjectSize() float32
	SetMaximumObjectSize(value float32)
}

// Init initializes the instance.
func (d VNDetectTrajectoriesRequest) Init() VNDetectTrajectoriesRequest {
	rv := objc.Send[VNDetectTrajectoriesRequest](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d VNDetectTrajectoriesRequest) Autorelease() VNDetectTrajectoriesRequest {
	rv := objc.Send[VNDetectTrajectoriesRequest](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewVNDetectTrajectoriesRequest creates a new VNDetectTrajectoriesRequest instance.
func NewVNDetectTrajectoriesRequest() VNDetectTrajectoriesRequest {
	class := getVNDetectTrajectoriesRequestClass()
	rv := objc.Send[VNDetectTrajectoriesRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewVNDetectTrajectoriesRequest] instead.
//
//go:fix inline
func NewDetectTrajectoriesRequest() VNDetectTrajectoriesRequest {
	return NewVNDetectTrajectoriesRequest()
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
func NewVNDetectTrajectoriesRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest {
	_block0, _cleanup0 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup0()
	instance := getVNDetectTrajectoriesRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCompletionHandler:"), _block0)
	return VNDetectTrajectoriesRequestFromID(rv)
}

// Deprecated: Use [NewVNDetectTrajectoriesRequestWithCompletionHandler] instead.
//
//go:fix inline
func NewDetectTrajectoriesRequestWithCompletionHandler(completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest {
	return NewVNDetectTrajectoriesRequestWithCompletionHandler(completionHandler)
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
func NewVNDetectTrajectoriesRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing coremedia.CMTime, completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest {
	_block1, _cleanup1 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup1()
	instance := getVNDetectTrajectoriesRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrameAnalysisSpacing:completionHandler:"), frameAnalysisSpacing, _block1)
	return VNDetectTrajectoriesRequestFromID(rv)
}

// Deprecated: Use [NewVNDetectTrajectoriesRequestWithFrameAnalysisSpacingCompletionHandler] instead.
//
//go:fix inline
func NewDetectTrajectoriesRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing coremedia.CMTime, completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest {
	return NewVNDetectTrajectoriesRequestWithFrameAnalysisSpacingCompletionHandler(frameAnalysisSpacing, completionHandler)
}

// Creates a new request to detect trajectories.
//
// frameAnalysisSpacing: A [CMTime] value that indicates the duration between analysis operations.
// Increase this value to reduce the number of frames analyzed on slower
// devices. Set this argument to [zero] to analyze all frames.
//
// trajectoryLength: The number of points required to analyze to determine that a shape follows
// a parabolic path. This argument value must be at least 5.
//
// completionHandler: A closure that’s invoked after the request completes its processing. The
// system invokes the completion handler on the same dispatch queue that the
// request uses to perform its processing.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/init(frameAnalysisSpacing:trajectoryLength:completionHandler:)
//
// [CMTime]: https://developer.apple.com/documentation/CoreMedia/CMTime
// [zero]: https://developer.apple.com/documentation/CoreMedia/CMTime/zero
func NewVNDetectTrajectoriesRequestWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler(frameAnalysisSpacing coremedia.CMTime, trajectoryLength int, completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	instance := getVNDetectTrajectoriesRequestClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrameAnalysisSpacing:trajectoryLength:completionHandler:"), frameAnalysisSpacing, trajectoryLength, _block2)
	return VNDetectTrajectoriesRequestFromID(rv)
}

// Deprecated: Use [NewVNDetectTrajectoriesRequestWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler] instead.
//
//go:fix inline
func NewDetectTrajectoriesRequestWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler(frameAnalysisSpacing coremedia.CMTime, trajectoryLength int, completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest {
	return NewVNDetectTrajectoriesRequestWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler(frameAnalysisSpacing, trajectoryLength, completionHandler)
}

// Creates a new request to detect trajectories.
//
// frameAnalysisSpacing: A [CMTime] value that indicates the duration between analysis operations.
// Increase this value to reduce the number of frames analyzed on slower
// devices. Set this argument to [zero] to analyze all frames.
//
// trajectoryLength: The number of points required to analyze to determine that a shape follows
// a parabolic path. This argument value must be at least 5.
//
// completionHandler: A closure that’s invoked after the request completes its processing. The
// system invokes the completion handler on the same dispatch queue that the
// request uses to perform its processing.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/init(frameAnalysisSpacing:trajectoryLength:completionHandler:)
//
// [CMTime]: https://developer.apple.com/documentation/CoreMedia/CMTime
// [zero]: https://developer.apple.com/documentation/CoreMedia/CMTime/zero
func (d VNDetectTrajectoriesRequest) InitWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler(frameAnalysisSpacing coremedia.CMTime, trajectoryLength int, completionHandler VNRequestErrorHandler) VNDetectTrajectoriesRequest {
	_block2, _cleanup2 := NewVNRequestErrorBlock(completionHandler)
	defer _cleanup2()
	rv := objc.Send[VNDetectTrajectoriesRequest](d.ID, objc.Sel("initWithFrameAnalysisSpacing:trajectoryLength:completionHandler:"), frameAnalysisSpacing, trajectoryLength, _block2)
	return rv
}

// The requested target frame time for processing trajectory detection.
//
// # Discussion
//
// Use this property value for real-time processing of frames, which requires
// execution within a specific amount of time. The request evaluates from
// frame-to-frame. If processing takes longer than the targeted time for the
// current frame, it attempts to decrease the overall time by reducing the
// accuracy (down to a set minimum) for the next frame. If a frame takes less
// time than the targeted time, the request increases the accuracy (up to a
// set maximum) of the next frame.
//
// The default value is [indefinite], which indicates that accuracy stays at
// the predefined maximum.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/targetFrameTime
//
// [indefinite]: https://developer.apple.com/documentation/CoreMedia/CMTime/indefinite
func (d VNDetectTrajectoriesRequest) TargetFrameTime() coremedia.CMTime {
	rv := objc.Send[coremedia.CMTime](d.ID, objc.Sel("targetFrameTime"))
	return coremedia.CMTime(rv)
}
func (d VNDetectTrajectoriesRequest) SetTargetFrameTime(value coremedia.CMTime) {
	objc.Send[struct{}](d.ID, objc.Sel("setTargetFrameTime:"), value)
}

// The number of points to detect before calculating a trajectory.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/trajectoryLength
func (d VNDetectTrajectoriesRequest) TrajectoryLength() int {
	rv := objc.Send[int](d.ID, objc.Sel("trajectoryLength"))
	return rv
}

// The minimum radius of the bounding circle of the object to track.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/objectMinimumNormalizedRadius
func (d VNDetectTrajectoriesRequest) ObjectMinimumNormalizedRadius() float32 {
	rv := objc.Send[float32](d.ID, objc.Sel("objectMinimumNormalizedRadius"))
	return rv
}
func (d VNDetectTrajectoriesRequest) SetObjectMinimumNormalizedRadius(value float32) {
	objc.Send[struct{}](d.ID, objc.Sel("setObjectMinimumNormalizedRadius:"), value)
}

// The maximum radius of the bounding circle of the object to track.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/objectMaximumNormalizedRadius
func (d VNDetectTrajectoriesRequest) ObjectMaximumNormalizedRadius() float32 {
	rv := objc.Send[float32](d.ID, objc.Sel("objectMaximumNormalizedRadius"))
	return rv
}
func (d VNDetectTrajectoriesRequest) SetObjectMaximumNormalizedRadius(value float32) {
	objc.Send[struct{}](d.ID, objc.Sel("setObjectMaximumNormalizedRadius:"), value)
}

// The minimum radius of the tracked shape’s bounding circle.
//
// # Discussion
//
// Set the minimum size to filter out noise and small objects. The default
// value is `0`, which means to apply no filtering.
//
// Changing this property value from frame to frame can produce erratic
// trajectories because objects either disappear or are added to the tracking
// based on this filtering.
//
// Specify the size in normalized (0.0 to 1.0) coordinates.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/minimumObjectSize
func (d VNDetectTrajectoriesRequest) MinimumObjectSize() float32 {
	rv := objc.Send[float32](d.ID, objc.Sel("minimumObjectSize"))
	return rv
}
func (d VNDetectTrajectoriesRequest) SetMinimumObjectSize(value float32) {
	objc.Send[struct{}](d.ID, objc.Sel("setMinimumObjectSize:"), value)
}

// The maximum radius of the tracked shape’s bounding circle.
//
// # Discussion
//
// Set the maximum size to filter out unwanted trajectories from larger
// objects moving through the scene. The default value is 1.0, which means to
// apply no filtering.
//
// Changing this property value from frame to frame can produce erratic
// trajectories because objects either disappear or are added to the tracking
// based on this filtering.
//
// Specify the size in normalized (0.0 to 1.0) coordinates.
//
// See: https://developer.apple.com/documentation/Vision/VNDetectTrajectoriesRequest/maximumObjectSize
func (d VNDetectTrajectoriesRequest) MaximumObjectSize() float32 {
	rv := objc.Send[float32](d.ID, objc.Sel("maximumObjectSize"))
	return rv
}
func (d VNDetectTrajectoriesRequest) SetMaximumObjectSize(value float32) {
	objc.Send[struct{}](d.ID, objc.Sel("setMaximumObjectSize:"), value)
}

// InitWithFrameAnalysisSpacingTrajectoryLength is a synchronous wrapper around [VNDetectTrajectoriesRequest.InitWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d VNDetectTrajectoriesRequest) InitWithFrameAnalysisSpacingTrajectoryLength(ctx context.Context, frameAnalysisSpacing coremedia.CMTime, trajectoryLength int) (*VNRequest, error) {
	type result struct {
		val *VNRequest
		err error
	}
	done := make(chan result, 1)
	d.InitWithFrameAnalysisSpacingTrajectoryLengthCompletionHandler(frameAnalysisSpacing, trajectoryLength, func(val *VNRequest, err error) {
		done <- result{val, err}
	})
	select {
	case r := <-done:
		return r.val, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

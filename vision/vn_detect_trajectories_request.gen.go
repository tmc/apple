// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"sync"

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
// # Configuring the Request
//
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
// # Configuring the Request
//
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

	// Topic: Configuring the Request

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

// Deprecated: use NewVNDetectTrajectoriesRequest instead.
var NewDetectTrajectoriesRequest = NewVNDetectTrajectoriesRequest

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

// Deprecated: use NewVNDetectTrajectoriesRequestWithCompletionHandler instead.
var NewDetectTrajectoriesRequestWithCompletionHandler = NewVNDetectTrajectoriesRequestWithCompletionHandler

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

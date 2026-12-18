// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostRenderAccumulatedState] class.
var (
	_SignpostRenderAccumulatedStateClass     SignpostRenderAccumulatedStateClass
	_SignpostRenderAccumulatedStateClassOnce sync.Once
)

func getSignpostRenderAccumulatedStateClass() SignpostRenderAccumulatedStateClass {
	_SignpostRenderAccumulatedStateClassOnce.Do(func() {
		_SignpostRenderAccumulatedStateClass = SignpostRenderAccumulatedStateClass{class: objc.GetClass("SignpostRenderAccumulatedState")}
	})
	return _SignpostRenderAccumulatedStateClass
}

// GetSignpostRenderAccumulatedStateClass returns the class object for SignpostRenderAccumulatedState.
func GetSignpostRenderAccumulatedStateClass() SignpostRenderAccumulatedStateClass {
	return getSignpostRenderAccumulatedStateClass()
}

type SignpostRenderAccumulatedStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostRenderAccumulatedStateClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostRenderAccumulatedStateClass) Alloc() SignpostRenderAccumulatedState {
	rv := objc.SendIfResponds[SignpostRenderAccumulatedState](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostRenderAccumulatedState.ClientDrawableIntervals]
//   - [SignpostRenderAccumulatedState.SetClientDrawableIntervals]
//   - [SignpostRenderAccumulatedState.FrameSeed]
//   - [SignpostRenderAccumulatedState.ImageQueueSampleEvents]
//   - [SignpostRenderAccumulatedState.SetImageQueueSampleEvents]
//   - [SignpostRenderAccumulatedState.InitWithFrameSeed]
type SignpostRenderAccumulatedState struct {
	objectivec.Object
}

// SignpostRenderAccumulatedStateFromID constructs a [SignpostRenderAccumulatedState] from an objc.ID.
func SignpostRenderAccumulatedStateFromID(id objc.ID) SignpostRenderAccumulatedState {
	return SignpostRenderAccumulatedState{objectivec.Object{ID: id}}
}

// Ensure SignpostRenderAccumulatedState implements ISignpostRenderAccumulatedState.
var _ ISignpostRenderAccumulatedState = SignpostRenderAccumulatedState{}

// An interface definition for the [SignpostRenderAccumulatedState] class.
//
// # Methods
//
//   - [ISignpostRenderAccumulatedState.ClientDrawableIntervals]
//   - [ISignpostRenderAccumulatedState.SetClientDrawableIntervals]
//   - [ISignpostRenderAccumulatedState.FrameSeed]
//   - [ISignpostRenderAccumulatedState.ImageQueueSampleEvents]
//   - [ISignpostRenderAccumulatedState.SetImageQueueSampleEvents]
//   - [ISignpostRenderAccumulatedState.InitWithFrameSeed]
type ISignpostRenderAccumulatedState interface {
	objectivec.IObject

	// Topic: Methods

	ClientDrawableIntervals() foundation.INSArray
	SetClientDrawableIntervals(value foundation.INSArray)
	FrameSeed() uint32
	ImageQueueSampleEvents() foundation.INSArray
	SetImageQueueSampleEvents(value foundation.INSArray)
	InitWithFrameSeed(seed uint32) SignpostRenderAccumulatedState
}

// Init initializes the instance.
func (s SignpostRenderAccumulatedState) Init() SignpostRenderAccumulatedState {
	rv := objc.SendIfResponds[SignpostRenderAccumulatedState](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostRenderAccumulatedState) Autorelease() SignpostRenderAccumulatedState {
	rv := objc.SendIfResponds[SignpostRenderAccumulatedState](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostRenderAccumulatedState creates a new SignpostRenderAccumulatedState instance.
func NewSignpostRenderAccumulatedState() SignpostRenderAccumulatedState {
	class := getSignpostRenderAccumulatedStateClass()
	rv := objc.SendIfResponds[SignpostRenderAccumulatedState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostRenderAccumulatedStateWithFrameSeed(seed uint32) SignpostRenderAccumulatedState {
	instance := getSignpostRenderAccumulatedStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrameSeed:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostRenderAccumulatedState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrameSeed:"), seed)
	return SignpostRenderAccumulatedStateFromID(rv)
}

func (s SignpostRenderAccumulatedState) InitWithFrameSeed(seed uint32) SignpostRenderAccumulatedState {
	rv := objc.SendIfResponds[SignpostRenderAccumulatedState](s.ID, objc.Sel("initWithFrameSeed:"), seed)
	return rv
}

func (s SignpostRenderAccumulatedState) ClientDrawableIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clientDrawableIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostRenderAccumulatedState) SetClientDrawableIntervals(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setClientDrawableIntervals:"), value)
}
func (s SignpostRenderAccumulatedState) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostRenderAccumulatedState) ImageQueueSampleEvents() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("imageQueueSampleEvents"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostRenderAccumulatedState) SetImageQueueSampleEvents(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setImageQueueSampleEvents:"), value)
}

// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostFrameAccumulatedState] class.
var (
	_SignpostFrameAccumulatedStateClass     SignpostFrameAccumulatedStateClass
	_SignpostFrameAccumulatedStateClassOnce sync.Once
)

func getSignpostFrameAccumulatedStateClass() SignpostFrameAccumulatedStateClass {
	_SignpostFrameAccumulatedStateClassOnce.Do(func() {
		_SignpostFrameAccumulatedStateClass = SignpostFrameAccumulatedStateClass{class: objc.GetClass("SignpostFrameAccumulatedState")}
	})
	return _SignpostFrameAccumulatedStateClass
}

// GetSignpostFrameAccumulatedStateClass returns the class object for SignpostFrameAccumulatedState.
func GetSignpostFrameAccumulatedStateClass() SignpostFrameAccumulatedStateClass {
	return getSignpostFrameAccumulatedStateClass()
}

type SignpostFrameAccumulatedStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostFrameAccumulatedStateClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostFrameAccumulatedStateClass) Alloc() SignpostFrameAccumulatedState {
	rv := objc.SendIfResponds[SignpostFrameAccumulatedState](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostFrameAccumulatedState._addSkippedRender]
//   - [SignpostFrameAccumulatedState.ContextIDtoContextInfoDict]
//   - [SignpostFrameAccumulatedState.SetContextIDtoContextInfoDict]
//   - [SignpostFrameAccumulatedState.FrameLatency]
//   - [SignpostFrameAccumulatedState.SetFrameLatency]
//   - [SignpostFrameAccumulatedState.FrameSeed]
//   - [SignpostFrameAccumulatedState.FrameSeedToSkippedRenderIntervals]
//   - [SignpostFrameAccumulatedState.SetFrameSeedToSkippedRenderIntervals]
//   - [SignpostFrameAccumulatedState.HidLatency]
//   - [SignpostFrameAccumulatedState.SetHidLatency]
//   - [SignpostFrameAccumulatedState.RenderInterval]
//   - [SignpostFrameAccumulatedState.SetRenderInterval]
//   - [SignpostFrameAccumulatedState.InitWithFrameSeed]
type SignpostFrameAccumulatedState struct {
	objectivec.Object
}

// SignpostFrameAccumulatedStateFromID constructs a [SignpostFrameAccumulatedState] from an objc.ID.
func SignpostFrameAccumulatedStateFromID(id objc.ID) SignpostFrameAccumulatedState {
	return SignpostFrameAccumulatedState{objectivec.Object{ID: id}}
}

// Ensure SignpostFrameAccumulatedState implements ISignpostFrameAccumulatedState.
var _ ISignpostFrameAccumulatedState = SignpostFrameAccumulatedState{}

// An interface definition for the [SignpostFrameAccumulatedState] class.
//
// # Methods
//
//   - [ISignpostFrameAccumulatedState._addSkippedRender]
//   - [ISignpostFrameAccumulatedState.ContextIDtoContextInfoDict]
//   - [ISignpostFrameAccumulatedState.SetContextIDtoContextInfoDict]
//   - [ISignpostFrameAccumulatedState.FrameLatency]
//   - [ISignpostFrameAccumulatedState.SetFrameLatency]
//   - [ISignpostFrameAccumulatedState.FrameSeed]
//   - [ISignpostFrameAccumulatedState.FrameSeedToSkippedRenderIntervals]
//   - [ISignpostFrameAccumulatedState.SetFrameSeedToSkippedRenderIntervals]
//   - [ISignpostFrameAccumulatedState.HidLatency]
//   - [ISignpostFrameAccumulatedState.SetHidLatency]
//   - [ISignpostFrameAccumulatedState.RenderInterval]
//   - [ISignpostFrameAccumulatedState.SetRenderInterval]
//   - [ISignpostFrameAccumulatedState.InitWithFrameSeed]
type ISignpostFrameAccumulatedState interface {
	objectivec.IObject

	// Topic: Methods

	_addSkippedRender(render objectivec.IObject)
	ContextIDtoContextInfoDict() foundation.INSDictionary
	SetContextIDtoContextInfoDict(value foundation.INSDictionary)
	FrameLatency() ISignpostFrameLatencyInterval
	SetFrameLatency(value ISignpostFrameLatencyInterval)
	FrameSeed() uint32
	FrameSeedToSkippedRenderIntervals() foundation.INSDictionary
	SetFrameSeedToSkippedRenderIntervals(value foundation.INSDictionary)
	HidLatency() ISignpostHIDLatencyInterval
	SetHidLatency(value ISignpostHIDLatencyInterval)
	RenderInterval() ISignpostRenderServerRenderInterval
	SetRenderInterval(value ISignpostRenderServerRenderInterval)
	InitWithFrameSeed(seed uint32) SignpostFrameAccumulatedState
}

// Init initializes the instance.
func (s SignpostFrameAccumulatedState) Init() SignpostFrameAccumulatedState {
	rv := objc.SendIfResponds[SignpostFrameAccumulatedState](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostFrameAccumulatedState) Autorelease() SignpostFrameAccumulatedState {
	rv := objc.SendIfResponds[SignpostFrameAccumulatedState](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostFrameAccumulatedState creates a new SignpostFrameAccumulatedState instance.
func NewSignpostFrameAccumulatedState() SignpostFrameAccumulatedState {
	class := getSignpostFrameAccumulatedStateClass()
	rv := objc.SendIfResponds[SignpostFrameAccumulatedState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostFrameAccumulatedStateWithFrameSeed(seed uint32) SignpostFrameAccumulatedState {
	instance := getSignpostFrameAccumulatedStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrameSeed:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameAccumulatedState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrameSeed:"), seed)
	return SignpostFrameAccumulatedStateFromID(rv)
}

func (s SignpostFrameAccumulatedState) _addSkippedRender(render objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addSkippedRender:"), render)
}

// AddSkippedRender is an exported wrapper for the private method _addSkippedRender.
func (s SignpostFrameAccumulatedState) AddSkippedRender(render objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addSkippedRender:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addSkippedRender:"}
		return err
	}
	s._addSkippedRender(render)
	return nil
}

// CanAddSkippedRender reports whether the receiver responds to the private selector _addSkippedRender:.
func (s SignpostFrameAccumulatedState) CanAddSkippedRender() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addSkippedRender:"))
}
func (s SignpostFrameAccumulatedState) InitWithFrameSeed(seed uint32) SignpostFrameAccumulatedState {
	rv := objc.SendIfResponds[SignpostFrameAccumulatedState](s.ID, objc.Sel("initWithFrameSeed:"), seed)
	return rv
}

func (s SignpostFrameAccumulatedState) ContextIDtoContextInfoDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contextIDtoContextInfoDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostFrameAccumulatedState) SetContextIDtoContextInfoDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setContextIDtoContextInfoDict:"), value)
}
func (s SignpostFrameAccumulatedState) FrameLatency() ISignpostFrameLatencyInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameLatency"))
	return SignpostFrameLatencyIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameAccumulatedState) SetFrameLatency(value ISignpostFrameLatencyInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLatency:"), value)
}
func (s SignpostFrameAccumulatedState) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostFrameAccumulatedState) FrameSeedToSkippedRenderIntervals() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameSeedToSkippedRenderIntervals"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostFrameAccumulatedState) SetFrameSeedToSkippedRenderIntervals(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameSeedToSkippedRenderIntervals:"), value)
}
func (s SignpostFrameAccumulatedState) HidLatency() ISignpostHIDLatencyInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("hidLatency"))
	return SignpostHIDLatencyIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameAccumulatedState) SetHidLatency(value ISignpostHIDLatencyInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHidLatency:"), value)
}
func (s SignpostFrameAccumulatedState) RenderInterval() ISignpostRenderServerRenderInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("renderInterval"))
	return SignpostRenderServerRenderIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameAccumulatedState) SetRenderInterval(value ISignpostRenderServerRenderInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRenderInterval:"), value)
}

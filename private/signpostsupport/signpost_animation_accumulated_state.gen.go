// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAnimationAccumulatedState] class.
var (
	_SignpostAnimationAccumulatedStateClass     SignpostAnimationAccumulatedStateClass
	_SignpostAnimationAccumulatedStateClassOnce sync.Once
)

func getSignpostAnimationAccumulatedStateClass() SignpostAnimationAccumulatedStateClass {
	_SignpostAnimationAccumulatedStateClassOnce.Do(func() {
		_SignpostAnimationAccumulatedStateClass = SignpostAnimationAccumulatedStateClass{class: objc.GetClass("SignpostAnimationAccumulatedState")}
	})
	return _SignpostAnimationAccumulatedStateClass
}

// GetSignpostAnimationAccumulatedStateClass returns the class object for SignpostAnimationAccumulatedState.
func GetSignpostAnimationAccumulatedStateClass() SignpostAnimationAccumulatedStateClass {
	return getSignpostAnimationAccumulatedStateClass()
}

type SignpostAnimationAccumulatedStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAnimationAccumulatedStateClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAnimationAccumulatedStateClass) Alloc() SignpostAnimationAccumulatedState {
	rv := objc.SendIfResponds[SignpostAnimationAccumulatedState](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAnimationAccumulatedState._handleClientDrawableIntervalIsLongIsConcise]
//   - [SignpostAnimationAccumulatedState._handleCommitIntervalIsLongIsConcise]
//   - [SignpostAnimationAccumulatedState._handleFrameLatencyIsLongIsConcise]
//   - [SignpostAnimationAccumulatedState._handleFrameLifetimeIsLongIsConcisePidToNameDict]
//   - [SignpostAnimationAccumulatedState._handleRenderServerRenderIsLongIsConcise]
//   - [SignpostAnimationAccumulatedState._handleUpdateInterval]
//   - [SignpostAnimationAccumulatedState.AddCompositorInterval]
//   - [SignpostAnimationAccumulatedState.AllClientDrawableIntervals]
//   - [SignpostAnimationAccumulatedState.AllCommitIntervals]
//   - [SignpostAnimationAccumulatedState.AllContributedFrameLifetimes]
//   - [SignpostAnimationAccumulatedState.AllFrameLatencies]
//   - [SignpostAnimationAccumulatedState.AllFrameLifetimes]
//   - [SignpostAnimationAccumulatedState.AllHIDLatencies]
//   - [SignpostAnimationAccumulatedState.AllRenders]
//   - [SignpostAnimationAccumulatedState.AllSystemwideClientDrawableIntervals]
//   - [SignpostAnimationAccumulatedState.AllSystemwideCommitIntervals]
//   - [SignpostAnimationAccumulatedState.AllTransactionLifetimes]
//   - [SignpostAnimationAccumulatedState.AllUpateIntervals]
//   - [SignpostAnimationAccumulatedState.AnimationBeginEvent]
//   - [SignpostAnimationAccumulatedState.CompositorIntervals]
//   - [SignpostAnimationAccumulatedState.LongClientDrawableIntervals]
//   - [SignpostAnimationAccumulatedState.LongCommitIntervals]
//   - [SignpostAnimationAccumulatedState.LongContributedFrameLifetimes]
//   - [SignpostAnimationAccumulatedState.LongFrameLatencies]
//   - [SignpostAnimationAccumulatedState.LongFrameLifetimes]
//   - [SignpostAnimationAccumulatedState.LongHIDLatencies]
//   - [SignpostAnimationAccumulatedState.LongRenders]
//   - [SignpostAnimationAccumulatedState.LongSystemwideClientDrawableIntervals]
//   - [SignpostAnimationAccumulatedState.LongSystemwideCommitIntervals]
//   - [SignpostAnimationAccumulatedState.LongTransactionLifetimes]
//   - [SignpostAnimationAccumulatedState.InitWithAnimationBeginEventShouldTrackComposites]
type SignpostAnimationAccumulatedState struct {
	objectivec.Object
}

// SignpostAnimationAccumulatedStateFromID constructs a [SignpostAnimationAccumulatedState] from an objc.ID.
func SignpostAnimationAccumulatedStateFromID(id objc.ID) SignpostAnimationAccumulatedState {
	return SignpostAnimationAccumulatedState{objectivec.Object{ID: id}}
}

// Ensure SignpostAnimationAccumulatedState implements ISignpostAnimationAccumulatedState.
var _ ISignpostAnimationAccumulatedState = SignpostAnimationAccumulatedState{}

// An interface definition for the [SignpostAnimationAccumulatedState] class.
//
// # Methods
//
//   - [ISignpostAnimationAccumulatedState._handleClientDrawableIntervalIsLongIsConcise]
//   - [ISignpostAnimationAccumulatedState._handleCommitIntervalIsLongIsConcise]
//   - [ISignpostAnimationAccumulatedState._handleFrameLatencyIsLongIsConcise]
//   - [ISignpostAnimationAccumulatedState._handleFrameLifetimeIsLongIsConcisePidToNameDict]
//   - [ISignpostAnimationAccumulatedState._handleRenderServerRenderIsLongIsConcise]
//   - [ISignpostAnimationAccumulatedState._handleUpdateInterval]
//   - [ISignpostAnimationAccumulatedState.AddCompositorInterval]
//   - [ISignpostAnimationAccumulatedState.AllClientDrawableIntervals]
//   - [ISignpostAnimationAccumulatedState.AllCommitIntervals]
//   - [ISignpostAnimationAccumulatedState.AllContributedFrameLifetimes]
//   - [ISignpostAnimationAccumulatedState.AllFrameLatencies]
//   - [ISignpostAnimationAccumulatedState.AllFrameLifetimes]
//   - [ISignpostAnimationAccumulatedState.AllHIDLatencies]
//   - [ISignpostAnimationAccumulatedState.AllRenders]
//   - [ISignpostAnimationAccumulatedState.AllSystemwideClientDrawableIntervals]
//   - [ISignpostAnimationAccumulatedState.AllSystemwideCommitIntervals]
//   - [ISignpostAnimationAccumulatedState.AllTransactionLifetimes]
//   - [ISignpostAnimationAccumulatedState.AllUpateIntervals]
//   - [ISignpostAnimationAccumulatedState.AnimationBeginEvent]
//   - [ISignpostAnimationAccumulatedState.CompositorIntervals]
//   - [ISignpostAnimationAccumulatedState.LongClientDrawableIntervals]
//   - [ISignpostAnimationAccumulatedState.LongCommitIntervals]
//   - [ISignpostAnimationAccumulatedState.LongContributedFrameLifetimes]
//   - [ISignpostAnimationAccumulatedState.LongFrameLatencies]
//   - [ISignpostAnimationAccumulatedState.LongFrameLifetimes]
//   - [ISignpostAnimationAccumulatedState.LongHIDLatencies]
//   - [ISignpostAnimationAccumulatedState.LongRenders]
//   - [ISignpostAnimationAccumulatedState.LongSystemwideClientDrawableIntervals]
//   - [ISignpostAnimationAccumulatedState.LongSystemwideCommitIntervals]
//   - [ISignpostAnimationAccumulatedState.LongTransactionLifetimes]
//   - [ISignpostAnimationAccumulatedState.InitWithAnimationBeginEventShouldTrackComposites]
type ISignpostAnimationAccumulatedState interface {
	objectivec.IObject

	// Topic: Methods

	_handleClientDrawableIntervalIsLongIsConcise(interval objectivec.IObject, long bool, concise bool)
	_handleCommitIntervalIsLongIsConcise(interval objectivec.IObject, long bool, concise bool)
	_handleFrameLatencyIsLongIsConcise(latency objectivec.IObject, long bool, concise bool)
	_handleFrameLifetimeIsLongIsConcisePidToNameDict(lifetime objectivec.IObject, long bool, concise bool, dict objectivec.IObject)
	_handleRenderServerRenderIsLongIsConcise(render objectivec.IObject, long bool, concise bool)
	_handleUpdateInterval(interval objectivec.IObject)
	AddCompositorInterval(interval objectivec.IObject)
	AllClientDrawableIntervals() foundation.INSArray
	AllCommitIntervals() foundation.INSArray
	AllContributedFrameLifetimes() foundation.INSArray
	AllFrameLatencies() foundation.INSArray
	AllFrameLifetimes() foundation.INSArray
	AllHIDLatencies() foundation.INSArray
	AllRenders() foundation.INSArray
	AllSystemwideClientDrawableIntervals() foundation.INSArray
	AllSystemwideCommitIntervals() foundation.INSArray
	AllTransactionLifetimes() foundation.INSArray
	AllUpateIntervals() foundation.INSArray
	AnimationBeginEvent() ISignpostEvent
	CompositorIntervals() foundation.INSArray
	LongClientDrawableIntervals() foundation.INSArray
	LongCommitIntervals() foundation.INSArray
	LongContributedFrameLifetimes() foundation.INSArray
	LongFrameLatencies() foundation.INSArray
	LongFrameLifetimes() foundation.INSArray
	LongHIDLatencies() foundation.INSArray
	LongRenders() foundation.INSArray
	LongSystemwideClientDrawableIntervals() foundation.INSArray
	LongSystemwideCommitIntervals() foundation.INSArray
	LongTransactionLifetimes() foundation.INSArray
	InitWithAnimationBeginEventShouldTrackComposites(event objectivec.IObject, composites bool) SignpostAnimationAccumulatedState
}

// Init initializes the instance.
func (s SignpostAnimationAccumulatedState) Init() SignpostAnimationAccumulatedState {
	rv := objc.SendIfResponds[SignpostAnimationAccumulatedState](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAnimationAccumulatedState) Autorelease() SignpostAnimationAccumulatedState {
	rv := objc.SendIfResponds[SignpostAnimationAccumulatedState](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAnimationAccumulatedState creates a new SignpostAnimationAccumulatedState instance.
func NewSignpostAnimationAccumulatedState() SignpostAnimationAccumulatedState {
	class := getSignpostAnimationAccumulatedStateClass()
	rv := objc.SendIfResponds[SignpostAnimationAccumulatedState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAnimationAccumulatedStateWithAnimationBeginEventShouldTrackComposites(event objectivec.IObject, composites bool) SignpostAnimationAccumulatedState {
	instance := getSignpostAnimationAccumulatedStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAnimationBeginEvent:shouldTrackComposites:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationAccumulatedState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAnimationBeginEvent:shouldTrackComposites:"), event, composites)
	return SignpostAnimationAccumulatedStateFromID(rv)
}

func (s SignpostAnimationAccumulatedState) _handleClientDrawableIntervalIsLongIsConcise(interval objectivec.IObject, long bool, concise bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleClientDrawableInterval:isLong:isConcise:"), interval, long, concise)
}

// HandleClientDrawableIntervalIsLongIsConcise is an exported wrapper for the private method _handleClientDrawableIntervalIsLongIsConcise.
func (s SignpostAnimationAccumulatedState) HandleClientDrawableIntervalIsLongIsConcise(interval objectivec.IObject, long bool, concise bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleClientDrawableInterval:isLong:isConcise:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleClientDrawableInterval:isLong:isConcise:"}
		return err
	}
	s._handleClientDrawableIntervalIsLongIsConcise(interval, long, concise)
	return nil
}

// CanHandleClientDrawableIntervalIsLongIsConcise reports whether the receiver responds to the private selector _handleClientDrawableInterval:isLong:isConcise:.
func (s SignpostAnimationAccumulatedState) CanHandleClientDrawableIntervalIsLongIsConcise() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleClientDrawableInterval:isLong:isConcise:"))
}
func (s SignpostAnimationAccumulatedState) _handleCommitIntervalIsLongIsConcise(interval objectivec.IObject, long bool, concise bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleCommitInterval:isLong:isConcise:"), interval, long, concise)
}

// HandleCommitIntervalIsLongIsConcise is an exported wrapper for the private method _handleCommitIntervalIsLongIsConcise.
func (s SignpostAnimationAccumulatedState) HandleCommitIntervalIsLongIsConcise(interval objectivec.IObject, long bool, concise bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleCommitInterval:isLong:isConcise:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleCommitInterval:isLong:isConcise:"}
		return err
	}
	s._handleCommitIntervalIsLongIsConcise(interval, long, concise)
	return nil
}

// CanHandleCommitIntervalIsLongIsConcise reports whether the receiver responds to the private selector _handleCommitInterval:isLong:isConcise:.
func (s SignpostAnimationAccumulatedState) CanHandleCommitIntervalIsLongIsConcise() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleCommitInterval:isLong:isConcise:"))
}
func (s SignpostAnimationAccumulatedState) _handleFrameLatencyIsLongIsConcise(latency objectivec.IObject, long bool, concise bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleFrameLatency:isLong:isConcise:"), latency, long, concise)
}

// HandleFrameLatencyIsLongIsConcise is an exported wrapper for the private method _handleFrameLatencyIsLongIsConcise.
func (s SignpostAnimationAccumulatedState) HandleFrameLatencyIsLongIsConcise(latency objectivec.IObject, long bool, concise bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLatency:isLong:isConcise:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleFrameLatency:isLong:isConcise:"}
		return err
	}
	s._handleFrameLatencyIsLongIsConcise(latency, long, concise)
	return nil
}

// CanHandleFrameLatencyIsLongIsConcise reports whether the receiver responds to the private selector _handleFrameLatency:isLong:isConcise:.
func (s SignpostAnimationAccumulatedState) CanHandleFrameLatencyIsLongIsConcise() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLatency:isLong:isConcise:"))
}
func (s SignpostAnimationAccumulatedState) _handleFrameLifetimeIsLongIsConcisePidToNameDict(lifetime objectivec.IObject, long bool, concise bool, dict objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleFrameLifetime:isLong:isConcise:pidToNameDict:"), lifetime, long, concise, dict)
}

// HandleFrameLifetimeIsLongIsConcisePidToNameDict is an exported wrapper for the private method _handleFrameLifetimeIsLongIsConcisePidToNameDict.
func (s SignpostAnimationAccumulatedState) HandleFrameLifetimeIsLongIsConcisePidToNameDict(lifetime objectivec.IObject, long bool, concise bool, dict objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLifetime:isLong:isConcise:pidToNameDict:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleFrameLifetime:isLong:isConcise:pidToNameDict:"}
		return err
	}
	s._handleFrameLifetimeIsLongIsConcisePidToNameDict(lifetime, long, concise, dict)
	return nil
}

// CanHandleFrameLifetimeIsLongIsConcisePidToNameDict reports whether the receiver responds to the private selector _handleFrameLifetime:isLong:isConcise:pidToNameDict:.
func (s SignpostAnimationAccumulatedState) CanHandleFrameLifetimeIsLongIsConcisePidToNameDict() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleFrameLifetime:isLong:isConcise:pidToNameDict:"))
}
func (s SignpostAnimationAccumulatedState) _handleRenderServerRenderIsLongIsConcise(render objectivec.IObject, long bool, concise bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleRenderServerRender:isLong:isConcise:"), render, long, concise)
}

// HandleRenderServerRenderIsLongIsConcise is an exported wrapper for the private method _handleRenderServerRenderIsLongIsConcise.
func (s SignpostAnimationAccumulatedState) HandleRenderServerRenderIsLongIsConcise(render objectivec.IObject, long bool, concise bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleRenderServerRender:isLong:isConcise:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleRenderServerRender:isLong:isConcise:"}
		return err
	}
	s._handleRenderServerRenderIsLongIsConcise(render, long, concise)
	return nil
}

// CanHandleRenderServerRenderIsLongIsConcise reports whether the receiver responds to the private selector _handleRenderServerRender:isLong:isConcise:.
func (s SignpostAnimationAccumulatedState) CanHandleRenderServerRenderIsLongIsConcise() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleRenderServerRender:isLong:isConcise:"))
}
func (s SignpostAnimationAccumulatedState) _handleUpdateInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleUpdateInterval:"), interval)
}

// HandleUpdateInterval is an exported wrapper for the private method _handleUpdateInterval.
func (s SignpostAnimationAccumulatedState) HandleUpdateInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleUpdateInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleUpdateInterval:"}
		return err
	}
	s._handleUpdateInterval(interval)
	return nil
}

// CanHandleUpdateInterval reports whether the receiver responds to the private selector _handleUpdateInterval:.
func (s SignpostAnimationAccumulatedState) CanHandleUpdateInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleUpdateInterval:"))
}
func (s SignpostAnimationAccumulatedState) AddCompositorInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addCompositorInterval:"), interval)
}
func (s SignpostAnimationAccumulatedState) InitWithAnimationBeginEventShouldTrackComposites(event objectivec.IObject, composites bool) SignpostAnimationAccumulatedState {
	rv := objc.SendIfResponds[SignpostAnimationAccumulatedState](s.ID, objc.Sel("initWithAnimationBeginEvent:shouldTrackComposites:"), event, composites)
	return rv
}

func (s SignpostAnimationAccumulatedState) AllClientDrawableIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allClientDrawableIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllCommitIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allCommitIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllContributedFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allContributedFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllHIDLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allHIDLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllRenders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allRenders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllSystemwideClientDrawableIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allSystemwideClientDrawableIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllSystemwideCommitIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allSystemwideCommitIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllTransactionLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allTransactionLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AllUpateIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allUpateIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) AnimationBeginEvent() ISignpostEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("animationBeginEvent"))
	return SignpostEventFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) CompositorIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("compositorIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongClientDrawableIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longClientDrawableIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongCommitIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longCommitIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongContributedFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longContributedFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongHIDLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longHIDLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongRenders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longRenders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongSystemwideClientDrawableIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longSystemwideClientDrawableIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongSystemwideCommitIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longSystemwideCommitIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationAccumulatedState) LongTransactionLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longTransactionLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

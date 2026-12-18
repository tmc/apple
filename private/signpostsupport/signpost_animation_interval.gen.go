// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAnimationInterval] class.
var (
	_SignpostAnimationIntervalClass     SignpostAnimationIntervalClass
	_SignpostAnimationIntervalClassOnce sync.Once
)

func getSignpostAnimationIntervalClass() SignpostAnimationIntervalClass {
	_SignpostAnimationIntervalClassOnce.Do(func() {
		_SignpostAnimationIntervalClass = SignpostAnimationIntervalClass{class: objc.GetClass("SignpostAnimationInterval")}
	})
	return _SignpostAnimationIntervalClass
}

// GetSignpostAnimationIntervalClass returns the class object for SignpostAnimationInterval.
func GetSignpostAnimationIntervalClass() SignpostAnimationIntervalClass {
	return getSignpostAnimationIntervalClass()
}

type SignpostAnimationIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAnimationIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAnimationIntervalClass) Alloc() SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAnimationInterval._animationStatsDescription]
//   - [SignpostAnimationInterval._detailedFrameDescription]
//   - [SignpostAnimationInterval._durationInSecondsFromDurationInMCTTimebaseRatio]
//   - [SignpostAnimationInterval._frameDescription]
//   - [SignpostAnimationInterval._poorPerfFrameDescription]
//   - [SignpostAnimationInterval._statsStringForTimeIntervalsLabel]
//   - [SignpostAnimationInterval._timeRatioForTimeIntervalArrayApplyPerceptionAdjustments]
//   - [SignpostAnimationInterval.AllClientDrawables]
//   - [SignpostAnimationInterval.AllCommits]
//   - [SignpostAnimationInterval.AllContributedFrameLatencies]
//   - [SignpostAnimationInterval.AllContributedFrameLifetimes]
//   - [SignpostAnimationInterval.AllDisplayIDs]
//   - [SignpostAnimationInterval.AllFrameLatencies]
//   - [SignpostAnimationInterval.AllFrameLifetimes]
//   - [SignpostAnimationInterval.AllHIDLatencies]
//   - [SignpostAnimationInterval.AllRenderServerRenders]
//   - [SignpostAnimationInterval.AllSystemwideClientDrawables]
//   - [SignpostAnimationInterval.AllSystemwideCommits]
//   - [SignpostAnimationInterval.AllTransactionLifetimes]
//   - [SignpostAnimationInterval.AnimationType]
//   - [SignpostAnimationInterval.CompositeIntervals]
//   - [SignpostAnimationInterval.SetCompositeIntervals]
//   - [SignpostAnimationInterval.ContributedFirstFrameGlitches]
//   - [SignpostAnimationInterval.ContributedGlitches]
//   - [SignpostAnimationInterval.ContributedLongFrameLatencies]
//   - [SignpostAnimationInterval.ContributedNonFirstFrameGlitches]
//   - [SignpostAnimationInterval.ContributingPidsForProcessName]
//   - [SignpostAnimationInterval.DurationToFirstBeginMachContinuousTime]
//   - [SignpostAnimationInterval.DurationToFirstBeginSeconds]
//   - [SignpostAnimationInterval.DurationToFirstEndMachContinuousTime]
//   - [SignpostAnimationInterval.DurationToFirstEndSeconds]
//   - [SignpostAnimationInterval.FirstFrameGlitchTimeRatio]
//   - [SignpostAnimationInterval.FirstFrameGlitchTimeRatioMsPerS]
//   - [SignpostAnimationInterval.FirstFrameGlitches]
//   - [SignpostAnimationInterval.FirstFrameGraceTimeMs]
//   - [SignpostAnimationInterval.FirstFrameLifetimes]
//   - [SignpostAnimationInterval.FrameCount]
//   - [SignpostAnimationInterval.FrameRate]
//   - [SignpostAnimationInterval.FrameStatisticsForDisplayID]
//   - [SignpostAnimationInterval.GlitchTimeRatio]
//   - [SignpostAnimationInterval.GlitchTimeRatioAdjusted]
//   - [SignpostAnimationInterval.GlitchTimeRatioAdjustedMsPerS]
//   - [SignpostAnimationInterval.GlitchTimeRatioMsPerS]
//   - [SignpostAnimationInterval.Glitches]
//   - [SignpostAnimationInterval.LongClientDrawables]
//   - [SignpostAnimationInterval.LongCommits]
//   - [SignpostAnimationInterval.LongContributedFrameLifetimes]
//   - [SignpostAnimationInterval.LongFrameLatencies]
//   - [SignpostAnimationInterval.LongFrameLifetimes]
//   - [SignpostAnimationInterval.LongHIDLatencies]
//   - [SignpostAnimationInterval.LongRenderServerRenders]
//   - [SignpostAnimationInterval.LongSystemwideClientDrawables]
//   - [SignpostAnimationInterval.LongSystemwideCommits]
//   - [SignpostAnimationInterval.LongTransactionLifetimes]
//   - [SignpostAnimationInterval.NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatio]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjusted]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjustedMsPerS]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatioMsPerS]
//   - [SignpostAnimationInterval.NonFirstFrameGlitches]
//   - [SignpostAnimationInterval.OverrunIntervals]
//   - [SignpostAnimationInterval.OverrunIntervalsOfTypeClassContributingPID]
//   - [SignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments]
//   - [SignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments]
//   - [SignpostAnimationInterval.InitWithBeginEventEndEventAccumulatedState]
//   - [SignpostAnimationInterval.InitWithFirstAnimatonIntervalSecondAnimationInterval]
//   - [SignpostAnimationInterval.InitWithFrameLifetimes]
type SignpostAnimationInterval struct {
	SignpostInterval
}

// SignpostAnimationIntervalFromID constructs a [SignpostAnimationInterval] from an objc.ID.
func SignpostAnimationIntervalFromID(id objc.ID) SignpostAnimationInterval {
	return SignpostAnimationInterval{SignpostInterval: SignpostIntervalFromID(id)}
}

// Ensure SignpostAnimationInterval implements ISignpostAnimationInterval.
var _ ISignpostAnimationInterval = SignpostAnimationInterval{}

// An interface definition for the [SignpostAnimationInterval] class.
//
// # Methods
//
//   - [ISignpostAnimationInterval._animationStatsDescription]
//   - [ISignpostAnimationInterval._detailedFrameDescription]
//   - [ISignpostAnimationInterval._durationInSecondsFromDurationInMCTTimebaseRatio]
//   - [ISignpostAnimationInterval._frameDescription]
//   - [ISignpostAnimationInterval._poorPerfFrameDescription]
//   - [ISignpostAnimationInterval._statsStringForTimeIntervalsLabel]
//   - [ISignpostAnimationInterval._timeRatioForTimeIntervalArrayApplyPerceptionAdjustments]
//   - [ISignpostAnimationInterval.AllClientDrawables]
//   - [ISignpostAnimationInterval.AllCommits]
//   - [ISignpostAnimationInterval.AllContributedFrameLatencies]
//   - [ISignpostAnimationInterval.AllContributedFrameLifetimes]
//   - [ISignpostAnimationInterval.AllDisplayIDs]
//   - [ISignpostAnimationInterval.AllFrameLatencies]
//   - [ISignpostAnimationInterval.AllFrameLifetimes]
//   - [ISignpostAnimationInterval.AllHIDLatencies]
//   - [ISignpostAnimationInterval.AllRenderServerRenders]
//   - [ISignpostAnimationInterval.AllSystemwideClientDrawables]
//   - [ISignpostAnimationInterval.AllSystemwideCommits]
//   - [ISignpostAnimationInterval.AllTransactionLifetimes]
//   - [ISignpostAnimationInterval.AnimationType]
//   - [ISignpostAnimationInterval.CompositeIntervals]
//   - [ISignpostAnimationInterval.SetCompositeIntervals]
//   - [ISignpostAnimationInterval.ContributedFirstFrameGlitches]
//   - [ISignpostAnimationInterval.ContributedGlitches]
//   - [ISignpostAnimationInterval.ContributedLongFrameLatencies]
//   - [ISignpostAnimationInterval.ContributedNonFirstFrameGlitches]
//   - [ISignpostAnimationInterval.ContributingPidsForProcessName]
//   - [ISignpostAnimationInterval.DurationToFirstBeginMachContinuousTime]
//   - [ISignpostAnimationInterval.DurationToFirstBeginSeconds]
//   - [ISignpostAnimationInterval.DurationToFirstEndMachContinuousTime]
//   - [ISignpostAnimationInterval.DurationToFirstEndSeconds]
//   - [ISignpostAnimationInterval.FirstFrameGlitchTimeRatio]
//   - [ISignpostAnimationInterval.FirstFrameGlitchTimeRatioMsPerS]
//   - [ISignpostAnimationInterval.FirstFrameGlitches]
//   - [ISignpostAnimationInterval.FirstFrameGraceTimeMs]
//   - [ISignpostAnimationInterval.FirstFrameLifetimes]
//   - [ISignpostAnimationInterval.FrameCount]
//   - [ISignpostAnimationInterval.FrameRate]
//   - [ISignpostAnimationInterval.FrameStatisticsForDisplayID]
//   - [ISignpostAnimationInterval.GlitchTimeRatio]
//   - [ISignpostAnimationInterval.GlitchTimeRatioAdjusted]
//   - [ISignpostAnimationInterval.GlitchTimeRatioAdjustedMsPerS]
//   - [ISignpostAnimationInterval.GlitchTimeRatioMsPerS]
//   - [ISignpostAnimationInterval.Glitches]
//   - [ISignpostAnimationInterval.LongClientDrawables]
//   - [ISignpostAnimationInterval.LongCommits]
//   - [ISignpostAnimationInterval.LongContributedFrameLifetimes]
//   - [ISignpostAnimationInterval.LongFrameLatencies]
//   - [ISignpostAnimationInterval.LongFrameLifetimes]
//   - [ISignpostAnimationInterval.LongHIDLatencies]
//   - [ISignpostAnimationInterval.LongRenderServerRenders]
//   - [ISignpostAnimationInterval.LongSystemwideClientDrawables]
//   - [ISignpostAnimationInterval.LongSystemwideCommits]
//   - [ISignpostAnimationInterval.LongTransactionLifetimes]
//   - [ISignpostAnimationInterval.NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatio]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjusted]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjustedMsPerS]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatioMsPerS]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitches]
//   - [ISignpostAnimationInterval.OverrunIntervals]
//   - [ISignpostAnimationInterval.OverrunIntervalsOfTypeClassContributingPID]
//   - [ISignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments]
//   - [ISignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments]
//   - [ISignpostAnimationInterval.InitWithBeginEventEndEventAccumulatedState]
//   - [ISignpostAnimationInterval.InitWithFirstAnimatonIntervalSecondAnimationInterval]
//   - [ISignpostAnimationInterval.InitWithFrameLifetimes]
type ISignpostAnimationInterval interface {
	ISignpostInterval

	// Topic: Methods

	_animationStatsDescription() objectivec.IObject
	_detailedFrameDescription() objectivec.IObject
	_durationInSecondsFromDurationInMCTTimebaseRatio(mct uint64, ratio float64) float32
	_frameDescription() objectivec.IObject
	_poorPerfFrameDescription() objectivec.IObject
	_statsStringForTimeIntervalsLabel(intervals objectivec.IObject, label objectivec.IObject) objectivec.IObject
	_timeRatioForTimeIntervalArrayApplyPerceptionAdjustments(array objectivec.IObject, adjustments uint64) float64
	AllClientDrawables() foundation.INSArray
	AllCommits() foundation.INSArray
	AllContributedFrameLatencies() foundation.INSArray
	AllContributedFrameLifetimes() foundation.INSArray
	AllDisplayIDs() foundation.NSIndexSet
	AllFrameLatencies() foundation.INSArray
	AllFrameLifetimes() foundation.INSArray
	AllHIDLatencies() foundation.INSArray
	AllRenderServerRenders() foundation.INSArray
	AllSystemwideClientDrawables() foundation.INSArray
	AllSystemwideCommits() foundation.INSArray
	AllTransactionLifetimes() foundation.INSArray
	AnimationType() uint64
	CompositeIntervals() foundation.INSArray
	SetCompositeIntervals(value foundation.INSArray)
	ContributedFirstFrameGlitches() foundation.INSArray
	ContributedGlitches() foundation.INSArray
	ContributedLongFrameLatencies() foundation.INSArray
	ContributedNonFirstFrameGlitches() foundation.INSArray
	ContributingPidsForProcessName(name objectivec.IObject) objectivec.IObject
	DurationToFirstBeginMachContinuousTime(time objectivec.IObject) uint64
	DurationToFirstBeginSeconds(seconds objectivec.IObject) float64
	DurationToFirstEndMachContinuousTime(time objectivec.IObject) uint64
	DurationToFirstEndSeconds(seconds objectivec.IObject) float64
	FirstFrameGlitchTimeRatio() float64
	FirstFrameGlitchTimeRatioMsPerS() float64
	FirstFrameGlitches() foundation.INSArray
	FirstFrameGraceTimeMs() uint64
	FirstFrameLifetimes() foundation.INSArray
	FrameCount() uint64
	FrameRate() float32
	FrameStatisticsForDisplayID(id objectivec.IObject) objectivec.IObject
	GlitchTimeRatio() float64
	GlitchTimeRatioAdjusted() float64
	GlitchTimeRatioAdjustedMsPerS() float64
	GlitchTimeRatioMsPerS() float64
	Glitches() foundation.INSArray
	LongClientDrawables() foundation.INSArray
	LongCommits() foundation.INSArray
	LongContributedFrameLifetimes() foundation.INSArray
	LongFrameLatencies() foundation.INSArray
	LongFrameLifetimes() foundation.INSArray
	LongHIDLatencies() foundation.INSArray
	LongRenderServerRenders() foundation.INSArray
	LongSystemwideClientDrawables() foundation.INSArray
	LongSystemwideCommits() foundation.INSArray
	LongTransactionLifetimes() foundation.INSArray
	NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS() float64
	NonFirstFrameGlitchTimeRatio() float64
	NonFirstFrameGlitchTimeRatioAdjusted() float64
	NonFirstFrameGlitchTimeRatioAdjustedMsPerS() float64
	NonFirstFrameGlitchTimeRatioMsPerS() float64
	NonFirstFrameGlitches() foundation.INSArray
	OverrunIntervals(intervals objectivec.IObject) objectivec.IObject
	OverrunIntervalsOfTypeClassContributingPID(type_ uint64, class uint64, pid objectivec.IObject) objectivec.IObject
	TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments(intervals objectivec.IObject, adjustments uint64) float64
	TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments(type_ uint64, class uint64, pid objectivec.IObject, adjustments uint64) float64
	InitWithBeginEventEndEventAccumulatedState(event objectivec.IObject, event2 objectivec.IObject, state objectivec.IObject) SignpostAnimationInterval
	InitWithFirstAnimatonIntervalSecondAnimationInterval(interval objectivec.IObject, interval2 objectivec.IObject) SignpostAnimationInterval
	InitWithFrameLifetimes(lifetimes objectivec.IObject) SignpostAnimationInterval
}

// Init initializes the instance.
func (s SignpostAnimationInterval) Init() SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAnimationInterval) Autorelease() SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAnimationInterval creates a new SignpostAnimationInterval instance.
func NewSignpostAnimationInterval() SignpostAnimationInterval {
	class := getSignpostAnimationIntervalClass()
	rv := objc.SendIfResponds[SignpostAnimationInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAnimationIntervalWithBeginEventEndEvent(event objectivec.IObject, event2 objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBeginEvent:endEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBeginEvent:endEvent:"), event, event2)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithBeginEventEndEventAccumulatedState(event objectivec.IObject, event2 objectivec.IObject, state objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBeginEvent:endEvent:accumulatedState:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBeginEvent:endEvent:accumulatedState:"), event, event2, state)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithDictionary(dictionary objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithFirstAnimatonIntervalSecondAnimationInterval(interval objectivec.IObject, interval2 objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFirstAnimatonInterval:secondAnimationInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFirstAnimatonInterval:secondAnimationInterval:"), interval, interval2)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithFrameLifetimes(lifetimes objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrameLifetimes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrameLifetimes:"), lifetimes)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:"), subsystem, category, name, id, scope, ratio, attributes)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostAnimationIntervalFromID(rv)
}

func (s SignpostAnimationInterval) _animationStatsDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_animationStatsDescription"))
	return objectivec.Object{ID: rv}
}

// AnimationStatsDescription is an exported wrapper for the private method _animationStatsDescription.
func (s SignpostAnimationInterval) AnimationStatsDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_animationStatsDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_animationStatsDescription"}
		return nil, err
	}
	return s._animationStatsDescription(), nil
}

// CanAnimationStatsDescription reports whether the receiver responds to the private selector _animationStatsDescription.
func (s SignpostAnimationInterval) CanAnimationStatsDescription() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_animationStatsDescription"))
}
func (s SignpostAnimationInterval) _detailedFrameDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_detailedFrameDescription"))
	return objectivec.Object{ID: rv}
}

// DetailedFrameDescription is an exported wrapper for the private method _detailedFrameDescription.
func (s SignpostAnimationInterval) DetailedFrameDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_detailedFrameDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_detailedFrameDescription"}
		return nil, err
	}
	return s._detailedFrameDescription(), nil
}

// CanDetailedFrameDescription reports whether the receiver responds to the private selector _detailedFrameDescription.
func (s SignpostAnimationInterval) CanDetailedFrameDescription() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_detailedFrameDescription"))
}
func (s SignpostAnimationInterval) _durationInSecondsFromDurationInMCTTimebaseRatio(mct uint64, ratio float64) float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("_durationInSecondsFromDurationInMCT:timebaseRatio:"), mct, ratio)
	return rv
}

// DurationInSecondsFromDurationInMCTTimebaseRatio is an exported wrapper for the private method _durationInSecondsFromDurationInMCTTimebaseRatio.
func (s SignpostAnimationInterval) DurationInSecondsFromDurationInMCTTimebaseRatio(mct uint64, ratio float64) (float32, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_durationInSecondsFromDurationInMCT:timebaseRatio:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_durationInSecondsFromDurationInMCT:timebaseRatio:"}
		return 0.0, err
	}
	return s._durationInSecondsFromDurationInMCTTimebaseRatio(mct, ratio), nil
}

// CanDurationInSecondsFromDurationInMCTTimebaseRatio reports whether the receiver responds to the private selector _durationInSecondsFromDurationInMCT:timebaseRatio:.
func (s SignpostAnimationInterval) CanDurationInSecondsFromDurationInMCTTimebaseRatio() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_durationInSecondsFromDurationInMCT:timebaseRatio:"))
}
func (s SignpostAnimationInterval) _frameDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_frameDescription"))
	return objectivec.Object{ID: rv}
}

// FrameDescription is an exported wrapper for the private method _frameDescription.
func (s SignpostAnimationInterval) FrameDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_frameDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_frameDescription"}
		return nil, err
	}
	return s._frameDescription(), nil
}

// CanFrameDescription reports whether the receiver responds to the private selector _frameDescription.
func (s SignpostAnimationInterval) CanFrameDescription() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_frameDescription"))
}
func (s SignpostAnimationInterval) _poorPerfFrameDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_poorPerfFrameDescription"))
	return objectivec.Object{ID: rv}
}

// PoorPerfFrameDescription is an exported wrapper for the private method _poorPerfFrameDescription.
func (s SignpostAnimationInterval) PoorPerfFrameDescription() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_poorPerfFrameDescription")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_poorPerfFrameDescription"}
		return nil, err
	}
	return s._poorPerfFrameDescription(), nil
}

// CanPoorPerfFrameDescription reports whether the receiver responds to the private selector _poorPerfFrameDescription.
func (s SignpostAnimationInterval) CanPoorPerfFrameDescription() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_poorPerfFrameDescription"))
}
func (s SignpostAnimationInterval) _statsStringForTimeIntervalsLabel(intervals objectivec.IObject, label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_statsStringForTimeIntervals:label:"), intervals, label)
	return objectivec.Object{ID: rv}
}

// StatsStringForTimeIntervalsLabel is an exported wrapper for the private method _statsStringForTimeIntervalsLabel.
func (s SignpostAnimationInterval) StatsStringForTimeIntervalsLabel(intervals objectivec.IObject, label objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_statsStringForTimeIntervals:label:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_statsStringForTimeIntervals:label:"}
		return nil, err
	}
	return s._statsStringForTimeIntervalsLabel(intervals, label), nil
}

// CanStatsStringForTimeIntervalsLabel reports whether the receiver responds to the private selector _statsStringForTimeIntervals:label:.
func (s SignpostAnimationInterval) CanStatsStringForTimeIntervalsLabel() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_statsStringForTimeIntervals:label:"))
}
func (s SignpostAnimationInterval) _timeRatioForTimeIntervalArrayApplyPerceptionAdjustments(array objectivec.IObject, adjustments uint64) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_timeRatioForTimeIntervalArray:applyPerceptionAdjustments:"), array, adjustments)
	return rv
}

// TimeRatioForTimeIntervalArrayApplyPerceptionAdjustments is an exported wrapper for the private method _timeRatioForTimeIntervalArrayApplyPerceptionAdjustments.
func (s SignpostAnimationInterval) TimeRatioForTimeIntervalArrayApplyPerceptionAdjustments(array objectivec.IObject, adjustments uint64) (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_timeRatioForTimeIntervalArray:applyPerceptionAdjustments:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_timeRatioForTimeIntervalArray:applyPerceptionAdjustments:"}
		return 0.0, err
	}
	return s._timeRatioForTimeIntervalArrayApplyPerceptionAdjustments(array, adjustments), nil
}

// CanTimeRatioForTimeIntervalArrayApplyPerceptionAdjustments reports whether the receiver responds to the private selector _timeRatioForTimeIntervalArray:applyPerceptionAdjustments:.
func (s SignpostAnimationInterval) CanTimeRatioForTimeIntervalArrayApplyPerceptionAdjustments() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_timeRatioForTimeIntervalArray:applyPerceptionAdjustments:"))
}
func (s SignpostAnimationInterval) ContributingPidsForProcessName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributingPidsForProcessName:"), name)
	return objectivec.Object{ID: rv}
}
func (s SignpostAnimationInterval) DurationToFirstBeginMachContinuousTime(time objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationToFirstBeginMachContinuousTime:"), time)
	return rv
}
func (s SignpostAnimationInterval) DurationToFirstBeginSeconds(seconds objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationToFirstBeginSeconds:"), seconds)
	return rv
}
func (s SignpostAnimationInterval) DurationToFirstEndMachContinuousTime(time objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationToFirstEndMachContinuousTime:"), time)
	return rv
}
func (s SignpostAnimationInterval) DurationToFirstEndSeconds(seconds objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationToFirstEndSeconds:"), seconds)
	return rv
}
func (s SignpostAnimationInterval) FrameStatisticsForDisplayID(id objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameStatisticsForDisplayID:"), id)
	return objectivec.Object{ID: rv}
}
func (s SignpostAnimationInterval) OverrunIntervals(intervals objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overrunIntervals:"), intervals)
	return objectivec.Object{ID: rv}
}
func (s SignpostAnimationInterval) OverrunIntervalsOfTypeClassContributingPID(type_ uint64, class uint64, pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overrunIntervalsOfType:class:contributingPID:"), type_, class, pid)
	return objectivec.Object{ID: rv}
}
func (s SignpostAnimationInterval) TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments(intervals objectivec.IObject, adjustments uint64) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timeRatioMSPerSForOverrunIntervals:applyPerceptionAdjustments:"), intervals, adjustments)
	return rv
}
func (s SignpostAnimationInterval) TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments(type_ uint64, class uint64, pid objectivec.IObject, adjustments uint64) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timeRatioMSPerSForOverrunIntervalsOfType:class:contributingPID:applyPerceptionAdjustments:"), type_, class, pid, adjustments)
	return rv
}
func (s SignpostAnimationInterval) InitWithBeginEventEndEventAccumulatedState(event objectivec.IObject, event2 objectivec.IObject, state objectivec.IObject) SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("initWithBeginEvent:endEvent:accumulatedState:"), event, event2, state)
	return rv
}
func (s SignpostAnimationInterval) InitWithFirstAnimatonIntervalSecondAnimationInterval(interval objectivec.IObject, interval2 objectivec.IObject) SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("initWithFirstAnimatonInterval:secondAnimationInterval:"), interval, interval2)
	return rv
}
func (s SignpostAnimationInterval) InitWithFrameLifetimes(lifetimes objectivec.IObject) SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("initWithFrameLifetimes:"), lifetimes)
	return rv
}

func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) _unionRangesForAnimations(animations objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("_unionRangesForAnimations:"), animations)
	return objectivec.Object{ID: rv}
}

// UnionRangesForAnimations is an exported wrapper for the private method _unionRangesForAnimations.
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) UnionRangesForAnimations(animations objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("_unionRangesForAnimations:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_unionRangesForAnimations:"}
		return nil, err
	}
	return _SignpostAnimationIntervalClass._unionRangesForAnimations(animations), nil
}

// CanUnionRangesForAnimations reports whether the receiver responds to the private selector _unionRangesForAnimations:.
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) CanUnionRangesForAnimations() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("_unionRangesForAnimations:"))
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) EffectiveGlitchTimeRatioAdjustedVersion() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("effectiveGlitchTimeRatioAdjustedVersion"))
	return rv
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) EffectiveGlitchTimeRatioContributedVersion() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("effectiveGlitchTimeRatioContributedVersion"))
	return rv
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) ForcedGlitchTimeRatioAdjustedVersion() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("forcedGlitchTimeRatioAdjustedVersion"))
	return rv
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) ForcedGlitchTimeRatioContributedVersion() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("forcedGlitchTimeRatioContributedVersion"))
	return rv
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) FrameStatisticsForFrameLifetimes(lifetimes objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("frameStatisticsForFrameLifetimes:"), lifetimes)
	return objectivec.Object{ID: rv}
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) NormalizeOverrunIntervals(intervals objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("normalizeOverrunIntervals:"), intervals)
	return objectivec.Object{ID: rv}
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) OverrunIntervalForOverrunQueryFrameLifetimes(query objectivec.IObject, lifetimes objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("overrunIntervalForOverrunQuery:frameLifetimes:"), query, lifetimes)
	return objectivec.Object{ID: rv}
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) SetForcedGlitchTimeRatioAdjustedVersion(version uint64) {
	objc.SendIfResponds[struct{}](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("setForcedGlitchTimeRatioAdjustedVersion:"), version)
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) SetForcedGlitchTimeRatioContributedVersion(version uint64) {
	objc.SendIfResponds[struct{}](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("setForcedGlitchTimeRatioContributedVersion:"), version)
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) TimeRatioMSPerSForOverrunQueryFrameLifetimesApplyPerceptionAdjustments(query objectivec.IObject, lifetimes objectivec.IObject, adjustments uint64) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("timeRatioMSPerSForOverrunQuery:frameLifetimes:applyPerceptionAdjustments:"), query, lifetimes, adjustments)
	return rv
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) UnionOfAnimationIntervals(intervals objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("unionOfAnimationIntervals:"), intervals)
	return objectivec.Object{ID: rv}
}

func (s SignpostAnimationInterval) AllClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllContributedFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allContributedFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllContributedFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allContributedFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllDisplayIDs() foundation.NSIndexSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allDisplayIDs"))
	return foundation.NSIndexSetFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllHIDLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allHIDLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllRenderServerRenders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allRenderServerRenders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllSystemwideClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allSystemwideClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllSystemwideCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allSystemwideCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllTransactionLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allTransactionLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AnimationType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("animationType"))
	return rv
}
func (s SignpostAnimationInterval) CompositeIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("compositeIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) SetCompositeIntervals(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCompositeIntervals:"), value)
}
func (s SignpostAnimationInterval) ContributedFirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedFirstFrameGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) ContributedGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) ContributedLongFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedLongFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) ContributedNonFirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedNonFirstFrameGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) FirstFrameGlitchTimeRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("firstFrameGlitchTimeRatio"))
	return rv
}
func (s SignpostAnimationInterval) FirstFrameGlitchTimeRatioMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("firstFrameGlitchTimeRatioMsPerS"))
	return rv
}
func (s SignpostAnimationInterval) FirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("firstFrameGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) FirstFrameGraceTimeMs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("firstFrameGraceTimeMs"))
	return rv
}
func (s SignpostAnimationInterval) FirstFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("firstFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) FrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("frameCount"))
	return rv
}
func (s SignpostAnimationInterval) FrameRate() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("frameRate"))
	return rv
}
func (s SignpostAnimationInterval) GlitchTimeRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("glitchTimeRatio"))
	return rv
}
func (s SignpostAnimationInterval) GlitchTimeRatioAdjusted() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("glitchTimeRatioAdjusted"))
	return rv
}
func (s SignpostAnimationInterval) GlitchTimeRatioAdjustedMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("glitchTimeRatioAdjustedMsPerS"))
	return rv
}
func (s SignpostAnimationInterval) GlitchTimeRatioMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("glitchTimeRatioMsPerS"))
	return rv
}
func (s SignpostAnimationInterval) Glitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("glitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongContributedFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longContributedFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongHIDLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longHIDLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongRenderServerRenders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longRenderServerRenders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongSystemwideClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longSystemwideClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongSystemwideCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longSystemwideCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongTransactionLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longTransactionLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS"))
	return rv
}
func (s SignpostAnimationInterval) NonFirstFrameGlitchTimeRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameGlitchTimeRatio"))
	return rv
}
func (s SignpostAnimationInterval) NonFirstFrameGlitchTimeRatioAdjusted() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameGlitchTimeRatioAdjusted"))
	return rv
}
func (s SignpostAnimationInterval) NonFirstFrameGlitchTimeRatioAdjustedMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameGlitchTimeRatioAdjustedMsPerS"))
	return rv
}
func (s SignpostAnimationInterval) NonFirstFrameGlitchTimeRatioMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameGlitchTimeRatioMsPerS"))
	return rv
}
func (s SignpostAnimationInterval) NonFirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("nonFirstFrameGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

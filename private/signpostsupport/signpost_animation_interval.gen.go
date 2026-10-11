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
//   - [SignpostAnimationInterval.ContributingPidsForProcessName]
//   - [SignpostAnimationInterval._statsStringForTimeIntervalsLabel]
//   - [SignpostAnimationInterval.DurationToFirstEndSeconds]
//   - [SignpostAnimationInterval._animationStatsDescription]
//   - [SignpostAnimationInterval.OverrunIntervals]
//   - [SignpostAnimationInterval.DurationToFirstBeginMachContinuousTime]
//   - [SignpostAnimationInterval._durationInSecondsFromDurationInMCTTimebaseRatio]
//   - [SignpostAnimationInterval.OverrunIntervalsOfTypeClassContributingPID]
//   - [SignpostAnimationInterval.DurationToFirstEndMachContinuousTime]
//   - [SignpostAnimationInterval.FrameStatisticsForDisplayID]
//   - [SignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments]
//   - [SignpostAnimationInterval._timeRatioForTimeIntervalArrayApplyPerceptionAdjustments]
//   - [SignpostAnimationInterval.DurationToFirstBeginSeconds]
//   - [SignpostAnimationInterval._detailedFrameDescription]
//   - [SignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments]
//   - [SignpostAnimationInterval._frameDescription]
//   - [SignpostAnimationInterval._poorPerfFrameDescription]
//   - [SignpostAnimationInterval.InitWithFirstAnimatonIntervalSecondAnimationInterval]
//   - [SignpostAnimationInterval.InitWithFrameLifetimes]
//   - [SignpostAnimationInterval.InitWithBeginEventEndEventAccumulatedState]
//   - [SignpostAnimationInterval.CompositeIntervals]
//   - [SignpostAnimationInterval.SetCompositeIntervals]
//   - [SignpostAnimationInterval.FirstFrameLifetimes]
//   - [SignpostAnimationInterval.FirstFrameGraceTimeMs]
//   - [SignpostAnimationInterval.AnimationType]
//   - [SignpostAnimationInterval.AllCommits]
//   - [SignpostAnimationInterval.LongCommits]
//   - [SignpostAnimationInterval.AllSystemwideCommits]
//   - [SignpostAnimationInterval.LongSystemwideCommits]
//   - [SignpostAnimationInterval.AllClientDrawables]
//   - [SignpostAnimationInterval.LongClientDrawables]
//   - [SignpostAnimationInterval.AllSystemwideClientDrawables]
//   - [SignpostAnimationInterval.LongSystemwideClientDrawables]
//   - [SignpostAnimationInterval.FrameRate]
//   - [SignpostAnimationInterval.FrameCount]
//   - [SignpostAnimationInterval.AllTransactionLifetimes]
//   - [SignpostAnimationInterval.LongTransactionLifetimes]
//   - [SignpostAnimationInterval.AllFrameLatencies]
//   - [SignpostAnimationInterval.AllContributedFrameLatencies]
//   - [SignpostAnimationInterval.LongFrameLatencies]
//   - [SignpostAnimationInterval.ContributedLongFrameLatencies]
//   - [SignpostAnimationInterval.AllFrameLifetimes]
//   - [SignpostAnimationInterval.AllContributedFrameLifetimes]
//   - [SignpostAnimationInterval.LongFrameLifetimes]
//   - [SignpostAnimationInterval.LongContributedFrameLifetimes]
//   - [SignpostAnimationInterval.AllHIDLatencies]
//   - [SignpostAnimationInterval.LongHIDLatencies]
//   - [SignpostAnimationInterval.AllRenderServerRenders]
//   - [SignpostAnimationInterval.LongRenderServerRenders]
//   - [SignpostAnimationInterval.AllDisplayIDs]
//   - [SignpostAnimationInterval.Glitches]
//   - [SignpostAnimationInterval.ContributedGlitches]
//   - [SignpostAnimationInterval.GlitchTimeRatio]
//   - [SignpostAnimationInterval.GlitchTimeRatioMsPerS]
//   - [SignpostAnimationInterval.GlitchTimeRatioAdjusted]
//   - [SignpostAnimationInterval.GlitchTimeRatioAdjustedMsPerS]
//   - [SignpostAnimationInterval.FirstFrameGlitches]
//   - [SignpostAnimationInterval.ContributedFirstFrameGlitches]
//   - [SignpostAnimationInterval.FirstFrameGlitchTimeRatio]
//   - [SignpostAnimationInterval.FirstFrameGlitchTimeRatioMsPerS]
//   - [SignpostAnimationInterval.NonFirstFrameGlitches]
//   - [SignpostAnimationInterval.ContributedNonFirstFrameGlitches]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatio]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatioMsPerS]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjusted]
//   - [SignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjustedMsPerS]
//   - [SignpostAnimationInterval.NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS]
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
//   - [ISignpostAnimationInterval.ContributingPidsForProcessName]
//   - [ISignpostAnimationInterval._statsStringForTimeIntervalsLabel]
//   - [ISignpostAnimationInterval.DurationToFirstEndSeconds]
//   - [ISignpostAnimationInterval._animationStatsDescription]
//   - [ISignpostAnimationInterval.OverrunIntervals]
//   - [ISignpostAnimationInterval.DurationToFirstBeginMachContinuousTime]
//   - [ISignpostAnimationInterval._durationInSecondsFromDurationInMCTTimebaseRatio]
//   - [ISignpostAnimationInterval.OverrunIntervalsOfTypeClassContributingPID]
//   - [ISignpostAnimationInterval.DurationToFirstEndMachContinuousTime]
//   - [ISignpostAnimationInterval.FrameStatisticsForDisplayID]
//   - [ISignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments]
//   - [ISignpostAnimationInterval._timeRatioForTimeIntervalArrayApplyPerceptionAdjustments]
//   - [ISignpostAnimationInterval.DurationToFirstBeginSeconds]
//   - [ISignpostAnimationInterval._detailedFrameDescription]
//   - [ISignpostAnimationInterval.TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments]
//   - [ISignpostAnimationInterval._frameDescription]
//   - [ISignpostAnimationInterval._poorPerfFrameDescription]
//   - [ISignpostAnimationInterval.InitWithFirstAnimatonIntervalSecondAnimationInterval]
//   - [ISignpostAnimationInterval.InitWithFrameLifetimes]
//   - [ISignpostAnimationInterval.InitWithBeginEventEndEventAccumulatedState]
//   - [ISignpostAnimationInterval.CompositeIntervals]
//   - [ISignpostAnimationInterval.SetCompositeIntervals]
//   - [ISignpostAnimationInterval.FirstFrameLifetimes]
//   - [ISignpostAnimationInterval.FirstFrameGraceTimeMs]
//   - [ISignpostAnimationInterval.AnimationType]
//   - [ISignpostAnimationInterval.AllCommits]
//   - [ISignpostAnimationInterval.LongCommits]
//   - [ISignpostAnimationInterval.AllSystemwideCommits]
//   - [ISignpostAnimationInterval.LongSystemwideCommits]
//   - [ISignpostAnimationInterval.AllClientDrawables]
//   - [ISignpostAnimationInterval.LongClientDrawables]
//   - [ISignpostAnimationInterval.AllSystemwideClientDrawables]
//   - [ISignpostAnimationInterval.LongSystemwideClientDrawables]
//   - [ISignpostAnimationInterval.FrameRate]
//   - [ISignpostAnimationInterval.FrameCount]
//   - [ISignpostAnimationInterval.AllTransactionLifetimes]
//   - [ISignpostAnimationInterval.LongTransactionLifetimes]
//   - [ISignpostAnimationInterval.AllFrameLatencies]
//   - [ISignpostAnimationInterval.AllContributedFrameLatencies]
//   - [ISignpostAnimationInterval.LongFrameLatencies]
//   - [ISignpostAnimationInterval.ContributedLongFrameLatencies]
//   - [ISignpostAnimationInterval.AllFrameLifetimes]
//   - [ISignpostAnimationInterval.AllContributedFrameLifetimes]
//   - [ISignpostAnimationInterval.LongFrameLifetimes]
//   - [ISignpostAnimationInterval.LongContributedFrameLifetimes]
//   - [ISignpostAnimationInterval.AllHIDLatencies]
//   - [ISignpostAnimationInterval.LongHIDLatencies]
//   - [ISignpostAnimationInterval.AllRenderServerRenders]
//   - [ISignpostAnimationInterval.LongRenderServerRenders]
//   - [ISignpostAnimationInterval.AllDisplayIDs]
//   - [ISignpostAnimationInterval.Glitches]
//   - [ISignpostAnimationInterval.ContributedGlitches]
//   - [ISignpostAnimationInterval.GlitchTimeRatio]
//   - [ISignpostAnimationInterval.GlitchTimeRatioMsPerS]
//   - [ISignpostAnimationInterval.GlitchTimeRatioAdjusted]
//   - [ISignpostAnimationInterval.GlitchTimeRatioAdjustedMsPerS]
//   - [ISignpostAnimationInterval.FirstFrameGlitches]
//   - [ISignpostAnimationInterval.ContributedFirstFrameGlitches]
//   - [ISignpostAnimationInterval.FirstFrameGlitchTimeRatio]
//   - [ISignpostAnimationInterval.FirstFrameGlitchTimeRatioMsPerS]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitches]
//   - [ISignpostAnimationInterval.ContributedNonFirstFrameGlitches]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatio]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatioMsPerS]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjusted]
//   - [ISignpostAnimationInterval.NonFirstFrameGlitchTimeRatioAdjustedMsPerS]
//   - [ISignpostAnimationInterval.NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS]
type ISignpostAnimationInterval interface {
	ISignpostInterval

	// Topic: Methods

	ContributingPidsForProcessName(name objectivec.IObject) objectivec.IObject
	_statsStringForTimeIntervalsLabel(intervals objectivec.IObject, label objectivec.IObject) objectivec.IObject
	DurationToFirstEndSeconds(seconds objectivec.IObject) float64
	_animationStatsDescription() objectivec.IObject
	OverrunIntervals(intervals objectivec.IObject) objectivec.IObject
	DurationToFirstBeginMachContinuousTime(time objectivec.IObject) uint64
	_durationInSecondsFromDurationInMCTTimebaseRatio(mct uint64, ratio float64) float32
	OverrunIntervalsOfTypeClassContributingPID(type_ uint64, _class uint64, pid objectivec.IObject) objectivec.IObject
	DurationToFirstEndMachContinuousTime(time objectivec.IObject) uint64
	FrameStatisticsForDisplayID(id objectivec.IObject) objectivec.IObject
	TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments(type_ uint64, _class uint64, pid objectivec.IObject, adjustments uint64) float64
	_timeRatioForTimeIntervalArrayApplyPerceptionAdjustments(array objectivec.IObject, adjustments uint64) float64
	DurationToFirstBeginSeconds(seconds objectivec.IObject) float64
	_detailedFrameDescription() objectivec.IObject
	TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments(intervals objectivec.IObject, adjustments uint64) float64
	_frameDescription() objectivec.IObject
	_poorPerfFrameDescription() objectivec.IObject
	InitWithFirstAnimatonIntervalSecondAnimationInterval(interval objectivec.IObject, interval2 objectivec.IObject) SignpostAnimationInterval
	InitWithFrameLifetimes(lifetimes objectivec.IObject) SignpostAnimationInterval
	InitWithBeginEventEndEventAccumulatedState(event objectivec.IObject, event2 objectivec.IObject, state objectivec.IObject) SignpostAnimationInterval
	CompositeIntervals() foundation.INSArray
	SetCompositeIntervals(value foundation.INSArray)
	FirstFrameLifetimes() foundation.INSArray
	FirstFrameGraceTimeMs() uint64
	AnimationType() uint64
	AllCommits() foundation.INSArray
	LongCommits() foundation.INSArray
	AllSystemwideCommits() foundation.INSArray
	LongSystemwideCommits() foundation.INSArray
	AllClientDrawables() foundation.INSArray
	LongClientDrawables() foundation.INSArray
	AllSystemwideClientDrawables() foundation.INSArray
	LongSystemwideClientDrawables() foundation.INSArray
	FrameRate() float32
	FrameCount() uint64
	AllTransactionLifetimes() foundation.INSArray
	LongTransactionLifetimes() foundation.INSArray
	AllFrameLatencies() foundation.INSArray
	AllContributedFrameLatencies() foundation.INSArray
	LongFrameLatencies() foundation.INSArray
	ContributedLongFrameLatencies() foundation.INSArray
	AllFrameLifetimes() foundation.INSArray
	AllContributedFrameLifetimes() foundation.INSArray
	LongFrameLifetimes() foundation.INSArray
	LongContributedFrameLifetimes() foundation.INSArray
	AllHIDLatencies() foundation.INSArray
	LongHIDLatencies() foundation.INSArray
	AllRenderServerRenders() foundation.INSArray
	LongRenderServerRenders() foundation.INSArray
	AllDisplayIDs() foundation.NSIndexSet
	Glitches() foundation.INSArray
	ContributedGlitches() foundation.INSArray
	GlitchTimeRatio() float64
	GlitchTimeRatioMsPerS() float64
	GlitchTimeRatioAdjusted() float64
	GlitchTimeRatioAdjustedMsPerS() float64
	FirstFrameGlitches() foundation.INSArray
	ContributedFirstFrameGlitches() foundation.INSArray
	FirstFrameGlitchTimeRatio() float64
	FirstFrameGlitchTimeRatioMsPerS() float64
	NonFirstFrameGlitches() foundation.INSArray
	ContributedNonFirstFrameGlitches() foundation.INSArray
	NonFirstFrameGlitchTimeRatio() float64
	NonFirstFrameGlitchTimeRatioMsPerS() float64
	NonFirstFrameGlitchTimeRatioAdjusted() float64
	NonFirstFrameGlitchTimeRatioAdjustedMsPerS() float64
	NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS() float64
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBeginEvent:endEvent:"), event, event2)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithBeginEventEndEventAccumulatedState(event objectivec.IObject, event2 objectivec.IObject, state objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBeginEvent:endEvent:accumulatedState:"), event, event2, state)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithDictionary(dictionary objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithFirstAnimatonIntervalSecondAnimationInterval(interval objectivec.IObject, interval2 objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFirstAnimatonInterval:secondAnimationInterval:"), interval, interval2)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithFrameLifetimes(lifetimes objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrameLifetimes:"), lifetimes)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:"), subsystem, category, name, id, scope, ratio, attributes)
	return SignpostAnimationIntervalFromID(rv)
}

func NewSignpostAnimationIntervalWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostAnimationInterval {
	instance := getSignpostAnimationIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostAnimationIntervalFromID(rv)
}

func (s SignpostAnimationInterval) ContributingPidsForProcessName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributingPidsForProcessName:"), name)
	return objectivec.Object{ID: rv}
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
func (s SignpostAnimationInterval) DurationToFirstEndSeconds(seconds objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationToFirstEndSeconds:"), seconds)
	return rv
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
func (s SignpostAnimationInterval) OverrunIntervals(intervals objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overrunIntervals:"), intervals)
	return objectivec.Object{ID: rv}
}
func (s SignpostAnimationInterval) DurationToFirstBeginMachContinuousTime(time objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationToFirstBeginMachContinuousTime:"), time)
	return rv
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
func (s SignpostAnimationInterval) OverrunIntervalsOfTypeClassContributingPID(type_ uint64, _class uint64, pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overrunIntervalsOfType:class:contributingPID:"), type_, _class, pid)
	return objectivec.Object{ID: rv}
}
func (s SignpostAnimationInterval) DurationToFirstEndMachContinuousTime(time objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationToFirstEndMachContinuousTime:"), time)
	return rv
}
func (s SignpostAnimationInterval) FrameStatisticsForDisplayID(id objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameStatisticsForDisplayID:"), id)
	return objectivec.Object{ID: rv}
}
func (s SignpostAnimationInterval) TimeRatioMSPerSForOverrunIntervalsOfTypeClassContributingPIDApplyPerceptionAdjustments(type_ uint64, _class uint64, pid objectivec.IObject, adjustments uint64) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timeRatioMSPerSForOverrunIntervalsOfType:class:contributingPID:applyPerceptionAdjustments:"), type_, _class, pid, adjustments)
	return rv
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
func (s SignpostAnimationInterval) DurationToFirstBeginSeconds(seconds objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationToFirstBeginSeconds:"), seconds)
	return rv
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
func (s SignpostAnimationInterval) TimeRatioMSPerSForOverrunIntervalsApplyPerceptionAdjustments(intervals objectivec.IObject, adjustments uint64) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timeRatioMSPerSForOverrunIntervals:applyPerceptionAdjustments:"), intervals, adjustments)
	return rv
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
func (s SignpostAnimationInterval) InitWithFirstAnimatonIntervalSecondAnimationInterval(interval objectivec.IObject, interval2 objectivec.IObject) SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("initWithFirstAnimatonInterval:secondAnimationInterval:"), interval, interval2)
	return rv
}
func (s SignpostAnimationInterval) InitWithFrameLifetimes(lifetimes objectivec.IObject) SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("initWithFrameLifetimes:"), lifetimes)
	return rv
}
func (s SignpostAnimationInterval) InitWithBeginEventEndEventAccumulatedState(event objectivec.IObject, event2 objectivec.IObject, state objectivec.IObject) SignpostAnimationInterval {
	rv := objc.SendIfResponds[SignpostAnimationInterval](s.ID, objc.Sel("initWithBeginEvent:endEvent:accumulatedState:"), event, event2, state)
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
	objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("setForcedGlitchTimeRatioAdjustedVersion:"), version)
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) SetForcedGlitchTimeRatioContributedVersion(version uint64) {
	objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("setForcedGlitchTimeRatioContributedVersion:"), version)
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) TimeRatioMSPerSForOverrunQueryFrameLifetimesApplyPerceptionAdjustments(query objectivec.IObject, lifetimes objectivec.IObject, adjustments uint64) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("timeRatioMSPerSForOverrunQuery:frameLifetimes:applyPerceptionAdjustments:"), query, lifetimes, adjustments)
	return rv
}
func (_SignpostAnimationIntervalClass SignpostAnimationIntervalClass) UnionOfAnimationIntervals(intervals objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationIntervalClass.class), objc.Sel("unionOfAnimationIntervals:"), intervals)
	return objectivec.Object{ID: rv}
}

func (s SignpostAnimationInterval) CompositeIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("compositeIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) SetCompositeIntervals(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCompositeIntervals:"), value)
}
func (s SignpostAnimationInterval) FirstFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("firstFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) FirstFrameGraceTimeMs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("firstFrameGraceTimeMs"))
	return rv
}
func (s SignpostAnimationInterval) AnimationType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("animationType"))
	return rv
}
func (s SignpostAnimationInterval) AllCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllSystemwideCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allSystemwideCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongSystemwideCommits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longSystemwideCommits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllSystemwideClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allSystemwideClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongSystemwideClientDrawables() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longSystemwideClientDrawables"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) FrameRate() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("frameRate"))
	return rv
}
func (s SignpostAnimationInterval) FrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("frameCount"))
	return rv
}
func (s SignpostAnimationInterval) AllTransactionLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allTransactionLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongTransactionLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longTransactionLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllContributedFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allContributedFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) ContributedLongFrameLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedLongFrameLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllContributedFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allContributedFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongContributedFrameLifetimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longContributedFrameLifetimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllHIDLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allHIDLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongHIDLatencies() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longHIDLatencies"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllRenderServerRenders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allRenderServerRenders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) LongRenderServerRenders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longRenderServerRenders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) AllDisplayIDs() foundation.NSIndexSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("allDisplayIDs"))
	return foundation.NSIndexSetFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) Glitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("glitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) ContributedGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) GlitchTimeRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("glitchTimeRatio"))
	return rv
}
func (s SignpostAnimationInterval) GlitchTimeRatioMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("glitchTimeRatioMsPerS"))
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
func (s SignpostAnimationInterval) FirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("firstFrameGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) ContributedFirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedFirstFrameGlitches"))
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
func (s SignpostAnimationInterval) NonFirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("nonFirstFrameGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) ContributedNonFirstFrameGlitches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributedNonFirstFrameGlitches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationInterval) NonFirstFrameGlitchTimeRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameGlitchTimeRatio"))
	return rv
}
func (s SignpostAnimationInterval) NonFirstFrameGlitchTimeRatioMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameGlitchTimeRatioMsPerS"))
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
func (s SignpostAnimationInterval) NonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nonFirstFrameContributedGlitchTimeRatioAdjustedMsPerS"))
	return rv
}

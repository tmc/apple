// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostFrameLifetimeInterval] class.
var (
	_SignpostFrameLifetimeIntervalClass     SignpostFrameLifetimeIntervalClass
	_SignpostFrameLifetimeIntervalClassOnce sync.Once
)

func getSignpostFrameLifetimeIntervalClass() SignpostFrameLifetimeIntervalClass {
	_SignpostFrameLifetimeIntervalClassOnce.Do(func() {
		_SignpostFrameLifetimeIntervalClass = SignpostFrameLifetimeIntervalClass{class: objc.GetClass("SignpostFrameLifetimeInterval")}
	})
	return _SignpostFrameLifetimeIntervalClass
}

// GetSignpostFrameLifetimeIntervalClass returns the class object for SignpostFrameLifetimeInterval.
func GetSignpostFrameLifetimeIntervalClass() SignpostFrameLifetimeIntervalClass {
	return getSignpostFrameLifetimeIntervalClass()
}

type SignpostFrameLifetimeIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostFrameLifetimeIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostFrameLifetimeIntervalClass) Alloc() SignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[SignpostFrameLifetimeInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostFrameLifetimeInterval._displayID]
//   - [SignpostFrameLifetimeInterval._glitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence]
//   - [SignpostFrameLifetimeInterval._glitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence]
//   - [SignpostFrameLifetimeInterval._hasDisplayID]
//   - [SignpostFrameLifetimeInterval._inProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence]
//   - [SignpostFrameLifetimeInterval._inProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence]
//   - [SignpostFrameLifetimeInterval._isLongMCTExpectedFrameLatency]
//   - [SignpostFrameLifetimeInterval._overrunBeginMCT]
//   - [SignpostFrameLifetimeInterval.InProcessAnimationDisplayTargetMCTForContributingPID]
//   - [SignpostFrameLifetimeInterval.IsPotentiallyLong]
//   - [SignpostFrameLifetimeInterval.OverrunIntervalOfTypeContributingPID]
//   - [SignpostFrameLifetimeInterval.OverrunIntervalOfTypeOverrunClassMaybeFirstFrameContributingPID]
//   - [SignpostFrameLifetimeInterval.PidToContextIDtoContextFrameLifetimeDict]
//   - [SignpostFrameLifetimeInterval.PreviousFramePresentationMCTForContributingPID]
//   - [SignpostFrameLifetimeInterval.UpdateIntervalsForPID]
//   - [SignpostFrameLifetimeInterval.InitWithIntervalContextArrayIsLongRenderIntervalGpuIntervalFrameSeedToSkippedRenderIntervals]
//   - [SignpostFrameLifetimeInterval.InitWithIntervalSwapIDSurfaceIDFrameSeedDisplayIDSkipRequestedBufferCountRefreshIntervalPreviousPresentationMCTInProcessTargetMCTContextArrayIsLongRenderIntervalGpuInterval]
//   - [SignpostFrameLifetimeInterval.Commits]
//   - [SignpostFrameLifetimeInterval.SetCommits]
//   - [SignpostFrameLifetimeInterval.UpdateIntervals]
//   - [SignpostFrameLifetimeInterval.SetUpdateIntervals]
//   - [SignpostFrameLifetimeInterval.FrameLatencyInterval]
//   - [SignpostFrameLifetimeInterval.SetFrameLatencyInterval]
//   - [SignpostFrameLifetimeInterval.InProcessAnimationDisplayTargetMCT]
//   - [SignpostFrameLifetimeInterval.PreviousFrameBufferCount]
//   - [SignpostFrameLifetimeInterval.SetPreviousFrameBufferCount]
//   - [SignpostFrameLifetimeInterval.NextFrameBufferCount]
//   - [SignpostFrameLifetimeInterval.SetNextFrameBufferCount]
//   - [SignpostFrameLifetimeInterval.IsMaintaningFrameCadanceWithPreviousFrameLifetime]
//   - [SignpostFrameLifetimeInterval.SetIsMaintaningFrameCadanceWithPreviousFrameLifetime]
//   - [SignpostFrameLifetimeInterval.ProcessNameToPidsDict]
//   - [SignpostFrameLifetimeInterval.SetProcessNameToPidsDict]
//   - [SignpostFrameLifetimeInterval.FrameSeed]
//   - [SignpostFrameLifetimeInterval.SwapID]
//   - [SignpostFrameLifetimeInterval.SurfaceID]
//   - [SignpostFrameLifetimeInterval.DisplayID]
//   - [SignpostFrameLifetimeInterval.DisplayIDNum]
//   - [SignpostFrameLifetimeInterval.DisplayRefreshIntervalDurationMachTime]
//   - [SignpostFrameLifetimeInterval.BufferCount]
//   - [SignpostFrameLifetimeInterval.FrameStallSkipRequest]
//   - [SignpostFrameLifetimeInterval.MissedVBLCount]
//   - [SignpostFrameLifetimeInterval.PreviousFramePresentationMCT]
//   - [SignpostFrameLifetimeInterval.FrameOverrunInterval]
//   - [SignpostFrameLifetimeInterval.FrameOverrunInactiveDisplayInterval]
//   - [SignpostFrameLifetimeInterval.UserVisibleGlitchInterval]
//   - [SignpostFrameLifetimeInterval.DiscrepancyFrameOverrunInactiveDisplayInterval]
//   - [SignpostFrameLifetimeInterval.PreviousFrameOnScreenInterval]
//   - [SignpostFrameLifetimeInterval.ContributingPIDs]
//   - [SignpostFrameLifetimeInterval.HasRenderServerUpdateOnly]
//   - [SignpostFrameLifetimeInterval.PidToContextInfoArrayDict]
//   - [SignpostFrameLifetimeInterval.HidLatencyInterval]
//   - [SignpostFrameLifetimeInterval.RenderInterval]
//   - [SignpostFrameLifetimeInterval.GpuInterval]
//   - [SignpostFrameLifetimeInterval.SkippedRenders]
//   - [SignpostFrameLifetimeInterval.LifetimeIsLong]
//   - [SignpostFrameLifetimeInterval.HidLatencyIsLong]
//   - [SignpostFrameLifetimeInterval.RenderIntervalIsLong]
//   - [SignpostFrameLifetimeInterval.FrameLatencyIsLong]
//   - [SignpostFrameLifetimeInterval.EarliestTimeContextInfo]
//   - [SignpostFrameLifetimeInterval.ContextInfoForHIDInput]
//   - [SignpostFrameLifetimeInterval.MayBeFirstFrame]
//   - [SignpostFrameLifetimeInterval.PotentiallyLong]
type SignpostFrameLifetimeInterval struct {
	SignpostAnimationSubInterval
}

// SignpostFrameLifetimeIntervalFromID constructs a [SignpostFrameLifetimeInterval] from an objc.ID.
func SignpostFrameLifetimeIntervalFromID(id objc.ID) SignpostFrameLifetimeInterval {
	return SignpostFrameLifetimeInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostFrameLifetimeInterval implements ISignpostFrameLifetimeInterval.
var _ ISignpostFrameLifetimeInterval = SignpostFrameLifetimeInterval{}

// An interface definition for the [SignpostFrameLifetimeInterval] class.
//
// # Methods
//
//   - [ISignpostFrameLifetimeInterval._displayID]
//   - [ISignpostFrameLifetimeInterval._glitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence]
//   - [ISignpostFrameLifetimeInterval._glitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence]
//   - [ISignpostFrameLifetimeInterval._hasDisplayID]
//   - [ISignpostFrameLifetimeInterval._inProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence]
//   - [ISignpostFrameLifetimeInterval._inProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence]
//   - [ISignpostFrameLifetimeInterval._isLongMCTExpectedFrameLatency]
//   - [ISignpostFrameLifetimeInterval._overrunBeginMCT]
//   - [ISignpostFrameLifetimeInterval.InProcessAnimationDisplayTargetMCTForContributingPID]
//   - [ISignpostFrameLifetimeInterval.IsPotentiallyLong]
//   - [ISignpostFrameLifetimeInterval.OverrunIntervalOfTypeContributingPID]
//   - [ISignpostFrameLifetimeInterval.OverrunIntervalOfTypeOverrunClassMaybeFirstFrameContributingPID]
//   - [ISignpostFrameLifetimeInterval.PidToContextIDtoContextFrameLifetimeDict]
//   - [ISignpostFrameLifetimeInterval.PreviousFramePresentationMCTForContributingPID]
//   - [ISignpostFrameLifetimeInterval.UpdateIntervalsForPID]
//   - [ISignpostFrameLifetimeInterval.InitWithIntervalContextArrayIsLongRenderIntervalGpuIntervalFrameSeedToSkippedRenderIntervals]
//   - [ISignpostFrameLifetimeInterval.InitWithIntervalSwapIDSurfaceIDFrameSeedDisplayIDSkipRequestedBufferCountRefreshIntervalPreviousPresentationMCTInProcessTargetMCTContextArrayIsLongRenderIntervalGpuInterval]
//   - [ISignpostFrameLifetimeInterval.Commits]
//   - [ISignpostFrameLifetimeInterval.SetCommits]
//   - [ISignpostFrameLifetimeInterval.UpdateIntervals]
//   - [ISignpostFrameLifetimeInterval.SetUpdateIntervals]
//   - [ISignpostFrameLifetimeInterval.FrameLatencyInterval]
//   - [ISignpostFrameLifetimeInterval.SetFrameLatencyInterval]
//   - [ISignpostFrameLifetimeInterval.InProcessAnimationDisplayTargetMCT]
//   - [ISignpostFrameLifetimeInterval.PreviousFrameBufferCount]
//   - [ISignpostFrameLifetimeInterval.SetPreviousFrameBufferCount]
//   - [ISignpostFrameLifetimeInterval.NextFrameBufferCount]
//   - [ISignpostFrameLifetimeInterval.SetNextFrameBufferCount]
//   - [ISignpostFrameLifetimeInterval.IsMaintaningFrameCadanceWithPreviousFrameLifetime]
//   - [ISignpostFrameLifetimeInterval.SetIsMaintaningFrameCadanceWithPreviousFrameLifetime]
//   - [ISignpostFrameLifetimeInterval.ProcessNameToPidsDict]
//   - [ISignpostFrameLifetimeInterval.SetProcessNameToPidsDict]
//   - [ISignpostFrameLifetimeInterval.FrameSeed]
//   - [ISignpostFrameLifetimeInterval.SwapID]
//   - [ISignpostFrameLifetimeInterval.SurfaceID]
//   - [ISignpostFrameLifetimeInterval.DisplayID]
//   - [ISignpostFrameLifetimeInterval.DisplayIDNum]
//   - [ISignpostFrameLifetimeInterval.DisplayRefreshIntervalDurationMachTime]
//   - [ISignpostFrameLifetimeInterval.BufferCount]
//   - [ISignpostFrameLifetimeInterval.FrameStallSkipRequest]
//   - [ISignpostFrameLifetimeInterval.MissedVBLCount]
//   - [ISignpostFrameLifetimeInterval.PreviousFramePresentationMCT]
//   - [ISignpostFrameLifetimeInterval.FrameOverrunInterval]
//   - [ISignpostFrameLifetimeInterval.FrameOverrunInactiveDisplayInterval]
//   - [ISignpostFrameLifetimeInterval.UserVisibleGlitchInterval]
//   - [ISignpostFrameLifetimeInterval.DiscrepancyFrameOverrunInactiveDisplayInterval]
//   - [ISignpostFrameLifetimeInterval.PreviousFrameOnScreenInterval]
//   - [ISignpostFrameLifetimeInterval.ContributingPIDs]
//   - [ISignpostFrameLifetimeInterval.HasRenderServerUpdateOnly]
//   - [ISignpostFrameLifetimeInterval.PidToContextInfoArrayDict]
//   - [ISignpostFrameLifetimeInterval.HidLatencyInterval]
//   - [ISignpostFrameLifetimeInterval.RenderInterval]
//   - [ISignpostFrameLifetimeInterval.GpuInterval]
//   - [ISignpostFrameLifetimeInterval.SkippedRenders]
//   - [ISignpostFrameLifetimeInterval.LifetimeIsLong]
//   - [ISignpostFrameLifetimeInterval.HidLatencyIsLong]
//   - [ISignpostFrameLifetimeInterval.RenderIntervalIsLong]
//   - [ISignpostFrameLifetimeInterval.FrameLatencyIsLong]
//   - [ISignpostFrameLifetimeInterval.EarliestTimeContextInfo]
//   - [ISignpostFrameLifetimeInterval.ContextInfoForHIDInput]
//   - [ISignpostFrameLifetimeInterval.MayBeFirstFrame]
//   - [ISignpostFrameLifetimeInterval.PotentiallyLong]
type ISignpostFrameLifetimeInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	_displayID() uint32
	_glitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence(time *uint64, up bool, mct uint64, sequence bool) bool
	_glitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence(up bool, mct uint64, sequence bool) objectivec.IObject
	_hasDisplayID() bool
	_inProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence(time *uint64, mct uint64, mct2 uint64, sequence bool) bool
	_inProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence(mct uint64, mct2 uint64, sequence bool) objectivec.IObject
	_isLongMCTExpectedFrameLatency(mct uint64, latency byte) bool
	_overrunBeginMCT() uint64
	InProcessAnimationDisplayTargetMCTForContributingPID(pid objectivec.IObject) uint64
	IsPotentiallyLong() bool
	OverrunIntervalOfTypeContributingPID(type_ uint64, pid objectivec.IObject) objectivec.IObject
	OverrunIntervalOfTypeOverrunClassMaybeFirstFrameContributingPID(type_ uint64, _class uint64, frame bool, pid objectivec.IObject) objectivec.IObject
	PidToContextIDtoContextFrameLifetimeDict() objectivec.IObject
	PreviousFramePresentationMCTForContributingPID(pid objectivec.IObject) uint64
	UpdateIntervalsForPID(pid int) objectivec.IObject
	InitWithIntervalContextArrayIsLongRenderIntervalGpuIntervalFrameSeedToSkippedRenderIntervals(interval objectivec.IObject, array objectivec.IObject, _long bool, interval2 objectivec.IObject, interval3 objectivec.IObject, intervals objectivec.IObject) SignpostFrameLifetimeInterval
	InitWithIntervalSwapIDSurfaceIDFrameSeedDisplayIDSkipRequestedBufferCountRefreshIntervalPreviousPresentationMCTInProcessTargetMCTContextArrayIsLongRenderIntervalGpuInterval(interval objectivec.IObject, id uint32, id2 uint32, seed uint32, id3 uint32, requested bool, count byte, interval2 uint64, mct uint64, mct2 uint64, array objectivec.IObject, _long bool, interval3 objectivec.IObject, interval4 objectivec.IObject) SignpostFrameLifetimeInterval
	Commits() foundation.INSArray
	SetCommits(value foundation.INSArray)
	UpdateIntervals() foundation.INSArray
	SetUpdateIntervals(value foundation.INSArray)
	FrameLatencyInterval() ISignpostFrameLatencyInterval
	SetFrameLatencyInterval(value ISignpostFrameLatencyInterval)
	InProcessAnimationDisplayTargetMCT() uint64
	PreviousFrameBufferCount() byte
	SetPreviousFrameBufferCount(value byte)
	NextFrameBufferCount() byte
	SetNextFrameBufferCount(value byte)
	IsMaintaningFrameCadanceWithPreviousFrameLifetime() bool
	SetIsMaintaningFrameCadanceWithPreviousFrameLifetime(value bool)
	ProcessNameToPidsDict() foundation.INSDictionary
	SetProcessNameToPidsDict(value foundation.INSDictionary)
	FrameSeed() uint32
	SwapID() uint32
	SurfaceID() uint32
	DisplayID() uint32
	DisplayIDNum() foundation.NSNumber
	DisplayRefreshIntervalDurationMachTime() uint64
	BufferCount() byte
	FrameStallSkipRequest() bool
	MissedVBLCount() uint64
	PreviousFramePresentationMCT() uint64
	FrameOverrunInterval() ISignpostFrameOverrunInterval
	FrameOverrunInactiveDisplayInterval() ISignpostFrameOverrunInterval
	UserVisibleGlitchInterval() ISignpostFrameOverrunInterval
	DiscrepancyFrameOverrunInactiveDisplayInterval() ISignpostFrameOverrunInterval
	PreviousFrameOnScreenInterval() unsafe.Pointer
	ContributingPIDs() foundation.INSSet
	HasRenderServerUpdateOnly() bool
	PidToContextInfoArrayDict() foundation.INSDictionary
	HidLatencyInterval() ISignpostHIDLatencyInterval
	RenderInterval() ISignpostRenderServerRenderInterval
	GpuInterval() ISignpostGPURenderInterval
	SkippedRenders() foundation.INSArray
	LifetimeIsLong() bool
	HidLatencyIsLong() bool
	RenderIntervalIsLong() bool
	FrameLatencyIsLong() bool
	EarliestTimeContextInfo() ISignpostContextInfo
	ContextInfoForHIDInput() ISignpostContextInfo
	MayBeFirstFrame() bool
	PotentiallyLong() bool
}

// Init initializes the instance.
func (s SignpostFrameLifetimeInterval) Init() SignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[SignpostFrameLifetimeInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostFrameLifetimeInterval) Autorelease() SignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[SignpostFrameLifetimeInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostFrameLifetimeInterval creates a new SignpostFrameLifetimeInterval instance.
func NewSignpostFrameLifetimeInterval() SignpostFrameLifetimeInterval {
	class := getSignpostFrameLifetimeIntervalClass()
	rv := objc.SendIfResponds[SignpostFrameLifetimeInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostFrameLifetimeIntervalWithInterval(interval objectivec.IObject) SignpostFrameLifetimeInterval {
	instance := getSignpostFrameLifetimeIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostFrameLifetimeIntervalFromID(rv)
}

func NewSignpostFrameLifetimeIntervalWithIntervalContextArrayIsLongRenderIntervalGpuIntervalFrameSeedToSkippedRenderIntervals(interval objectivec.IObject, array objectivec.IObject, _long bool, interval2 objectivec.IObject, interval3 objectivec.IObject, intervals objectivec.IObject) SignpostFrameLifetimeInterval {
	instance := getSignpostFrameLifetimeIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:contextArray:isLong:renderInterval:gpuInterval:frameSeedToSkippedRenderIntervals:"), interval, array, _long, interval2, interval3, intervals)
	return SignpostFrameLifetimeIntervalFromID(rv)
}

func NewSignpostFrameLifetimeIntervalWithIntervalSwapIDSurfaceIDFrameSeedDisplayIDSkipRequestedBufferCountRefreshIntervalPreviousPresentationMCTInProcessTargetMCTContextArrayIsLongRenderIntervalGpuInterval(interval objectivec.IObject, id uint32, id2 uint32, seed uint32, id3 uint32, requested bool, count byte, interval2 uint64, mct uint64, mct2 uint64, array objectivec.IObject, _long bool, interval3 objectivec.IObject, interval4 objectivec.IObject) SignpostFrameLifetimeInterval {
	instance := getSignpostFrameLifetimeIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:swapID:surfaceID:frameSeed:displayID:skipRequested:bufferCount:refreshInterval:previousPresentationMCT:inProcessTargetMCT:contextArray:isLong:renderInterval:gpuInterval:"), interval, id, id2, seed, id3, requested, count, interval2, mct, mct2, array, _long, interval3, interval4)
	return SignpostFrameLifetimeIntervalFromID(rv)
}

func NewSignpostFrameLifetimeIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostFrameLifetimeInterval {
	instance := getSignpostFrameLifetimeIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostFrameLifetimeIntervalFromID(rv)
}

func (s SignpostFrameLifetimeInterval) _displayID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("_displayID"))
	return rv
}
func (s SignpostFrameLifetimeInterval) _glitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence(time *uint64, up bool, mct uint64, sequence bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_glitchIntervalBeginTime:roundingUp:previousMCT:hasLongUpdateSequence:"), unsafe.Pointer(time), up, mct, sequence)
	return rv
}

// GlitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence is an exported wrapper for the private method _glitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence.
func (s SignpostFrameLifetimeInterval) GlitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence(time *uint64, up bool, mct uint64, sequence bool) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_glitchIntervalBeginTime:roundingUp:previousMCT:hasLongUpdateSequence:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_glitchIntervalBeginTime:roundingUp:previousMCT:hasLongUpdateSequence:"}
		return false, err
	}
	return s._glitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence(time, up, mct, sequence), nil
}

// CanGlitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence reports whether the receiver responds to the private selector _glitchIntervalBeginTime:roundingUp:previousMCT:hasLongUpdateSequence:.
func (s SignpostFrameLifetimeInterval) CanGlitchIntervalBeginTimeRoundingUpPreviousMCTHasLongUpdateSequence() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_glitchIntervalBeginTime:roundingUp:previousMCT:hasLongUpdateSequence:"))
}
func (s SignpostFrameLifetimeInterval) _glitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence(up bool, mct uint64, sequence bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_glitchIntervalWithRoundingUp:previousMCT:hasLongUpdateSequence:"), up, mct, sequence)
	return objectivec.Object{ID: rv}
}

// GlitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence is an exported wrapper for the private method _glitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence.
func (s SignpostFrameLifetimeInterval) GlitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence(up bool, mct uint64, sequence bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_glitchIntervalWithRoundingUp:previousMCT:hasLongUpdateSequence:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_glitchIntervalWithRoundingUp:previousMCT:hasLongUpdateSequence:"}
		return nil, err
	}
	return s._glitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence(up, mct, sequence), nil
}

// CanGlitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence reports whether the receiver responds to the private selector _glitchIntervalWithRoundingUp:previousMCT:hasLongUpdateSequence:.
func (s SignpostFrameLifetimeInterval) CanGlitchIntervalWithRoundingUpPreviousMCTHasLongUpdateSequence() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_glitchIntervalWithRoundingUp:previousMCT:hasLongUpdateSequence:"))
}
func (s SignpostFrameLifetimeInterval) _hasDisplayID() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasDisplayID"))
	return rv
}

// HasDisplayID is an exported wrapper for the private method _hasDisplayID.
func (s SignpostFrameLifetimeInterval) HasDisplayID() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasDisplayID")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasDisplayID"}
		return false, err
	}
	return s._hasDisplayID(), nil
}

// CanHasDisplayID reports whether the receiver responds to the private selector _hasDisplayID.
func (s SignpostFrameLifetimeInterval) CanHasDisplayID() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasDisplayID"))
}
func (s SignpostFrameLifetimeInterval) _inProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence(time *uint64, mct uint64, mct2 uint64, sequence bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_inProcessGlitchIntervalBeginTime:targetMCT:previousMCT:hasLongUpdateSequence:"), unsafe.Pointer(time), mct, mct2, sequence)
	return rv
}

// InProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence is an exported wrapper for the private method _inProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence.
func (s SignpostFrameLifetimeInterval) InProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence(time *uint64, mct uint64, mct2 uint64, sequence bool) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_inProcessGlitchIntervalBeginTime:targetMCT:previousMCT:hasLongUpdateSequence:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_inProcessGlitchIntervalBeginTime:targetMCT:previousMCT:hasLongUpdateSequence:"}
		return false, err
	}
	return s._inProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence(time, mct, mct2, sequence), nil
}

// CanInProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence reports whether the receiver responds to the private selector _inProcessGlitchIntervalBeginTime:targetMCT:previousMCT:hasLongUpdateSequence:.
func (s SignpostFrameLifetimeInterval) CanInProcessGlitchIntervalBeginTimeTargetMCTPreviousMCTHasLongUpdateSequence() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_inProcessGlitchIntervalBeginTime:targetMCT:previousMCT:hasLongUpdateSequence:"))
}
func (s SignpostFrameLifetimeInterval) _inProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence(mct uint64, mct2 uint64, sequence bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_inProcessGlitchIntervalWithTargetMCT:previousMCT:hasLongUpdateSequence:"), mct, mct2, sequence)
	return objectivec.Object{ID: rv}
}

// InProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence is an exported wrapper for the private method _inProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence.
func (s SignpostFrameLifetimeInterval) InProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence(mct uint64, mct2 uint64, sequence bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_inProcessGlitchIntervalWithTargetMCT:previousMCT:hasLongUpdateSequence:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_inProcessGlitchIntervalWithTargetMCT:previousMCT:hasLongUpdateSequence:"}
		return nil, err
	}
	return s._inProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence(mct, mct2, sequence), nil
}

// CanInProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence reports whether the receiver responds to the private selector _inProcessGlitchIntervalWithTargetMCT:previousMCT:hasLongUpdateSequence:.
func (s SignpostFrameLifetimeInterval) CanInProcessGlitchIntervalWithTargetMCTPreviousMCTHasLongUpdateSequence() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_inProcessGlitchIntervalWithTargetMCT:previousMCT:hasLongUpdateSequence:"))
}
func (s SignpostFrameLifetimeInterval) _isLongMCTExpectedFrameLatency(mct uint64, latency byte) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_isLongMCT:expectedFrameLatency:"), mct, latency)
	return rv
}

// IsLongMCTExpectedFrameLatency is an exported wrapper for the private method _isLongMCTExpectedFrameLatency.
func (s SignpostFrameLifetimeInterval) IsLongMCTExpectedFrameLatency(mct uint64, latency byte) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_isLongMCT:expectedFrameLatency:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isLongMCT:expectedFrameLatency:"}
		return false, err
	}
	return s._isLongMCTExpectedFrameLatency(mct, latency), nil
}

// CanIsLongMCTExpectedFrameLatency reports whether the receiver responds to the private selector _isLongMCT:expectedFrameLatency:.
func (s SignpostFrameLifetimeInterval) CanIsLongMCTExpectedFrameLatency() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_isLongMCT:expectedFrameLatency:"))
}
func (s SignpostFrameLifetimeInterval) _overrunBeginMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_overrunBeginMCT"))
	return rv
}

// OverrunBeginMCT is an exported wrapper for the private method _overrunBeginMCT.
func (s SignpostFrameLifetimeInterval) OverrunBeginMCT() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_overrunBeginMCT")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_overrunBeginMCT"}
		return 0, err
	}
	return s._overrunBeginMCT(), nil
}

// CanOverrunBeginMCT reports whether the receiver responds to the private selector _overrunBeginMCT.
func (s SignpostFrameLifetimeInterval) CanOverrunBeginMCT() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_overrunBeginMCT"))
}
func (s SignpostFrameLifetimeInterval) InProcessAnimationDisplayTargetMCTForContributingPID(pid objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("inProcessAnimationDisplayTargetMCTForContributingPID:"), pid)
	return rv
}
func (s SignpostFrameLifetimeInterval) IsPotentiallyLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isPotentiallyLong"))
	return rv
}
func (s SignpostFrameLifetimeInterval) OverrunIntervalOfTypeContributingPID(type_ uint64, pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overrunIntervalOfType:contributingPID:"), type_, pid)
	return objectivec.Object{ID: rv}
}
func (s SignpostFrameLifetimeInterval) OverrunIntervalOfTypeOverrunClassMaybeFirstFrameContributingPID(type_ uint64, _class uint64, frame bool, pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("overrunIntervalOfType:overrunClass:maybeFirstFrame:contributingPID:"), type_, _class, frame, pid)
	return objectivec.Object{ID: rv}
}
func (s SignpostFrameLifetimeInterval) PidToContextIDtoContextFrameLifetimeDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pidToContextIDtoContextFrameLifetimeDict"))
	return objectivec.Object{ID: rv}
}
func (s SignpostFrameLifetimeInterval) PreviousFramePresentationMCTForContributingPID(pid objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("previousFramePresentationMCTForContributingPID:"), pid)
	return rv
}
func (s SignpostFrameLifetimeInterval) UpdateIntervalsForPID(pid int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("updateIntervalsForPID:"), pid)
	return objectivec.Object{ID: rv}
}
func (s SignpostFrameLifetimeInterval) InitWithIntervalContextArrayIsLongRenderIntervalGpuIntervalFrameSeedToSkippedRenderIntervals(interval objectivec.IObject, array objectivec.IObject, _long bool, interval2 objectivec.IObject, interval3 objectivec.IObject, intervals objectivec.IObject) SignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[SignpostFrameLifetimeInterval](s.ID, objc.Sel("initWithInterval:contextArray:isLong:renderInterval:gpuInterval:frameSeedToSkippedRenderIntervals:"), interval, array, _long, interval2, interval3, intervals)
	return rv
}
func (s SignpostFrameLifetimeInterval) InitWithIntervalSwapIDSurfaceIDFrameSeedDisplayIDSkipRequestedBufferCountRefreshIntervalPreviousPresentationMCTInProcessTargetMCTContextArrayIsLongRenderIntervalGpuInterval(interval objectivec.IObject, id uint32, id2 uint32, seed uint32, id3 uint32, requested bool, count byte, interval2 uint64, mct uint64, mct2 uint64, array objectivec.IObject, _long bool, interval3 objectivec.IObject, interval4 objectivec.IObject) SignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[SignpostFrameLifetimeInterval](s.ID, objc.Sel("initWithInterval:swapID:surfaceID:frameSeed:displayID:skipRequested:bufferCount:refreshInterval:previousPresentationMCT:inProcessTargetMCT:contextArray:isLong:renderInterval:gpuInterval:"), interval, id, id2, seed, id3, requested, count, interval2, mct, mct2, array, _long, interval3, interval4)
	return rv
}

func (_SignpostFrameLifetimeIntervalClass SignpostFrameLifetimeIntervalClass) _frameSeedForLifetimeIntervalBegin(begin objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostFrameLifetimeIntervalClass.class), objc.Sel("_frameSeedForLifetimeIntervalBegin:"), begin)
	return objectivec.Object{ID: rv}
}

// FrameSeedForLifetimeIntervalBegin is an exported wrapper for the private method _frameSeedForLifetimeIntervalBegin.
func (_SignpostFrameLifetimeIntervalClass SignpostFrameLifetimeIntervalClass) FrameSeedForLifetimeIntervalBegin(begin objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostFrameLifetimeIntervalClass.class), objc.Sel("_frameSeedForLifetimeIntervalBegin:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_frameSeedForLifetimeIntervalBegin:"}
		return nil, err
	}
	return _SignpostFrameLifetimeIntervalClass._frameSeedForLifetimeIntervalBegin(begin), nil
}

// CanFrameSeedForLifetimeIntervalBegin reports whether the receiver responds to the private selector _frameSeedForLifetimeIntervalBegin:.
func (_SignpostFrameLifetimeIntervalClass SignpostFrameLifetimeIntervalClass) CanFrameSeedForLifetimeIntervalBegin() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostFrameLifetimeIntervalClass.class), objc.Sel("_frameSeedForLifetimeIntervalBegin:"))
}

func (s SignpostFrameLifetimeInterval) Commits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("commits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) SetCommits(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCommits:"), value)
}
func (s SignpostFrameLifetimeInterval) UpdateIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("updateIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) SetUpdateIntervals(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUpdateIntervals:"), value)
}
func (s SignpostFrameLifetimeInterval) FrameLatencyInterval() ISignpostFrameLatencyInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameLatencyInterval"))
	return SignpostFrameLatencyIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) SetFrameLatencyInterval(value ISignpostFrameLatencyInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLatencyInterval:"), value)
}
func (s SignpostFrameLifetimeInterval) InProcessAnimationDisplayTargetMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("inProcessAnimationDisplayTargetMCT"))
	return rv
}
func (s SignpostFrameLifetimeInterval) PreviousFrameBufferCount() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("previousFrameBufferCount"))
	return rv
}
func (s SignpostFrameLifetimeInterval) SetPreviousFrameBufferCount(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPreviousFrameBufferCount:"), value)
}
func (s SignpostFrameLifetimeInterval) NextFrameBufferCount() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("nextFrameBufferCount"))
	return rv
}
func (s SignpostFrameLifetimeInterval) SetNextFrameBufferCount(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNextFrameBufferCount:"), value)
}
func (s SignpostFrameLifetimeInterval) IsMaintaningFrameCadanceWithPreviousFrameLifetime() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isMaintaningFrameCadanceWithPreviousFrameLifetime"))
	return rv
}
func (s SignpostFrameLifetimeInterval) SetIsMaintaningFrameCadanceWithPreviousFrameLifetime(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIsMaintaningFrameCadanceWithPreviousFrameLifetime:"), value)
}
func (s SignpostFrameLifetimeInterval) ProcessNameToPidsDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameToPidsDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) SetProcessNameToPidsDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessNameToPidsDict:"), value)
}
func (s SignpostFrameLifetimeInterval) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostFrameLifetimeInterval) SwapID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swapID"))
	return rv
}
func (s SignpostFrameLifetimeInterval) SurfaceID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("surfaceID"))
	return rv
}
func (s SignpostFrameLifetimeInterval) DisplayID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("displayID"))
	return rv
}
func (s SignpostFrameLifetimeInterval) DisplayIDNum() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("displayIDNum"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) DisplayRefreshIntervalDurationMachTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("displayRefreshIntervalDurationMachTime"))
	return rv
}
func (s SignpostFrameLifetimeInterval) BufferCount() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("bufferCount"))
	return rv
}
func (s SignpostFrameLifetimeInterval) FrameStallSkipRequest() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("frameStallSkipRequest"))
	return rv
}
func (s SignpostFrameLifetimeInterval) MissedVBLCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("missedVBLCount"))
	return rv
}
func (s SignpostFrameLifetimeInterval) PreviousFramePresentationMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("previousFramePresentationMCT"))
	return rv
}
func (s SignpostFrameLifetimeInterval) FrameOverrunInterval() ISignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameOverrunInterval"))
	return SignpostFrameOverrunIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) FrameOverrunInactiveDisplayInterval() ISignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameOverrunInactiveDisplayInterval"))
	return SignpostFrameOverrunIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) UserVisibleGlitchInterval() ISignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("userVisibleGlitchInterval"))
	return SignpostFrameOverrunIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) DiscrepancyFrameOverrunInactiveDisplayInterval() ISignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("discrepancyFrameOverrunInactiveDisplayInterval"))
	return SignpostFrameOverrunIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) PreviousFrameOnScreenInterval() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("previousFrameOnScreenInterval"))
	return rv
}
func (s SignpostFrameLifetimeInterval) ContributingPIDs() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributingPIDs"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) HasRenderServerUpdateOnly() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasRenderServerUpdateOnly"))
	return rv
}
func (s SignpostFrameLifetimeInterval) PidToContextInfoArrayDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pidToContextInfoArrayDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) HidLatencyInterval() ISignpostHIDLatencyInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("hidLatencyInterval"))
	return SignpostHIDLatencyIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) RenderInterval() ISignpostRenderServerRenderInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("renderInterval"))
	return SignpostRenderServerRenderIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) GpuInterval() ISignpostGPURenderInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuInterval"))
	return SignpostGPURenderIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) SkippedRenders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("skippedRenders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) LifetimeIsLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("lifetimeIsLong"))
	return rv
}
func (s SignpostFrameLifetimeInterval) HidLatencyIsLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hidLatencyIsLong"))
	return rv
}
func (s SignpostFrameLifetimeInterval) RenderIntervalIsLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("renderIntervalIsLong"))
	return rv
}
func (s SignpostFrameLifetimeInterval) FrameLatencyIsLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("frameLatencyIsLong"))
	return rv
}
func (s SignpostFrameLifetimeInterval) EarliestTimeContextInfo() ISignpostContextInfo {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestTimeContextInfo"))
	return SignpostContextInfoFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) ContextInfoForHIDInput() ISignpostContextInfo {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contextInfoForHIDInput"))
	return SignpostContextInfoFromID(objc.ID(rv))
}
func (s SignpostFrameLifetimeInterval) MayBeFirstFrame() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("mayBeFirstFrame"))
	return rv
}
func (s SignpostFrameLifetimeInterval) PotentiallyLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("potentiallyLong"))
	return rv
}

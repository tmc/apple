// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostIntervalBuilder] class.
var (
	_SignpostIntervalBuilderClass     SignpostIntervalBuilderClass
	_SignpostIntervalBuilderClassOnce sync.Once
)

func getSignpostIntervalBuilderClass() SignpostIntervalBuilderClass {
	_SignpostIntervalBuilderClassOnce.Do(func() {
		_SignpostIntervalBuilderClass = SignpostIntervalBuilderClass{class: objc.GetClass("SignpostIntervalBuilder")}
	})
	return _SignpostIntervalBuilderClass
}

// GetSignpostIntervalBuilderClass returns the class object for SignpostIntervalBuilder.
func GetSignpostIntervalBuilderClass() SignpostIntervalBuilderClass {
	return getSignpostIntervalBuilderClass()
}

type SignpostIntervalBuilderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostIntervalBuilderClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostIntervalBuilderClass) Alloc() SignpostIntervalBuilder {
	rv := objc.SendIfResponds[SignpostIntervalBuilder](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostIntervalBuilder._animationWithBeginEndEvent]
//   - [SignpostIntervalBuilder._cleanupStateForBeginEvent]
//   - [SignpostIntervalBuilder._handleCommonSpecialIntervals]
//   - [SignpostIntervalBuilder._handleMacOsSpecialIntervals]
//   - [SignpostIntervalBuilder._initializeMapsIfNecessary]
//   - [SignpostIntervalBuilder._matchingEventForEventRemoveIfFound]
//   - [SignpostIntervalBuilder._processSkyLightCompositeInterval]
//   - [SignpostIntervalBuilder._splitAnimationWithBeginEventAtEventIntervalBuilderSource]
//   - [SignpostIntervalBuilder._splitAnimationsIfNeededWithEventIntervalBuilderSource]
//   - [SignpostIntervalBuilder._startTrackingAnimationWithBeginEvent]
//   - [SignpostIntervalBuilder._trackBegin]
//   - [SignpostIntervalBuilder.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostIntervalBuilder.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostIntervalBuilder.CaInstrumentationProcessor]
//   - [SignpostIntervalBuilder.CollectPIDToProcessNameForEvent]
//   - [SignpostIntervalBuilder.DoneProcessingWithIntervalBuilderSource]
//   - [SignpostIntervalBuilder.DropAccumulatedState]
//   - [SignpostIntervalBuilder.HasOutstandingAnimations]
//   - [SignpostIntervalBuilder.IsMetadataSubsystemCategory]
//   - [SignpostIntervalBuilder.IsProcessingSplitAnimations]
//   - [SignpostIntervalBuilder.SetIsProcessingSplitAnimations]
//   - [SignpostIntervalBuilder.IsSkyLightCompositeLoopSubsystemCategory]
//   - [SignpostIntervalBuilder.MatchingEventForEventRemoveIfFound]
//   - [SignpostIntervalBuilder.MaximumAnimationIntervalProcessingDuration]
//   - [SignpostIntervalBuilder.SetMaximumAnimationIntervalProcessingDuration]
//   - [SignpostIntervalBuilder.OutstandingAnimationState]
//   - [SignpostIntervalBuilder.SetOutstandingAnimationState]
//   - [SignpostIntervalBuilder.PidToProcessNameDictionary]
//   - [SignpostIntervalBuilder.PreviousMCT]
//   - [SignpostIntervalBuilder.SetPreviousMCT]
//   - [SignpostIntervalBuilder.ProcessBeginEvent]
//   - [SignpostIntervalBuilder.ProcessBeginEventEndEventIntervalBuilderSourceIsAnimation]
//   - [SignpostIntervalBuilder.ProcessBeginEventIntervalBuilderSource]
//   - [SignpostIntervalBuilder.ProcessEmittedEvent]
//   - [SignpostIntervalBuilder.ProcessEmittedEventIntervalBuilderSource]
//   - [SignpostIntervalBuilder.ProcessEndEventIntervalBuilderSourceIsAnimation]
//   - [SignpostIntervalBuilder.ProcesswideDictionary]
//   - [SignpostIntervalBuilder.RunSynchronized]
//   - [SignpostIntervalBuilder.SignpostIsAnimationMetadata]
//   - [SignpostIntervalBuilder.SignpostIsSkyLightCompositeLoop]
//   - [SignpostIntervalBuilder.SkyLightCompositeIntervalIsInFlight]
//   - [SignpostIntervalBuilder.SetSkyLightCompositeIntervalIsInFlight]
//   - [SignpostIntervalBuilder.SystemwideDictionary]
//   - [SignpostIntervalBuilder.ThreadwideDictionary]
//   - [SignpostIntervalBuilder.TimestampIndicatesDeviceReboot]
//   - [SignpostIntervalBuilder.TotalSkyLightCompositeIntervalCount]
//   - [SignpostIntervalBuilder.SetTotalSkyLightCompositeIntervalCount]
type SignpostIntervalBuilder struct {
	objectivec.Object
}

// SignpostIntervalBuilderFromID constructs a [SignpostIntervalBuilder] from an objc.ID.
func SignpostIntervalBuilderFromID(id objc.ID) SignpostIntervalBuilder {
	return SignpostIntervalBuilder{objectivec.Object{ID: id}}
}

// Ensure SignpostIntervalBuilder implements ISignpostIntervalBuilder.
var _ ISignpostIntervalBuilder = SignpostIntervalBuilder{}

// An interface definition for the [SignpostIntervalBuilder] class.
//
// # Methods
//
//   - [ISignpostIntervalBuilder._animationWithBeginEndEvent]
//   - [ISignpostIntervalBuilder._cleanupStateForBeginEvent]
//   - [ISignpostIntervalBuilder._handleCommonSpecialIntervals]
//   - [ISignpostIntervalBuilder._handleMacOsSpecialIntervals]
//   - [ISignpostIntervalBuilder._initializeMapsIfNecessary]
//   - [ISignpostIntervalBuilder._matchingEventForEventRemoveIfFound]
//   - [ISignpostIntervalBuilder._processSkyLightCompositeInterval]
//   - [ISignpostIntervalBuilder._splitAnimationWithBeginEventAtEventIntervalBuilderSource]
//   - [ISignpostIntervalBuilder._splitAnimationsIfNeededWithEventIntervalBuilderSource]
//   - [ISignpostIntervalBuilder._startTrackingAnimationWithBeginEvent]
//   - [ISignpostIntervalBuilder._trackBegin]
//   - [ISignpostIntervalBuilder.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostIntervalBuilder.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostIntervalBuilder.CaInstrumentationProcessor]
//   - [ISignpostIntervalBuilder.CollectPIDToProcessNameForEvent]
//   - [ISignpostIntervalBuilder.DoneProcessingWithIntervalBuilderSource]
//   - [ISignpostIntervalBuilder.DropAccumulatedState]
//   - [ISignpostIntervalBuilder.HasOutstandingAnimations]
//   - [ISignpostIntervalBuilder.IsMetadataSubsystemCategory]
//   - [ISignpostIntervalBuilder.IsProcessingSplitAnimations]
//   - [ISignpostIntervalBuilder.SetIsProcessingSplitAnimations]
//   - [ISignpostIntervalBuilder.IsSkyLightCompositeLoopSubsystemCategory]
//   - [ISignpostIntervalBuilder.MatchingEventForEventRemoveIfFound]
//   - [ISignpostIntervalBuilder.MaximumAnimationIntervalProcessingDuration]
//   - [ISignpostIntervalBuilder.SetMaximumAnimationIntervalProcessingDuration]
//   - [ISignpostIntervalBuilder.OutstandingAnimationState]
//   - [ISignpostIntervalBuilder.SetOutstandingAnimationState]
//   - [ISignpostIntervalBuilder.PidToProcessNameDictionary]
//   - [ISignpostIntervalBuilder.PreviousMCT]
//   - [ISignpostIntervalBuilder.SetPreviousMCT]
//   - [ISignpostIntervalBuilder.ProcessBeginEvent]
//   - [ISignpostIntervalBuilder.ProcessBeginEventEndEventIntervalBuilderSourceIsAnimation]
//   - [ISignpostIntervalBuilder.ProcessBeginEventIntervalBuilderSource]
//   - [ISignpostIntervalBuilder.ProcessEmittedEvent]
//   - [ISignpostIntervalBuilder.ProcessEmittedEventIntervalBuilderSource]
//   - [ISignpostIntervalBuilder.ProcessEndEventIntervalBuilderSourceIsAnimation]
//   - [ISignpostIntervalBuilder.ProcesswideDictionary]
//   - [ISignpostIntervalBuilder.RunSynchronized]
//   - [ISignpostIntervalBuilder.SignpostIsAnimationMetadata]
//   - [ISignpostIntervalBuilder.SignpostIsSkyLightCompositeLoop]
//   - [ISignpostIntervalBuilder.SkyLightCompositeIntervalIsInFlight]
//   - [ISignpostIntervalBuilder.SetSkyLightCompositeIntervalIsInFlight]
//   - [ISignpostIntervalBuilder.SystemwideDictionary]
//   - [ISignpostIntervalBuilder.ThreadwideDictionary]
//   - [ISignpostIntervalBuilder.TimestampIndicatesDeviceReboot]
//   - [ISignpostIntervalBuilder.TotalSkyLightCompositeIntervalCount]
//   - [ISignpostIntervalBuilder.SetTotalSkyLightCompositeIntervalCount]
type ISignpostIntervalBuilder interface {
	objectivec.IObject

	// Topic: Methods

	_animationWithBeginEndEvent(begin objectivec.IObject, event objectivec.IObject) objectivec.IObject
	_cleanupStateForBeginEvent(event objectivec.IObject)
	_handleCommonSpecialIntervals(intervals objectivec.IObject) bool
	_handleMacOsSpecialIntervals(intervals objectivec.IObject) bool
	_initializeMapsIfNecessary()
	_matchingEventForEventRemoveIfFound(event objectivec.IObject, found bool) objectivec.IObject
	_processSkyLightCompositeInterval(interval objectivec.IObject)
	_splitAnimationWithBeginEventAtEventIntervalBuilderSource(event objectivec.IObject, event2 objectivec.IObject, source objectivec.IObject)
	_splitAnimationsIfNeededWithEventIntervalBuilderSource(event objectivec.IObject, source objectivec.IObject)
	_startTrackingAnimationWithBeginEvent(event objectivec.IObject)
	_trackBegin(begin objectivec.IObject) bool
	BuildSkyLightAnimationCompositeIntervalTimelines() bool
	SetBuildSkyLightAnimationCompositeIntervalTimelines(value bool)
	CaInstrumentationProcessor() ISignpostCAInstrumentationProcessor
	CollectPIDToProcessNameForEvent(event objectivec.IObject)
	DoneProcessingWithIntervalBuilderSource(source objectivec.IObject) objectivec.IObject
	DropAccumulatedState()
	HasOutstandingAnimations() bool
	IsMetadataSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool
	IsProcessingSplitAnimations() bool
	SetIsProcessingSplitAnimations(value bool)
	IsSkyLightCompositeLoopSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool
	MatchingEventForEventRemoveIfFound(event objectivec.IObject, found bool) objectivec.IObject
	MaximumAnimationIntervalProcessingDuration() float64
	SetMaximumAnimationIntervalProcessingDuration(value float64)
	OutstandingAnimationState() foundation.NSMapTable
	SetOutstandingAnimationState(value foundation.NSMapTable)
	PidToProcessNameDictionary() foundation.INSDictionary
	PreviousMCT() uint64
	SetPreviousMCT(value uint64)
	ProcessBeginEvent(event objectivec.IObject) bool
	ProcessBeginEventEndEventIntervalBuilderSourceIsAnimation(event objectivec.IObject, event2 objectivec.IObject, source objectivec.IObject, animation *bool) objectivec.IObject
	ProcessBeginEventIntervalBuilderSource(event objectivec.IObject, source objectivec.IObject) bool
	ProcessEmittedEvent(event objectivec.IObject)
	ProcessEmittedEventIntervalBuilderSource(event objectivec.IObject, source objectivec.IObject)
	ProcessEndEventIntervalBuilderSourceIsAnimation(event objectivec.IObject, source objectivec.IObject, animation *bool) objectivec.IObject
	ProcesswideDictionary() foundation.INSDictionary
	RunSynchronized(synchronized VoidHandler)
	SignpostIsAnimationMetadata(metadata objectivec.IObject) bool
	SignpostIsSkyLightCompositeLoop(loop objectivec.IObject) bool
	SkyLightCompositeIntervalIsInFlight() bool
	SetSkyLightCompositeIntervalIsInFlight(value bool)
	SystemwideDictionary() foundation.INSDictionary
	ThreadwideDictionary() foundation.INSDictionary
	TimestampIndicatesDeviceReboot(reboot uint64) bool
	TotalSkyLightCompositeIntervalCount() uint64
	SetTotalSkyLightCompositeIntervalCount(value uint64)
}

// Init initializes the instance.
func (s SignpostIntervalBuilder) Init() SignpostIntervalBuilder {
	rv := objc.SendIfResponds[SignpostIntervalBuilder](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostIntervalBuilder) Autorelease() SignpostIntervalBuilder {
	rv := objc.SendIfResponds[SignpostIntervalBuilder](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostIntervalBuilder creates a new SignpostIntervalBuilder instance.
func NewSignpostIntervalBuilder() SignpostIntervalBuilder {
	class := getSignpostIntervalBuilderClass()
	rv := objc.SendIfResponds[SignpostIntervalBuilder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostIntervalBuilder) _animationWithBeginEndEvent(begin objectivec.IObject, event objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_animationWithBegin:endEvent:"), begin, event)
	return objectivec.Object{ID: rv}
}

// AnimationWithBeginEndEvent is an exported wrapper for the private method _animationWithBeginEndEvent.
func (s SignpostIntervalBuilder) AnimationWithBeginEndEvent(begin objectivec.IObject, event objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_animationWithBegin:endEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_animationWithBegin:endEvent:"}
		return nil, err
	}
	return s._animationWithBeginEndEvent(begin, event), nil
}

// CanAnimationWithBeginEndEvent reports whether the receiver responds to the private selector _animationWithBegin:endEvent:.
func (s SignpostIntervalBuilder) CanAnimationWithBeginEndEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_animationWithBegin:endEvent:"))
}
func (s SignpostIntervalBuilder) _cleanupStateForBeginEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_cleanupStateForBeginEvent:"), event)
}

// CleanupStateForBeginEvent is an exported wrapper for the private method _cleanupStateForBeginEvent.
func (s SignpostIntervalBuilder) CleanupStateForBeginEvent(event objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_cleanupStateForBeginEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cleanupStateForBeginEvent:"}
		return err
	}
	s._cleanupStateForBeginEvent(event)
	return nil
}

// CanCleanupStateForBeginEvent reports whether the receiver responds to the private selector _cleanupStateForBeginEvent:.
func (s SignpostIntervalBuilder) CanCleanupStateForBeginEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_cleanupStateForBeginEvent:"))
}
func (s SignpostIntervalBuilder) _handleCommonSpecialIntervals(intervals objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_handleCommonSpecialIntervals:"), intervals)
	return rv
}

// HandleCommonSpecialIntervals is an exported wrapper for the private method _handleCommonSpecialIntervals.
func (s SignpostIntervalBuilder) HandleCommonSpecialIntervals(intervals objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleCommonSpecialIntervals:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleCommonSpecialIntervals:"}
		return false, err
	}
	return s._handleCommonSpecialIntervals(intervals), nil
}

// CanHandleCommonSpecialIntervals reports whether the receiver responds to the private selector _handleCommonSpecialIntervals:.
func (s SignpostIntervalBuilder) CanHandleCommonSpecialIntervals() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleCommonSpecialIntervals:"))
}
func (s SignpostIntervalBuilder) _handleMacOsSpecialIntervals(intervals objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_handleMacOsSpecialIntervals:"), intervals)
	return rv
}

// HandleMacOsSpecialIntervals is an exported wrapper for the private method _handleMacOsSpecialIntervals.
func (s SignpostIntervalBuilder) HandleMacOsSpecialIntervals(intervals objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleMacOsSpecialIntervals:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleMacOsSpecialIntervals:"}
		return false, err
	}
	return s._handleMacOsSpecialIntervals(intervals), nil
}

// CanHandleMacOsSpecialIntervals reports whether the receiver responds to the private selector _handleMacOsSpecialIntervals:.
func (s SignpostIntervalBuilder) CanHandleMacOsSpecialIntervals() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleMacOsSpecialIntervals:"))
}
func (s SignpostIntervalBuilder) _initializeMapsIfNecessary() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_initializeMapsIfNecessary"))
}

// InitializeMapsIfNecessary is an exported wrapper for the private method _initializeMapsIfNecessary.
func (s SignpostIntervalBuilder) InitializeMapsIfNecessary() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initializeMapsIfNecessary")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeMapsIfNecessary"}
		return err
	}
	s._initializeMapsIfNecessary()
	return nil
}

// CanInitializeMapsIfNecessary reports whether the receiver responds to the private selector _initializeMapsIfNecessary.
func (s SignpostIntervalBuilder) CanInitializeMapsIfNecessary() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initializeMapsIfNecessary"))
}
func (s SignpostIntervalBuilder) _matchingEventForEventRemoveIfFound(event objectivec.IObject, found bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_matchingEventForEvent:removeIfFound:"), event, found)
	return objectivec.Object{ID: rv}
}
func (s SignpostIntervalBuilder) _processSkyLightCompositeInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processSkyLightCompositeInterval:"), interval)
}

// ProcessSkyLightCompositeInterval is an exported wrapper for the private method _processSkyLightCompositeInterval.
func (s SignpostIntervalBuilder) ProcessSkyLightCompositeInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processSkyLightCompositeInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processSkyLightCompositeInterval:"}
		return err
	}
	s._processSkyLightCompositeInterval(interval)
	return nil
}

// CanProcessSkyLightCompositeInterval reports whether the receiver responds to the private selector _processSkyLightCompositeInterval:.
func (s SignpostIntervalBuilder) CanProcessSkyLightCompositeInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processSkyLightCompositeInterval:"))
}
func (s SignpostIntervalBuilder) _splitAnimationWithBeginEventAtEventIntervalBuilderSource(event objectivec.IObject, event2 objectivec.IObject, source objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_splitAnimationWithBeginEvent:atEvent:intervalBuilderSource:"), event, event2, source)
}

// SplitAnimationWithBeginEventAtEventIntervalBuilderSource is an exported wrapper for the private method _splitAnimationWithBeginEventAtEventIntervalBuilderSource.
func (s SignpostIntervalBuilder) SplitAnimationWithBeginEventAtEventIntervalBuilderSource(event objectivec.IObject, event2 objectivec.IObject, source objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_splitAnimationWithBeginEvent:atEvent:intervalBuilderSource:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_splitAnimationWithBeginEvent:atEvent:intervalBuilderSource:"}
		return err
	}
	s._splitAnimationWithBeginEventAtEventIntervalBuilderSource(event, event2, source)
	return nil
}

// CanSplitAnimationWithBeginEventAtEventIntervalBuilderSource reports whether the receiver responds to the private selector _splitAnimationWithBeginEvent:atEvent:intervalBuilderSource:.
func (s SignpostIntervalBuilder) CanSplitAnimationWithBeginEventAtEventIntervalBuilderSource() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_splitAnimationWithBeginEvent:atEvent:intervalBuilderSource:"))
}
func (s SignpostIntervalBuilder) _splitAnimationsIfNeededWithEventIntervalBuilderSource(event objectivec.IObject, source objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_splitAnimationsIfNeededWithEvent:intervalBuilderSource:"), event, source)
}

// SplitAnimationsIfNeededWithEventIntervalBuilderSource is an exported wrapper for the private method _splitAnimationsIfNeededWithEventIntervalBuilderSource.
func (s SignpostIntervalBuilder) SplitAnimationsIfNeededWithEventIntervalBuilderSource(event objectivec.IObject, source objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_splitAnimationsIfNeededWithEvent:intervalBuilderSource:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_splitAnimationsIfNeededWithEvent:intervalBuilderSource:"}
		return err
	}
	s._splitAnimationsIfNeededWithEventIntervalBuilderSource(event, source)
	return nil
}

// CanSplitAnimationsIfNeededWithEventIntervalBuilderSource reports whether the receiver responds to the private selector _splitAnimationsIfNeededWithEvent:intervalBuilderSource:.
func (s SignpostIntervalBuilder) CanSplitAnimationsIfNeededWithEventIntervalBuilderSource() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_splitAnimationsIfNeededWithEvent:intervalBuilderSource:"))
}
func (s SignpostIntervalBuilder) _startTrackingAnimationWithBeginEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_startTrackingAnimationWithBeginEvent:"), event)
}

// StartTrackingAnimationWithBeginEvent is an exported wrapper for the private method _startTrackingAnimationWithBeginEvent.
func (s SignpostIntervalBuilder) StartTrackingAnimationWithBeginEvent(event objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_startTrackingAnimationWithBeginEvent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_startTrackingAnimationWithBeginEvent:"}
		return err
	}
	s._startTrackingAnimationWithBeginEvent(event)
	return nil
}

// CanStartTrackingAnimationWithBeginEvent reports whether the receiver responds to the private selector _startTrackingAnimationWithBeginEvent:.
func (s SignpostIntervalBuilder) CanStartTrackingAnimationWithBeginEvent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_startTrackingAnimationWithBeginEvent:"))
}
func (s SignpostIntervalBuilder) _trackBegin(begin objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_trackBegin:"), begin)
	return rv
}

// TrackBegin is an exported wrapper for the private method _trackBegin.
func (s SignpostIntervalBuilder) TrackBegin(begin objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_trackBegin:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_trackBegin:"}
		return false, err
	}
	return s._trackBegin(begin), nil
}

// CanTrackBegin reports whether the receiver responds to the private selector _trackBegin:.
func (s SignpostIntervalBuilder) CanTrackBegin() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_trackBegin:"))
}
func (s SignpostIntervalBuilder) CollectPIDToProcessNameForEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("collectPIDToProcessNameForEvent:"), event)
}
func (s SignpostIntervalBuilder) DoneProcessingWithIntervalBuilderSource(source objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("doneProcessingWithIntervalBuilderSource:"), source)
	return objectivec.Object{ID: rv}
}
func (s SignpostIntervalBuilder) DropAccumulatedState() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("dropAccumulatedState"))
}
func (s SignpostIntervalBuilder) IsMetadataSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isMetadataSubsystem:category:"), subsystem, category)
	return rv
}
func (s SignpostIntervalBuilder) IsSkyLightCompositeLoopSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isSkyLightCompositeLoopSubsystem:category:"), subsystem, category)
	return rv
}
func (s SignpostIntervalBuilder) MatchingEventForEventRemoveIfFound(event objectivec.IObject, found bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("matchingEventForEvent:removeIfFound:"), event, found)
	return objectivec.Object{ID: rv}
}
func (s SignpostIntervalBuilder) ProcessBeginEvent(event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processBeginEvent:"), event)
	return rv
}
func (s SignpostIntervalBuilder) ProcessBeginEventEndEventIntervalBuilderSourceIsAnimation(event objectivec.IObject, event2 objectivec.IObject, source objectivec.IObject, animation *bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processBeginEvent:endEvent:intervalBuilderSource:isAnimation:"), event, event2, source, animation)
	return objectivec.Object{ID: rv}
}
func (s SignpostIntervalBuilder) ProcessBeginEventIntervalBuilderSource(event objectivec.IObject, source objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processBeginEvent:intervalBuilderSource:"), event, source)
	return rv
}
func (s SignpostIntervalBuilder) ProcessEmittedEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("processEmittedEvent:"), event)
}
func (s SignpostIntervalBuilder) ProcessEmittedEventIntervalBuilderSource(event objectivec.IObject, source objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("processEmittedEvent:intervalBuilderSource:"), event, source)
}
func (s SignpostIntervalBuilder) ProcessEndEventIntervalBuilderSourceIsAnimation(event objectivec.IObject, source objectivec.IObject, animation *bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processEndEvent:intervalBuilderSource:isAnimation:"), event, source, animation)
	return objectivec.Object{ID: rv}
}
func (s SignpostIntervalBuilder) RunSynchronized(synchronized VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(synchronized)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("runSynchronized:"), _block0)
}
func (s SignpostIntervalBuilder) SignpostIsAnimationMetadata(metadata objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("signpostIsAnimationMetadata:"), metadata)
	return rv
}
func (s SignpostIntervalBuilder) SignpostIsSkyLightCompositeLoop(loop objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("signpostIsSkyLightCompositeLoop:"), loop)
	return rv
}
func (s SignpostIntervalBuilder) TimestampIndicatesDeviceReboot(reboot uint64) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("timestampIndicatesDeviceReboot:"), reboot)
	return rv
}

func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) _filterPassesRequiredSCForFramerateIncludeMetalPlatform(framerate objectivec.IObject, metal bool, platform uint64) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_filterPassesRequiredSCForFramerate:includeMetal:platform:"), framerate, metal, platform)
	return rv
}

// FilterPassesRequiredSCForFramerateIncludeMetalPlatform is an exported wrapper for the private method _filterPassesRequiredSCForFramerateIncludeMetalPlatform.
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) FilterPassesRequiredSCForFramerateIncludeMetalPlatform(framerate objectivec.IObject, metal bool, platform uint64) (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_filterPassesRequiredSCForFramerate:includeMetal:platform:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_filterPassesRequiredSCForFramerate:includeMetal:platform:"}
		return false, err
	}
	return _SignpostIntervalBuilderClass._filterPassesRequiredSCForFramerateIncludeMetalPlatform(framerate, metal, platform), nil
}

// CanFilterPassesRequiredSCForFramerateIncludeMetalPlatform reports whether the receiver responds to the private selector _filterPassesRequiredSCForFramerate:includeMetal:platform:.
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) CanFilterPassesRequiredSCForFramerateIncludeMetalPlatform() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_filterPassesRequiredSCForFramerate:includeMetal:platform:"))
}
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) _framerateCalculationAllowlistPlatform(allowlist bool, platform uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_framerateCalculationAllowlist:platform:"), allowlist, platform)
	return objectivec.Object{ID: rv}
}

// FramerateCalculationAllowlistPlatform is an exported wrapper for the private method _framerateCalculationAllowlistPlatform.
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) FramerateCalculationAllowlistPlatform(allowlist bool, platform uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_framerateCalculationAllowlist:platform:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_framerateCalculationAllowlist:platform:"}
		return nil, err
	}
	return _SignpostIntervalBuilderClass._framerateCalculationAllowlistPlatform(allowlist, platform), nil
}

// CanFramerateCalculationAllowlistPlatform reports whether the receiver responds to the private selector _framerateCalculationAllowlist:platform:.
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) CanFramerateCalculationAllowlistPlatform() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_framerateCalculationAllowlist:platform:"))
}
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) _metalCalculationAllowlist() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_metalCalculationAllowlist"))
	return objectivec.Object{ID: rv}
}

// MetalCalculationAllowlist is an exported wrapper for the private method _metalCalculationAllowlist.
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) MetalCalculationAllowlist() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_metalCalculationAllowlist")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_metalCalculationAllowlist"}
		return nil, err
	}
	return _SignpostIntervalBuilderClass._metalCalculationAllowlist(), nil
}

// CanMetalCalculationAllowlist reports whether the receiver responds to the private selector _metalCalculationAllowlist.
func (_SignpostIntervalBuilderClass SignpostIntervalBuilderClass) CanMetalCalculationAllowlist() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostIntervalBuilderClass.class), objc.Sel("_metalCalculationAllowlist"))
}

func (s SignpostIntervalBuilder) BuildSkyLightAnimationCompositeIntervalTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("buildSkyLightAnimationCompositeIntervalTimelines"))
	return rv
}
func (s SignpostIntervalBuilder) SetBuildSkyLightAnimationCompositeIntervalTimelines(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBuildSkyLightAnimationCompositeIntervalTimelines:"), value)
}
func (s SignpostIntervalBuilder) CaInstrumentationProcessor() ISignpostCAInstrumentationProcessor {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("caInstrumentationProcessor"))
	return SignpostCAInstrumentationProcessorFromID(objc.ID(rv))
}
func (s SignpostIntervalBuilder) HasOutstandingAnimations() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasOutstandingAnimations"))
	return rv
}
func (s SignpostIntervalBuilder) IsProcessingSplitAnimations() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isProcessingSplitAnimations"))
	return rv
}
func (s SignpostIntervalBuilder) SetIsProcessingSplitAnimations(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIsProcessingSplitAnimations:"), value)
}
func (s SignpostIntervalBuilder) MaximumAnimationIntervalProcessingDuration() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("maximumAnimationIntervalProcessingDuration"))
	return rv
}
func (s SignpostIntervalBuilder) SetMaximumAnimationIntervalProcessingDuration(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMaximumAnimationIntervalProcessingDuration:"), value)
}
func (s SignpostIntervalBuilder) OutstandingAnimationState() foundation.NSMapTable {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("outstandingAnimationState"))
	return foundation.NSMapTableFromID(objc.ID(rv))
}
func (s SignpostIntervalBuilder) SetOutstandingAnimationState(value foundation.NSMapTable) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOutstandingAnimationState:"), value)
}
func (s SignpostIntervalBuilder) PidToProcessNameDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pidToProcessNameDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostIntervalBuilder) PreviousMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("previousMCT"))
	return rv
}
func (s SignpostIntervalBuilder) SetPreviousMCT(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPreviousMCT:"), value)
}
func (s SignpostIntervalBuilder) ProcesswideDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processwideDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostIntervalBuilder) SkyLightCompositeIntervalIsInFlight() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("skyLightCompositeIntervalIsInFlight"))
	return rv
}
func (s SignpostIntervalBuilder) SetSkyLightCompositeIntervalIsInFlight(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSkyLightCompositeIntervalIsInFlight:"), value)
}
func (s SignpostIntervalBuilder) SystemwideDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("systemwideDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostIntervalBuilder) ThreadwideDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("threadwideDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostIntervalBuilder) TotalSkyLightCompositeIntervalCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("totalSkyLightCompositeIntervalCount"))
	return rv
}
func (s SignpostIntervalBuilder) SetTotalSkyLightCompositeIntervalCount(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTotalSkyLightCompositeIntervalCount:"), value)
}

// RunSynchronizedSync is a synchronous wrapper around [SignpostIntervalBuilder.RunSynchronized].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostIntervalBuilder) RunSynchronizedSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.RunSynchronized(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

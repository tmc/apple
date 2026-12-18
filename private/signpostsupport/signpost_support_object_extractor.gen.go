// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportObjectExtractor] class.
var (
	_SignpostSupportObjectExtractorClass     SignpostSupportObjectExtractorClass
	_SignpostSupportObjectExtractorClassOnce sync.Once
)

func getSignpostSupportObjectExtractorClass() SignpostSupportObjectExtractorClass {
	_SignpostSupportObjectExtractorClassOnce.Do(func() {
		_SignpostSupportObjectExtractorClass = SignpostSupportObjectExtractorClass{class: objc.GetClass("SignpostSupportObjectExtractor")}
	})
	return _SignpostSupportObjectExtractorClass
}

// GetSignpostSupportObjectExtractorClass returns the class object for SignpostSupportObjectExtractor.
func GetSignpostSupportObjectExtractorClass() SignpostSupportObjectExtractorClass {
	return getSignpostSupportObjectExtractorClass()
}

type SignpostSupportObjectExtractorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportObjectExtractorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportObjectExtractorClass) Alloc() SignpostSupportObjectExtractor {
	rv := objc.SendIfResponds[SignpostSupportObjectExtractor](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportObjectExtractor._calculateLoggingSupportStreamPredicateFromFilters]
//   - [SignpostSupportObjectExtractor._calculateRawFilterPredicate]
//   - [SignpostSupportObjectExtractor._checkProcessingConfiguration]
//   - [SignpostSupportObjectExtractor._eventPassesFilters]
//   - [SignpostSupportObjectExtractor._eventPassesWithPidUniquePidProcessNameSubsystemCategory]
//   - [SignpostSupportObjectExtractor._generateIntervalFromEndShouldReport]
//   - [SignpostSupportObjectExtractor._hasExplicitSignpostProcessingBlock]
//   - [SignpostSupportObjectExtractor._hasNonObjectFilters]
//   - [SignpostSupportObjectExtractor._hasNonPredicateFirstPassFilter]
//   - [SignpostSupportObjectExtractor._hasNonReportedStateBlocks]
//   - [SignpostSupportObjectExtractor._hasOnlyReportedStateBlocks]
//   - [SignpostSupportObjectExtractor._hasProcessingBlock]
//   - [SignpostSupportObjectExtractor._hasReportedStateBlocks]
//   - [SignpostSupportObjectExtractor._hasSignpostDependentProcessingBlock]
//   - [SignpostSupportObjectExtractor._hasSupportedFilterConfiguration]
//   - [SignpostSupportObjectExtractor._isTrackingIntervals]
//   - [SignpostSupportObjectExtractor._liveStream]
//   - [SignpostSupportObjectExtractor.Set_liveStream]
//   - [SignpostSupportObjectExtractor._needsFrameratePredicate]
//   - [SignpostSupportObjectExtractor._notificationTimeout]
//   - [SignpostSupportObjectExtractor.Set_notificationTimeout]
//   - [SignpostSupportObjectExtractor._processInternalSignpostEventShouldReport]
//   - [SignpostSupportObjectExtractor._processSignpostEventShouldReport]
//   - [SignpostSupportObjectExtractor._processSignpostSupportLogMessage]
//   - [SignpostSupportObjectExtractor._processingCompleted]
//   - [SignpostSupportObjectExtractor._shouldProcessEventShouldReport]
//   - [SignpostSupportObjectExtractor._shouldStopProcessing]
//   - [SignpostSupportObjectExtractor.Set_shouldStopProcessing]
//   - [SignpostSupportObjectExtractor._startDeserializationProcessing]
//   - [SignpostSupportObjectExtractor.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostSupportObjectExtractor.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostSupportObjectExtractor.CachedTimebaseRatio]
//   - [SignpostSupportObjectExtractor.SetCachedTimebaseRatio]
//   - [SignpostSupportObjectExtractor.CompletionSemaphore]
//   - [SignpostSupportObjectExtractor.CurrentBootUUID]
//   - [SignpostSupportObjectExtractor.SetCurrentBootUUID]
//   - [SignpostSupportObjectExtractor.DidComplete]
//   - [SignpostSupportObjectExtractor.SetDidComplete]
//   - [SignpostSupportObjectExtractor.DisableGeneratorProcessing]
//   - [SignpostSupportObjectExtractor.SetDisableGeneratorProcessing]
//   - [SignpostSupportObjectExtractor.FilterPredicate]
//   - [SignpostSupportObjectExtractor.SetFilterPredicate]
//   - [SignpostSupportObjectExtractor.FilterPredicateString]
//   - [SignpostSupportObjectExtractor.SetFilterPredicateString]
//   - [SignpostSupportObjectExtractor.FinishProcessingSerializedData]
//   - [SignpostSupportObjectExtractor.FullFilterPredicate]
//   - [SignpostSupportObjectExtractor.SetFullFilterPredicate]
//   - [SignpostSupportObjectExtractor.ImplicitFilterPredicate]
//   - [SignpostSupportObjectExtractor.SetImplicitFilterPredicate]
//   - [SignpostSupportObjectExtractor.IncludeMetalAnalysis]
//   - [SignpostSupportObjectExtractor.SetIncludeMetalAnalysis]
//   - [SignpostSupportObjectExtractor.IntervalBuilder]
//   - [SignpostSupportObjectExtractor.LastKnownDate]
//   - [SignpostSupportObjectExtractor.SetLastKnownDate]
//   - [SignpostSupportObjectExtractor.LastKnownMCT]
//   - [SignpostSupportObjectExtractor.SetLastKnownMCT]
//   - [SignpostSupportObjectExtractor.MonitorStateHeartbeats]
//   - [SignpostSupportObjectExtractor.SetMonitorStateHeartbeats]
//   - [SignpostSupportObjectExtractor.NotificationProcessingQueue]
//   - [SignpostSupportObjectExtractor.SetNotificationProcessingQueue]
//   - [SignpostSupportObjectExtractor.ObjectFilter]
//   - [SignpostSupportObjectExtractor.SetObjectFilter]
//   - [SignpostSupportObjectExtractor.PidFilter]
//   - [SignpostSupportObjectExtractor.SetPidFilter]
//   - [SignpostSupportObjectExtractor.ProcessIntervalIsAnimation]
//   - [SignpostSupportObjectExtractor.ProcessNameFilter]
//   - [SignpostSupportObjectExtractor.SetProcessNameFilter]
//   - [SignpostSupportObjectExtractor.ProcessSerializedObjectsFromDataErrorOut]
//   - [SignpostSupportObjectExtractor.ProcessSerializedObjectsFromSignpostFileErrorOut]
//   - [SignpostSupportObjectExtractor.ProcessSynthesizedIntervalSplitEvent]
//   - [SignpostSupportObjectExtractor.ProcessedEventCount]
//   - [SignpostSupportObjectExtractor.SetProcessedEventCount]
//   - [SignpostSupportObjectExtractor.RawFilterPredicate]
//   - [SignpostSupportObjectExtractor.SetRawFilterPredicate]
//   - [SignpostSupportObjectExtractor.ReportedStateProcessor]
//   - [SignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [SignpostSupportObjectExtractor.SetRateLimitWindowEndBlock]
//   - [SignpostSupportObjectExtractor.SetRateLimitWindowStartBlock]
//   - [SignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetStateHeartbeatBlock]
//   - [SignpostSupportObjectExtractor.SetStateTransitionBlock]
//   - [SignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetVolatileUpdateBlock]
//   - [SignpostSupportObjectExtractor.Set_intervalEndHandler]
//   - [SignpostSupportObjectExtractor.Set_stopProcessingBlock]
//   - [SignpostSupportObjectExtractor.ShouldComposeMetadataString]
//   - [SignpostSupportObjectExtractor.SetShouldComposeMetadataString]
//   - [SignpostSupportObjectExtractor.SkipAnimationStateTrackingOptimization]
//   - [SignpostSupportObjectExtractor.SetSkipAnimationStateTrackingOptimization]
//   - [SignpostSupportObjectExtractor.StopProcessing]
//   - [SignpostSupportObjectExtractor.SubsystemCategoryFilter]
//   - [SignpostSupportObjectExtractor.SetSubsystemCategoryFilter]
//   - [SignpostSupportObjectExtractor.SyncSem]
//   - [SignpostSupportObjectExtractor.TargetPlatform]
//   - [SignpostSupportObjectExtractor.SetTargetPlatform]
//   - [SignpostSupportObjectExtractor.TranslatedClientDerivedFilterPredicate]
//   - [SignpostSupportObjectExtractor.SetTranslatedClientDerivedFilterPredicate]
//   - [SignpostSupportObjectExtractor.UniquePidFilter]
//   - [SignpostSupportObjectExtractor.SetUniquePidFilter]
//   - [SignpostSupportObjectExtractor.UnprocessedClientDerivedFilterPredicate]
//   - [SignpostSupportObjectExtractor.SetUnprocessedClientDerivedFilterPredicate]
//   - [SignpostSupportObjectExtractor.DebugDescription]
//   - [SignpostSupportObjectExtractor.Description]
//   - [SignpostSupportObjectExtractor.Hash]
//   - [SignpostSupportObjectExtractor.Superclass]
type SignpostSupportObjectExtractor struct {
	objectivec.Object
}

// SignpostSupportObjectExtractorFromID constructs a [SignpostSupportObjectExtractor] from an objc.ID.
func SignpostSupportObjectExtractorFromID(id objc.ID) SignpostSupportObjectExtractor {
	return SignpostSupportObjectExtractor{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportObjectExtractor implements ISignpostSupportObjectExtractor.
var _ ISignpostSupportObjectExtractor = SignpostSupportObjectExtractor{}

// An interface definition for the [SignpostSupportObjectExtractor] class.
//
// # Methods
//
//   - [ISignpostSupportObjectExtractor._calculateLoggingSupportStreamPredicateFromFilters]
//   - [ISignpostSupportObjectExtractor._calculateRawFilterPredicate]
//   - [ISignpostSupportObjectExtractor._checkProcessingConfiguration]
//   - [ISignpostSupportObjectExtractor._eventPassesFilters]
//   - [ISignpostSupportObjectExtractor._eventPassesWithPidUniquePidProcessNameSubsystemCategory]
//   - [ISignpostSupportObjectExtractor._generateIntervalFromEndShouldReport]
//   - [ISignpostSupportObjectExtractor._hasExplicitSignpostProcessingBlock]
//   - [ISignpostSupportObjectExtractor._hasNonObjectFilters]
//   - [ISignpostSupportObjectExtractor._hasNonPredicateFirstPassFilter]
//   - [ISignpostSupportObjectExtractor._hasNonReportedStateBlocks]
//   - [ISignpostSupportObjectExtractor._hasOnlyReportedStateBlocks]
//   - [ISignpostSupportObjectExtractor._hasProcessingBlock]
//   - [ISignpostSupportObjectExtractor._hasReportedStateBlocks]
//   - [ISignpostSupportObjectExtractor._hasSignpostDependentProcessingBlock]
//   - [ISignpostSupportObjectExtractor._hasSupportedFilterConfiguration]
//   - [ISignpostSupportObjectExtractor._isTrackingIntervals]
//   - [ISignpostSupportObjectExtractor._liveStream]
//   - [ISignpostSupportObjectExtractor.Set_liveStream]
//   - [ISignpostSupportObjectExtractor._needsFrameratePredicate]
//   - [ISignpostSupportObjectExtractor._notificationTimeout]
//   - [ISignpostSupportObjectExtractor.Set_notificationTimeout]
//   - [ISignpostSupportObjectExtractor._processInternalSignpostEventShouldReport]
//   - [ISignpostSupportObjectExtractor._processSignpostEventShouldReport]
//   - [ISignpostSupportObjectExtractor._processSignpostSupportLogMessage]
//   - [ISignpostSupportObjectExtractor._processingCompleted]
//   - [ISignpostSupportObjectExtractor._shouldProcessEventShouldReport]
//   - [ISignpostSupportObjectExtractor._shouldStopProcessing]
//   - [ISignpostSupportObjectExtractor.Set_shouldStopProcessing]
//   - [ISignpostSupportObjectExtractor._startDeserializationProcessing]
//   - [ISignpostSupportObjectExtractor.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostSupportObjectExtractor.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostSupportObjectExtractor.CachedTimebaseRatio]
//   - [ISignpostSupportObjectExtractor.SetCachedTimebaseRatio]
//   - [ISignpostSupportObjectExtractor.CompletionSemaphore]
//   - [ISignpostSupportObjectExtractor.CurrentBootUUID]
//   - [ISignpostSupportObjectExtractor.SetCurrentBootUUID]
//   - [ISignpostSupportObjectExtractor.DidComplete]
//   - [ISignpostSupportObjectExtractor.SetDidComplete]
//   - [ISignpostSupportObjectExtractor.DisableGeneratorProcessing]
//   - [ISignpostSupportObjectExtractor.SetDisableGeneratorProcessing]
//   - [ISignpostSupportObjectExtractor.FilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetFilterPredicate]
//   - [ISignpostSupportObjectExtractor.FilterPredicateString]
//   - [ISignpostSupportObjectExtractor.SetFilterPredicateString]
//   - [ISignpostSupportObjectExtractor.FinishProcessingSerializedData]
//   - [ISignpostSupportObjectExtractor.FullFilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetFullFilterPredicate]
//   - [ISignpostSupportObjectExtractor.ImplicitFilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetImplicitFilterPredicate]
//   - [ISignpostSupportObjectExtractor.IncludeMetalAnalysis]
//   - [ISignpostSupportObjectExtractor.SetIncludeMetalAnalysis]
//   - [ISignpostSupportObjectExtractor.IntervalBuilder]
//   - [ISignpostSupportObjectExtractor.LastKnownDate]
//   - [ISignpostSupportObjectExtractor.SetLastKnownDate]
//   - [ISignpostSupportObjectExtractor.LastKnownMCT]
//   - [ISignpostSupportObjectExtractor.SetLastKnownMCT]
//   - [ISignpostSupportObjectExtractor.MonitorStateHeartbeats]
//   - [ISignpostSupportObjectExtractor.SetMonitorStateHeartbeats]
//   - [ISignpostSupportObjectExtractor.NotificationProcessingQueue]
//   - [ISignpostSupportObjectExtractor.SetNotificationProcessingQueue]
//   - [ISignpostSupportObjectExtractor.ObjectFilter]
//   - [ISignpostSupportObjectExtractor.SetObjectFilter]
//   - [ISignpostSupportObjectExtractor.PidFilter]
//   - [ISignpostSupportObjectExtractor.SetPidFilter]
//   - [ISignpostSupportObjectExtractor.ProcessIntervalIsAnimation]
//   - [ISignpostSupportObjectExtractor.ProcessNameFilter]
//   - [ISignpostSupportObjectExtractor.SetProcessNameFilter]
//   - [ISignpostSupportObjectExtractor.ProcessSerializedObjectsFromDataErrorOut]
//   - [ISignpostSupportObjectExtractor.ProcessSerializedObjectsFromSignpostFileErrorOut]
//   - [ISignpostSupportObjectExtractor.ProcessSynthesizedIntervalSplitEvent]
//   - [ISignpostSupportObjectExtractor.ProcessedEventCount]
//   - [ISignpostSupportObjectExtractor.SetProcessedEventCount]
//   - [ISignpostSupportObjectExtractor.RawFilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetRawFilterPredicate]
//   - [ISignpostSupportObjectExtractor.ReportedStateProcessor]
//   - [ISignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [ISignpostSupportObjectExtractor.SetRateLimitWindowEndBlock]
//   - [ISignpostSupportObjectExtractor.SetRateLimitWindowStartBlock]
//   - [ISignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetStateHeartbeatBlock]
//   - [ISignpostSupportObjectExtractor.SetStateTransitionBlock]
//   - [ISignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetVolatileUpdateBlock]
//   - [ISignpostSupportObjectExtractor.Set_intervalEndHandler]
//   - [ISignpostSupportObjectExtractor.Set_stopProcessingBlock]
//   - [ISignpostSupportObjectExtractor.ShouldComposeMetadataString]
//   - [ISignpostSupportObjectExtractor.SetShouldComposeMetadataString]
//   - [ISignpostSupportObjectExtractor.SkipAnimationStateTrackingOptimization]
//   - [ISignpostSupportObjectExtractor.SetSkipAnimationStateTrackingOptimization]
//   - [ISignpostSupportObjectExtractor.StopProcessing]
//   - [ISignpostSupportObjectExtractor.SubsystemCategoryFilter]
//   - [ISignpostSupportObjectExtractor.SetSubsystemCategoryFilter]
//   - [ISignpostSupportObjectExtractor.SyncSem]
//   - [ISignpostSupportObjectExtractor.TargetPlatform]
//   - [ISignpostSupportObjectExtractor.SetTargetPlatform]
//   - [ISignpostSupportObjectExtractor.TranslatedClientDerivedFilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetTranslatedClientDerivedFilterPredicate]
//   - [ISignpostSupportObjectExtractor.UniquePidFilter]
//   - [ISignpostSupportObjectExtractor.SetUniquePidFilter]
//   - [ISignpostSupportObjectExtractor.UnprocessedClientDerivedFilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetUnprocessedClientDerivedFilterPredicate]
//   - [ISignpostSupportObjectExtractor.DebugDescription]
//   - [ISignpostSupportObjectExtractor.Description]
//   - [ISignpostSupportObjectExtractor.Hash]
//   - [ISignpostSupportObjectExtractor.Superclass]
type ISignpostSupportObjectExtractor interface {
	objectivec.IObject

	// Topic: Methods

	_calculateLoggingSupportStreamPredicateFromFilters() objectivec.IObject
	_calculateRawFilterPredicate() objectivec.IObject
	_checkProcessingConfiguration() objectivec.IObject
	_eventPassesFilters(filters objectivec.IObject) bool
	_eventPassesWithPidUniquePidProcessNameSubsystemCategory(pid int32, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) bool
	_generateIntervalFromEndShouldReport(end objectivec.IObject, report bool) bool
	_hasExplicitSignpostProcessingBlock() bool
	_hasNonObjectFilters() bool
	_hasNonPredicateFirstPassFilter() bool
	_hasNonReportedStateBlocks() bool
	_hasOnlyReportedStateBlocks() bool
	_hasProcessingBlock() bool
	_hasReportedStateBlocks() bool
	_hasSignpostDependentProcessingBlock() bool
	_hasSupportedFilterConfiguration() bool
	_isTrackingIntervals() bool
	_liveStream() unsafe.Pointer
	Set_liveStream(value unsafe.Pointer)
	_needsFrameratePredicate() bool
	_notificationTimeout() uint64
	Set_notificationTimeout(value uint64)
	_processInternalSignpostEventShouldReport(event objectivec.IObject, report bool) bool
	_processSignpostEventShouldReport(event objectivec.IObject, report bool) bool
	_processSignpostSupportLogMessage(message objectivec.IObject) bool
	_processingCompleted(completed objectivec.IObject)
	_shouldProcessEventShouldReport(event objectivec.IObject) (bool, bool)
	_shouldStopProcessing() bool
	Set_shouldStopProcessing(value bool)
	_startDeserializationProcessing() objectivec.IObject
	BuildSkyLightAnimationCompositeIntervalTimelines() bool
	SetBuildSkyLightAnimationCompositeIntervalTimelines(value bool)
	CachedTimebaseRatio() float64
	SetCachedTimebaseRatio(value float64)
	CompletionSemaphore() objectivec.Object
	CurrentBootUUID() foundation.NSUUID
	SetCurrentBootUUID(value foundation.NSUUID)
	DidComplete() bool
	SetDidComplete(value bool)
	DisableGeneratorProcessing() bool
	SetDisableGeneratorProcessing(value bool)
	FilterPredicate() foundation.NSPredicate
	SetFilterPredicate(value foundation.NSPredicate)
	FilterPredicateString() string
	SetFilterPredicateString(value string)
	FinishProcessingSerializedData()
	FullFilterPredicate() foundation.NSPredicate
	SetFullFilterPredicate(value foundation.NSPredicate)
	ImplicitFilterPredicate() foundation.NSPredicate
	SetImplicitFilterPredicate(value foundation.NSPredicate)
	IncludeMetalAnalysis() bool
	SetIncludeMetalAnalysis(value bool)
	IntervalBuilder() ISignpostIntervalBuilder
	LastKnownDate() foundation.NSDate
	SetLastKnownDate(value foundation.NSDate)
	LastKnownMCT() foundation.NSNumber
	SetLastKnownMCT(value foundation.NSNumber)
	MonitorStateHeartbeats() bool
	SetMonitorStateHeartbeats(value bool)
	NotificationProcessingQueue() objectivec.Object
	SetNotificationProcessingQueue(value objectivec.Object)
	ObjectFilter() ISignpostSupportObjectFilter
	SetObjectFilter(value ISignpostSupportObjectFilter)
	PidFilter() ISignpostSupportPIDFilter
	SetPidFilter(value ISignpostSupportPIDFilter)
	ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool
	ProcessNameFilter() ISignpostSupportExactProcessNameFilter
	SetProcessNameFilter(value ISignpostSupportExactProcessNameFilter)
	ProcessSerializedObjectsFromDataErrorOut(data objectivec.IObject, out *objc.ID) bool
	ProcessSerializedObjectsFromSignpostFileErrorOut(file objectivec.IObject, out *objc.ID) bool
	ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject)
	ProcessedEventCount() uint64
	SetProcessedEventCount(value uint64)
	RawFilterPredicate() foundation.NSPredicate
	SetRawFilterPredicate(value foundation.NSPredicate)
	ReportedStateProcessor() ISSReportedStateProcessor
	SetAnimationIntervalCompletionProcessingBlock(block VoidHandler)
	SetBeginEventProcessingBlock(block VoidHandler)
	SetDeviceRebootProcessingBlock(block VoidHandler)
	SetEmitEventProcessingBlock(block VoidHandler)
	SetEndEventProcessingBlock(block VoidHandler)
	SetIntervalCompletionProcessingBlock(block VoidHandler)
	SetIntervalReconstructionProcessingBlock(block VoidHandler)
	SetLogMessageProcessingBlock(block VoidHandler)
	SetProcessingCompletionBlock(block VoidHandler)
	SetRateLimitWindowEndBlock(block VoidHandler)
	SetRateLimitWindowStartBlock(block VoidHandler)
	SetRepeatedBeginEventProcessingBlock(block VoidHandler)
	SetStateHeartbeatBlock(block VoidHandler)
	SetStateTransitionBlock(block VoidHandler)
	SetTimedOutBeginEventProcessingBlock(block VoidHandler)
	SetUnmatchedEndEventProcessingBlock(block VoidHandler)
	SetVolatileUpdateBlock(block VoidHandler)
	Set_intervalEndHandler(handler VoidHandler)
	Set_stopProcessingBlock(block VoidHandler)
	ShouldComposeMetadataString() bool
	SetShouldComposeMetadataString(value bool)
	SkipAnimationStateTrackingOptimization() bool
	SetSkipAnimationStateTrackingOptimization(value bool)
	StopProcessing()
	SubsystemCategoryFilter() ISignpostSupportSubsystemCategoryFilter
	SetSubsystemCategoryFilter(value ISignpostSupportSubsystemCategoryFilter)
	SyncSem() objectivec.Object
	TargetPlatform() uint64
	SetTargetPlatform(value uint64)
	TranslatedClientDerivedFilterPredicate() foundation.NSPredicate
	SetTranslatedClientDerivedFilterPredicate(value foundation.NSPredicate)
	UniquePidFilter() ISignpostSupportUniquePIDFilter
	SetUniquePidFilter(value ISignpostSupportUniquePIDFilter)
	UnprocessedClientDerivedFilterPredicate() foundation.NSPredicate
	SetUnprocessedClientDerivedFilterPredicate(value foundation.NSPredicate)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SignpostSupportObjectExtractor) Init() SignpostSupportObjectExtractor {
	rv := objc.SendIfResponds[SignpostSupportObjectExtractor](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportObjectExtractor) Autorelease() SignpostSupportObjectExtractor {
	rv := objc.SendIfResponds[SignpostSupportObjectExtractor](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportObjectExtractor creates a new SignpostSupportObjectExtractor instance.
func NewSignpostSupportObjectExtractor() SignpostSupportObjectExtractor {
	class := getSignpostSupportObjectExtractorClass()
	rv := objc.SendIfResponds[SignpostSupportObjectExtractor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSupportObjectExtractor) _calculateLoggingSupportStreamPredicateFromFilters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_calculateLoggingSupportStreamPredicateFromFilters"))
	return objectivec.Object{ID: rv}
}

// CalculateLoggingSupportStreamPredicateFromFilters is an exported wrapper for the private method _calculateLoggingSupportStreamPredicateFromFilters.
func (s SignpostSupportObjectExtractor) CalculateLoggingSupportStreamPredicateFromFilters() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_calculateLoggingSupportStreamPredicateFromFilters")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculateLoggingSupportStreamPredicateFromFilters"}
		return nil, err
	}
	return s._calculateLoggingSupportStreamPredicateFromFilters(), nil
}

// CanCalculateLoggingSupportStreamPredicateFromFilters reports whether the receiver responds to the private selector _calculateLoggingSupportStreamPredicateFromFilters.
func (s SignpostSupportObjectExtractor) CanCalculateLoggingSupportStreamPredicateFromFilters() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_calculateLoggingSupportStreamPredicateFromFilters"))
}
func (s SignpostSupportObjectExtractor) _calculateRawFilterPredicate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_calculateRawFilterPredicate"))
	return objectivec.Object{ID: rv}
}

// CalculateRawFilterPredicate is an exported wrapper for the private method _calculateRawFilterPredicate.
func (s SignpostSupportObjectExtractor) CalculateRawFilterPredicate() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_calculateRawFilterPredicate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculateRawFilterPredicate"}
		return nil, err
	}
	return s._calculateRawFilterPredicate(), nil
}

// CanCalculateRawFilterPredicate reports whether the receiver responds to the private selector _calculateRawFilterPredicate.
func (s SignpostSupportObjectExtractor) CanCalculateRawFilterPredicate() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_calculateRawFilterPredicate"))
}
func (s SignpostSupportObjectExtractor) _checkProcessingConfiguration() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_checkProcessingConfiguration"))
	return objectivec.Object{ID: rv}
}

// CheckProcessingConfiguration is an exported wrapper for the private method _checkProcessingConfiguration.
func (s SignpostSupportObjectExtractor) CheckProcessingConfiguration() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkProcessingConfiguration")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkProcessingConfiguration"}
		return nil, err
	}
	return s._checkProcessingConfiguration(), nil
}

// CanCheckProcessingConfiguration reports whether the receiver responds to the private selector _checkProcessingConfiguration.
func (s SignpostSupportObjectExtractor) CanCheckProcessingConfiguration() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkProcessingConfiguration"))
}
func (s SignpostSupportObjectExtractor) _eventPassesFilters(filters objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_eventPassesFilters:"), filters)
	return rv
}

// EventPassesFilters is an exported wrapper for the private method _eventPassesFilters.
func (s SignpostSupportObjectExtractor) EventPassesFilters(filters objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_eventPassesFilters:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_eventPassesFilters:"}
		return false, err
	}
	return s._eventPassesFilters(filters), nil
}

// CanEventPassesFilters reports whether the receiver responds to the private selector _eventPassesFilters:.
func (s SignpostSupportObjectExtractor) CanEventPassesFilters() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_eventPassesFilters:"))
}
func (s SignpostSupportObjectExtractor) _eventPassesWithPidUniquePidProcessNameSubsystemCategory(pid int32, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_eventPassesWithPid:uniquePid:processName:subsystem:category:"), pid, pid2, name, subsystem, category)
	return rv
}

// EventPassesWithPidUniquePidProcessNameSubsystemCategory is an exported wrapper for the private method _eventPassesWithPidUniquePidProcessNameSubsystemCategory.
func (s SignpostSupportObjectExtractor) EventPassesWithPidUniquePidProcessNameSubsystemCategory(pid int32, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_eventPassesWithPid:uniquePid:processName:subsystem:category:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_eventPassesWithPid:uniquePid:processName:subsystem:category:"}
		return false, err
	}
	return s._eventPassesWithPidUniquePidProcessNameSubsystemCategory(pid, pid2, name, subsystem, category), nil
}

// CanEventPassesWithPidUniquePidProcessNameSubsystemCategory reports whether the receiver responds to the private selector _eventPassesWithPid:uniquePid:processName:subsystem:category:.
func (s SignpostSupportObjectExtractor) CanEventPassesWithPidUniquePidProcessNameSubsystemCategory() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_eventPassesWithPid:uniquePid:processName:subsystem:category:"))
}
func (s SignpostSupportObjectExtractor) _generateIntervalFromEndShouldReport(end objectivec.IObject, report bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_generateIntervalFromEnd:shouldReport:"), end, report)
	return rv
}

// GenerateIntervalFromEndShouldReport is an exported wrapper for the private method _generateIntervalFromEndShouldReport.
func (s SignpostSupportObjectExtractor) GenerateIntervalFromEndShouldReport(end objectivec.IObject, report bool) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_generateIntervalFromEnd:shouldReport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateIntervalFromEnd:shouldReport:"}
		return false, err
	}
	return s._generateIntervalFromEndShouldReport(end, report), nil
}

// CanGenerateIntervalFromEndShouldReport reports whether the receiver responds to the private selector _generateIntervalFromEnd:shouldReport:.
func (s SignpostSupportObjectExtractor) CanGenerateIntervalFromEndShouldReport() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_generateIntervalFromEnd:shouldReport:"))
}
func (s SignpostSupportObjectExtractor) _hasExplicitSignpostProcessingBlock() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasExplicitSignpostProcessingBlock"))
	return rv
}

// HasExplicitSignpostProcessingBlock is an exported wrapper for the private method _hasExplicitSignpostProcessingBlock.
func (s SignpostSupportObjectExtractor) HasExplicitSignpostProcessingBlock() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasExplicitSignpostProcessingBlock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasExplicitSignpostProcessingBlock"}
		return false, err
	}
	return s._hasExplicitSignpostProcessingBlock(), nil
}

// CanHasExplicitSignpostProcessingBlock reports whether the receiver responds to the private selector _hasExplicitSignpostProcessingBlock.
func (s SignpostSupportObjectExtractor) CanHasExplicitSignpostProcessingBlock() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasExplicitSignpostProcessingBlock"))
}
func (s SignpostSupportObjectExtractor) _hasNonObjectFilters() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasNonObjectFilters"))
	return rv
}

// HasNonObjectFilters is an exported wrapper for the private method _hasNonObjectFilters.
func (s SignpostSupportObjectExtractor) HasNonObjectFilters() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasNonObjectFilters")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasNonObjectFilters"}
		return false, err
	}
	return s._hasNonObjectFilters(), nil
}

// CanHasNonObjectFilters reports whether the receiver responds to the private selector _hasNonObjectFilters.
func (s SignpostSupportObjectExtractor) CanHasNonObjectFilters() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasNonObjectFilters"))
}
func (s SignpostSupportObjectExtractor) _hasNonPredicateFirstPassFilter() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasNonPredicateFirstPassFilter"))
	return rv
}

// HasNonPredicateFirstPassFilter is an exported wrapper for the private method _hasNonPredicateFirstPassFilter.
func (s SignpostSupportObjectExtractor) HasNonPredicateFirstPassFilter() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasNonPredicateFirstPassFilter")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasNonPredicateFirstPassFilter"}
		return false, err
	}
	return s._hasNonPredicateFirstPassFilter(), nil
}

// CanHasNonPredicateFirstPassFilter reports whether the receiver responds to the private selector _hasNonPredicateFirstPassFilter.
func (s SignpostSupportObjectExtractor) CanHasNonPredicateFirstPassFilter() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasNonPredicateFirstPassFilter"))
}
func (s SignpostSupportObjectExtractor) _hasNonReportedStateBlocks() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasNonReportedStateBlocks"))
	return rv
}

// HasNonReportedStateBlocks is an exported wrapper for the private method _hasNonReportedStateBlocks.
func (s SignpostSupportObjectExtractor) HasNonReportedStateBlocks() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasNonReportedStateBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasNonReportedStateBlocks"}
		return false, err
	}
	return s._hasNonReportedStateBlocks(), nil
}

// CanHasNonReportedStateBlocks reports whether the receiver responds to the private selector _hasNonReportedStateBlocks.
func (s SignpostSupportObjectExtractor) CanHasNonReportedStateBlocks() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasNonReportedStateBlocks"))
}
func (s SignpostSupportObjectExtractor) _hasOnlyReportedStateBlocks() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasOnlyReportedStateBlocks"))
	return rv
}

// HasOnlyReportedStateBlocks is an exported wrapper for the private method _hasOnlyReportedStateBlocks.
func (s SignpostSupportObjectExtractor) HasOnlyReportedStateBlocks() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasOnlyReportedStateBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasOnlyReportedStateBlocks"}
		return false, err
	}
	return s._hasOnlyReportedStateBlocks(), nil
}

// CanHasOnlyReportedStateBlocks reports whether the receiver responds to the private selector _hasOnlyReportedStateBlocks.
func (s SignpostSupportObjectExtractor) CanHasOnlyReportedStateBlocks() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasOnlyReportedStateBlocks"))
}
func (s SignpostSupportObjectExtractor) _hasProcessingBlock() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasProcessingBlock"))
	return rv
}

// HasProcessingBlock is an exported wrapper for the private method _hasProcessingBlock.
func (s SignpostSupportObjectExtractor) HasProcessingBlock() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasProcessingBlock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasProcessingBlock"}
		return false, err
	}
	return s._hasProcessingBlock(), nil
}

// CanHasProcessingBlock reports whether the receiver responds to the private selector _hasProcessingBlock.
func (s SignpostSupportObjectExtractor) CanHasProcessingBlock() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasProcessingBlock"))
}
func (s SignpostSupportObjectExtractor) _hasReportedStateBlocks() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasReportedStateBlocks"))
	return rv
}

// HasReportedStateBlocks is an exported wrapper for the private method _hasReportedStateBlocks.
func (s SignpostSupportObjectExtractor) HasReportedStateBlocks() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasReportedStateBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasReportedStateBlocks"}
		return false, err
	}
	return s._hasReportedStateBlocks(), nil
}

// CanHasReportedStateBlocks reports whether the receiver responds to the private selector _hasReportedStateBlocks.
func (s SignpostSupportObjectExtractor) CanHasReportedStateBlocks() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasReportedStateBlocks"))
}
func (s SignpostSupportObjectExtractor) _hasSignpostDependentProcessingBlock() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasSignpostDependentProcessingBlock"))
	return rv
}

// HasSignpostDependentProcessingBlock is an exported wrapper for the private method _hasSignpostDependentProcessingBlock.
func (s SignpostSupportObjectExtractor) HasSignpostDependentProcessingBlock() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasSignpostDependentProcessingBlock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasSignpostDependentProcessingBlock"}
		return false, err
	}
	return s._hasSignpostDependentProcessingBlock(), nil
}

// CanHasSignpostDependentProcessingBlock reports whether the receiver responds to the private selector _hasSignpostDependentProcessingBlock.
func (s SignpostSupportObjectExtractor) CanHasSignpostDependentProcessingBlock() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasSignpostDependentProcessingBlock"))
}
func (s SignpostSupportObjectExtractor) _hasSupportedFilterConfiguration() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasSupportedFilterConfiguration"))
	return rv
}

// HasSupportedFilterConfiguration is an exported wrapper for the private method _hasSupportedFilterConfiguration.
func (s SignpostSupportObjectExtractor) HasSupportedFilterConfiguration() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasSupportedFilterConfiguration")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasSupportedFilterConfiguration"}
		return false, err
	}
	return s._hasSupportedFilterConfiguration(), nil
}

// CanHasSupportedFilterConfiguration reports whether the receiver responds to the private selector _hasSupportedFilterConfiguration.
func (s SignpostSupportObjectExtractor) CanHasSupportedFilterConfiguration() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasSupportedFilterConfiguration"))
}
func (s SignpostSupportObjectExtractor) _isTrackingIntervals() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_isTrackingIntervals"))
	return rv
}

// IsTrackingIntervals is an exported wrapper for the private method _isTrackingIntervals.
func (s SignpostSupportObjectExtractor) IsTrackingIntervals() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_isTrackingIntervals")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isTrackingIntervals"}
		return false, err
	}
	return s._isTrackingIntervals(), nil
}

// CanIsTrackingIntervals reports whether the receiver responds to the private selector _isTrackingIntervals.
func (s SignpostSupportObjectExtractor) CanIsTrackingIntervals() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_isTrackingIntervals"))
}
func (s SignpostSupportObjectExtractor) _needsFrameratePredicate() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_needsFrameratePredicate"))
	return rv
}

// NeedsFrameratePredicate is an exported wrapper for the private method _needsFrameratePredicate.
func (s SignpostSupportObjectExtractor) NeedsFrameratePredicate() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_needsFrameratePredicate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_needsFrameratePredicate"}
		return false, err
	}
	return s._needsFrameratePredicate(), nil
}

// CanNeedsFrameratePredicate reports whether the receiver responds to the private selector _needsFrameratePredicate.
func (s SignpostSupportObjectExtractor) CanNeedsFrameratePredicate() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_needsFrameratePredicate"))
}
func (s SignpostSupportObjectExtractor) _processInternalSignpostEventShouldReport(event objectivec.IObject, report bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_processInternalSignpostEvent:shouldReport:"), event, report)
	return rv
}

// ProcessInternalSignpostEventShouldReport is an exported wrapper for the private method _processInternalSignpostEventShouldReport.
func (s SignpostSupportObjectExtractor) ProcessInternalSignpostEventShouldReport(event objectivec.IObject, report bool) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processInternalSignpostEvent:shouldReport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processInternalSignpostEvent:shouldReport:"}
		return false, err
	}
	return s._processInternalSignpostEventShouldReport(event, report), nil
}

// CanProcessInternalSignpostEventShouldReport reports whether the receiver responds to the private selector _processInternalSignpostEvent:shouldReport:.
func (s SignpostSupportObjectExtractor) CanProcessInternalSignpostEventShouldReport() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processInternalSignpostEvent:shouldReport:"))
}
func (s SignpostSupportObjectExtractor) _processSignpostEventShouldReport(event objectivec.IObject, report bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_processSignpostEvent:shouldReport:"), event, report)
	return rv
}

// ProcessSignpostEventShouldReport is an exported wrapper for the private method _processSignpostEventShouldReport.
func (s SignpostSupportObjectExtractor) ProcessSignpostEventShouldReport(event objectivec.IObject, report bool) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processSignpostEvent:shouldReport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processSignpostEvent:shouldReport:"}
		return false, err
	}
	return s._processSignpostEventShouldReport(event, report), nil
}

// CanProcessSignpostEventShouldReport reports whether the receiver responds to the private selector _processSignpostEvent:shouldReport:.
func (s SignpostSupportObjectExtractor) CanProcessSignpostEventShouldReport() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processSignpostEvent:shouldReport:"))
}
func (s SignpostSupportObjectExtractor) _processSignpostSupportLogMessage(message objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_processSignpostSupportLogMessage:"), message)
	return rv
}

// ProcessSignpostSupportLogMessage is an exported wrapper for the private method _processSignpostSupportLogMessage.
func (s SignpostSupportObjectExtractor) ProcessSignpostSupportLogMessage(message objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processSignpostSupportLogMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processSignpostSupportLogMessage:"}
		return false, err
	}
	return s._processSignpostSupportLogMessage(message), nil
}

// CanProcessSignpostSupportLogMessage reports whether the receiver responds to the private selector _processSignpostSupportLogMessage:.
func (s SignpostSupportObjectExtractor) CanProcessSignpostSupportLogMessage() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processSignpostSupportLogMessage:"))
}
func (s SignpostSupportObjectExtractor) _processingCompleted(completed objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_processingCompleted:"), completed)
}

// ProcessingCompleted is an exported wrapper for the private method _processingCompleted.
func (s SignpostSupportObjectExtractor) ProcessingCompleted(completed objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_processingCompleted:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processingCompleted:"}
		return err
	}
	s._processingCompleted(completed)
	return nil
}

// CanProcessingCompleted reports whether the receiver responds to the private selector _processingCompleted:.
func (s SignpostSupportObjectExtractor) CanProcessingCompleted() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_processingCompleted:"))
}
func (s SignpostSupportObjectExtractor) _shouldProcessEventShouldReport(event objectivec.IObject) (bool, bool) {
	var report bool
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_shouldProcessEvent:shouldReport:"), event, unsafe.Pointer(&report))
	return report, rv
}

// ShouldProcessEventShouldReport is an exported wrapper for the private method _shouldProcessEventShouldReport.
func (s SignpostSupportObjectExtractor) ShouldProcessEventShouldReport(event objectivec.IObject) (bool, bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_shouldProcessEvent:shouldReport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shouldProcessEvent:shouldReport:"}
		return false, false, err
	}
	report, ok := s._shouldProcessEventShouldReport(event)
	return report, ok, nil
}

// CanShouldProcessEventShouldReport reports whether the receiver responds to the private selector _shouldProcessEvent:shouldReport:.
func (s SignpostSupportObjectExtractor) CanShouldProcessEventShouldReport() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_shouldProcessEvent:shouldReport:"))
}
func (s SignpostSupportObjectExtractor) _startDeserializationProcessing() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_startDeserializationProcessing"))
	return objectivec.Object{ID: rv}
}

// StartDeserializationProcessing is an exported wrapper for the private method _startDeserializationProcessing.
func (s SignpostSupportObjectExtractor) StartDeserializationProcessing() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_startDeserializationProcessing")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_startDeserializationProcessing"}
		return nil, err
	}
	return s._startDeserializationProcessing(), nil
}

// CanStartDeserializationProcessing reports whether the receiver responds to the private selector _startDeserializationProcessing.
func (s SignpostSupportObjectExtractor) CanStartDeserializationProcessing() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_startDeserializationProcessing"))
}
func (s SignpostSupportObjectExtractor) FinishProcessingSerializedData() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("finishProcessingSerializedData"))
}
func (s SignpostSupportObjectExtractor) ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processInterval:isAnimation:"), interval, animation)
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSerializedObjectsFromDataErrorOut(data objectivec.IObject, out *objc.ID) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processSerializedObjectsFromData:errorOut:"), data, unsafe.Pointer(out))
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSerializedObjectsFromSignpostFileErrorOut(file objectivec.IObject, out *objc.ID) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processSerializedObjectsFromSignpostFile:errorOut:"), file, unsafe.Pointer(out))
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("processSynthesizedIntervalSplitEvent:"), event)
}

var _signpostsupportobjectextractor_setanimationintervalcompletionprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetAnimationIntervalCompletionProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAnimationIntervalCompletionProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setbegineventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetBeginEventProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBeginEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setdevicerebootprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetDeviceRebootProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeviceRebootProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setemiteventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetEmitEventProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEmitEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setendeventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetEndEventProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setintervalcompletionprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetIntervalCompletionProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIntervalCompletionProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setintervalreconstructionprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetIntervalReconstructionProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIntervalReconstructionProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setlogmessageprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetLogMessageProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLogMessageProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setprocessingcompletionblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetProcessingCompletionBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessingCompletionBlock:"), _block0)
}

var _signpostsupportobjectextractor_setratelimitwindowendblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetRateLimitWindowEndBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRateLimitWindowEndBlock:"), _block0)
}

var _signpostsupportobjectextractor_setratelimitwindowstartblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetRateLimitWindowStartBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRateLimitWindowStartBlock:"), _block0)
}

var _signpostsupportobjectextractor_setrepeatedbegineventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetRepeatedBeginEventProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRepeatedBeginEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setstateheartbeatblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetStateHeartbeatBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStateHeartbeatBlock:"), _block0)
}

var _signpostsupportobjectextractor_setstatetransitionblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetStateTransitionBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStateTransitionBlock:"), _block0)
}

var _signpostsupportobjectextractor_settimedoutbegineventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetTimedOutBeginEventProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTimedOutBeginEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setunmatchedendeventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetUnmatchedEndEventProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUnmatchedEndEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setvolatileupdateblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetVolatileUpdateBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setVolatileUpdateBlock:"), _block0)
}
func (s SignpostSupportObjectExtractor) Set_intervalEndHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_intervalEndHandler:"), _block0)
}

var _signpostsupportobjectextractor_set_stopprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) Set_stopProcessingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_stopProcessingBlock:"), _block0)
}
func (s SignpostSupportObjectExtractor) StopProcessing() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("stopProcessing"))
}

func (_SignpostSupportObjectExtractorClass SignpostSupportObjectExtractorClass) _checkDateRangeEndDate(range_ objectivec.IObject, date objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostSupportObjectExtractorClass.class), objc.Sel("_checkDateRange:endDate:"), range_, date)
	return objectivec.Object{ID: rv}
}

// CheckDateRangeEndDate is an exported wrapper for the private method _checkDateRangeEndDate.
func (_SignpostSupportObjectExtractorClass SignpostSupportObjectExtractorClass) CheckDateRangeEndDate(range_ objectivec.IObject, date objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostSupportObjectExtractorClass.class), objc.Sel("_checkDateRange:endDate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkDateRange:endDate:"}
		return nil, err
	}
	return _SignpostSupportObjectExtractorClass._checkDateRangeEndDate(range_, date), nil
}

// CanCheckDateRangeEndDate reports whether the receiver responds to the private selector _checkDateRange:endDate:.
func (_SignpostSupportObjectExtractorClass SignpostSupportObjectExtractorClass) CanCheckDateRangeEndDate() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostSupportObjectExtractorClass.class), objc.Sel("_checkDateRange:endDate:"))
}

func (s SignpostSupportObjectExtractor) _liveStream() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("_liveStream"))
	return rv
}

// CanLiveStream reports whether the receiver responds to the private selector _liveStream.
func (s SignpostSupportObjectExtractor) CanLiveStream() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_liveStream"))
}

// LiveStream is an exported wrapper for the private property _liveStream.
func (s SignpostSupportObjectExtractor) LiveStream() (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_liveStream")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_liveStream"}
	}
	return s._liveStream(), nil
}
func (s SignpostSupportObjectExtractor) Set_liveStream(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_liveStream:"), value)
}
func (s SignpostSupportObjectExtractor) _notificationTimeout() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_notificationTimeout"))
	return rv
}

// CanNotificationTimeout reports whether the receiver responds to the private selector _notificationTimeout.
func (s SignpostSupportObjectExtractor) CanNotificationTimeout() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_notificationTimeout"))
}

// NotificationTimeout is an exported wrapper for the private property _notificationTimeout.
func (s SignpostSupportObjectExtractor) NotificationTimeout() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_notificationTimeout")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_notificationTimeout"}
	}
	return s._notificationTimeout(), nil
}
func (s SignpostSupportObjectExtractor) Set_notificationTimeout(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_notificationTimeout:"), value)
}
func (s SignpostSupportObjectExtractor) _shouldStopProcessing() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_shouldStopProcessing"))
	return rv
}

// CanShouldStopProcessing reports whether the receiver responds to the private selector _shouldStopProcessing.
func (s SignpostSupportObjectExtractor) CanShouldStopProcessing() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_shouldStopProcessing"))
}

// ShouldStopProcessing is an exported wrapper for the private property _shouldStopProcessing.
func (s SignpostSupportObjectExtractor) ShouldStopProcessing() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_shouldStopProcessing")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_shouldStopProcessing"}
	}
	return s._shouldStopProcessing(), nil
}
func (s SignpostSupportObjectExtractor) Set_shouldStopProcessing(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_shouldStopProcessing:"), value)
}
func (s SignpostSupportObjectExtractor) BuildSkyLightAnimationCompositeIntervalTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("buildSkyLightAnimationCompositeIntervalTimelines"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetBuildSkyLightAnimationCompositeIntervalTimelines(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBuildSkyLightAnimationCompositeIntervalTimelines:"), value)
}
func (s SignpostSupportObjectExtractor) CachedTimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("cachedTimebaseRatio"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetCachedTimebaseRatio(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCachedTimebaseRatio:"), value)
}
func (s SignpostSupportObjectExtractor) CompletionSemaphore() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("completionSemaphore"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) CurrentBootUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("currentBootUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetCurrentBootUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCurrentBootUUID:"), value)
}
func (s SignpostSupportObjectExtractor) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObjectExtractor) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObjectExtractor) DidComplete() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("didComplete"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetDidComplete(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDidComplete:"), value)
}
func (s SignpostSupportObjectExtractor) DisableGeneratorProcessing() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("disableGeneratorProcessing"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetDisableGeneratorProcessing(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisableGeneratorProcessing:"), value)
}
func (s SignpostSupportObjectExtractor) FilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFilterPredicate:"), value)
}
func (s SignpostSupportObjectExtractor) FilterPredicateString() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filterPredicateString"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObjectExtractor) SetFilterPredicateString(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFilterPredicateString:"), objc.String(value))
}
func (s SignpostSupportObjectExtractor) FullFilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("fullFilterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetFullFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFullFilterPredicate:"), value)
}
func (s SignpostSupportObjectExtractor) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostSupportObjectExtractor) ImplicitFilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("implicitFilterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetImplicitFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setImplicitFilterPredicate:"), value)
}
func (s SignpostSupportObjectExtractor) IncludeMetalAnalysis() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeMetalAnalysis"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetIncludeMetalAnalysis(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIncludeMetalAnalysis:"), value)
}
func (s SignpostSupportObjectExtractor) IntervalBuilder() ISignpostIntervalBuilder {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("intervalBuilder"))
	return SignpostIntervalBuilderFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) LastKnownDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lastKnownDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetLastKnownDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLastKnownDate:"), value)
}
func (s SignpostSupportObjectExtractor) LastKnownMCT() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lastKnownMCT"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetLastKnownMCT(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLastKnownMCT:"), value)
}
func (s SignpostSupportObjectExtractor) MonitorStateHeartbeats() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("monitorStateHeartbeats"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetMonitorStateHeartbeats(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMonitorStateHeartbeats:"), value)
}
func (s SignpostSupportObjectExtractor) NotificationProcessingQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("notificationProcessingQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetNotificationProcessingQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNotificationProcessingQueue:"), value)
}
func (s SignpostSupportObjectExtractor) ObjectFilter() ISignpostSupportObjectFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("objectFilter"))
	return SignpostSupportObjectFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetObjectFilter(value ISignpostSupportObjectFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setObjectFilter:"), value)
}
func (s SignpostSupportObjectExtractor) PidFilter() ISignpostSupportPIDFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pidFilter"))
	return SignpostSupportPIDFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetPidFilter(value ISignpostSupportPIDFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPidFilter:"), value)
}
func (s SignpostSupportObjectExtractor) ProcessNameFilter() ISignpostSupportExactProcessNameFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameFilter"))
	return SignpostSupportExactProcessNameFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetProcessNameFilter(value ISignpostSupportExactProcessNameFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessNameFilter:"), value)
}
func (s SignpostSupportObjectExtractor) ProcessedEventCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("processedEventCount"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetProcessedEventCount(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessedEventCount:"), value)
}
func (s SignpostSupportObjectExtractor) RawFilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("rawFilterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetRawFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRawFilterPredicate:"), value)
}
func (s SignpostSupportObjectExtractor) ReportedStateProcessor() ISSReportedStateProcessor {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("reportedStateProcessor"))
	return SSReportedStateProcessorFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) ShouldComposeMetadataString() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("shouldComposeMetadataString"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetShouldComposeMetadataString(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setShouldComposeMetadataString:"), value)
}
func (s SignpostSupportObjectExtractor) SkipAnimationStateTrackingOptimization() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("skipAnimationStateTrackingOptimization"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetSkipAnimationStateTrackingOptimization(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSkipAnimationStateTrackingOptimization:"), value)
}
func (s SignpostSupportObjectExtractor) SubsystemCategoryFilter() ISignpostSupportSubsystemCategoryFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystemCategoryFilter"))
	return SignpostSupportSubsystemCategoryFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetSubsystemCategoryFilter(value ISignpostSupportSubsystemCategoryFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSubsystemCategoryFilter:"), value)
}
func (s SignpostSupportObjectExtractor) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SignpostSupportObjectExtractor) SyncSem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("syncSem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) TargetPlatform() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("targetPlatform"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetTargetPlatform(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTargetPlatform:"), value)
}
func (s SignpostSupportObjectExtractor) TranslatedClientDerivedFilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("translatedClientDerivedFilterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetTranslatedClientDerivedFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTranslatedClientDerivedFilterPredicate:"), value)
}
func (s SignpostSupportObjectExtractor) UniquePidFilter() ISignpostSupportUniquePIDFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uniquePidFilter"))
	return SignpostSupportUniquePIDFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetUniquePidFilter(value ISignpostSupportUniquePIDFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUniquePidFilter:"), value)
}
func (s SignpostSupportObjectExtractor) UnprocessedClientDerivedFilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("unprocessedClientDerivedFilterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetUnprocessedClientDerivedFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUnprocessedClientDerivedFilterPredicate:"), value)
}

// SetAnimationIntervalCompletionProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetAnimationIntervalCompletionProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetAnimationIntervalCompletionProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetBeginEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetBeginEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetBeginEventProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetBeginEventProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetDeviceRebootProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetDeviceRebootProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetDeviceRebootProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetEmitEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetEmitEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetEmitEventProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetEmitEventProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetEndEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetEndEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetEndEventProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetEndEventProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetIntervalCompletionProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetIntervalCompletionProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetIntervalCompletionProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetIntervalReconstructionProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetIntervalReconstructionProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetIntervalReconstructionProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetLogMessageProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetLogMessageProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetLogMessageProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetLogMessageProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetProcessingCompletionBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetProcessingCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetProcessingCompletionBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetProcessingCompletionBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRateLimitWindowEndBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetRateLimitWindowEndBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetRateLimitWindowEndBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetRateLimitWindowEndBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRateLimitWindowStartBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetRateLimitWindowStartBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetRateLimitWindowStartBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetRateLimitWindowStartBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRepeatedBeginEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetRepeatedBeginEventProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetRepeatedBeginEventProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetStateHeartbeatBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetStateHeartbeatBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetStateHeartbeatBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetStateHeartbeatBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetStateTransitionBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetStateTransitionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetStateTransitionBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetStateTransitionBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetTimedOutBeginEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetTimedOutBeginEventProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetTimedOutBeginEventProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetUnmatchedEndEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetUnmatchedEndEventProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetUnmatchedEndEventProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetVolatileUpdateBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetVolatileUpdateBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetVolatileUpdateBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetVolatileUpdateBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// Set_intervalEndHandlerSync is a synchronous wrapper around [SignpostSupportObjectExtractor.Set_intervalEndHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) Set_intervalEndHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.Set_intervalEndHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// Set_stopProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.Set_stopProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) Set_stopProcessingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.Set_stopProcessingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

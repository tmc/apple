// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [SignpostSupportObjectExtractor._calculateRawFilterPredicate]
//   - [SignpostSupportObjectExtractor._checkProcessingConfiguration]
//   - [SignpostSupportObjectExtractor._eventPassesFilters]
//   - [SignpostSupportObjectExtractor._eventPassesWithPidUniquePidProcessNameSubsystemCategory]
//   - [SignpostSupportObjectExtractor._generateIntervalFromEndShouldReport]
//   - [SignpostSupportObjectExtractor._hasNonObjectFilters]
//   - [SignpostSupportObjectExtractor._hasNonPredicateFirstPassFilter]
//   - [SignpostSupportObjectExtractor._hasProcessingBlock]
//   - [SignpostSupportObjectExtractor._hasSignpostProcessingBlock]
//   - [SignpostSupportObjectExtractor._hasSupportedFilterConfiguration]
//   - [SignpostSupportObjectExtractor._isTrackingIntervals]
//   - [SignpostSupportObjectExtractor._liveStream]
//   - [SignpostSupportObjectExtractor.Set_liveStream]
//   - [SignpostSupportObjectExtractor._loggingSupportStreamPredicateFromFiltersWithForLiveStreaming]
//   - [SignpostSupportObjectExtractor._notificationTimeout]
//   - [SignpostSupportObjectExtractor.Set_notificationTimeout]
//   - [SignpostSupportObjectExtractor._processInternalSignpostEventShouldReport]
//   - [SignpostSupportObjectExtractor._processSignpostEventShouldReport]
//   - [SignpostSupportObjectExtractor._processSignpostSupportLogMessage]
//   - [SignpostSupportObjectExtractor._processingCompleted]
//   - [SignpostSupportObjectExtractor._shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport]
//   - [SignpostSupportObjectExtractor._shouldProcessEventShouldReport]
//   - [SignpostSupportObjectExtractor._shouldStopProcessing]
//   - [SignpostSupportObjectExtractor.Set_shouldStopProcessing]
//   - [SignpostSupportObjectExtractor._startDeserializationProcessing]
//   - [SignpostSupportObjectExtractor.AnimationFirstFrameGraceTimeController]
//   - [SignpostSupportObjectExtractor.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostSupportObjectExtractor.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostSupportObjectExtractor.CachedTimebaseRatio]
//   - [SignpostSupportObjectExtractor.SetCachedTimebaseRatio]
//   - [SignpostSupportObjectExtractor.CompletionSemaphore]
//   - [SignpostSupportObjectExtractor.CurrentBootUUID]
//   - [SignpostSupportObjectExtractor.SetCurrentBootUUID]
//   - [SignpostSupportObjectExtractor.DisableGeneratorProcessing]
//   - [SignpostSupportObjectExtractor.SetDisableGeneratorProcessing]
//   - [SignpostSupportObjectExtractor.FilterPredicate]
//   - [SignpostSupportObjectExtractor.SetFilterPredicate]
//   - [SignpostSupportObjectExtractor.FilterPredicateString]
//   - [SignpostSupportObjectExtractor.SetFilterPredicateString]
//   - [SignpostSupportObjectExtractor.FinishProcessingSerializedData]
//   - [SignpostSupportObjectExtractor.IncludeMetalAnalysis]
//   - [SignpostSupportObjectExtractor.SetIncludeMetalAnalysis]
//   - [SignpostSupportObjectExtractor.IntervalBuilder]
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
//   - [SignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [SignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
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
//   - [SignpostSupportObjectExtractor.UniquePidFilter]
//   - [SignpostSupportObjectExtractor.SetUniquePidFilter]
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
//   - [ISignpostSupportObjectExtractor._calculateRawFilterPredicate]
//   - [ISignpostSupportObjectExtractor._checkProcessingConfiguration]
//   - [ISignpostSupportObjectExtractor._eventPassesFilters]
//   - [ISignpostSupportObjectExtractor._eventPassesWithPidUniquePidProcessNameSubsystemCategory]
//   - [ISignpostSupportObjectExtractor._generateIntervalFromEndShouldReport]
//   - [ISignpostSupportObjectExtractor._hasNonObjectFilters]
//   - [ISignpostSupportObjectExtractor._hasNonPredicateFirstPassFilter]
//   - [ISignpostSupportObjectExtractor._hasProcessingBlock]
//   - [ISignpostSupportObjectExtractor._hasSignpostProcessingBlock]
//   - [ISignpostSupportObjectExtractor._hasSupportedFilterConfiguration]
//   - [ISignpostSupportObjectExtractor._isTrackingIntervals]
//   - [ISignpostSupportObjectExtractor._liveStream]
//   - [ISignpostSupportObjectExtractor.Set_liveStream]
//   - [ISignpostSupportObjectExtractor._loggingSupportStreamPredicateFromFiltersWithForLiveStreaming]
//   - [ISignpostSupportObjectExtractor._notificationTimeout]
//   - [ISignpostSupportObjectExtractor.Set_notificationTimeout]
//   - [ISignpostSupportObjectExtractor._processInternalSignpostEventShouldReport]
//   - [ISignpostSupportObjectExtractor._processSignpostEventShouldReport]
//   - [ISignpostSupportObjectExtractor._processSignpostSupportLogMessage]
//   - [ISignpostSupportObjectExtractor._processingCompleted]
//   - [ISignpostSupportObjectExtractor._shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport]
//   - [ISignpostSupportObjectExtractor._shouldProcessEventShouldReport]
//   - [ISignpostSupportObjectExtractor._shouldStopProcessing]
//   - [ISignpostSupportObjectExtractor.Set_shouldStopProcessing]
//   - [ISignpostSupportObjectExtractor._startDeserializationProcessing]
//   - [ISignpostSupportObjectExtractor.AnimationFirstFrameGraceTimeController]
//   - [ISignpostSupportObjectExtractor.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostSupportObjectExtractor.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostSupportObjectExtractor.CachedTimebaseRatio]
//   - [ISignpostSupportObjectExtractor.SetCachedTimebaseRatio]
//   - [ISignpostSupportObjectExtractor.CompletionSemaphore]
//   - [ISignpostSupportObjectExtractor.CurrentBootUUID]
//   - [ISignpostSupportObjectExtractor.SetCurrentBootUUID]
//   - [ISignpostSupportObjectExtractor.DisableGeneratorProcessing]
//   - [ISignpostSupportObjectExtractor.SetDisableGeneratorProcessing]
//   - [ISignpostSupportObjectExtractor.FilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetFilterPredicate]
//   - [ISignpostSupportObjectExtractor.FilterPredicateString]
//   - [ISignpostSupportObjectExtractor.SetFilterPredicateString]
//   - [ISignpostSupportObjectExtractor.FinishProcessingSerializedData]
//   - [ISignpostSupportObjectExtractor.IncludeMetalAnalysis]
//   - [ISignpostSupportObjectExtractor.SetIncludeMetalAnalysis]
//   - [ISignpostSupportObjectExtractor.IntervalBuilder]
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
//   - [ISignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [ISignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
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
//   - [ISignpostSupportObjectExtractor.UniquePidFilter]
//   - [ISignpostSupportObjectExtractor.SetUniquePidFilter]
//   - [ISignpostSupportObjectExtractor.DebugDescription]
//   - [ISignpostSupportObjectExtractor.Description]
//   - [ISignpostSupportObjectExtractor.Hash]
//   - [ISignpostSupportObjectExtractor.Superclass]
type ISignpostSupportObjectExtractor interface {
	objectivec.IObject

	// Topic: Methods

	_calculateRawFilterPredicate() objectivec.IObject
	_checkProcessingConfiguration() objectivec.IObject
	_eventPassesFilters(filters objectivec.IObject) bool
	_eventPassesWithPidUniquePidProcessNameSubsystemCategory(pid int32, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) bool
	_generateIntervalFromEndShouldReport(end objectivec.IObject, report bool) bool
	_hasNonObjectFilters() bool
	_hasNonPredicateFirstPassFilter() bool
	_hasProcessingBlock() bool
	_hasSignpostProcessingBlock() bool
	_hasSupportedFilterConfiguration() bool
	_isTrackingIntervals() bool
	_liveStream() unsafe.Pointer
	Set_liveStream(value unsafe.Pointer)
	_loggingSupportStreamPredicateFromFiltersWithForLiveStreaming(streaming bool) objectivec.IObject
	_notificationTimeout() uint64
	Set_notificationTimeout(value uint64)
	_processInternalSignpostEventShouldReport(event objectivec.IObject, report bool) bool
	_processSignpostEventShouldReport(event objectivec.IObject, report bool) bool
	_processSignpostSupportLogMessage(message objectivec.IObject) bool
	_processingCompleted(completed objectivec.IObject)
	_shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) (bool, bool)
	_shouldProcessEventShouldReport(event objectivec.IObject) (bool, bool)
	_shouldStopProcessing() bool
	Set_shouldStopProcessing(value bool)
	_startDeserializationProcessing() objectivec.IObject
	AnimationFirstFrameGraceTimeController() ISignpostSupportAnimationGraceTimeController
	BuildSkyLightAnimationCompositeIntervalTimelines() bool
	SetBuildSkyLightAnimationCompositeIntervalTimelines(value bool)
	CachedTimebaseRatio() float64
	SetCachedTimebaseRatio(value float64)
	CompletionSemaphore() objectivec.Object
	CurrentBootUUID() foundation.NSUUID
	SetCurrentBootUUID(value foundation.NSUUID)
	DisableGeneratorProcessing() bool
	SetDisableGeneratorProcessing(value bool)
	FilterPredicate() foundation.NSPredicate
	SetFilterPredicate(value foundation.NSPredicate)
	FilterPredicateString() string
	SetFilterPredicateString(value string)
	FinishProcessingSerializedData()
	IncludeMetalAnalysis() bool
	SetIncludeMetalAnalysis(value bool)
	IntervalBuilder() ISignpostIntervalBuilder
	NotificationProcessingQueue() objectivec.Object
	SetNotificationProcessingQueue(value objectivec.Object)
	ObjectFilter() ISignpostSupportObjectFilter
	SetObjectFilter(value ISignpostSupportObjectFilter)
	PidFilter() ISignpostSupportPIDFilter
	SetPidFilter(value ISignpostSupportPIDFilter)
	ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool
	ProcessNameFilter() ISignpostSupportExactProcessNameFilter
	SetProcessNameFilter(value ISignpostSupportExactProcessNameFilter)
	ProcessSerializedObjectsFromDataErrorOut(data objectivec.IObject, out []objectivec.IObject) bool
	ProcessSerializedObjectsFromSignpostFileErrorOut(file objectivec.IObject, out []objectivec.IObject) bool
	ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject)
	ProcessedEventCount() uint64
	SetProcessedEventCount(value uint64)
	RawFilterPredicate() foundation.NSPredicate
	SetRawFilterPredicate(value foundation.NSPredicate)
	SetAnimationIntervalCompletionProcessingBlock(block VoidHandler)
	SetBeginEventProcessingBlock(block VoidHandler)
	SetDeviceRebootProcessingBlock(block VoidHandler)
	SetEmitEventProcessingBlock(block VoidHandler)
	SetEndEventProcessingBlock(block VoidHandler)
	SetIntervalCompletionProcessingBlock(block VoidHandler)
	SetIntervalReconstructionProcessingBlock(block VoidHandler)
	SetLogMessageProcessingBlock(block VoidHandler)
	SetProcessingCompletionBlock(block VoidHandler)
	SetRepeatedBeginEventProcessingBlock(block VoidHandler)
	SetTimedOutBeginEventProcessingBlock(block VoidHandler)
	SetUnmatchedEndEventProcessingBlock(block VoidHandler)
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
	UniquePidFilter() ISignpostSupportUniquePIDFilter
	SetUniquePidFilter(value ISignpostSupportUniquePIDFilter)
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
func (s SignpostSupportObjectExtractor) _hasSignpostProcessingBlock() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasSignpostProcessingBlock"))
	return rv
}

// HasSignpostProcessingBlock is an exported wrapper for the private method _hasSignpostProcessingBlock.
func (s SignpostSupportObjectExtractor) HasSignpostProcessingBlock() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasSignpostProcessingBlock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasSignpostProcessingBlock"}
		return false, err
	}
	return s._hasSignpostProcessingBlock(), nil
}

// CanHasSignpostProcessingBlock reports whether the receiver responds to the private selector _hasSignpostProcessingBlock.
func (s SignpostSupportObjectExtractor) CanHasSignpostProcessingBlock() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasSignpostProcessingBlock"))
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
func (s SignpostSupportObjectExtractor) _loggingSupportStreamPredicateFromFiltersWithForLiveStreaming(streaming bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_loggingSupportStreamPredicateFromFiltersWithForLiveStreaming:"), streaming)
	return objectivec.Object{ID: rv}
}

// LoggingSupportStreamPredicateFromFiltersWithForLiveStreaming is an exported wrapper for the private method _loggingSupportStreamPredicateFromFiltersWithForLiveStreaming.
func (s SignpostSupportObjectExtractor) LoggingSupportStreamPredicateFromFiltersWithForLiveStreaming(streaming bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_loggingSupportStreamPredicateFromFiltersWithForLiveStreaming:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loggingSupportStreamPredicateFromFiltersWithForLiveStreaming:"}
		return nil, err
	}
	return s._loggingSupportStreamPredicateFromFiltersWithForLiveStreaming(streaming), nil
}

// CanLoggingSupportStreamPredicateFromFiltersWithForLiveStreaming reports whether the receiver responds to the private selector _loggingSupportStreamPredicateFromFiltersWithForLiveStreaming:.
func (s SignpostSupportObjectExtractor) CanLoggingSupportStreamPredicateFromFiltersWithForLiveStreaming() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_loggingSupportStreamPredicateFromFiltersWithForLiveStreaming:"))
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
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_processingCompleted:"), completed)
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
func (s SignpostSupportObjectExtractor) _shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) (bool, bool) {
	var report bool
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:"), pid, pid2, name, subsystem, category, unsafe.Pointer(&report))
	return report, rv
}

// ShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport is an exported wrapper for the private method _shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport.
func (s SignpostSupportObjectExtractor) ShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) (bool, bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:"}
		return false, false, err
	}
	report, ok := s._shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid, pid2, name, subsystem, category)
	return report, ok, nil
}

// CanShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport reports whether the receiver responds to the private selector _shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:.
func (s SignpostSupportObjectExtractor) CanShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:"))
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
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("finishProcessingSerializedData"))
}
func (s SignpostSupportObjectExtractor) ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processInterval:isAnimation:"), interval, animation)
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSerializedObjectsFromDataErrorOut(data objectivec.IObject, out []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processSerializedObjectsFromData:errorOut:"), data, objectivec.IObjectSliceToNSArray(out))
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSerializedObjectsFromSignpostFileErrorOut(file objectivec.IObject, out []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processSerializedObjectsFromSignpostFile:errorOut:"), file, objectivec.IObjectSliceToNSArray(out))
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processSynthesizedIntervalSplitEvent:"), event)
}

var _signpostsupportobjectextractor_setanimationintervalcompletionprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetAnimationIntervalCompletionProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setAnimationIntervalCompletionProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setbegineventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetBeginEventProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setBeginEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setdevicerebootprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetDeviceRebootProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setDeviceRebootProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setemiteventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetEmitEventProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setEmitEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setendeventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetEndEventProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setEndEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setintervalcompletionprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetIntervalCompletionProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setIntervalCompletionProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setintervalreconstructionprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetIntervalReconstructionProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setIntervalReconstructionProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setlogmessageprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetLogMessageProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setLogMessageProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setprocessingcompletionblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetProcessingCompletionBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setProcessingCompletionBlock:"), _block0)
}

var _signpostsupportobjectextractor_setrepeatedbegineventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetRepeatedBeginEventProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setRepeatedBeginEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_settimedoutbegineventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetTimedOutBeginEventProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setTimedOutBeginEventProcessingBlock:"), _block0)
}

var _signpostsupportobjectextractor_setunmatchedendeventprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) SetUnmatchedEndEventProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setUnmatchedEndEventProcessingBlock:"), _block0)
}
func (s SignpostSupportObjectExtractor) Set_intervalEndHandler(handler VoidHandler) {
	_block0, _ := NewVoidBlock(handler)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("set_intervalEndHandler:"), _block0)
}

var _signpostsupportobjectextractor_set_stopprocessingblock_p0_key byte

func (s SignpostSupportObjectExtractor) Set_stopProcessingBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("set_stopProcessingBlock:"), _block0)
}
func (s SignpostSupportObjectExtractor) StopProcessing() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stopProcessing"))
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
func (s SignpostSupportObjectExtractor) AnimationFirstFrameGraceTimeController() ISignpostSupportAnimationGraceTimeController {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("animationFirstFrameGraceTimeController"))
	return SignpostSupportAnimationGraceTimeControllerFromID(objc.ID(rv))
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
func (s SignpostSupportObjectExtractor) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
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
func (s SignpostSupportObjectExtractor) UniquePidFilter() ISignpostSupportUniquePIDFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uniquePidFilter"))
	return SignpostSupportUniquePIDFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetUniquePidFilter(value ISignpostSupportUniquePIDFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUniquePidFilter:"), value)
}

// SetAnimationIntervalCompletionProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetAnimationIntervalCompletionProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetAnimationIntervalCompletionProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetBeginEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetBeginEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetBeginEventProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetBeginEventProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetDeviceRebootProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetDeviceRebootProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetDeviceRebootProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetEmitEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetEmitEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetEmitEventProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetEmitEventProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetEndEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetEndEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetEndEventProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetEndEventProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetIntervalCompletionProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetIntervalCompletionProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetIntervalCompletionProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetIntervalReconstructionProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetIntervalReconstructionProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetIntervalReconstructionProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetLogMessageProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetLogMessageProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetLogMessageProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetLogMessageProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetProcessingCompletionBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetProcessingCompletionBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetProcessingCompletionBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetProcessingCompletionBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetRepeatedBeginEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetRepeatedBeginEventProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetRepeatedBeginEventProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetTimedOutBeginEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetTimedOutBeginEventProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetTimedOutBeginEventProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetUnmatchedEndEventProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) SetUnmatchedEndEventProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetUnmatchedEndEventProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Set_intervalEndHandlerSync is a synchronous wrapper around [SignpostSupportObjectExtractor.Set_intervalEndHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) Set_intervalEndHandlerSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.Set_intervalEndHandler(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Set_stopProcessingBlockSync is a synchronous wrapper around [SignpostSupportObjectExtractor.Set_stopProcessingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectExtractor) Set_stopProcessingBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.Set_stopProcessingBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

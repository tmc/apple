// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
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
//   - [SignpostSupportObjectExtractor.Dealloc]
//   - [SignpostSupportObjectExtractor._checkProcessingConfiguration]
//   - [SignpostSupportObjectExtractor._hasSignpostProcessingBlock]
//   - [SignpostSupportObjectExtractor._isTrackingIntervals]
//   - [SignpostSupportObjectExtractor._loggingSupportStreamPredicateFromFiltersWithForLiveStreaming]
//   - [SignpostSupportObjectExtractor._processSignpostEventShouldReport]
//   - [SignpostSupportObjectExtractor._processSignpostSupportLogMessage]
//   - [SignpostSupportObjectExtractor._processingCompleted]
//   - [SignpostSupportObjectExtractor._shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport]
//   - [SignpostSupportObjectExtractor.FinishProcessingSerializedData]
//   - [SignpostSupportObjectExtractor.ProcessSerializedObjectsFromDataErrorOut]
//   - [SignpostSupportObjectExtractor.StopProcessing]
//   - [SignpostSupportObjectExtractor._hasNonPredicateFirstPassFilter]
//   - [SignpostSupportObjectExtractor._startDeserializationProcessing]
//   - [SignpostSupportObjectExtractor._calculateRawFilterPredicate]
//   - [SignpostSupportObjectExtractor._eventPassesFilters]
//   - [SignpostSupportObjectExtractor._eventPassesWithPidUniquePidProcessNameSubsystemCategory]
//   - [SignpostSupportObjectExtractor._generateIntervalFromEndShouldReport]
//   - [SignpostSupportObjectExtractor._hasNonObjectFilters]
//   - [SignpostSupportObjectExtractor._hasProcessingBlock]
//   - [SignpostSupportObjectExtractor._hasSupportedFilterConfiguration]
//   - [SignpostSupportObjectExtractor._processInternalSignpostEventShouldReport]
//   - [SignpostSupportObjectExtractor._shouldProcessEventShouldReport]
//   - [SignpostSupportObjectExtractor.ProcessIntervalIsAnimation]
//   - [SignpostSupportObjectExtractor.ProcessSerializedObjectsFromSignpostFileErrorOut]
//   - [SignpostSupportObjectExtractor.ProcessSynthesizedIntervalSplitEvent]
//   - [SignpostSupportObjectExtractor.IntervalBuilder]
//   - [SignpostSupportObjectExtractor.ProcessedEventCount]
//   - [SignpostSupportObjectExtractor.SetProcessedEventCount]
//   - [SignpostSupportObjectExtractor.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostSupportObjectExtractor.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [SignpostSupportObjectExtractor.TimedOutBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor._shouldStopProcessing]
//   - [SignpostSupportObjectExtractor.Set_shouldStopProcessing]
//   - [SignpostSupportObjectExtractor.CompletionSemaphore]
//   - [SignpostSupportObjectExtractor.SyncSem]
//   - [SignpostSupportObjectExtractor.CurrentBootUUID]
//   - [SignpostSupportObjectExtractor.SetCurrentBootUUID]
//   - [SignpostSupportObjectExtractor.RawFilterPredicate]
//   - [SignpostSupportObjectExtractor.SetRawFilterPredicate]
//   - [SignpostSupportObjectExtractor._notificationTimeout]
//   - [SignpostSupportObjectExtractor.Set_notificationTimeout]
//   - [SignpostSupportObjectExtractor.NotificationProcessingQueue]
//   - [SignpostSupportObjectExtractor.SetNotificationProcessingQueue]
//   - [SignpostSupportObjectExtractor._liveStream]
//   - [SignpostSupportObjectExtractor.Set_liveStream]
//   - [SignpostSupportObjectExtractor._stopProcessingBlock]
//   - [SignpostSupportObjectExtractor.Set_stopProcessingBlock]
//   - [SignpostSupportObjectExtractor._intervalEndHandler]
//   - [SignpostSupportObjectExtractor.Set_intervalEndHandler]
//   - [SignpostSupportObjectExtractor.SkipAnimationStateTrackingOptimization]
//   - [SignpostSupportObjectExtractor.SetSkipAnimationStateTrackingOptimization]
//   - [SignpostSupportObjectExtractor.DisableGeneratorProcessing]
//   - [SignpostSupportObjectExtractor.SetDisableGeneratorProcessing]
//   - [SignpostSupportObjectExtractor.CachedTimebaseRatio]
//   - [SignpostSupportObjectExtractor.SetCachedTimebaseRatio]
//   - [SignpostSupportObjectExtractor.SubsystemCategoryFilter]
//   - [SignpostSupportObjectExtractor.SetSubsystemCategoryFilter]
//   - [SignpostSupportObjectExtractor.ProcessNameFilter]
//   - [SignpostSupportObjectExtractor.SetProcessNameFilter]
//   - [SignpostSupportObjectExtractor.PidFilter]
//   - [SignpostSupportObjectExtractor.SetPidFilter]
//   - [SignpostSupportObjectExtractor.UniquePidFilter]
//   - [SignpostSupportObjectExtractor.SetUniquePidFilter]
//   - [SignpostSupportObjectExtractor.FilterPredicateString]
//   - [SignpostSupportObjectExtractor.SetFilterPredicateString]
//   - [SignpostSupportObjectExtractor.FilterPredicate]
//   - [SignpostSupportObjectExtractor.SetFilterPredicate]
//   - [SignpostSupportObjectExtractor.ObjectFilter]
//   - [SignpostSupportObjectExtractor.SetObjectFilter]
//   - [SignpostSupportObjectExtractor.ShouldComposeMetadataString]
//   - [SignpostSupportObjectExtractor.SetShouldComposeMetadataString]
//   - [SignpostSupportObjectExtractor.IncludeMetalAnalysis]
//   - [SignpostSupportObjectExtractor.SetIncludeMetalAnalysis]
//   - [SignpostSupportObjectExtractor.TargetPlatform]
//   - [SignpostSupportObjectExtractor.SetTargetPlatform]
//   - [SignpostSupportObjectExtractor.BeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.EndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.RepeatedBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.UnmatchedEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.IntervalReconstructionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [SignpostSupportObjectExtractor.EmitEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [SignpostSupportObjectExtractor.IntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.AnimationIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [SignpostSupportObjectExtractor.LogMessageProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [SignpostSupportObjectExtractor.DeviceRebootProcessingBlock]
//   - [SignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [SignpostSupportObjectExtractor.ProcessingCompletionBlock]
//   - [SignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [SignpostSupportObjectExtractor.AnimationFirstFrameGraceTimeController]
//   - [SignpostSupportObjectExtractor.Hash]
//   - [SignpostSupportObjectExtractor.Superclass]
//   - [SignpostSupportObjectExtractor.Description]
//   - [SignpostSupportObjectExtractor.DebugDescription]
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
//   - [ISignpostSupportObjectExtractor.Dealloc]
//   - [ISignpostSupportObjectExtractor._checkProcessingConfiguration]
//   - [ISignpostSupportObjectExtractor._hasSignpostProcessingBlock]
//   - [ISignpostSupportObjectExtractor._isTrackingIntervals]
//   - [ISignpostSupportObjectExtractor._loggingSupportStreamPredicateFromFiltersWithForLiveStreaming]
//   - [ISignpostSupportObjectExtractor._processSignpostEventShouldReport]
//   - [ISignpostSupportObjectExtractor._processSignpostSupportLogMessage]
//   - [ISignpostSupportObjectExtractor._processingCompleted]
//   - [ISignpostSupportObjectExtractor._shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport]
//   - [ISignpostSupportObjectExtractor.FinishProcessingSerializedData]
//   - [ISignpostSupportObjectExtractor.ProcessSerializedObjectsFromDataErrorOut]
//   - [ISignpostSupportObjectExtractor.StopProcessing]
//   - [ISignpostSupportObjectExtractor._hasNonPredicateFirstPassFilter]
//   - [ISignpostSupportObjectExtractor._startDeserializationProcessing]
//   - [ISignpostSupportObjectExtractor._calculateRawFilterPredicate]
//   - [ISignpostSupportObjectExtractor._eventPassesFilters]
//   - [ISignpostSupportObjectExtractor._eventPassesWithPidUniquePidProcessNameSubsystemCategory]
//   - [ISignpostSupportObjectExtractor._generateIntervalFromEndShouldReport]
//   - [ISignpostSupportObjectExtractor._hasNonObjectFilters]
//   - [ISignpostSupportObjectExtractor._hasProcessingBlock]
//   - [ISignpostSupportObjectExtractor._hasSupportedFilterConfiguration]
//   - [ISignpostSupportObjectExtractor._processInternalSignpostEventShouldReport]
//   - [ISignpostSupportObjectExtractor._shouldProcessEventShouldReport]
//   - [ISignpostSupportObjectExtractor.ProcessIntervalIsAnimation]
//   - [ISignpostSupportObjectExtractor.ProcessSerializedObjectsFromSignpostFileErrorOut]
//   - [ISignpostSupportObjectExtractor.ProcessSynthesizedIntervalSplitEvent]
//   - [ISignpostSupportObjectExtractor.IntervalBuilder]
//   - [ISignpostSupportObjectExtractor.ProcessedEventCount]
//   - [ISignpostSupportObjectExtractor.SetProcessedEventCount]
//   - [ISignpostSupportObjectExtractor.BuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostSupportObjectExtractor.SetBuildSkyLightAnimationCompositeIntervalTimelines]
//   - [ISignpostSupportObjectExtractor.TimedOutBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetTimedOutBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor._shouldStopProcessing]
//   - [ISignpostSupportObjectExtractor.Set_shouldStopProcessing]
//   - [ISignpostSupportObjectExtractor.CompletionSemaphore]
//   - [ISignpostSupportObjectExtractor.SyncSem]
//   - [ISignpostSupportObjectExtractor.CurrentBootUUID]
//   - [ISignpostSupportObjectExtractor.SetCurrentBootUUID]
//   - [ISignpostSupportObjectExtractor.RawFilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetRawFilterPredicate]
//   - [ISignpostSupportObjectExtractor._notificationTimeout]
//   - [ISignpostSupportObjectExtractor.Set_notificationTimeout]
//   - [ISignpostSupportObjectExtractor.NotificationProcessingQueue]
//   - [ISignpostSupportObjectExtractor.SetNotificationProcessingQueue]
//   - [ISignpostSupportObjectExtractor._liveStream]
//   - [ISignpostSupportObjectExtractor.Set_liveStream]
//   - [ISignpostSupportObjectExtractor._stopProcessingBlock]
//   - [ISignpostSupportObjectExtractor.Set_stopProcessingBlock]
//   - [ISignpostSupportObjectExtractor._intervalEndHandler]
//   - [ISignpostSupportObjectExtractor.Set_intervalEndHandler]
//   - [ISignpostSupportObjectExtractor.SkipAnimationStateTrackingOptimization]
//   - [ISignpostSupportObjectExtractor.SetSkipAnimationStateTrackingOptimization]
//   - [ISignpostSupportObjectExtractor.DisableGeneratorProcessing]
//   - [ISignpostSupportObjectExtractor.SetDisableGeneratorProcessing]
//   - [ISignpostSupportObjectExtractor.CachedTimebaseRatio]
//   - [ISignpostSupportObjectExtractor.SetCachedTimebaseRatio]
//   - [ISignpostSupportObjectExtractor.SubsystemCategoryFilter]
//   - [ISignpostSupportObjectExtractor.SetSubsystemCategoryFilter]
//   - [ISignpostSupportObjectExtractor.ProcessNameFilter]
//   - [ISignpostSupportObjectExtractor.SetProcessNameFilter]
//   - [ISignpostSupportObjectExtractor.PidFilter]
//   - [ISignpostSupportObjectExtractor.SetPidFilter]
//   - [ISignpostSupportObjectExtractor.UniquePidFilter]
//   - [ISignpostSupportObjectExtractor.SetUniquePidFilter]
//   - [ISignpostSupportObjectExtractor.FilterPredicateString]
//   - [ISignpostSupportObjectExtractor.SetFilterPredicateString]
//   - [ISignpostSupportObjectExtractor.FilterPredicate]
//   - [ISignpostSupportObjectExtractor.SetFilterPredicate]
//   - [ISignpostSupportObjectExtractor.ObjectFilter]
//   - [ISignpostSupportObjectExtractor.SetObjectFilter]
//   - [ISignpostSupportObjectExtractor.ShouldComposeMetadataString]
//   - [ISignpostSupportObjectExtractor.SetShouldComposeMetadataString]
//   - [ISignpostSupportObjectExtractor.IncludeMetalAnalysis]
//   - [ISignpostSupportObjectExtractor.SetIncludeMetalAnalysis]
//   - [ISignpostSupportObjectExtractor.TargetPlatform]
//   - [ISignpostSupportObjectExtractor.SetTargetPlatform]
//   - [ISignpostSupportObjectExtractor.BeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.EndEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetEndEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.RepeatedBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetRepeatedBeginEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.UnmatchedEndEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetUnmatchedEndEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.IntervalReconstructionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetIntervalReconstructionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.EmitEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetEmitEventProcessingBlock]
//   - [ISignpostSupportObjectExtractor.IntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetIntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.AnimationIntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetAnimationIntervalCompletionProcessingBlock]
//   - [ISignpostSupportObjectExtractor.LogMessageProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetLogMessageProcessingBlock]
//   - [ISignpostSupportObjectExtractor.DeviceRebootProcessingBlock]
//   - [ISignpostSupportObjectExtractor.SetDeviceRebootProcessingBlock]
//   - [ISignpostSupportObjectExtractor.ProcessingCompletionBlock]
//   - [ISignpostSupportObjectExtractor.SetProcessingCompletionBlock]
//   - [ISignpostSupportObjectExtractor.AnimationFirstFrameGraceTimeController]
//   - [ISignpostSupportObjectExtractor.Hash]
//   - [ISignpostSupportObjectExtractor.Superclass]
//   - [ISignpostSupportObjectExtractor.Description]
//   - [ISignpostSupportObjectExtractor.DebugDescription]
type ISignpostSupportObjectExtractor interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	_checkProcessingConfiguration() objectivec.IObject
	_hasSignpostProcessingBlock() bool
	_isTrackingIntervals() bool
	_loggingSupportStreamPredicateFromFiltersWithForLiveStreaming(streaming bool) objectivec.IObject
	_processSignpostEventShouldReport(event objectivec.IObject, report bool) bool
	_processSignpostSupportLogMessage(message objectivec.IObject) bool
	_processingCompleted(completed objectivec.IObject)
	_shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject, report *bool) bool
	FinishProcessingSerializedData()
	ProcessSerializedObjectsFromDataErrorOut(data objectivec.IObject, out []objectivec.IObject) bool
	StopProcessing()
	_hasNonPredicateFirstPassFilter() bool
	_startDeserializationProcessing() objectivec.IObject
	_calculateRawFilterPredicate() objectivec.IObject
	_eventPassesFilters(filters objectivec.IObject) bool
	_eventPassesWithPidUniquePidProcessNameSubsystemCategory(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) bool
	_generateIntervalFromEndShouldReport(end objectivec.IObject, report bool) bool
	_hasNonObjectFilters() bool
	_hasProcessingBlock() bool
	_hasSupportedFilterConfiguration() bool
	_processInternalSignpostEventShouldReport(event objectivec.IObject, report bool) bool
	_shouldProcessEventShouldReport(event objectivec.IObject, report *bool) bool
	ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool
	ProcessSerializedObjectsFromSignpostFileErrorOut(file objectivec.IObject, out []objectivec.IObject) bool
	ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject)
	IntervalBuilder() ISignpostIntervalBuilder
	ProcessedEventCount() uint64
	SetProcessedEventCount(value uint64)
	BuildSkyLightAnimationCompositeIntervalTimelines() bool
	SetBuildSkyLightAnimationCompositeIntervalTimelines(value bool)
	TimedOutBeginEventProcessingBlock() unsafe.Pointer
	SetTimedOutBeginEventProcessingBlock(value unsafe.Pointer)
	_shouldStopProcessing() bool
	Set_shouldStopProcessing(value bool)
	CompletionSemaphore() objectivec.Object
	SyncSem() objectivec.Object
	CurrentBootUUID() foundation.NSUUID
	SetCurrentBootUUID(value foundation.NSUUID)
	RawFilterPredicate() foundation.NSPredicate
	SetRawFilterPredicate(value foundation.NSPredicate)
	_notificationTimeout() uint64
	Set_notificationTimeout(value uint64)
	NotificationProcessingQueue() objectivec.Object
	SetNotificationProcessingQueue(value objectivec.Object)
	_liveStream() unsafe.Pointer
	Set_liveStream(value unsafe.Pointer)
	_stopProcessingBlock() unsafe.Pointer
	Set_stopProcessingBlock(value unsafe.Pointer)
	_intervalEndHandler() unsafe.Pointer
	Set_intervalEndHandler(value unsafe.Pointer)
	SkipAnimationStateTrackingOptimization() bool
	SetSkipAnimationStateTrackingOptimization(value bool)
	DisableGeneratorProcessing() bool
	SetDisableGeneratorProcessing(value bool)
	CachedTimebaseRatio() float64
	SetCachedTimebaseRatio(value float64)
	SubsystemCategoryFilter() ISignpostSupportSubsystemCategoryFilter
	SetSubsystemCategoryFilter(value ISignpostSupportSubsystemCategoryFilter)
	ProcessNameFilter() ISignpostSupportExactProcessNameFilter
	SetProcessNameFilter(value ISignpostSupportExactProcessNameFilter)
	PidFilter() ISignpostSupportPIDFilter
	SetPidFilter(value ISignpostSupportPIDFilter)
	UniquePidFilter() ISignpostSupportUniquePIDFilter
	SetUniquePidFilter(value ISignpostSupportUniquePIDFilter)
	FilterPredicateString() string
	SetFilterPredicateString(value string)
	FilterPredicate() foundation.NSPredicate
	SetFilterPredicate(value foundation.NSPredicate)
	ObjectFilter() ISignpostSupportObjectFilter
	SetObjectFilter(value ISignpostSupportObjectFilter)
	ShouldComposeMetadataString() bool
	SetShouldComposeMetadataString(value bool)
	IncludeMetalAnalysis() bool
	SetIncludeMetalAnalysis(value bool)
	TargetPlatform() uint64
	SetTargetPlatform(value uint64)
	BeginEventProcessingBlock() unsafe.Pointer
	SetBeginEventProcessingBlock(value unsafe.Pointer)
	EndEventProcessingBlock() unsafe.Pointer
	SetEndEventProcessingBlock(value unsafe.Pointer)
	RepeatedBeginEventProcessingBlock() unsafe.Pointer
	SetRepeatedBeginEventProcessingBlock(value unsafe.Pointer)
	UnmatchedEndEventProcessingBlock() unsafe.Pointer
	SetUnmatchedEndEventProcessingBlock(value unsafe.Pointer)
	IntervalReconstructionProcessingBlock() unsafe.Pointer
	SetIntervalReconstructionProcessingBlock(value unsafe.Pointer)
	EmitEventProcessingBlock() unsafe.Pointer
	SetEmitEventProcessingBlock(value unsafe.Pointer)
	IntervalCompletionProcessingBlock() unsafe.Pointer
	SetIntervalCompletionProcessingBlock(value unsafe.Pointer)
	AnimationIntervalCompletionProcessingBlock() unsafe.Pointer
	SetAnimationIntervalCompletionProcessingBlock(value unsafe.Pointer)
	LogMessageProcessingBlock() unsafe.Pointer
	SetLogMessageProcessingBlock(value unsafe.Pointer)
	DeviceRebootProcessingBlock() unsafe.Pointer
	SetDeviceRebootProcessingBlock(value unsafe.Pointer)
	ProcessingCompletionBlock() unsafe.Pointer
	SetProcessingCompletionBlock(value unsafe.Pointer)
	AnimationFirstFrameGraceTimeController() ISignpostSupportAnimationGraceTimeController
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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

func (s SignpostSupportObjectExtractor) Dealloc() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dealloc"))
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
func (s SignpostSupportObjectExtractor) _shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject, report *bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:"), pid, pid2, name, subsystem, category, report)
	return rv
}

// ShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport is an exported wrapper for the private method _shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport.
func (s SignpostSupportObjectExtractor) ShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject, report *bool) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:"}
		return false, err
	}
	return s._shouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport(pid, pid2, name, subsystem, category, report), nil
}

// CanShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport reports whether the receiver responds to the private selector _shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:.
func (s SignpostSupportObjectExtractor) CanShouldBuildEventWithPidUniquePidProcessNameSubsystemCategoryShouldReport() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_shouldBuildEventWithPid:uniquePid:processName:subsystem:category:shouldReport:"))
}
func (s SignpostSupportObjectExtractor) FinishProcessingSerializedData() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("finishProcessingSerializedData"))
}
func (s SignpostSupportObjectExtractor) ProcessSerializedObjectsFromDataErrorOut(data objectivec.IObject, out []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processSerializedObjectsFromData:errorOut:"), data, objectivec.IObjectSliceToNSArray(out))
	return rv
}
func (s SignpostSupportObjectExtractor) StopProcessing() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stopProcessing"))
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
func (s SignpostSupportObjectExtractor) _eventPassesWithPidUniquePidProcessNameSubsystemCategory(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_eventPassesWithPid:uniquePid:processName:subsystem:category:"), pid, pid2, name, subsystem, category)
	return rv
}

// EventPassesWithPidUniquePidProcessNameSubsystemCategory is an exported wrapper for the private method _eventPassesWithPidUniquePidProcessNameSubsystemCategory.
func (s SignpostSupportObjectExtractor) EventPassesWithPidUniquePidProcessNameSubsystemCategory(pid int, pid2 uint64, name objectivec.IObject, subsystem objectivec.IObject, category objectivec.IObject) (bool, error) {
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
func (s SignpostSupportObjectExtractor) _shouldProcessEventShouldReport(event objectivec.IObject, report *bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_shouldProcessEvent:shouldReport:"), event, report)
	return rv
}

// ShouldProcessEventShouldReport is an exported wrapper for the private method _shouldProcessEventShouldReport.
func (s SignpostSupportObjectExtractor) ShouldProcessEventShouldReport(event objectivec.IObject, report *bool) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_shouldProcessEvent:shouldReport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shouldProcessEvent:shouldReport:"}
		return false, err
	}
	return s._shouldProcessEventShouldReport(event, report), nil
}

// CanShouldProcessEventShouldReport reports whether the receiver responds to the private selector _shouldProcessEvent:shouldReport:.
func (s SignpostSupportObjectExtractor) CanShouldProcessEventShouldReport() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_shouldProcessEvent:shouldReport:"))
}
func (s SignpostSupportObjectExtractor) ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processInterval:isAnimation:"), interval, animation)
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSerializedObjectsFromSignpostFileErrorOut(file objectivec.IObject, out []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("processSerializedObjectsFromSignpostFile:errorOut:"), file, objectivec.IObjectSliceToNSArray(out))
	return rv
}
func (s SignpostSupportObjectExtractor) ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processSynthesizedIntervalSplitEvent:"), event)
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

func (s SignpostSupportObjectExtractor) IntervalBuilder() ISignpostIntervalBuilder {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("intervalBuilder"))
	return SignpostIntervalBuilderFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) ProcessedEventCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("processedEventCount"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetProcessedEventCount(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessedEventCount:"), value)
}
func (s SignpostSupportObjectExtractor) BuildSkyLightAnimationCompositeIntervalTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("buildSkyLightAnimationCompositeIntervalTimelines"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetBuildSkyLightAnimationCompositeIntervalTimelines(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBuildSkyLightAnimationCompositeIntervalTimelines:"), value)
}
func (s SignpostSupportObjectExtractor) TimedOutBeginEventProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("timedOutBeginEventProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetTimedOutBeginEventProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTimedOutBeginEventProcessingBlock:"), value)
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
func (s SignpostSupportObjectExtractor) CompletionSemaphore() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("completionSemaphore"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SyncSem() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("syncSem"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) CurrentBootUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("currentBootUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetCurrentBootUUID(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCurrentBootUUID:"), value)
}
func (s SignpostSupportObjectExtractor) RawFilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("rawFilterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetRawFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRawFilterPredicate:"), value)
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
func (s SignpostSupportObjectExtractor) NotificationProcessingQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("notificationProcessingQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetNotificationProcessingQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNotificationProcessingQueue:"), value)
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
func (s SignpostSupportObjectExtractor) _stopProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("_stopProcessingBlock"))
	return rv
}

// CanStopProcessingBlock reports whether the receiver responds to the private selector _stopProcessingBlock.
func (s SignpostSupportObjectExtractor) CanStopProcessingBlock() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_stopProcessingBlock"))
}

// StopProcessingBlock is an exported wrapper for the private property _stopProcessingBlock.
func (s SignpostSupportObjectExtractor) StopProcessingBlock() (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_stopProcessingBlock")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_stopProcessingBlock"}
	}
	return s._stopProcessingBlock(), nil
}
func (s SignpostSupportObjectExtractor) Set_stopProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_stopProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) _intervalEndHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("_intervalEndHandler"))
	return rv
}

// CanIntervalEndHandler reports whether the receiver responds to the private selector _intervalEndHandler.
func (s SignpostSupportObjectExtractor) CanIntervalEndHandler() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_intervalEndHandler"))
}

// IntervalEndHandler is an exported wrapper for the private property _intervalEndHandler.
func (s SignpostSupportObjectExtractor) IntervalEndHandler() (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_intervalEndHandler")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_intervalEndHandler"}
	}
	return s._intervalEndHandler(), nil
}
func (s SignpostSupportObjectExtractor) Set_intervalEndHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_intervalEndHandler:"), value)
}
func (s SignpostSupportObjectExtractor) SkipAnimationStateTrackingOptimization() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("skipAnimationStateTrackingOptimization"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetSkipAnimationStateTrackingOptimization(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSkipAnimationStateTrackingOptimization:"), value)
}
func (s SignpostSupportObjectExtractor) DisableGeneratorProcessing() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("disableGeneratorProcessing"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetDisableGeneratorProcessing(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisableGeneratorProcessing:"), value)
}
func (s SignpostSupportObjectExtractor) CachedTimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("cachedTimebaseRatio"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetCachedTimebaseRatio(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCachedTimebaseRatio:"), value)
}
func (s SignpostSupportObjectExtractor) SubsystemCategoryFilter() ISignpostSupportSubsystemCategoryFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystemCategoryFilter"))
	return SignpostSupportSubsystemCategoryFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetSubsystemCategoryFilter(value ISignpostSupportSubsystemCategoryFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSubsystemCategoryFilter:"), value)
}
func (s SignpostSupportObjectExtractor) ProcessNameFilter() ISignpostSupportExactProcessNameFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameFilter"))
	return SignpostSupportExactProcessNameFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetProcessNameFilter(value ISignpostSupportExactProcessNameFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessNameFilter:"), value)
}
func (s SignpostSupportObjectExtractor) PidFilter() ISignpostSupportPIDFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pidFilter"))
	return SignpostSupportPIDFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetPidFilter(value ISignpostSupportPIDFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPidFilter:"), value)
}
func (s SignpostSupportObjectExtractor) UniquePidFilter() ISignpostSupportUniquePIDFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uniquePidFilter"))
	return SignpostSupportUniquePIDFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetUniquePidFilter(value ISignpostSupportUniquePIDFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUniquePidFilter:"), value)
}
func (s SignpostSupportObjectExtractor) FilterPredicateString() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filterPredicateString"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObjectExtractor) SetFilterPredicateString(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFilterPredicateString:"), objc.String(value))
}
func (s SignpostSupportObjectExtractor) FilterPredicate() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filterPredicate"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetFilterPredicate(value foundation.NSPredicate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFilterPredicate:"), value)
}
func (s SignpostSupportObjectExtractor) ObjectFilter() ISignpostSupportObjectFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("objectFilter"))
	return SignpostSupportObjectFilterFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) SetObjectFilter(value ISignpostSupportObjectFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setObjectFilter:"), value)
}
func (s SignpostSupportObjectExtractor) ShouldComposeMetadataString() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("shouldComposeMetadataString"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetShouldComposeMetadataString(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setShouldComposeMetadataString:"), value)
}
func (s SignpostSupportObjectExtractor) IncludeMetalAnalysis() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeMetalAnalysis"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetIncludeMetalAnalysis(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIncludeMetalAnalysis:"), value)
}
func (s SignpostSupportObjectExtractor) TargetPlatform() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("targetPlatform"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetTargetPlatform(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTargetPlatform:"), value)
}
func (s SignpostSupportObjectExtractor) BeginEventProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("beginEventProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetBeginEventProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBeginEventProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) EndEventProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("endEventProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetEndEventProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndEventProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) RepeatedBeginEventProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("repeatedBeginEventProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetRepeatedBeginEventProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRepeatedBeginEventProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) UnmatchedEndEventProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("unmatchedEndEventProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetUnmatchedEndEventProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUnmatchedEndEventProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) IntervalReconstructionProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("intervalReconstructionProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetIntervalReconstructionProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIntervalReconstructionProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) EmitEventProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("emitEventProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetEmitEventProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEmitEventProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) IntervalCompletionProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("intervalCompletionProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetIntervalCompletionProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setIntervalCompletionProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) AnimationIntervalCompletionProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("animationIntervalCompletionProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetAnimationIntervalCompletionProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAnimationIntervalCompletionProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) LogMessageProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("logMessageProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetLogMessageProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLogMessageProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) DeviceRebootProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("deviceRebootProcessingBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetDeviceRebootProcessingBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeviceRebootProcessingBlock:"), value)
}
func (s SignpostSupportObjectExtractor) ProcessingCompletionBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("processingCompletionBlock"))
	return rv
}
func (s SignpostSupportObjectExtractor) SetProcessingCompletionBlock(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProcessingCompletionBlock:"), value)
}
func (s SignpostSupportObjectExtractor) AnimationFirstFrameGraceTimeController() ISignpostSupportAnimationGraceTimeController {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("animationFirstFrameGraceTimeController"))
	return SignpostSupportAnimationGraceTimeControllerFromID(objc.ID(rv))
}
func (s SignpostSupportObjectExtractor) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostSupportObjectExtractor) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SignpostSupportObjectExtractor) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObjectExtractor) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerSession] class.
var (
	_SSCAMetalLayerSessionClass     SSCAMetalLayerSessionClass
	_SSCAMetalLayerSessionClassOnce sync.Once
)

func getSSCAMetalLayerSessionClass() SSCAMetalLayerSessionClass {
	_SSCAMetalLayerSessionClassOnce.Do(func() {
		_SSCAMetalLayerSessionClass = SSCAMetalLayerSessionClass{class: objc.GetClass("SSCAMetalLayerSession")}
	})
	return _SSCAMetalLayerSessionClass
}

// GetSSCAMetalLayerSessionClass returns the class object for SSCAMetalLayerSession.
func GetSSCAMetalLayerSessionClass() SSCAMetalLayerSessionClass {
	return getSSCAMetalLayerSessionClass()
}

type SSCAMetalLayerSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerSessionClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerSessionClass) Alloc() SSCAMetalLayerSession {
	rv := objc.SendIfResponds[SSCAMetalLayerSession](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerSession._dictionaryRepresentation]
//   - [SSCAMetalLayerSession._ingestAggregationTimebaseRatioParentClientSessionParentAccumulator]
//   - [SSCAMetalLayerSession._ingestConfigurationInterval]
//   - [SSCAMetalLayerSession._ingestOnGlassDrawableInterval]
//   - [SSCAMetalLayerSession._ingestShaderCompilerStatsInterval]
//   - [SSCAMetalLayerSession._sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut]
//   - [SSCAMetalLayerSession.CachedStats]
//   - [SSCAMetalLayerSession.SetCachedStats]
//   - [SSCAMetalLayerSession.ConfigurationTimeline]
//   - [SSCAMetalLayerSession.DictionaryRepresentation]
//   - [SSCAMetalLayerSession.DurationMachContinuousTime]
//   - [SSCAMetalLayerSession.DurationMs]
//   - [SSCAMetalLayerSession.DurationNanoseconds]
//   - [SSCAMetalLayerSession.DurationSeconds]
//   - [SSCAMetalLayerSession.EndDate]
//   - [SSCAMetalLayerSession.EndMachContinuousTime]
//   - [SSCAMetalLayerSession.EndMs]
//   - [SSCAMetalLayerSession.EndNanoseconds]
//   - [SSCAMetalLayerSession.EndSeconds]
//   - [SSCAMetalLayerSession.InFlightStats]
//   - [SSCAMetalLayerSession.SetInFlightStats]
//   - [SSCAMetalLayerSession.IncludeTimelines]
//   - [SSCAMetalLayerSession.JsonDescription]
//   - [SSCAMetalLayerSession.LayerID]
//   - [SSCAMetalLayerSession.LayerSessionFilteredToStartDateEndDateErrorOut]
//   - [SSCAMetalLayerSession.LayerSessionFilteredToStartMCTEndMCTErrorOut]
//   - [SSCAMetalLayerSession.MutableConfigurationTimeline]
//   - [SSCAMetalLayerSession.MutableOnGlassDrawableIntervalTimeline]
//   - [SSCAMetalLayerSession.SetMutableOnGlassDrawableIntervalTimeline]
//   - [SSCAMetalLayerSession.MutableStatsTimeline]
//   - [SSCAMetalLayerSession.OnGlassDrawableIntervalStats]
//   - [SSCAMetalLayerSession.OnGlassDrawableIntervalTimeline]
//   - [SSCAMetalLayerSession.ShaderCompilerStats]
//   - [SSCAMetalLayerSession.SetShaderCompilerStats]
//   - [SSCAMetalLayerSession.StartDate]
//   - [SSCAMetalLayerSession.StartMachContinuousTime]
//   - [SSCAMetalLayerSession.StartMs]
//   - [SSCAMetalLayerSession.StartNanoseconds]
//   - [SSCAMetalLayerSession.StartSeconds]
//   - [SSCAMetalLayerSession.StatsTimeline]
//   - [SSCAMetalLayerSession.TimebaseRatio]
//   - [SSCAMetalLayerSession.TotalSessionStats]
//   - [SSCAMetalLayerSession.InitWithIDIncludeTimelinesTimebaseRatio]
//   - [SSCAMetalLayerSession.DebugDescription]
//   - [SSCAMetalLayerSession.Description]
//   - [SSCAMetalLayerSession.Hash]
//   - [SSCAMetalLayerSession.Superclass]
type SSCAMetalLayerSession struct {
	objectivec.Object
}

// SSCAMetalLayerSessionFromID constructs a [SSCAMetalLayerSession] from an objc.ID.
func SSCAMetalLayerSessionFromID(id objc.ID) SSCAMetalLayerSession {
	return SSCAMetalLayerSession{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerSession implements ISSCAMetalLayerSession.
var _ ISSCAMetalLayerSession = SSCAMetalLayerSession{}

// An interface definition for the [SSCAMetalLayerSession] class.
//
// # Methods
//
//   - [ISSCAMetalLayerSession._dictionaryRepresentation]
//   - [ISSCAMetalLayerSession._ingestAggregationTimebaseRatioParentClientSessionParentAccumulator]
//   - [ISSCAMetalLayerSession._ingestConfigurationInterval]
//   - [ISSCAMetalLayerSession._ingestOnGlassDrawableInterval]
//   - [ISSCAMetalLayerSession._ingestShaderCompilerStatsInterval]
//   - [ISSCAMetalLayerSession._sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut]
//   - [ISSCAMetalLayerSession.CachedStats]
//   - [ISSCAMetalLayerSession.SetCachedStats]
//   - [ISSCAMetalLayerSession.ConfigurationTimeline]
//   - [ISSCAMetalLayerSession.DictionaryRepresentation]
//   - [ISSCAMetalLayerSession.DurationMachContinuousTime]
//   - [ISSCAMetalLayerSession.DurationMs]
//   - [ISSCAMetalLayerSession.DurationNanoseconds]
//   - [ISSCAMetalLayerSession.DurationSeconds]
//   - [ISSCAMetalLayerSession.EndDate]
//   - [ISSCAMetalLayerSession.EndMachContinuousTime]
//   - [ISSCAMetalLayerSession.EndMs]
//   - [ISSCAMetalLayerSession.EndNanoseconds]
//   - [ISSCAMetalLayerSession.EndSeconds]
//   - [ISSCAMetalLayerSession.InFlightStats]
//   - [ISSCAMetalLayerSession.SetInFlightStats]
//   - [ISSCAMetalLayerSession.IncludeTimelines]
//   - [ISSCAMetalLayerSession.JsonDescription]
//   - [ISSCAMetalLayerSession.LayerID]
//   - [ISSCAMetalLayerSession.LayerSessionFilteredToStartDateEndDateErrorOut]
//   - [ISSCAMetalLayerSession.LayerSessionFilteredToStartMCTEndMCTErrorOut]
//   - [ISSCAMetalLayerSession.MutableConfigurationTimeline]
//   - [ISSCAMetalLayerSession.MutableOnGlassDrawableIntervalTimeline]
//   - [ISSCAMetalLayerSession.SetMutableOnGlassDrawableIntervalTimeline]
//   - [ISSCAMetalLayerSession.MutableStatsTimeline]
//   - [ISSCAMetalLayerSession.OnGlassDrawableIntervalStats]
//   - [ISSCAMetalLayerSession.OnGlassDrawableIntervalTimeline]
//   - [ISSCAMetalLayerSession.ShaderCompilerStats]
//   - [ISSCAMetalLayerSession.SetShaderCompilerStats]
//   - [ISSCAMetalLayerSession.StartDate]
//   - [ISSCAMetalLayerSession.StartMachContinuousTime]
//   - [ISSCAMetalLayerSession.StartMs]
//   - [ISSCAMetalLayerSession.StartNanoseconds]
//   - [ISSCAMetalLayerSession.StartSeconds]
//   - [ISSCAMetalLayerSession.StatsTimeline]
//   - [ISSCAMetalLayerSession.TimebaseRatio]
//   - [ISSCAMetalLayerSession.TotalSessionStats]
//   - [ISSCAMetalLayerSession.InitWithIDIncludeTimelinesTimebaseRatio]
//   - [ISSCAMetalLayerSession.DebugDescription]
//   - [ISSCAMetalLayerSession.Description]
//   - [ISSCAMetalLayerSession.Hash]
//   - [ISSCAMetalLayerSession.Superclass]
type ISSCAMetalLayerSession interface {
	objectivec.IObject

	// Topic: Methods

	_dictionaryRepresentation(representation bool) objectivec.IObject
	_ingestAggregationTimebaseRatioParentClientSessionParentAccumulator(aggregation objectivec.IObject, ratio float64, session objectivec.IObject, accumulator objectivec.IObject) objectivec.IObject
	_ingestConfigurationInterval(interval objectivec.IObject) objectivec.IObject
	_ingestOnGlassDrawableInterval(interval objectivec.IObject) objectivec.IObject
	_ingestShaderCompilerStatsInterval(interval objectivec.IObject) objectivec.IObject
	_sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut(results objectivec.IObject, timeline objectivec.IObject, timeline2 objectivec.IObject, out *objc.ID) objectivec.IObject
	CachedStats() ISSOnGlassCAMetalDrawableStats
	SetCachedStats(value ISSOnGlassCAMetalDrawableStats)
	ConfigurationTimeline() foundation.INSArray
	DictionaryRepresentation() objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	InFlightStats() ISSInflightCAMetalLayerIntervalStats
	SetInFlightStats(value ISSInflightCAMetalLayerIntervalStats)
	IncludeTimelines() bool
	JsonDescription(description uint64) objectivec.IObject
	LayerID() uint64
	LayerSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out *objc.ID) objectivec.IObject
	LayerSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out *objc.ID) objectivec.IObject
	MutableConfigurationTimeline() foundation.INSArray
	MutableOnGlassDrawableIntervalTimeline() foundation.INSArray
	SetMutableOnGlassDrawableIntervalTimeline(value foundation.INSArray)
	MutableStatsTimeline() foundation.INSArray
	OnGlassDrawableIntervalStats() ISSOnGlassCAMetalDrawableStats
	OnGlassDrawableIntervalTimeline() foundation.INSArray
	ShaderCompilerStats() ISSCAMetalLayerFrameStatsShaderCompiler
	SetShaderCompilerStats(value ISSCAMetalLayerFrameStatsShaderCompiler)
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	StatsTimeline() foundation.INSArray
	TimebaseRatio() float64
	TotalSessionStats() ISSCAMetalLayerStats
	InitWithIDIncludeTimelinesTimebaseRatio(id uint64, timelines bool, ratio float64) SSCAMetalLayerSession
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerSession) Init() SSCAMetalLayerSession {
	rv := objc.SendIfResponds[SSCAMetalLayerSession](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerSession) Autorelease() SSCAMetalLayerSession {
	rv := objc.SendIfResponds[SSCAMetalLayerSession](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerSession creates a new SSCAMetalLayerSession instance.
func NewSSCAMetalLayerSession() SSCAMetalLayerSession {
	class := getSSCAMetalLayerSessionClass()
	rv := objc.SendIfResponds[SSCAMetalLayerSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerSessionWithIDIncludeTimelinesTimebaseRatio(id uint64, timelines bool, ratio float64) SSCAMetalLayerSession {
	instance := getSSCAMetalLayerSessionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithID:includeTimelines:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerSession{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithID:includeTimelines:timebaseRatio:"), id, timelines, ratio)
	return SSCAMetalLayerSessionFromID(rv)
}

func (s SSCAMetalLayerSession) _dictionaryRepresentation(representation bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictionaryRepresentation:"), representation)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerSession) _ingestAggregationTimebaseRatioParentClientSessionParentAccumulator(aggregation objectivec.IObject, ratio float64, session objectivec.IObject, accumulator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestAggregation:timebaseRatio:parentClientSession:parentAccumulator:"), aggregation, ratio, session, accumulator)
	return objectivec.Object{ID: rv}
}

// IngestAggregationTimebaseRatioParentClientSessionParentAccumulator is an exported wrapper for the private method _ingestAggregationTimebaseRatioParentClientSessionParentAccumulator.
func (s SSCAMetalLayerSession) IngestAggregationTimebaseRatioParentClientSessionParentAccumulator(aggregation objectivec.IObject, ratio float64, session objectivec.IObject, accumulator objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestAggregation:timebaseRatio:parentClientSession:parentAccumulator:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestAggregation:timebaseRatio:parentClientSession:parentAccumulator:"}
		return nil, err
	}
	return s._ingestAggregationTimebaseRatioParentClientSessionParentAccumulator(aggregation, ratio, session, accumulator), nil
}

// CanIngestAggregationTimebaseRatioParentClientSessionParentAccumulator reports whether the receiver responds to the private selector _ingestAggregation:timebaseRatio:parentClientSession:parentAccumulator:.
func (s SSCAMetalLayerSession) CanIngestAggregationTimebaseRatioParentClientSessionParentAccumulator() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestAggregation:timebaseRatio:parentClientSession:parentAccumulator:"))
}
func (s SSCAMetalLayerSession) _ingestConfigurationInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestConfigurationInterval:"), interval)
	return objectivec.Object{ID: rv}
}

// IngestConfigurationInterval is an exported wrapper for the private method _ingestConfigurationInterval.
func (s SSCAMetalLayerSession) IngestConfigurationInterval(interval objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestConfigurationInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestConfigurationInterval:"}
		return nil, err
	}
	return s._ingestConfigurationInterval(interval), nil
}

// CanIngestConfigurationInterval reports whether the receiver responds to the private selector _ingestConfigurationInterval:.
func (s SSCAMetalLayerSession) CanIngestConfigurationInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestConfigurationInterval:"))
}
func (s SSCAMetalLayerSession) _ingestOnGlassDrawableInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestOnGlassDrawableInterval:"), interval)
	return objectivec.Object{ID: rv}
}

// IngestOnGlassDrawableInterval is an exported wrapper for the private method _ingestOnGlassDrawableInterval.
func (s SSCAMetalLayerSession) IngestOnGlassDrawableInterval(interval objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestOnGlassDrawableInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestOnGlassDrawableInterval:"}
		return nil, err
	}
	return s._ingestOnGlassDrawableInterval(interval), nil
}

// CanIngestOnGlassDrawableInterval reports whether the receiver responds to the private selector _ingestOnGlassDrawableInterval:.
func (s SSCAMetalLayerSession) CanIngestOnGlassDrawableInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestOnGlassDrawableInterval:"))
}
func (s SSCAMetalLayerSession) _ingestShaderCompilerStatsInterval(interval objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestShaderCompilerStatsInterval:"), interval)
	return objectivec.Object{ID: rv}
}

// IngestShaderCompilerStatsInterval is an exported wrapper for the private method _ingestShaderCompilerStatsInterval.
func (s SSCAMetalLayerSession) IngestShaderCompilerStatsInterval(interval objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestShaderCompilerStatsInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestShaderCompilerStatsInterval:"}
		return nil, err
	}
	return s._ingestShaderCompilerStatsInterval(interval), nil
}

// CanIngestShaderCompilerStatsInterval reports whether the receiver responds to the private selector _ingestShaderCompilerStatsInterval:.
func (s SSCAMetalLayerSession) CanIngestShaderCompilerStatsInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestShaderCompilerStatsInterval:"))
}
func (s SSCAMetalLayerSession) _sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut(results objectivec.IObject, timeline objectivec.IObject, timeline2 objectivec.IObject, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_sessionFromFilteredResults:configurationTimeline:onGlassTimeline:errorOut:"), results, timeline, timeline2, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}

// SessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut is an exported wrapper for the private method _sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut.
func (s SSCAMetalLayerSession) SessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut(results objectivec.IObject, timeline objectivec.IObject, timeline2 objectivec.IObject, out *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_sessionFromFilteredResults:configurationTimeline:onGlassTimeline:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sessionFromFilteredResults:configurationTimeline:onGlassTimeline:errorOut:"}
		return nil, err
	}
	return s._sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut(results, timeline, timeline2, out), nil
}

// CanSessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut reports whether the receiver responds to the private selector _sessionFromFilteredResults:configurationTimeline:onGlassTimeline:errorOut:.
func (s SSCAMetalLayerSession) CanSessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_sessionFromFilteredResults:configurationTimeline:onGlassTimeline:errorOut:"))
}
func (s SSCAMetalLayerSession) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerSession) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerSession) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerSession) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerSession) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerSession) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerSession) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCAMetalLayerSession) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCAMetalLayerSession) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCAMetalLayerSession) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerSession) LayerSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerSessionFilteredToStartDate:endDate:errorOut:"), date, date2, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerSession) LayerSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerSessionFilteredToStartMCT:endMCT:errorOut:"), mct, mct2, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerSession) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerSession) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCAMetalLayerSession) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCAMetalLayerSession) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCAMetalLayerSession) InitWithIDIncludeTimelinesTimebaseRatio(id uint64, timelines bool, ratio float64) SSCAMetalLayerSession {
	rv := objc.SendIfResponds[SSCAMetalLayerSession](s.ID, objc.Sel("initWithID:includeTimelines:timebaseRatio:"), id, timelines, ratio)
	return rv
}

func (s SSCAMetalLayerSession) CachedStats() ISSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cachedStats"))
	return SSOnGlassCAMetalDrawableStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) SetCachedStats(value ISSOnGlassCAMetalDrawableStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCachedStats:"), value)
}
func (s SSCAMetalLayerSession) ConfigurationTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("configurationTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerSession) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerSession) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerSession) InFlightStats() ISSInflightCAMetalLayerIntervalStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightStats"))
	return SSInflightCAMetalLayerIntervalStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) SetInFlightStats(value ISSInflightCAMetalLayerIntervalStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInFlightStats:"), value)
}
func (s SSCAMetalLayerSession) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerSession) LayerID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("layerID"))
	return rv
}
func (s SSCAMetalLayerSession) MutableConfigurationTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableConfigurationTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) MutableOnGlassDrawableIntervalTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableOnGlassDrawableIntervalTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) SetMutableOnGlassDrawableIntervalTimeline(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMutableOnGlassDrawableIntervalTimeline:"), value)
}
func (s SSCAMetalLayerSession) MutableStatsTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableStatsTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) OnGlassDrawableIntervalStats() ISSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("onGlassDrawableIntervalStats"))
	return SSOnGlassCAMetalDrawableStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) OnGlassDrawableIntervalTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("onGlassDrawableIntervalTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) ShaderCompilerStats() ISSCAMetalLayerFrameStatsShaderCompiler {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("shaderCompilerStats"))
	return SSCAMetalLayerFrameStatsShaderCompilerFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) SetShaderCompilerStats(value ISSCAMetalLayerFrameStatsShaderCompiler) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setShaderCompilerStats:"), value)
}
func (s SSCAMetalLayerSession) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) StatsTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("statsTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerSession) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerSession) TotalSessionStats() ISSCAMetalLayerStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalSessionStats"))
	return SSCAMetalLayerStatsFromID(objc.ID(rv))
}

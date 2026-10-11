// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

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
//   - [SSCAMetalLayerSession.EndMachContinuousTime]
//   - [SSCAMetalLayerSession.DurationSeconds]
//   - [SSCAMetalLayerSession.StartMachContinuousTime]
//   - [SSCAMetalLayerSession.DurationMachContinuousTime]
//   - [SSCAMetalLayerSession.DictionaryRepresentation]
//   - [SSCAMetalLayerSession.DurationMs]
//   - [SSCAMetalLayerSession.JsonDescription]
//   - [SSCAMetalLayerSession._ingestOnGlassDrawableInterval]
//   - [SSCAMetalLayerSession.StartMs]
//   - [SSCAMetalLayerSession._dictionaryRepresentation]
//   - [SSCAMetalLayerSession._ingestAggregationTimebaseRatioParentClientSessionParentAccumulator]
//   - [SSCAMetalLayerSession._ingestConfigurationInterval]
//   - [SSCAMetalLayerSession._sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut]
//   - [SSCAMetalLayerSession.DurationNanoseconds]
//   - [SSCAMetalLayerSession.EndMs]
//   - [SSCAMetalLayerSession.EndNanoseconds]
//   - [SSCAMetalLayerSession.EndSeconds]
//   - [SSCAMetalLayerSession.LayerSessionFilteredToStartDateEndDateErrorOut]
//   - [SSCAMetalLayerSession.LayerSessionFilteredToStartMCTEndMCTErrorOut]
//   - [SSCAMetalLayerSession.StartNanoseconds]
//   - [SSCAMetalLayerSession.StartSeconds]
//   - [SSCAMetalLayerSession.InitWithIDIncludeTimelinesTimebaseRatio]
//   - [SSCAMetalLayerSession.TimebaseRatio]
//   - [SSCAMetalLayerSession.InFlightStats]
//   - [SSCAMetalLayerSession.SetInFlightStats]
//   - [SSCAMetalLayerSession.MutableStatsTimeline]
//   - [SSCAMetalLayerSession.MutableConfigurationTimeline]
//   - [SSCAMetalLayerSession.MutableOnGlassDrawableIntervalTimeline]
//   - [SSCAMetalLayerSession.SetMutableOnGlassDrawableIntervalTimeline]
//   - [SSCAMetalLayerSession.CachedStats]
//   - [SSCAMetalLayerSession.SetCachedStats]
//   - [SSCAMetalLayerSession.LayerID]
//   - [SSCAMetalLayerSession.TotalSessionStats]
//   - [SSCAMetalLayerSession.StatsTimeline]
//   - [SSCAMetalLayerSession.OnGlassDrawableIntervalStats]
//   - [SSCAMetalLayerSession.OnGlassDrawableIntervalTimeline]
//   - [SSCAMetalLayerSession.ConfigurationTimeline]
//   - [SSCAMetalLayerSession.IncludeTimelines]
//   - [SSCAMetalLayerSession.Hash]
//   - [SSCAMetalLayerSession.Superclass]
//   - [SSCAMetalLayerSession.Description]
//   - [SSCAMetalLayerSession.DebugDescription]
//   - [SSCAMetalLayerSession.StartDate]
//   - [SSCAMetalLayerSession.EndDate]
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
//   - [ISSCAMetalLayerSession.EndMachContinuousTime]
//   - [ISSCAMetalLayerSession.DurationSeconds]
//   - [ISSCAMetalLayerSession.StartMachContinuousTime]
//   - [ISSCAMetalLayerSession.DurationMachContinuousTime]
//   - [ISSCAMetalLayerSession.DictionaryRepresentation]
//   - [ISSCAMetalLayerSession.DurationMs]
//   - [ISSCAMetalLayerSession.JsonDescription]
//   - [ISSCAMetalLayerSession._ingestOnGlassDrawableInterval]
//   - [ISSCAMetalLayerSession.StartMs]
//   - [ISSCAMetalLayerSession._dictionaryRepresentation]
//   - [ISSCAMetalLayerSession._ingestAggregationTimebaseRatioParentClientSessionParentAccumulator]
//   - [ISSCAMetalLayerSession._ingestConfigurationInterval]
//   - [ISSCAMetalLayerSession._sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut]
//   - [ISSCAMetalLayerSession.DurationNanoseconds]
//   - [ISSCAMetalLayerSession.EndMs]
//   - [ISSCAMetalLayerSession.EndNanoseconds]
//   - [ISSCAMetalLayerSession.EndSeconds]
//   - [ISSCAMetalLayerSession.LayerSessionFilteredToStartDateEndDateErrorOut]
//   - [ISSCAMetalLayerSession.LayerSessionFilteredToStartMCTEndMCTErrorOut]
//   - [ISSCAMetalLayerSession.StartNanoseconds]
//   - [ISSCAMetalLayerSession.StartSeconds]
//   - [ISSCAMetalLayerSession.InitWithIDIncludeTimelinesTimebaseRatio]
//   - [ISSCAMetalLayerSession.TimebaseRatio]
//   - [ISSCAMetalLayerSession.InFlightStats]
//   - [ISSCAMetalLayerSession.SetInFlightStats]
//   - [ISSCAMetalLayerSession.MutableStatsTimeline]
//   - [ISSCAMetalLayerSession.MutableConfigurationTimeline]
//   - [ISSCAMetalLayerSession.MutableOnGlassDrawableIntervalTimeline]
//   - [ISSCAMetalLayerSession.SetMutableOnGlassDrawableIntervalTimeline]
//   - [ISSCAMetalLayerSession.CachedStats]
//   - [ISSCAMetalLayerSession.SetCachedStats]
//   - [ISSCAMetalLayerSession.LayerID]
//   - [ISSCAMetalLayerSession.TotalSessionStats]
//   - [ISSCAMetalLayerSession.StatsTimeline]
//   - [ISSCAMetalLayerSession.OnGlassDrawableIntervalStats]
//   - [ISSCAMetalLayerSession.OnGlassDrawableIntervalTimeline]
//   - [ISSCAMetalLayerSession.ConfigurationTimeline]
//   - [ISSCAMetalLayerSession.IncludeTimelines]
//   - [ISSCAMetalLayerSession.Hash]
//   - [ISSCAMetalLayerSession.Superclass]
//   - [ISSCAMetalLayerSession.Description]
//   - [ISSCAMetalLayerSession.DebugDescription]
//   - [ISSCAMetalLayerSession.StartDate]
//   - [ISSCAMetalLayerSession.EndDate]
type ISSCAMetalLayerSession interface {
	objectivec.IObject

	// Topic: Methods

	EndMachContinuousTime() uint64
	DurationSeconds() float32
	StartMachContinuousTime() uint64
	DurationMachContinuousTime() uint64
	DictionaryRepresentation() objectivec.IObject
	DurationMs() float64
	JsonDescription(description uint64) objectivec.IObject
	_ingestOnGlassDrawableInterval(interval objectivec.IObject) objectivec.IObject
	StartMs() float64
	_dictionaryRepresentation(representation bool) objectivec.IObject
	_ingestAggregationTimebaseRatioParentClientSessionParentAccumulator(aggregation objectivec.IObject, ratio float64, session objectivec.IObject, accumulator objectivec.IObject) objectivec.IObject
	_ingestConfigurationInterval(interval objectivec.IObject) objectivec.IObject
	_sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut(results objectivec.IObject, timeline objectivec.IObject, timeline2 objectivec.IObject, out []objectivec.IObject) objectivec.IObject
	DurationNanoseconds() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	LayerSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out []objectivec.IObject) objectivec.IObject
	LayerSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out []objectivec.IObject) objectivec.IObject
	StartNanoseconds() uint64
	StartSeconds() float64
	InitWithIDIncludeTimelinesTimebaseRatio(id uint64, timelines bool, ratio float64) SSCAMetalLayerSession
	TimebaseRatio() float64
	InFlightStats() ISSInflightCAMetalLayerIntervalStats
	SetInFlightStats(value ISSInflightCAMetalLayerIntervalStats)
	MutableStatsTimeline() foundation.INSArray
	MutableConfigurationTimeline() foundation.INSArray
	MutableOnGlassDrawableIntervalTimeline() foundation.INSArray
	SetMutableOnGlassDrawableIntervalTimeline(value foundation.INSArray)
	CachedStats() ISSOnGlassCAMetalDrawableStats
	SetCachedStats(value ISSOnGlassCAMetalDrawableStats)
	LayerID() uint64
	TotalSessionStats() ISSCAMetalLayerStats
	StatsTimeline() foundation.INSArray
	OnGlassDrawableIntervalStats() ISSOnGlassCAMetalDrawableStats
	OnGlassDrawableIntervalTimeline() foundation.INSArray
	ConfigurationTimeline() foundation.INSArray
	IncludeTimelines() bool
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
	StartDate() foundation.NSDate
	EndDate() foundation.NSDate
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithID:includeTimelines:timebaseRatio:"), id, timelines, ratio)
	return SSCAMetalLayerSessionFromID(rv)
}

func (s SSCAMetalLayerSession) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerSession) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerSession) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerSession) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerSession) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerSession) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerSession) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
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
func (s SSCAMetalLayerSession) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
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
func (s SSCAMetalLayerSession) _sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut(results objectivec.IObject, timeline objectivec.IObject, timeline2 objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_sessionFromFilteredResults:configurationTimeline:onGlassTimeline:errorOut:"), results, timeline, timeline2, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}

// SessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut is an exported wrapper for the private method _sessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut.
func (s SSCAMetalLayerSession) SessionFromFilteredResultsConfigurationTimelineOnGlassTimelineErrorOut(results objectivec.IObject, timeline objectivec.IObject, timeline2 objectivec.IObject, out []objectivec.IObject) (objectivec.IObject, error) {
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
func (s SSCAMetalLayerSession) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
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
func (s SSCAMetalLayerSession) LayerSessionFilteredToStartDateEndDateErrorOut(date objectivec.IObject, date2 objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerSessionFilteredToStartDate:endDate:errorOut:"), date, date2, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerSession) LayerSessionFilteredToStartMCTEndMCTErrorOut(mct uint64, mct2 uint64, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("layerSessionFilteredToStartMCT:endMCT:errorOut:"), mct, mct2, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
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

func (s SSCAMetalLayerSession) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerSession) InFlightStats() ISSInflightCAMetalLayerIntervalStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightStats"))
	return SSInflightCAMetalLayerIntervalStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) SetInFlightStats(value ISSInflightCAMetalLayerIntervalStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInFlightStats:"), value)
}
func (s SSCAMetalLayerSession) MutableStatsTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableStatsTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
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
func (s SSCAMetalLayerSession) CachedStats() ISSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cachedStats"))
	return SSOnGlassCAMetalDrawableStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) SetCachedStats(value ISSOnGlassCAMetalDrawableStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCachedStats:"), value)
}
func (s SSCAMetalLayerSession) LayerID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("layerID"))
	return rv
}
func (s SSCAMetalLayerSession) TotalSessionStats() ISSCAMetalLayerStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalSessionStats"))
	return SSCAMetalLayerStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) StatsTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("statsTimeline"))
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
func (s SSCAMetalLayerSession) ConfigurationTimeline() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("configurationTimeline"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerSession) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerSession) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMetalLayerSession) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerSession) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerSession) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerSession) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}

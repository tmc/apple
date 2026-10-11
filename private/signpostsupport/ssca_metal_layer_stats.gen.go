// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerStats] class.
var (
	_SSCAMetalLayerStatsClass     SSCAMetalLayerStatsClass
	_SSCAMetalLayerStatsClassOnce sync.Once
)

func getSSCAMetalLayerStatsClass() SSCAMetalLayerStatsClass {
	_SSCAMetalLayerStatsClassOnce.Do(func() {
		_SSCAMetalLayerStatsClass = SSCAMetalLayerStatsClass{class: objc.GetClass("SSCAMetalLayerStats")}
	})
	return _SSCAMetalLayerStatsClass
}

// GetSSCAMetalLayerStatsClass returns the class object for SSCAMetalLayerStats.
func GetSSCAMetalLayerStatsClass() SSCAMetalLayerStatsClass {
	return getSSCAMetalLayerStatsClass()
}

type SSCAMetalLayerStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerStatsClass) Alloc() SSCAMetalLayerStats {
	rv := objc.SendIfResponds[SSCAMetalLayerStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerStats.DurationSeconds]
//   - [SSCAMetalLayerStats.DurationMachContinuousTime]
//   - [SSCAMetalLayerStats.DictionaryRepresentation]
//   - [SSCAMetalLayerStats.DurationMs]
//   - [SSCAMetalLayerStats.JsonDescription]
//   - [SSCAMetalLayerStats.StartMs]
//   - [SSCAMetalLayerStats._accumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate]
//   - [SSCAMetalLayerStats._dropOverallIntervals]
//   - [SSCAMetalLayerStats._initEmpty]
//   - [SSCAMetalLayerStats._updateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation]
//   - [SSCAMetalLayerStats.AccumulateFinishedInFlightStats]
//   - [SSCAMetalLayerStats.AccumulateNewStats]
//   - [SSCAMetalLayerStats.DurationNanoseconds]
//   - [SSCAMetalLayerStats.EndMs]
//   - [SSCAMetalLayerStats.EndNanoseconds]
//   - [SSCAMetalLayerStats.EndSeconds]
//   - [SSCAMetalLayerStats.IncludeTimelines]
//   - [SSCAMetalLayerStats.StartNanoseconds]
//   - [SSCAMetalLayerStats.StartSeconds]
//   - [SSCAMetalLayerStats.InitWithInFlightStats]
//   - [SSCAMetalLayerStats.PresentedFrameStatsAggregation]
//   - [SSCAMetalLayerStats.SetPresentedFrameStatsAggregation]
//   - [SSCAMetalLayerStats.SkippedFrameStatsAggregation]
//   - [SSCAMetalLayerStats.SetSkippedFrameStatsAggregation]
//   - [SSCAMetalLayerStats.LateClientPresentStatsAggregation]
//   - [SSCAMetalLayerStats.SetLateClientPresentStatsAggregation]
//   - [SSCAMetalLayerStats.LatePresentOnGlassStatsAggregation]
//   - [SSCAMetalLayerStats.SetLatePresentOnGlassStatsAggregation]
//   - [SSCAMetalLayerStats.StartMachContinuousTime]
//   - [SSCAMetalLayerStats.SetStartMachContinuousTime]
//   - [SSCAMetalLayerStats.EndMachContinuousTime]
//   - [SSCAMetalLayerStats.SetEndMachContinuousTime]
//   - [SSCAMetalLayerStats.StartDate]
//   - [SSCAMetalLayerStats.SetStartDate]
//   - [SSCAMetalLayerStats.EndDate]
//   - [SSCAMetalLayerStats.SetEndDate]
//   - [SSCAMetalLayerStats.TimebaseRatio]
//   - [SSCAMetalLayerStats.IntervalCount]
//   - [SSCAMetalLayerStats.TotalDurationSeconds]
//   - [SSCAMetalLayerStats.ActiveSeconds]
//   - [SSCAMetalLayerStats.PresentedFrameStats]
//   - [SSCAMetalLayerStats.SkippedFrameStats]
//   - [SSCAMetalLayerStats.FrameOnGlassIntervalStats]
//   - [SSCAMetalLayerStats.LateClientPresentStats]
//   - [SSCAMetalLayerStats.LateOnGlassPresentStats]
//   - [SSCAMetalLayerStats.Hash]
//   - [SSCAMetalLayerStats.Superclass]
//   - [SSCAMetalLayerStats.Description]
//   - [SSCAMetalLayerStats.DebugDescription]
type SSCAMetalLayerStats struct {
	objectivec.Object
}

// SSCAMetalLayerStatsFromID constructs a [SSCAMetalLayerStats] from an objc.ID.
func SSCAMetalLayerStatsFromID(id objc.ID) SSCAMetalLayerStats {
	return SSCAMetalLayerStats{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerStats implements ISSCAMetalLayerStats.
var _ ISSCAMetalLayerStats = SSCAMetalLayerStats{}

// An interface definition for the [SSCAMetalLayerStats] class.
//
// # Methods
//
//   - [ISSCAMetalLayerStats.DurationSeconds]
//   - [ISSCAMetalLayerStats.DurationMachContinuousTime]
//   - [ISSCAMetalLayerStats.DictionaryRepresentation]
//   - [ISSCAMetalLayerStats.DurationMs]
//   - [ISSCAMetalLayerStats.JsonDescription]
//   - [ISSCAMetalLayerStats.StartMs]
//   - [ISSCAMetalLayerStats._accumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate]
//   - [ISSCAMetalLayerStats._dropOverallIntervals]
//   - [ISSCAMetalLayerStats._initEmpty]
//   - [ISSCAMetalLayerStats._updateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation]
//   - [ISSCAMetalLayerStats.AccumulateFinishedInFlightStats]
//   - [ISSCAMetalLayerStats.AccumulateNewStats]
//   - [ISSCAMetalLayerStats.DurationNanoseconds]
//   - [ISSCAMetalLayerStats.EndMs]
//   - [ISSCAMetalLayerStats.EndNanoseconds]
//   - [ISSCAMetalLayerStats.EndSeconds]
//   - [ISSCAMetalLayerStats.IncludeTimelines]
//   - [ISSCAMetalLayerStats.StartNanoseconds]
//   - [ISSCAMetalLayerStats.StartSeconds]
//   - [ISSCAMetalLayerStats.InitWithInFlightStats]
//   - [ISSCAMetalLayerStats.PresentedFrameStatsAggregation]
//   - [ISSCAMetalLayerStats.SetPresentedFrameStatsAggregation]
//   - [ISSCAMetalLayerStats.SkippedFrameStatsAggregation]
//   - [ISSCAMetalLayerStats.SetSkippedFrameStatsAggregation]
//   - [ISSCAMetalLayerStats.LateClientPresentStatsAggregation]
//   - [ISSCAMetalLayerStats.SetLateClientPresentStatsAggregation]
//   - [ISSCAMetalLayerStats.LatePresentOnGlassStatsAggregation]
//   - [ISSCAMetalLayerStats.SetLatePresentOnGlassStatsAggregation]
//   - [ISSCAMetalLayerStats.StartMachContinuousTime]
//   - [ISSCAMetalLayerStats.SetStartMachContinuousTime]
//   - [ISSCAMetalLayerStats.EndMachContinuousTime]
//   - [ISSCAMetalLayerStats.SetEndMachContinuousTime]
//   - [ISSCAMetalLayerStats.StartDate]
//   - [ISSCAMetalLayerStats.SetStartDate]
//   - [ISSCAMetalLayerStats.EndDate]
//   - [ISSCAMetalLayerStats.SetEndDate]
//   - [ISSCAMetalLayerStats.TimebaseRatio]
//   - [ISSCAMetalLayerStats.IntervalCount]
//   - [ISSCAMetalLayerStats.TotalDurationSeconds]
//   - [ISSCAMetalLayerStats.ActiveSeconds]
//   - [ISSCAMetalLayerStats.PresentedFrameStats]
//   - [ISSCAMetalLayerStats.SkippedFrameStats]
//   - [ISSCAMetalLayerStats.FrameOnGlassIntervalStats]
//   - [ISSCAMetalLayerStats.LateClientPresentStats]
//   - [ISSCAMetalLayerStats.LateOnGlassPresentStats]
//   - [ISSCAMetalLayerStats.Hash]
//   - [ISSCAMetalLayerStats.Superclass]
//   - [ISSCAMetalLayerStats.Description]
//   - [ISSCAMetalLayerStats.DebugDescription]
type ISSCAMetalLayerStats interface {
	objectivec.IObject

	// Topic: Methods

	DurationSeconds() float32
	DurationMachContinuousTime() uint64
	DictionaryRepresentation() objectivec.IObject
	DurationMs() float64
	JsonDescription(description uint64) objectivec.IObject
	StartMs() float64
	_accumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate(aggregations objectivec.IObject, aggregation objectivec.IObject, aggregation2 objectivec.IObject, aggregation3 objectivec.IObject, mct uint64, mct2 uint64, date objectivec.IObject, date2 objectivec.IObject) objectivec.IObject
	_dropOverallIntervals()
	_initEmpty(empty float64) objectivec.IObject
	_updateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation(aggregation objectivec.IObject, aggregation2 objectivec.IObject, aggregation3 objectivec.IObject, aggregation4 objectivec.IObject)
	AccumulateFinishedInFlightStats(stats objectivec.IObject) objectivec.IObject
	AccumulateNewStats(stats objectivec.IObject) objectivec.IObject
	DurationNanoseconds() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	IncludeTimelines() bool
	StartNanoseconds() uint64
	StartSeconds() float64
	InitWithInFlightStats(stats objectivec.IObject) SSCAMetalLayerStats
	PresentedFrameStatsAggregation() ISignpostAggregation
	SetPresentedFrameStatsAggregation(value ISignpostAggregation)
	SkippedFrameStatsAggregation() ISignpostAggregation
	SetSkippedFrameStatsAggregation(value ISignpostAggregation)
	LateClientPresentStatsAggregation() ISignpostAggregation
	SetLateClientPresentStatsAggregation(value ISignpostAggregation)
	LatePresentOnGlassStatsAggregation() ISignpostAggregation
	SetLatePresentOnGlassStatsAggregation(value ISignpostAggregation)
	StartMachContinuousTime() uint64
	SetStartMachContinuousTime(value uint64)
	EndMachContinuousTime() uint64
	SetEndMachContinuousTime(value uint64)
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	TimebaseRatio() float64
	IntervalCount() uint64
	TotalDurationSeconds() float64
	ActiveSeconds() float64
	PresentedFrameStats() ISSCAMetalLayerFrameStats
	SkippedFrameStats() ISSCAMetalLayerFrameStats
	FrameOnGlassIntervalStats() ISSCAMLDurationStats
	LateClientPresentStats() ISSCAMLDurationStats
	LateOnGlassPresentStats() ISSCAMLDurationStats
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SSCAMetalLayerStats) Init() SSCAMetalLayerStats {
	rv := objc.SendIfResponds[SSCAMetalLayerStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerStats) Autorelease() SSCAMetalLayerStats {
	rv := objc.SendIfResponds[SSCAMetalLayerStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerStats creates a new SSCAMetalLayerStats instance.
func NewSSCAMetalLayerStats() SSCAMetalLayerStats {
	class := getSSCAMetalLayerStatsClass()
	rv := objc.SendIfResponds[SSCAMetalLayerStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerStatsWithInFlightStats(stats objectivec.IObject) SSCAMetalLayerStats {
	instance := getSSCAMetalLayerStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInFlightStats:"), stats)
	return SSCAMetalLayerStatsFromID(rv)
}

func (s SSCAMetalLayerStats) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerStats) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerStats) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerStats) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCAMetalLayerStats) _accumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate(aggregations objectivec.IObject, aggregation objectivec.IObject, aggregation2 objectivec.IObject, aggregation3 objectivec.IObject, mct uint64, mct2 uint64, date objectivec.IObject, date2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_accumulateNewAggregations:skippedFrameStatsAggregation:lateClientPresentStatsAggregation:latePresentOnGlassStatsAggregation:intervalBeginMCT:intervalEndMCT:intervalBeginDate:intervalEndDate:"), aggregations, aggregation, aggregation2, aggregation3, mct, mct2, date, date2)
	return objectivec.Object{ID: rv}
}

// AccumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate is an exported wrapper for the private method _accumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate.
func (s SSCAMetalLayerStats) AccumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate(aggregations objectivec.IObject, aggregation objectivec.IObject, aggregation2 objectivec.IObject, aggregation3 objectivec.IObject, mct uint64, mct2 uint64, date objectivec.IObject, date2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_accumulateNewAggregations:skippedFrameStatsAggregation:lateClientPresentStatsAggregation:latePresentOnGlassStatsAggregation:intervalBeginMCT:intervalEndMCT:intervalBeginDate:intervalEndDate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_accumulateNewAggregations:skippedFrameStatsAggregation:lateClientPresentStatsAggregation:latePresentOnGlassStatsAggregation:intervalBeginMCT:intervalEndMCT:intervalBeginDate:intervalEndDate:"}
		return nil, err
	}
	return s._accumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate(aggregations, aggregation, aggregation2, aggregation3, mct, mct2, date, date2), nil
}

// CanAccumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate reports whether the receiver responds to the private selector _accumulateNewAggregations:skippedFrameStatsAggregation:lateClientPresentStatsAggregation:latePresentOnGlassStatsAggregation:intervalBeginMCT:intervalEndMCT:intervalBeginDate:intervalEndDate:.
func (s SSCAMetalLayerStats) CanAccumulateNewAggregationsSkippedFrameStatsAggregationLateClientPresentStatsAggregationLatePresentOnGlassStatsAggregationIntervalBeginMCTIntervalEndMCTIntervalBeginDateIntervalEndDate() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_accumulateNewAggregations:skippedFrameStatsAggregation:lateClientPresentStatsAggregation:latePresentOnGlassStatsAggregation:intervalBeginMCT:intervalEndMCT:intervalBeginDate:intervalEndDate:"))
}
func (s SSCAMetalLayerStats) _dropOverallIntervals() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dropOverallIntervals"))
}

// DropOverallIntervals is an exported wrapper for the private method _dropOverallIntervals.
func (s SSCAMetalLayerStats) DropOverallIntervals() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dropOverallIntervals")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dropOverallIntervals"}
		return err
	}
	s._dropOverallIntervals()
	return nil
}

// CanDropOverallIntervals reports whether the receiver responds to the private selector _dropOverallIntervals.
func (s SSCAMetalLayerStats) CanDropOverallIntervals() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dropOverallIntervals"))
}
func (s SSCAMetalLayerStats) _initEmpty(empty float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initEmpty:"), empty)
	return objectivec.Object{ID: rv}
}

// InitEmpty is an exported wrapper for the private method _initEmpty.
func (s SSCAMetalLayerStats) InitEmpty(empty float64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initEmpty:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initEmpty:"}
		return nil, err
	}
	return s._initEmpty(empty), nil
}

// CanInitEmpty reports whether the receiver responds to the private selector _initEmpty:.
func (s SSCAMetalLayerStats) CanInitEmpty() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initEmpty:"))
}
func (s SSCAMetalLayerStats) _updateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation(aggregation objectivec.IObject, aggregation2 objectivec.IObject, aggregation3 objectivec.IObject, aggregation4 objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_updateStatsWithPresentedFrameStatsAggregation:skippedAggregation:lateClientPresentAggregation:lateOnGlassPresentAggregation:"), aggregation, aggregation2, aggregation3, aggregation4)
}

// UpdateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation is an exported wrapper for the private method _updateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation.
func (s SSCAMetalLayerStats) UpdateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation(aggregation objectivec.IObject, aggregation2 objectivec.IObject, aggregation3 objectivec.IObject, aggregation4 objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_updateStatsWithPresentedFrameStatsAggregation:skippedAggregation:lateClientPresentAggregation:lateOnGlassPresentAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateStatsWithPresentedFrameStatsAggregation:skippedAggregation:lateClientPresentAggregation:lateOnGlassPresentAggregation:"}
		return err
	}
	s._updateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation(aggregation, aggregation2, aggregation3, aggregation4)
	return nil
}

// CanUpdateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation reports whether the receiver responds to the private selector _updateStatsWithPresentedFrameStatsAggregation:skippedAggregation:lateClientPresentAggregation:lateOnGlassPresentAggregation:.
func (s SSCAMetalLayerStats) CanUpdateStatsWithPresentedFrameStatsAggregationSkippedAggregationLateClientPresentAggregationLateOnGlassPresentAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_updateStatsWithPresentedFrameStatsAggregation:skippedAggregation:lateClientPresentAggregation:lateOnGlassPresentAggregation:"))
}
func (s SSCAMetalLayerStats) AccumulateFinishedInFlightStats(stats objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("accumulateFinishedInFlightStats:"), stats)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerStats) AccumulateNewStats(stats objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("accumulateNewStats:"), stats)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerStats) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerStats) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCAMetalLayerStats) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCAMetalLayerStats) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCAMetalLayerStats) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerStats) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCAMetalLayerStats) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCAMetalLayerStats) InitWithInFlightStats(stats objectivec.IObject) SSCAMetalLayerStats {
	rv := objc.SendIfResponds[SSCAMetalLayerStats](s.ID, objc.Sel("initWithInFlightStats:"), stats)
	return rv
}

func (_SSCAMetalLayerStatsClass SSCAMetalLayerStatsClass) TotalStatsFromStatsArrayErrorOut(array objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSCAMetalLayerStatsClass.class), objc.Sel("totalStatsFromStatsArray:errorOut:"), array, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}

func (s SSCAMetalLayerStats) PresentedFrameStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("presentedFrameStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) SetPresentedFrameStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPresentedFrameStatsAggregation:"), value)
}
func (s SSCAMetalLayerStats) SkippedFrameStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("skippedFrameStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) SetSkippedFrameStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSkippedFrameStatsAggregation:"), value)
}
func (s SSCAMetalLayerStats) LateClientPresentStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lateClientPresentStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) SetLateClientPresentStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLateClientPresentStatsAggregation:"), value)
}
func (s SSCAMetalLayerStats) LatePresentOnGlassStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latePresentOnGlassStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) SetLatePresentOnGlassStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatePresentOnGlassStatsAggregation:"), value)
}
func (s SSCAMetalLayerStats) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerStats) SetStartMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartMachContinuousTime:"), value)
}
func (s SSCAMetalLayerStats) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerStats) SetEndMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndMachContinuousTime:"), value)
}
func (s SSCAMetalLayerStats) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartDate:"), value)
}
func (s SSCAMetalLayerStats) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndDate:"), value)
}
func (s SSCAMetalLayerStats) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerStats) IntervalCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("intervalCount"))
	return rv
}
func (s SSCAMetalLayerStats) TotalDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationSeconds"))
	return rv
}
func (s SSCAMetalLayerStats) ActiveSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("activeSeconds"))
	return rv
}
func (s SSCAMetalLayerStats) PresentedFrameStats() ISSCAMetalLayerFrameStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("presentedFrameStats"))
	return SSCAMetalLayerFrameStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) SkippedFrameStats() ISSCAMetalLayerFrameStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("skippedFrameStats"))
	return SSCAMetalLayerFrameStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) FrameOnGlassIntervalStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameOnGlassIntervalStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) LateClientPresentStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lateClientPresentStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) LateOnGlassPresentStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lateOnGlassPresentStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerStats) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMetalLayerStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

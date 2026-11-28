// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostCAIntervalAggregationStats] class.
var (
	_SignpostCAIntervalAggregationStatsClass     SignpostCAIntervalAggregationStatsClass
	_SignpostCAIntervalAggregationStatsClassOnce sync.Once
)

func getSignpostCAIntervalAggregationStatsClass() SignpostCAIntervalAggregationStatsClass {
	_SignpostCAIntervalAggregationStatsClassOnce.Do(func() {
		_SignpostCAIntervalAggregationStatsClass = SignpostCAIntervalAggregationStatsClass{class: objc.GetClass("SignpostCAIntervalAggregationStats")}
	})
	return _SignpostCAIntervalAggregationStatsClass
}

// GetSignpostCAIntervalAggregationStatsClass returns the class object for SignpostCAIntervalAggregationStats.
func GetSignpostCAIntervalAggregationStatsClass() SignpostCAIntervalAggregationStatsClass {
	return getSignpostCAIntervalAggregationStatsClass()
}

type SignpostCAIntervalAggregationStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostCAIntervalAggregationStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostCAIntervalAggregationStatsClass) Alloc() SignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[SignpostCAIntervalAggregationStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostCAIntervalAggregationStats._addAggregationStats]
//   - [SignpostCAIntervalAggregationStats._addDurationNsToAggregation]
//   - [SignpostCAIntervalAggregationStats.AverageIntervalDurationNs]
//   - [SignpostCAIntervalAggregationStats.IntervalCount]
//   - [SignpostCAIntervalAggregationStats.MaxIntervalDurationNs]
//   - [SignpostCAIntervalAggregationStats.TotalIntervalDurationNs]
type SignpostCAIntervalAggregationStats struct {
	objectivec.Object
}

// SignpostCAIntervalAggregationStatsFromID constructs a [SignpostCAIntervalAggregationStats] from an objc.ID.
func SignpostCAIntervalAggregationStatsFromID(id objc.ID) SignpostCAIntervalAggregationStats {
	return SignpostCAIntervalAggregationStats{objectivec.Object{ID: id}}
}

// Ensure SignpostCAIntervalAggregationStats implements ISignpostCAIntervalAggregationStats.
var _ ISignpostCAIntervalAggregationStats = SignpostCAIntervalAggregationStats{}

// An interface definition for the [SignpostCAIntervalAggregationStats] class.
//
// # Methods
//
//   - [ISignpostCAIntervalAggregationStats._addAggregationStats]
//   - [ISignpostCAIntervalAggregationStats._addDurationNsToAggregation]
//   - [ISignpostCAIntervalAggregationStats.AverageIntervalDurationNs]
//   - [ISignpostCAIntervalAggregationStats.IntervalCount]
//   - [ISignpostCAIntervalAggregationStats.MaxIntervalDurationNs]
//   - [ISignpostCAIntervalAggregationStats.TotalIntervalDurationNs]
type ISignpostCAIntervalAggregationStats interface {
	objectivec.IObject

	// Topic: Methods

	_addAggregationStats(stats objectivec.IObject)
	_addDurationNsToAggregation(aggregation uint64)
	AverageIntervalDurationNs() float32
	IntervalCount() uint64
	MaxIntervalDurationNs() float32
	TotalIntervalDurationNs() uint64
}

// Init initializes the instance.
func (s SignpostCAIntervalAggregationStats) Init() SignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[SignpostCAIntervalAggregationStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostCAIntervalAggregationStats) Autorelease() SignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[SignpostCAIntervalAggregationStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostCAIntervalAggregationStats creates a new SignpostCAIntervalAggregationStats instance.
func NewSignpostCAIntervalAggregationStats() SignpostCAIntervalAggregationStats {
	class := getSignpostCAIntervalAggregationStatsClass()
	rv := objc.SendIfResponds[SignpostCAIntervalAggregationStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostCAIntervalAggregationStats) _addAggregationStats(stats objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addAggregationStats:"), stats)
}

// AddAggregationStats is an exported wrapper for the private method _addAggregationStats.
func (s SignpostCAIntervalAggregationStats) AddAggregationStats(stats objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addAggregationStats:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addAggregationStats:"}
		return err
	}
	s._addAggregationStats(stats)
	return nil
}

// CanAddAggregationStats reports whether the receiver responds to the private selector _addAggregationStats:.
func (s SignpostCAIntervalAggregationStats) CanAddAggregationStats() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addAggregationStats:"))
}
func (s SignpostCAIntervalAggregationStats) _addDurationNsToAggregation(aggregation uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addDurationNsToAggregation:"), aggregation)
}

// AddDurationNsToAggregation is an exported wrapper for the private method _addDurationNsToAggregation.
func (s SignpostCAIntervalAggregationStats) AddDurationNsToAggregation(aggregation uint64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addDurationNsToAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addDurationNsToAggregation:"}
		return err
	}
	s._addDurationNsToAggregation(aggregation)
	return nil
}

// CanAddDurationNsToAggregation reports whether the receiver responds to the private selector _addDurationNsToAggregation:.
func (s SignpostCAIntervalAggregationStats) CanAddDurationNsToAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addDurationNsToAggregation:"))
}

func (s SignpostCAIntervalAggregationStats) AverageIntervalDurationNs() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("averageIntervalDurationNs"))
	return rv
}
func (s SignpostCAIntervalAggregationStats) IntervalCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("intervalCount"))
	return rv
}
func (s SignpostCAIntervalAggregationStats) MaxIntervalDurationNs() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("maxIntervalDurationNs"))
	return rv
}
func (s SignpostCAIntervalAggregationStats) TotalIntervalDurationNs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("totalIntervalDurationNs"))
	return rv
}

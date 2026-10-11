// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportValueStats] class.
var (
	_SignpostSupportValueStatsClass     SignpostSupportValueStatsClass
	_SignpostSupportValueStatsClassOnce sync.Once
)

func getSignpostSupportValueStatsClass() SignpostSupportValueStatsClass {
	_SignpostSupportValueStatsClassOnce.Do(func() {
		_SignpostSupportValueStatsClass = SignpostSupportValueStatsClass{class: objc.GetClass("SignpostSupportValueStats")}
	})
	return _SignpostSupportValueStatsClass
}

// GetSignpostSupportValueStatsClass returns the class object for SignpostSupportValueStats.
func GetSignpostSupportValueStatsClass() SignpostSupportValueStatsClass {
	return getSignpostSupportValueStatsClass()
}

type SignpostSupportValueStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportValueStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportValueStatsClass) Alloc() SignpostSupportValueStats {
	rv := objc.SendIfResponds[SignpostSupportValueStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportValueStats.AddValuesCount]
//   - [SignpostSupportValueStats.AddValue]
//   - [SignpostSupportValueStats.Dealloc]
//   - [SignpostSupportValueStats.DictionaryRepresentation]
//   - [SignpostSupportValueStats.AddValues]
//   - [SignpostSupportValueStats.JsonDescription]
//   - [SignpostSupportValueStats._percentile]
//   - [SignpostSupportValueStats._sortValuesIfNeeded]
//   - [SignpostSupportValueStats.ValueForPercentile]
//   - [SignpostSupportValueStats.InitWithCapacityUnitsLabel]
//   - [SignpostSupportValueStats.InitWithValuesUnitsLabelSupportsDynamicPercentiles]
//   - [SignpostSupportValueStats.Count]
//   - [SignpostSupportValueStats.Sum]
//   - [SignpostSupportValueStats.Average]
//   - [SignpostSupportValueStats.Min]
//   - [SignpostSupportValueStats.Max]
//   - [SignpostSupportValueStats.Variance]
//   - [SignpostSupportValueStats.Stddev]
//   - [SignpostSupportValueStats.P50]
//   - [SignpostSupportValueStats.P90]
//   - [SignpostSupportValueStats.P95]
//   - [SignpostSupportValueStats.P99]
//   - [SignpostSupportValueStats.SupportsDynamicPercentiles]
//   - [SignpostSupportValueStats.SetSupportsDynamicPercentiles]
//   - [SignpostSupportValueStats.UnitsLabel]
//   - [SignpostSupportValueStats.Hash]
//   - [SignpostSupportValueStats.Superclass]
//   - [SignpostSupportValueStats.Description]
//   - [SignpostSupportValueStats.DebugDescription]
type SignpostSupportValueStats struct {
	objectivec.Object
}

// SignpostSupportValueStatsFromID constructs a [SignpostSupportValueStats] from an objc.ID.
func SignpostSupportValueStatsFromID(id objc.ID) SignpostSupportValueStats {
	return SignpostSupportValueStats{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportValueStats implements ISignpostSupportValueStats.
var _ ISignpostSupportValueStats = SignpostSupportValueStats{}

// An interface definition for the [SignpostSupportValueStats] class.
//
// # Methods
//
//   - [ISignpostSupportValueStats.AddValuesCount]
//   - [ISignpostSupportValueStats.AddValue]
//   - [ISignpostSupportValueStats.Dealloc]
//   - [ISignpostSupportValueStats.DictionaryRepresentation]
//   - [ISignpostSupportValueStats.AddValues]
//   - [ISignpostSupportValueStats.JsonDescription]
//   - [ISignpostSupportValueStats._percentile]
//   - [ISignpostSupportValueStats._sortValuesIfNeeded]
//   - [ISignpostSupportValueStats.ValueForPercentile]
//   - [ISignpostSupportValueStats.InitWithCapacityUnitsLabel]
//   - [ISignpostSupportValueStats.InitWithValuesUnitsLabelSupportsDynamicPercentiles]
//   - [ISignpostSupportValueStats.Count]
//   - [ISignpostSupportValueStats.Sum]
//   - [ISignpostSupportValueStats.Average]
//   - [ISignpostSupportValueStats.Min]
//   - [ISignpostSupportValueStats.Max]
//   - [ISignpostSupportValueStats.Variance]
//   - [ISignpostSupportValueStats.Stddev]
//   - [ISignpostSupportValueStats.P50]
//   - [ISignpostSupportValueStats.P90]
//   - [ISignpostSupportValueStats.P95]
//   - [ISignpostSupportValueStats.P99]
//   - [ISignpostSupportValueStats.SupportsDynamicPercentiles]
//   - [ISignpostSupportValueStats.SetSupportsDynamicPercentiles]
//   - [ISignpostSupportValueStats.UnitsLabel]
//   - [ISignpostSupportValueStats.Hash]
//   - [ISignpostSupportValueStats.Superclass]
//   - [ISignpostSupportValueStats.Description]
//   - [ISignpostSupportValueStats.DebugDescription]
type ISignpostSupportValueStats interface {
	objectivec.IObject

	// Topic: Methods

	AddValuesCount(values []float64, count uint64)
	AddValue(value float64)
	Dealloc()
	DictionaryRepresentation() objectivec.IObject
	AddValues(values objectivec.IObject)
	JsonDescription(description uint64) objectivec.IObject
	_percentile(_percentile float64) float64
	_sortValuesIfNeeded()
	ValueForPercentile(percentile float64) objectivec.IObject
	InitWithCapacityUnitsLabel(capacity uint64, label objectivec.IObject) SignpostSupportValueStats
	InitWithValuesUnitsLabelSupportsDynamicPercentiles(values objectivec.IObject, label objectivec.IObject, percentiles bool) SignpostSupportValueStats
	Count() uint64
	Sum() float64
	Average() float64
	Min() float64
	Max() float64
	Variance() float64
	Stddev() float64
	P50() float64
	P90() float64
	P95() float64
	P99() float64
	SupportsDynamicPercentiles() bool
	SetSupportsDynamicPercentiles(value bool)
	UnitsLabel() string
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SignpostSupportValueStats) Init() SignpostSupportValueStats {
	rv := objc.SendIfResponds[SignpostSupportValueStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportValueStats) Autorelease() SignpostSupportValueStats {
	rv := objc.SendIfResponds[SignpostSupportValueStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportValueStats creates a new SignpostSupportValueStats instance.
func NewSignpostSupportValueStats() SignpostSupportValueStats {
	class := getSignpostSupportValueStatsClass()
	rv := objc.SendIfResponds[SignpostSupportValueStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportValueStatsWithCapacityUnitsLabel(capacity uint64, label objectivec.IObject) SignpostSupportValueStats {
	instance := getSignpostSupportValueStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:unitsLabel:"), capacity, label)
	return SignpostSupportValueStatsFromID(rv)
}

func NewSignpostSupportValueStatsWithValuesUnitsLabelSupportsDynamicPercentiles(values objectivec.IObject, label objectivec.IObject, percentiles bool) SignpostSupportValueStats {
	instance := getSignpostSupportValueStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValues:unitsLabel:supportsDynamicPercentiles:"), values, label, percentiles)
	return SignpostSupportValueStatsFromID(rv)
}

func (s SignpostSupportValueStats) AddValuesCount(values []float64, count uint64) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("addValues:count:"), objc.CArray(values), count)
}
func (s SignpostSupportValueStats) AddValue(value float64) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("addValue:"), value)
}
func (s SignpostSupportValueStats) Dealloc() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dealloc"))
}
func (s SignpostSupportValueStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportValueStats) AddValues(values objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("addValues:"), values)
}
func (s SignpostSupportValueStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportValueStats) _percentile(_percentile float64) float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_percentile:"), _percentile)
	return rv
}

// Percentile is an exported wrapper for the private method _percentile.
func (s SignpostSupportValueStats) Percentile(_percentile float64) (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_percentile:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_percentile:"}
		return 0.0, err
	}
	return s._percentile(_percentile), nil
}

// CanPercentile reports whether the receiver responds to the private selector _percentile:.
func (s SignpostSupportValueStats) CanPercentile() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_percentile:"))
}
func (s SignpostSupportValueStats) _sortValuesIfNeeded() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_sortValuesIfNeeded"))
}

// SortValuesIfNeeded is an exported wrapper for the private method _sortValuesIfNeeded.
func (s SignpostSupportValueStats) SortValuesIfNeeded() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_sortValuesIfNeeded")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sortValuesIfNeeded"}
		return err
	}
	s._sortValuesIfNeeded()
	return nil
}

// CanSortValuesIfNeeded reports whether the receiver responds to the private selector _sortValuesIfNeeded.
func (s SignpostSupportValueStats) CanSortValuesIfNeeded() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_sortValuesIfNeeded"))
}
func (s SignpostSupportValueStats) ValueForPercentile(percentile float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("valueForPercentile:"), percentile)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportValueStats) InitWithCapacityUnitsLabel(capacity uint64, label objectivec.IObject) SignpostSupportValueStats {
	rv := objc.SendIfResponds[SignpostSupportValueStats](s.ID, objc.Sel("initWithCapacity:unitsLabel:"), capacity, label)
	return rv
}
func (s SignpostSupportValueStats) InitWithValuesUnitsLabelSupportsDynamicPercentiles(values objectivec.IObject, label objectivec.IObject, percentiles bool) SignpostSupportValueStats {
	rv := objc.SendIfResponds[SignpostSupportValueStats](s.ID, objc.Sel("initWithValues:unitsLabel:supportsDynamicPercentiles:"), values, label, percentiles)
	return rv
}

func (s SignpostSupportValueStats) Count() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("count"))
	return rv
}
func (s SignpostSupportValueStats) Sum() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("sum"))
	return rv
}
func (s SignpostSupportValueStats) Average() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("average"))
	return rv
}
func (s SignpostSupportValueStats) Min() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("min"))
	return rv
}
func (s SignpostSupportValueStats) Max() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("max"))
	return rv
}
func (s SignpostSupportValueStats) Variance() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("variance"))
	return rv
}
func (s SignpostSupportValueStats) Stddev() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("stddev"))
	return rv
}
func (s SignpostSupportValueStats) P50() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("p50"))
	return rv
}
func (s SignpostSupportValueStats) P90() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("p90"))
	return rv
}
func (s SignpostSupportValueStats) P95() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("p95"))
	return rv
}
func (s SignpostSupportValueStats) P99() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("p99"))
	return rv
}
func (s SignpostSupportValueStats) SupportsDynamicPercentiles() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("supportsDynamicPercentiles"))
	return rv
}
func (s SignpostSupportValueStats) SetSupportsDynamicPercentiles(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSupportsDynamicPercentiles:"), value)
}
func (s SignpostSupportValueStats) UnitsLabel() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("unitsLabel"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportValueStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostSupportValueStats) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SignpostSupportValueStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportValueStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

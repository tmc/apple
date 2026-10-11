// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregationValueStats] class.
var (
	_SignpostAggregationValueStatsClass     SignpostAggregationValueStatsClass
	_SignpostAggregationValueStatsClassOnce sync.Once
)

func getSignpostAggregationValueStatsClass() SignpostAggregationValueStatsClass {
	_SignpostAggregationValueStatsClassOnce.Do(func() {
		_SignpostAggregationValueStatsClass = SignpostAggregationValueStatsClass{class: objc.GetClass("SignpostAggregationValueStats")}
	})
	return _SignpostAggregationValueStatsClass
}

// GetSignpostAggregationValueStatsClass returns the class object for SignpostAggregationValueStats.
func GetSignpostAggregationValueStatsClass() SignpostAggregationValueStatsClass {
	return getSignpostAggregationValueStatsClass()
}

type SignpostAggregationValueStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationValueStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationValueStatsClass) Alloc() SignpostAggregationValueStats {
	rv := objc.SendIfResponds[SignpostAggregationValueStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregationValueStats._finalizeState]
//   - [SignpostAggregationValueStats.Count]
//   - [SignpostAggregationValueStats.SetCount]
//   - [SignpostAggregationValueStats.Min]
//   - [SignpostAggregationValueStats.SetMin]
//   - [SignpostAggregationValueStats.Max]
//   - [SignpostAggregationValueStats.SetMax]
//   - [SignpostAggregationValueStats.Stddev]
//   - [SignpostAggregationValueStats.SetStddev]
//   - [SignpostAggregationValueStats._rawTotal]
//   - [SignpostAggregationValueStats.Set_rawTotal]
//   - [SignpostAggregationValueStats._rawAverage]
//   - [SignpostAggregationValueStats.Set_rawAverage]
//   - [SignpostAggregationValueStats.Total]
//   - [SignpostAggregationValueStats.Average]
type SignpostAggregationValueStats struct {
	objectivec.Object
}

// SignpostAggregationValueStatsFromID constructs a [SignpostAggregationValueStats] from an objc.ID.
func SignpostAggregationValueStatsFromID(id objc.ID) SignpostAggregationValueStats {
	return SignpostAggregationValueStats{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregationValueStats implements ISignpostAggregationValueStats.
var _ ISignpostAggregationValueStats = SignpostAggregationValueStats{}

// An interface definition for the [SignpostAggregationValueStats] class.
//
// # Methods
//
//   - [ISignpostAggregationValueStats._finalizeState]
//   - [ISignpostAggregationValueStats.Count]
//   - [ISignpostAggregationValueStats.SetCount]
//   - [ISignpostAggregationValueStats.Min]
//   - [ISignpostAggregationValueStats.SetMin]
//   - [ISignpostAggregationValueStats.Max]
//   - [ISignpostAggregationValueStats.SetMax]
//   - [ISignpostAggregationValueStats.Stddev]
//   - [ISignpostAggregationValueStats.SetStddev]
//   - [ISignpostAggregationValueStats._rawTotal]
//   - [ISignpostAggregationValueStats.Set_rawTotal]
//   - [ISignpostAggregationValueStats._rawAverage]
//   - [ISignpostAggregationValueStats.Set_rawAverage]
//   - [ISignpostAggregationValueStats.Total]
//   - [ISignpostAggregationValueStats.Average]
type ISignpostAggregationValueStats interface {
	objectivec.IObject

	// Topic: Methods

	_finalizeState() objectivec.IObject
	Count() foundation.NSNumber
	SetCount(value foundation.NSNumber)
	Min() foundation.NSNumber
	SetMin(value foundation.NSNumber)
	Max() foundation.NSNumber
	SetMax(value foundation.NSNumber)
	Stddev() foundation.NSNumber
	SetStddev(value foundation.NSNumber)
	_rawTotal() foundation.NSNumber
	Set_rawTotal(value foundation.NSNumber)
	_rawAverage() foundation.NSNumber
	Set_rawAverage(value foundation.NSNumber)
	Total() foundation.NSNumber
	Average() foundation.NSNumber
}

// Init initializes the instance.
func (s SignpostAggregationValueStats) Init() SignpostAggregationValueStats {
	rv := objc.SendIfResponds[SignpostAggregationValueStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregationValueStats) Autorelease() SignpostAggregationValueStats {
	rv := objc.SendIfResponds[SignpostAggregationValueStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregationValueStats creates a new SignpostAggregationValueStats instance.
func NewSignpostAggregationValueStats() SignpostAggregationValueStats {
	class := getSignpostAggregationValueStatsClass()
	rv := objc.SendIfResponds[SignpostAggregationValueStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostAggregationValueStats) _finalizeState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_finalizeState"))
	return objectivec.Object{ID: rv}
}

// FinalizeState is an exported wrapper for the private method _finalizeState.
func (s SignpostAggregationValueStats) FinalizeState() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_finalizeState")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_finalizeState"}
		return nil, err
	}
	return s._finalizeState(), nil
}

// CanFinalizeState reports whether the receiver responds to the private selector _finalizeState.
func (s SignpostAggregationValueStats) CanFinalizeState() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_finalizeState"))
}

func (_SignpostAggregationValueStatsClass SignpostAggregationValueStatsClass) SumOfStats0Stats1ErrorOut(stats0 objectivec.IObject, stats1 objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationValueStatsClass.class), objc.Sel("sumOfStats0:stats1:errorOut:"), stats0, stats1, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}
func (_SignpostAggregationValueStatsClass SignpostAggregationValueStatsClass) ZeroedValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationValueStatsClass.class), objc.Sel("zeroedValue"))
	return objectivec.Object{ID: rv}
}

func (s SignpostAggregationValueStats) Count() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("count"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationValueStats) SetCount(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCount:"), value)
}
func (s SignpostAggregationValueStats) Min() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("min"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationValueStats) SetMin(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMin:"), value)
}
func (s SignpostAggregationValueStats) Max() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("max"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationValueStats) SetMax(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMax:"), value)
}
func (s SignpostAggregationValueStats) Stddev() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stddev"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationValueStats) SetStddev(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStddev:"), value)
}
func (s SignpostAggregationValueStats) _rawTotal() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_rawTotal"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// CanRawTotal reports whether the receiver responds to the private selector _rawTotal.
func (s SignpostAggregationValueStats) CanRawTotal() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_rawTotal"))
}

// RawTotal is an exported wrapper for the private property _rawTotal.
func (s SignpostAggregationValueStats) RawTotal() (foundation.NSNumber, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_rawTotal")) {
		return foundation.NSNumber{}, &objc.UnrecognizedSelectorError{Selector: "_rawTotal"}
	}
	return s._rawTotal(), nil
}
func (s SignpostAggregationValueStats) Set_rawTotal(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_rawTotal:"), value)
}
func (s SignpostAggregationValueStats) _rawAverage() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_rawAverage"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// CanRawAverage reports whether the receiver responds to the private selector _rawAverage.
func (s SignpostAggregationValueStats) CanRawAverage() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_rawAverage"))
}

// RawAverage is an exported wrapper for the private property _rawAverage.
func (s SignpostAggregationValueStats) RawAverage() (foundation.NSNumber, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_rawAverage")) {
		return foundation.NSNumber{}, &objc.UnrecognizedSelectorError{Selector: "_rawAverage"}
	}
	return s._rawAverage(), nil
}
func (s SignpostAggregationValueStats) Set_rawAverage(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_rawAverage:"), value)
}
func (s SignpostAggregationValueStats) Total() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("total"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationValueStats) Average() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("average"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

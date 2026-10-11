// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregationGroupDuration] class.
var (
	_SignpostAggregationGroupDurationClass     SignpostAggregationGroupDurationClass
	_SignpostAggregationGroupDurationClassOnce sync.Once
)

func getSignpostAggregationGroupDurationClass() SignpostAggregationGroupDurationClass {
	_SignpostAggregationGroupDurationClassOnce.Do(func() {
		_SignpostAggregationGroupDurationClass = SignpostAggregationGroupDurationClass{class: objc.GetClass("SignpostAggregationGroupDuration")}
	})
	return _SignpostAggregationGroupDurationClass
}

// GetSignpostAggregationGroupDurationClass returns the class object for SignpostAggregationGroupDuration.
func GetSignpostAggregationGroupDurationClass() SignpostAggregationGroupDurationClass {
	return getSignpostAggregationGroupDurationClass()
}

type SignpostAggregationGroupDurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationGroupDurationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationGroupDurationClass) Alloc() SignpostAggregationGroupDuration {
	rv := objc.SendIfResponds[SignpostAggregationGroupDuration](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregationGroupDuration.Max]
//   - [SignpostAggregationGroupDuration._dictionaryRepresentation]
//   - [SignpostAggregationGroupDuration.Total]
//   - [SignpostAggregationGroupDuration.Min]
//   - [SignpostAggregationGroupDuration._coreAnalyticsMaxFieldName]
//   - [SignpostAggregationGroupDuration._coreAnalyticsMinFieldName]
//   - [SignpostAggregationGroupDuration._coreAnalyticsStdDevFieldName]
//   - [SignpostAggregationGroupDuration._coreAnalyticsTotalFieldName]
//   - [SignpostAggregationGroupDuration._initWithGroupType]
//   - [SignpostAggregationGroupDuration._initWithParser]
//   - [SignpostAggregationGroupDuration.ShouldAdd]
//   - [SignpostAggregationGroupDuration.Stddev]
//   - [SignpostAggregationGroupDuration.Stats]
//   - [SignpostAggregationGroupDuration._isTotalDuration]
//   - [SignpostAggregationGroupDuration._durationValue]
//   - [SignpostAggregationGroupDuration.TelemetryEnabled]
//   - [SignpostAggregationGroupDuration.SetTelemetryEnabled]
//   - [SignpostAggregationGroupDuration.Type]
//   - [SignpostAggregationGroupDuration.GroupName]
//   - [SignpostAggregationGroupDuration.TotalDurationNs]
//   - [SignpostAggregationGroupDuration.TotalDurationMs]
//   - [SignpostAggregationGroupDuration.TotalDurationSeconds]
//   - [SignpostAggregationGroupDuration.AverageDurationNs]
//   - [SignpostAggregationGroupDuration.AverageDurationMs]
//   - [SignpostAggregationGroupDuration.AverageDurationSeconds]
//   - [SignpostAggregationGroupDuration.MinDurationNs]
//   - [SignpostAggregationGroupDuration.MinDurationMs]
//   - [SignpostAggregationGroupDuration.MinDurationSeconds]
//   - [SignpostAggregationGroupDuration.MaxDurationNs]
//   - [SignpostAggregationGroupDuration.MaxDurationMs]
//   - [SignpostAggregationGroupDuration.MaxDurationSeconds]
//   - [SignpostAggregationGroupDuration.StdDevNs]
//   - [SignpostAggregationGroupDuration.StdDevMs]
//   - [SignpostAggregationGroupDuration.StdDevSeconds]
//   - [SignpostAggregationGroupDuration.Unit]
//   - [SignpostAggregationGroupDuration.Hash]
//   - [SignpostAggregationGroupDuration.Superclass]
//   - [SignpostAggregationGroupDuration.Description]
//   - [SignpostAggregationGroupDuration.DebugDescription]
type SignpostAggregationGroupDuration struct {
	objectivec.Object
}

// SignpostAggregationGroupDurationFromID constructs a [SignpostAggregationGroupDuration] from an objc.ID.
func SignpostAggregationGroupDurationFromID(id objc.ID) SignpostAggregationGroupDuration {
	return SignpostAggregationGroupDuration{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregationGroupDuration implements ISignpostAggregationGroupDuration.
var _ ISignpostAggregationGroupDuration = SignpostAggregationGroupDuration{}

// An interface definition for the [SignpostAggregationGroupDuration] class.
//
// # Methods
//
//   - [ISignpostAggregationGroupDuration.Max]
//   - [ISignpostAggregationGroupDuration._dictionaryRepresentation]
//   - [ISignpostAggregationGroupDuration.Total]
//   - [ISignpostAggregationGroupDuration.Min]
//   - [ISignpostAggregationGroupDuration._coreAnalyticsMaxFieldName]
//   - [ISignpostAggregationGroupDuration._coreAnalyticsMinFieldName]
//   - [ISignpostAggregationGroupDuration._coreAnalyticsStdDevFieldName]
//   - [ISignpostAggregationGroupDuration._coreAnalyticsTotalFieldName]
//   - [ISignpostAggregationGroupDuration._initWithGroupType]
//   - [ISignpostAggregationGroupDuration._initWithParser]
//   - [ISignpostAggregationGroupDuration.ShouldAdd]
//   - [ISignpostAggregationGroupDuration.Stddev]
//   - [ISignpostAggregationGroupDuration.Stats]
//   - [ISignpostAggregationGroupDuration._isTotalDuration]
//   - [ISignpostAggregationGroupDuration._durationValue]
//   - [ISignpostAggregationGroupDuration.TelemetryEnabled]
//   - [ISignpostAggregationGroupDuration.SetTelemetryEnabled]
//   - [ISignpostAggregationGroupDuration.Type]
//   - [ISignpostAggregationGroupDuration.GroupName]
//   - [ISignpostAggregationGroupDuration.TotalDurationNs]
//   - [ISignpostAggregationGroupDuration.TotalDurationMs]
//   - [ISignpostAggregationGroupDuration.TotalDurationSeconds]
//   - [ISignpostAggregationGroupDuration.AverageDurationNs]
//   - [ISignpostAggregationGroupDuration.AverageDurationMs]
//   - [ISignpostAggregationGroupDuration.AverageDurationSeconds]
//   - [ISignpostAggregationGroupDuration.MinDurationNs]
//   - [ISignpostAggregationGroupDuration.MinDurationMs]
//   - [ISignpostAggregationGroupDuration.MinDurationSeconds]
//   - [ISignpostAggregationGroupDuration.MaxDurationNs]
//   - [ISignpostAggregationGroupDuration.MaxDurationMs]
//   - [ISignpostAggregationGroupDuration.MaxDurationSeconds]
//   - [ISignpostAggregationGroupDuration.StdDevNs]
//   - [ISignpostAggregationGroupDuration.StdDevMs]
//   - [ISignpostAggregationGroupDuration.StdDevSeconds]
//   - [ISignpostAggregationGroupDuration.Unit]
//   - [ISignpostAggregationGroupDuration.Hash]
//   - [ISignpostAggregationGroupDuration.Superclass]
//   - [ISignpostAggregationGroupDuration.Description]
//   - [ISignpostAggregationGroupDuration.DebugDescription]
type ISignpostAggregationGroupDuration interface {
	objectivec.IObject

	// Topic: Methods

	Max() objectivec.IObject
	_dictionaryRepresentation() objectivec.IObject
	Total() objectivec.IObject
	Min() objectivec.IObject
	_coreAnalyticsMaxFieldName() objectivec.IObject
	_coreAnalyticsMinFieldName() objectivec.IObject
	_coreAnalyticsStdDevFieldName() objectivec.IObject
	_coreAnalyticsTotalFieldName() objectivec.IObject
	_initWithGroupType(group objectivec.IObject, type_ objectivec.IObject) objectivec.IObject
	_initWithParser(parser objectivec.IObject) objectivec.IObject
	ShouldAdd() bool
	Stddev() objectivec.IObject
	Stats() ISignpostAggregationValueStats
	_isTotalDuration() bool
	_durationValue() foundation.NSNumber
	TelemetryEnabled() bool
	SetTelemetryEnabled(value bool)
	Type() string
	GroupName() string
	TotalDurationNs() float64
	TotalDurationMs() float64
	TotalDurationSeconds() float64
	AverageDurationNs() float64
	AverageDurationMs() float64
	AverageDurationSeconds() float64
	MinDurationNs() foundation.NSNumber
	MinDurationMs() foundation.NSNumber
	MinDurationSeconds() foundation.NSNumber
	MaxDurationNs() foundation.NSNumber
	MaxDurationMs() foundation.NSNumber
	MaxDurationSeconds() foundation.NSNumber
	StdDevNs() foundation.NSNumber
	StdDevMs() foundation.NSNumber
	StdDevSeconds() foundation.NSNumber
	Unit() string
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SignpostAggregationGroupDuration) Init() SignpostAggregationGroupDuration {
	rv := objc.SendIfResponds[SignpostAggregationGroupDuration](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregationGroupDuration) Autorelease() SignpostAggregationGroupDuration {
	rv := objc.SendIfResponds[SignpostAggregationGroupDuration](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregationGroupDuration creates a new SignpostAggregationGroupDuration instance.
func NewSignpostAggregationGroupDuration() SignpostAggregationGroupDuration {
	class := getSignpostAggregationGroupDurationClass()
	rv := objc.SendIfResponds[SignpostAggregationGroupDuration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostAggregationGroupDuration) Max() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("max"))
	return objectivec.Object{ID: rv}
}
func (s SignpostAggregationGroupDuration) _dictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// DictionaryRepresentation is an exported wrapper for the private method _dictionaryRepresentation.
func (s SignpostAggregationGroupDuration) DictionaryRepresentation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dictionaryRepresentation"}
		return nil, err
	}
	return s._dictionaryRepresentation(), nil
}

// CanDictionaryRepresentation reports whether the receiver responds to the private selector _dictionaryRepresentation.
func (s SignpostAggregationGroupDuration) CanDictionaryRepresentation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentation"))
}
func (s SignpostAggregationGroupDuration) Total() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("total"))
	return objectivec.Object{ID: rv}
}
func (s SignpostAggregationGroupDuration) Min() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("min"))
	return objectivec.Object{ID: rv}
}
func (s SignpostAggregationGroupDuration) _coreAnalyticsMaxFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsMaxFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsMaxFieldName is an exported wrapper for the private method _coreAnalyticsMaxFieldName.
func (s SignpostAggregationGroupDuration) CoreAnalyticsMaxFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMaxFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsMaxFieldName"}
		return nil, err
	}
	return s._coreAnalyticsMaxFieldName(), nil
}

// CanCoreAnalyticsMaxFieldName reports whether the receiver responds to the private selector _coreAnalyticsMaxFieldName.
func (s SignpostAggregationGroupDuration) CanCoreAnalyticsMaxFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMaxFieldName"))
}
func (s SignpostAggregationGroupDuration) _coreAnalyticsMinFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsMinFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsMinFieldName is an exported wrapper for the private method _coreAnalyticsMinFieldName.
func (s SignpostAggregationGroupDuration) CoreAnalyticsMinFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMinFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsMinFieldName"}
		return nil, err
	}
	return s._coreAnalyticsMinFieldName(), nil
}

// CanCoreAnalyticsMinFieldName reports whether the receiver responds to the private selector _coreAnalyticsMinFieldName.
func (s SignpostAggregationGroupDuration) CanCoreAnalyticsMinFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMinFieldName"))
}
func (s SignpostAggregationGroupDuration) _coreAnalyticsStdDevFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsStdDevFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsStdDevFieldName is an exported wrapper for the private method _coreAnalyticsStdDevFieldName.
func (s SignpostAggregationGroupDuration) CoreAnalyticsStdDevFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsStdDevFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsStdDevFieldName"}
		return nil, err
	}
	return s._coreAnalyticsStdDevFieldName(), nil
}

// CanCoreAnalyticsStdDevFieldName reports whether the receiver responds to the private selector _coreAnalyticsStdDevFieldName.
func (s SignpostAggregationGroupDuration) CanCoreAnalyticsStdDevFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsStdDevFieldName"))
}
func (s SignpostAggregationGroupDuration) _coreAnalyticsTotalFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsTotalFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsTotalFieldName is an exported wrapper for the private method _coreAnalyticsTotalFieldName.
func (s SignpostAggregationGroupDuration) CoreAnalyticsTotalFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsTotalFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsTotalFieldName"}
		return nil, err
	}
	return s._coreAnalyticsTotalFieldName(), nil
}

// CanCoreAnalyticsTotalFieldName reports whether the receiver responds to the private selector _coreAnalyticsTotalFieldName.
func (s SignpostAggregationGroupDuration) CanCoreAnalyticsTotalFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsTotalFieldName"))
}
func (s SignpostAggregationGroupDuration) _initWithGroupType(group objectivec.IObject, type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithGroup:type:"), group, type_)
	return objectivec.Object{ID: rv}
}

// InitWithGroupType is an exported wrapper for the private method _initWithGroupType.
func (s SignpostAggregationGroupDuration) InitWithGroupType(group objectivec.IObject, type_ objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithGroup:type:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithGroup:type:"}
		return nil, err
	}
	return s._initWithGroupType(group, type_), nil
}

// CanInitWithGroupType reports whether the receiver responds to the private selector _initWithGroup:type:.
func (s SignpostAggregationGroupDuration) CanInitWithGroupType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithGroup:type:"))
}
func (s SignpostAggregationGroupDuration) _initWithParser(parser objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithParser:"), parser)
	return objectivec.Object{ID: rv}
}

// InitWithParser is an exported wrapper for the private method _initWithParser.
func (s SignpostAggregationGroupDuration) InitWithParser(parser objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithParser:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithParser:"}
		return nil, err
	}
	return s._initWithParser(parser), nil
}

// CanInitWithParser reports whether the receiver responds to the private selector _initWithParser:.
func (s SignpostAggregationGroupDuration) CanInitWithParser() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithParser:"))
}
func (s SignpostAggregationGroupDuration) ShouldAdd() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("shouldAdd"))
	return rv
}
func (s SignpostAggregationGroupDuration) Stddev() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stddev"))
	return objectivec.Object{ID: rv}
}

func (_SignpostAggregationGroupDurationClass SignpostAggregationGroupDurationClass) _sumOfDuration0Duration1ErrorOut(duration0 objectivec.IObject, duration1 objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationGroupDurationClass.class), objc.Sel("_sumOfDuration0:duration1:errorOut:"), duration0, duration1, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}

// SumOfDuration0Duration1ErrorOut is an exported wrapper for the private method _sumOfDuration0Duration1ErrorOut.
func (_SignpostAggregationGroupDurationClass SignpostAggregationGroupDurationClass) SumOfDuration0Duration1ErrorOut(duration0 objectivec.IObject, duration1 objectivec.IObject, out []objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostAggregationGroupDurationClass.class), objc.Sel("_sumOfDuration0:duration1:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sumOfDuration0:duration1:errorOut:"}
		return nil, err
	}
	return _SignpostAggregationGroupDurationClass._sumOfDuration0Duration1ErrorOut(duration0, duration1, out), nil
}

// CanSumOfDuration0Duration1ErrorOut reports whether the receiver responds to the private selector _sumOfDuration0:duration1:errorOut:.
func (_SignpostAggregationGroupDurationClass SignpostAggregationGroupDurationClass) CanSumOfDuration0Duration1ErrorOut() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAggregationGroupDurationClass.class), objc.Sel("_sumOfDuration0:duration1:errorOut:"))
}

func (s SignpostAggregationGroupDuration) Stats() ISignpostAggregationValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stats"))
	return SignpostAggregationValueStatsFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) _isTotalDuration() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_isTotalDuration"))
	return rv
}

// CanIsTotalDuration reports whether the receiver responds to the private selector _isTotalDuration.
func (s SignpostAggregationGroupDuration) CanIsTotalDuration() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_isTotalDuration"))
}

// IsTotalDuration is an exported wrapper for the private property _isTotalDuration.
func (s SignpostAggregationGroupDuration) IsTotalDuration() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_isTotalDuration")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_isTotalDuration"}
	}
	return s._isTotalDuration(), nil
}
func (s SignpostAggregationGroupDuration) _durationValue() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_durationValue"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// CanDurationValue reports whether the receiver responds to the private selector _durationValue.
func (s SignpostAggregationGroupDuration) CanDurationValue() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_durationValue"))
}

// DurationValue is an exported wrapper for the private property _durationValue.
func (s SignpostAggregationGroupDuration) DurationValue() (foundation.NSNumber, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_durationValue")) {
		return foundation.NSNumber{}, &objc.UnrecognizedSelectorError{Selector: "_durationValue"}
	}
	return s._durationValue(), nil
}
func (s SignpostAggregationGroupDuration) TelemetryEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("telemetryEnabled"))
	return rv
}
func (s SignpostAggregationGroupDuration) SetTelemetryEnabled(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTelemetryEnabled:"), value)
}
func (s SignpostAggregationGroupDuration) Type() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupDuration) GroupName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("groupName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupDuration) TotalDurationNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationNs"))
	return rv
}
func (s SignpostAggregationGroupDuration) TotalDurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationMs"))
	return rv
}
func (s SignpostAggregationGroupDuration) TotalDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationSeconds"))
	return rv
}
func (s SignpostAggregationGroupDuration) AverageDurationNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageDurationNs"))
	return rv
}
func (s SignpostAggregationGroupDuration) AverageDurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageDurationMs"))
	return rv
}
func (s SignpostAggregationGroupDuration) AverageDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageDurationSeconds"))
	return rv
}
func (s SignpostAggregationGroupDuration) MinDurationNs() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("minDurationNs"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) MinDurationMs() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("minDurationMs"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) MinDurationSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("minDurationSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) MaxDurationNs() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("maxDurationNs"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) MaxDurationMs() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("maxDurationMs"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) MaxDurationSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("maxDurationSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) StdDevNs() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stdDevNs"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) StdDevMs() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stdDevMs"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) StdDevSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stdDevSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupDuration) Unit() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("unit"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupDuration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostAggregationGroupDuration) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SignpostAggregationGroupDuration) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupDuration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

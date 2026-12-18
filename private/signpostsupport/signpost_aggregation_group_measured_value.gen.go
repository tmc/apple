// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregationGroupMeasuredValue] class.
var (
	_SignpostAggregationGroupMeasuredValueClass     SignpostAggregationGroupMeasuredValueClass
	_SignpostAggregationGroupMeasuredValueClassOnce sync.Once
)

func getSignpostAggregationGroupMeasuredValueClass() SignpostAggregationGroupMeasuredValueClass {
	_SignpostAggregationGroupMeasuredValueClassOnce.Do(func() {
		_SignpostAggregationGroupMeasuredValueClass = SignpostAggregationGroupMeasuredValueClass{class: objc.GetClass("SignpostAggregationGroupMeasuredValue")}
	})
	return _SignpostAggregationGroupMeasuredValueClass
}

// GetSignpostAggregationGroupMeasuredValueClass returns the class object for SignpostAggregationGroupMeasuredValue.
func GetSignpostAggregationGroupMeasuredValueClass() SignpostAggregationGroupMeasuredValueClass {
	return getSignpostAggregationGroupMeasuredValueClass()
}

type SignpostAggregationGroupMeasuredValueClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationGroupMeasuredValueClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationGroupMeasuredValueClass) Alloc() SignpostAggregationGroupMeasuredValue {
	rv := objc.SendIfResponds[SignpostAggregationGroupMeasuredValue](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregationGroupMeasuredValue._coreAnalyticsMaxFieldName]
//   - [SignpostAggregationGroupMeasuredValue._coreAnalyticsMinFieldName]
//   - [SignpostAggregationGroupMeasuredValue._coreAnalyticsStdDevFieldName]
//   - [SignpostAggregationGroupMeasuredValue._coreAnalyticsTotalFieldName]
//   - [SignpostAggregationGroupMeasuredValue._dictionaryRepresentation]
//   - [SignpostAggregationGroupMeasuredValue._initWithParser]
//   - [SignpostAggregationGroupMeasuredValue.Average]
//   - [SignpostAggregationGroupMeasuredValue.Count]
//   - [SignpostAggregationGroupMeasuredValue.GroupName]
//   - [SignpostAggregationGroupMeasuredValue.Max]
//   - [SignpostAggregationGroupMeasuredValue.Min]
//   - [SignpostAggregationGroupMeasuredValue.ShouldAdd]
//   - [SignpostAggregationGroupMeasuredValue.Stats]
//   - [SignpostAggregationGroupMeasuredValue.Stddev]
//   - [SignpostAggregationGroupMeasuredValue.TelemetryEnabled]
//   - [SignpostAggregationGroupMeasuredValue.SetTelemetryEnabled]
//   - [SignpostAggregationGroupMeasuredValue.Total]
//   - [SignpostAggregationGroupMeasuredValue.Type]
//   - [SignpostAggregationGroupMeasuredValue.Unit]
//   - [SignpostAggregationGroupMeasuredValue.InitWithGroupNameTypeUnit]
//   - [SignpostAggregationGroupMeasuredValue.DebugDescription]
//   - [SignpostAggregationGroupMeasuredValue.Description]
//   - [SignpostAggregationGroupMeasuredValue.Hash]
//   - [SignpostAggregationGroupMeasuredValue.Superclass]
type SignpostAggregationGroupMeasuredValue struct {
	objectivec.Object
}

// SignpostAggregationGroupMeasuredValueFromID constructs a [SignpostAggregationGroupMeasuredValue] from an objc.ID.
func SignpostAggregationGroupMeasuredValueFromID(id objc.ID) SignpostAggregationGroupMeasuredValue {
	return SignpostAggregationGroupMeasuredValue{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregationGroupMeasuredValue implements ISignpostAggregationGroupMeasuredValue.
var _ ISignpostAggregationGroupMeasuredValue = SignpostAggregationGroupMeasuredValue{}

// An interface definition for the [SignpostAggregationGroupMeasuredValue] class.
//
// # Methods
//
//   - [ISignpostAggregationGroupMeasuredValue._coreAnalyticsMaxFieldName]
//   - [ISignpostAggregationGroupMeasuredValue._coreAnalyticsMinFieldName]
//   - [ISignpostAggregationGroupMeasuredValue._coreAnalyticsStdDevFieldName]
//   - [ISignpostAggregationGroupMeasuredValue._coreAnalyticsTotalFieldName]
//   - [ISignpostAggregationGroupMeasuredValue._dictionaryRepresentation]
//   - [ISignpostAggregationGroupMeasuredValue._initWithParser]
//   - [ISignpostAggregationGroupMeasuredValue.Average]
//   - [ISignpostAggregationGroupMeasuredValue.Count]
//   - [ISignpostAggregationGroupMeasuredValue.GroupName]
//   - [ISignpostAggregationGroupMeasuredValue.Max]
//   - [ISignpostAggregationGroupMeasuredValue.Min]
//   - [ISignpostAggregationGroupMeasuredValue.ShouldAdd]
//   - [ISignpostAggregationGroupMeasuredValue.Stats]
//   - [ISignpostAggregationGroupMeasuredValue.Stddev]
//   - [ISignpostAggregationGroupMeasuredValue.TelemetryEnabled]
//   - [ISignpostAggregationGroupMeasuredValue.SetTelemetryEnabled]
//   - [ISignpostAggregationGroupMeasuredValue.Total]
//   - [ISignpostAggregationGroupMeasuredValue.Type]
//   - [ISignpostAggregationGroupMeasuredValue.Unit]
//   - [ISignpostAggregationGroupMeasuredValue.InitWithGroupNameTypeUnit]
//   - [ISignpostAggregationGroupMeasuredValue.DebugDescription]
//   - [ISignpostAggregationGroupMeasuredValue.Description]
//   - [ISignpostAggregationGroupMeasuredValue.Hash]
//   - [ISignpostAggregationGroupMeasuredValue.Superclass]
type ISignpostAggregationGroupMeasuredValue interface {
	objectivec.IObject

	// Topic: Methods

	_coreAnalyticsMaxFieldName() objectivec.IObject
	_coreAnalyticsMinFieldName() objectivec.IObject
	_coreAnalyticsStdDevFieldName() objectivec.IObject
	_coreAnalyticsTotalFieldName() objectivec.IObject
	_dictionaryRepresentation() objectivec.IObject
	_initWithParser(parser objectivec.IObject) objectivec.IObject
	Average() foundation.NSNumber
	Count() uint64
	GroupName() string
	Max() foundation.NSNumber
	Min() foundation.NSNumber
	ShouldAdd() bool
	Stats() ISignpostAggregationValueStats
	Stddev() foundation.NSNumber
	TelemetryEnabled() bool
	SetTelemetryEnabled(value bool)
	Total() foundation.NSNumber
	Type() string
	Unit() string
	InitWithGroupNameTypeUnit(name objectivec.IObject, type_ objectivec.IObject, unit objectivec.IObject) SignpostAggregationGroupMeasuredValue
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SignpostAggregationGroupMeasuredValue) Init() SignpostAggregationGroupMeasuredValue {
	rv := objc.SendIfResponds[SignpostAggregationGroupMeasuredValue](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregationGroupMeasuredValue) Autorelease() SignpostAggregationGroupMeasuredValue {
	rv := objc.SendIfResponds[SignpostAggregationGroupMeasuredValue](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregationGroupMeasuredValue creates a new SignpostAggregationGroupMeasuredValue instance.
func NewSignpostAggregationGroupMeasuredValue() SignpostAggregationGroupMeasuredValue {
	class := getSignpostAggregationGroupMeasuredValueClass()
	rv := objc.SendIfResponds[SignpostAggregationGroupMeasuredValue](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAggregationGroupMeasuredValueWithGroupNameTypeUnit(name objectivec.IObject, type_ objectivec.IObject, unit objectivec.IObject) SignpostAggregationGroupMeasuredValue {
	instance := getSignpostAggregationGroupMeasuredValueClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGroupName:type:unit:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAggregationGroupMeasuredValue{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGroupName:type:unit:"), name, type_, unit)
	return SignpostAggregationGroupMeasuredValueFromID(rv)
}

func (s SignpostAggregationGroupMeasuredValue) _coreAnalyticsMaxFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsMaxFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsMaxFieldName is an exported wrapper for the private method _coreAnalyticsMaxFieldName.
func (s SignpostAggregationGroupMeasuredValue) CoreAnalyticsMaxFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMaxFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsMaxFieldName"}
		return nil, err
	}
	return s._coreAnalyticsMaxFieldName(), nil
}

// CanCoreAnalyticsMaxFieldName reports whether the receiver responds to the private selector _coreAnalyticsMaxFieldName.
func (s SignpostAggregationGroupMeasuredValue) CanCoreAnalyticsMaxFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMaxFieldName"))
}
func (s SignpostAggregationGroupMeasuredValue) _coreAnalyticsMinFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsMinFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsMinFieldName is an exported wrapper for the private method _coreAnalyticsMinFieldName.
func (s SignpostAggregationGroupMeasuredValue) CoreAnalyticsMinFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMinFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsMinFieldName"}
		return nil, err
	}
	return s._coreAnalyticsMinFieldName(), nil
}

// CanCoreAnalyticsMinFieldName reports whether the receiver responds to the private selector _coreAnalyticsMinFieldName.
func (s SignpostAggregationGroupMeasuredValue) CanCoreAnalyticsMinFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsMinFieldName"))
}
func (s SignpostAggregationGroupMeasuredValue) _coreAnalyticsStdDevFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsStdDevFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsStdDevFieldName is an exported wrapper for the private method _coreAnalyticsStdDevFieldName.
func (s SignpostAggregationGroupMeasuredValue) CoreAnalyticsStdDevFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsStdDevFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsStdDevFieldName"}
		return nil, err
	}
	return s._coreAnalyticsStdDevFieldName(), nil
}

// CanCoreAnalyticsStdDevFieldName reports whether the receiver responds to the private selector _coreAnalyticsStdDevFieldName.
func (s SignpostAggregationGroupMeasuredValue) CanCoreAnalyticsStdDevFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsStdDevFieldName"))
}
func (s SignpostAggregationGroupMeasuredValue) _coreAnalyticsTotalFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsTotalFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsTotalFieldName is an exported wrapper for the private method _coreAnalyticsTotalFieldName.
func (s SignpostAggregationGroupMeasuredValue) CoreAnalyticsTotalFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsTotalFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsTotalFieldName"}
		return nil, err
	}
	return s._coreAnalyticsTotalFieldName(), nil
}

// CanCoreAnalyticsTotalFieldName reports whether the receiver responds to the private selector _coreAnalyticsTotalFieldName.
func (s SignpostAggregationGroupMeasuredValue) CanCoreAnalyticsTotalFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsTotalFieldName"))
}
func (s SignpostAggregationGroupMeasuredValue) _dictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// DictionaryRepresentation is an exported wrapper for the private method _dictionaryRepresentation.
func (s SignpostAggregationGroupMeasuredValue) DictionaryRepresentation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dictionaryRepresentation"}
		return nil, err
	}
	return s._dictionaryRepresentation(), nil
}

// CanDictionaryRepresentation reports whether the receiver responds to the private selector _dictionaryRepresentation.
func (s SignpostAggregationGroupMeasuredValue) CanDictionaryRepresentation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentation"))
}
func (s SignpostAggregationGroupMeasuredValue) _initWithParser(parser objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithParser:"), parser)
	return objectivec.Object{ID: rv}
}

// InitWithParser is an exported wrapper for the private method _initWithParser.
func (s SignpostAggregationGroupMeasuredValue) InitWithParser(parser objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithParser:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithParser:"}
		return nil, err
	}
	return s._initWithParser(parser), nil
}

// CanInitWithParser reports whether the receiver responds to the private selector _initWithParser:.
func (s SignpostAggregationGroupMeasuredValue) CanInitWithParser() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithParser:"))
}
func (s SignpostAggregationGroupMeasuredValue) ShouldAdd() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("shouldAdd"))
	return rv
}
func (s SignpostAggregationGroupMeasuredValue) InitWithGroupNameTypeUnit(name objectivec.IObject, type_ objectivec.IObject, unit objectivec.IObject) SignpostAggregationGroupMeasuredValue {
	rv := objc.SendIfResponds[SignpostAggregationGroupMeasuredValue](s.ID, objc.Sel("initWithGroupName:type:unit:"), name, type_, unit)
	return rv
}

func (_SignpostAggregationGroupMeasuredValueClass SignpostAggregationGroupMeasuredValueClass) _sumOfValue0Value1ErrorOut(value0 objectivec.IObject, value1 objectivec.IObject, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationGroupMeasuredValueClass.class), objc.Sel("_sumOfValue0:value1:errorOut:"), value0, value1, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}

// SumOfValue0Value1ErrorOut is an exported wrapper for the private method _sumOfValue0Value1ErrorOut.
func (_SignpostAggregationGroupMeasuredValueClass SignpostAggregationGroupMeasuredValueClass) SumOfValue0Value1ErrorOut(value0 objectivec.IObject, value1 objectivec.IObject, out *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostAggregationGroupMeasuredValueClass.class), objc.Sel("_sumOfValue0:value1:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sumOfValue0:value1:errorOut:"}
		return nil, err
	}
	return _SignpostAggregationGroupMeasuredValueClass._sumOfValue0Value1ErrorOut(value0, value1, out), nil
}

// CanSumOfValue0Value1ErrorOut reports whether the receiver responds to the private selector _sumOfValue0:value1:errorOut:.
func (_SignpostAggregationGroupMeasuredValueClass SignpostAggregationGroupMeasuredValueClass) CanSumOfValue0Value1ErrorOut() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAggregationGroupMeasuredValueClass.class), objc.Sel("_sumOfValue0:value1:errorOut:"))
}

func (s SignpostAggregationGroupMeasuredValue) Average() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("average"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupMeasuredValue) Count() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("count"))
	return rv
}
func (s SignpostAggregationGroupMeasuredValue) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupMeasuredValue) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupMeasuredValue) GroupName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("groupName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupMeasuredValue) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostAggregationGroupMeasuredValue) Max() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("max"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupMeasuredValue) Min() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("min"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupMeasuredValue) Stats() ISignpostAggregationValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stats"))
	return SignpostAggregationValueStatsFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupMeasuredValue) Stddev() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stddev"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupMeasuredValue) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SignpostAggregationGroupMeasuredValue) TelemetryEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("telemetryEnabled"))
	return rv
}
func (s SignpostAggregationGroupMeasuredValue) SetTelemetryEnabled(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTelemetryEnabled:"), value)
}
func (s SignpostAggregationGroupMeasuredValue) Total() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("total"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAggregationGroupMeasuredValue) Type() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroupMeasuredValue) Unit() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("unit"))
	return foundation.NSStringFromID(rv).String()
}

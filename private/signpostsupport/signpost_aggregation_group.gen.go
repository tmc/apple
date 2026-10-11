// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregationGroup] class.
var (
	_SignpostAggregationGroupClass     SignpostAggregationGroupClass
	_SignpostAggregationGroupClassOnce sync.Once
)

func getSignpostAggregationGroupClass() SignpostAggregationGroupClass {
	_SignpostAggregationGroupClassOnce.Do(func() {
		_SignpostAggregationGroupClass = SignpostAggregationGroupClass{class: objc.GetClass("SignpostAggregationGroup")}
	})
	return _SignpostAggregationGroupClass
}

// GetSignpostAggregationGroupClass returns the class object for SignpostAggregationGroup.
func GetSignpostAggregationGroupClass() SignpostAggregationGroupClass {
	return getSignpostAggregationGroupClass()
}

type SignpostAggregationGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationGroupClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationGroupClass) Alloc() SignpostAggregationGroup {
	rv := objc.SendIfResponds[SignpostAggregationGroup](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregationGroup._dictionaryRepresentation]
//   - [SignpostAggregationGroup._telemetryEnabledGroupDurations]
//   - [SignpostAggregationGroup._addGroup]
//   - [SignpostAggregationGroup._coreAnalyticsFieldName]
//   - [SignpostAggregationGroup._initWithMetadataSegmentErrorOut]
//   - [SignpostAggregationGroup._initWithNameCountCountUnitTelemetryEnabled]
//   - [SignpostAggregationGroup.AddToPayloadDictionary]
//   - [SignpostAggregationGroup.ParentAggregation]
//   - [SignpostAggregationGroup.SetParentAggregation]
//   - [SignpostAggregationGroup.DurationTypeToDurationDict]
//   - [SignpostAggregationGroup.SetDurationTypeToDurationDict]
//   - [SignpostAggregationGroup.MeasuredValueTypeToMeasuredValueDict]
//   - [SignpostAggregationGroup.SetMeasuredValueTypeToMeasuredValueDict]
//   - [SignpostAggregationGroup.Count]
//   - [SignpostAggregationGroup.CountUnit]
//   - [SignpostAggregationGroup.CountPerNs]
//   - [SignpostAggregationGroup.CountPerMs]
//   - [SignpostAggregationGroup.CountPerSecond]
//   - [SignpostAggregationGroup.Name]
//   - [SignpostAggregationGroup.TelemetryEnabled]
type SignpostAggregationGroup struct {
	objectivec.Object
}

// SignpostAggregationGroupFromID constructs a [SignpostAggregationGroup] from an objc.ID.
func SignpostAggregationGroupFromID(id objc.ID) SignpostAggregationGroup {
	return SignpostAggregationGroup{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregationGroup implements ISignpostAggregationGroup.
var _ ISignpostAggregationGroup = SignpostAggregationGroup{}

// An interface definition for the [SignpostAggregationGroup] class.
//
// # Methods
//
//   - [ISignpostAggregationGroup._dictionaryRepresentation]
//   - [ISignpostAggregationGroup._telemetryEnabledGroupDurations]
//   - [ISignpostAggregationGroup._addGroup]
//   - [ISignpostAggregationGroup._coreAnalyticsFieldName]
//   - [ISignpostAggregationGroup._initWithMetadataSegmentErrorOut]
//   - [ISignpostAggregationGroup._initWithNameCountCountUnitTelemetryEnabled]
//   - [ISignpostAggregationGroup.AddToPayloadDictionary]
//   - [ISignpostAggregationGroup.ParentAggregation]
//   - [ISignpostAggregationGroup.SetParentAggregation]
//   - [ISignpostAggregationGroup.DurationTypeToDurationDict]
//   - [ISignpostAggregationGroup.SetDurationTypeToDurationDict]
//   - [ISignpostAggregationGroup.MeasuredValueTypeToMeasuredValueDict]
//   - [ISignpostAggregationGroup.SetMeasuredValueTypeToMeasuredValueDict]
//   - [ISignpostAggregationGroup.Count]
//   - [ISignpostAggregationGroup.CountUnit]
//   - [ISignpostAggregationGroup.CountPerNs]
//   - [ISignpostAggregationGroup.CountPerMs]
//   - [ISignpostAggregationGroup.CountPerSecond]
//   - [ISignpostAggregationGroup.Name]
//   - [ISignpostAggregationGroup.TelemetryEnabled]
type ISignpostAggregationGroup interface {
	objectivec.IObject

	// Topic: Methods

	_dictionaryRepresentation() objectivec.IObject
	_telemetryEnabledGroupDurations() objectivec.IObject
	_addGroup(group objectivec.IObject) objectivec.IObject
	_coreAnalyticsFieldName() objectivec.IObject
	_initWithMetadataSegmentErrorOut(segment objectivec.IObject, out []objectivec.IObject) objectivec.IObject
	_initWithNameCountCountUnitTelemetryEnabled(name objectivec.IObject, count uint64, unit objectivec.IObject, enabled bool) objectivec.IObject
	AddToPayloadDictionary(dictionary objectivec.IObject)
	ParentAggregation() ISignpostAggregation
	SetParentAggregation(value ISignpostAggregation)
	DurationTypeToDurationDict() foundation.INSDictionary
	SetDurationTypeToDurationDict(value foundation.INSDictionary)
	MeasuredValueTypeToMeasuredValueDict() foundation.INSDictionary
	SetMeasuredValueTypeToMeasuredValueDict(value foundation.INSDictionary)
	Count() uint64
	CountUnit() string
	CountPerNs() float64
	CountPerMs() float64
	CountPerSecond() float64
	Name() string
	TelemetryEnabled() bool
}

// Init initializes the instance.
func (s SignpostAggregationGroup) Init() SignpostAggregationGroup {
	rv := objc.SendIfResponds[SignpostAggregationGroup](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregationGroup) Autorelease() SignpostAggregationGroup {
	rv := objc.SendIfResponds[SignpostAggregationGroup](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregationGroup creates a new SignpostAggregationGroup instance.
func NewSignpostAggregationGroup() SignpostAggregationGroup {
	class := getSignpostAggregationGroupClass()
	rv := objc.SendIfResponds[SignpostAggregationGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostAggregationGroup) _dictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// DictionaryRepresentation is an exported wrapper for the private method _dictionaryRepresentation.
func (s SignpostAggregationGroup) DictionaryRepresentation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dictionaryRepresentation"}
		return nil, err
	}
	return s._dictionaryRepresentation(), nil
}

// CanDictionaryRepresentation reports whether the receiver responds to the private selector _dictionaryRepresentation.
func (s SignpostAggregationGroup) CanDictionaryRepresentation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentation"))
}
func (s SignpostAggregationGroup) _telemetryEnabledGroupDurations() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_telemetryEnabledGroupDurations"))
	return objectivec.Object{ID: rv}
}

// TelemetryEnabledGroupDurations is an exported wrapper for the private method _telemetryEnabledGroupDurations.
func (s SignpostAggregationGroup) TelemetryEnabledGroupDurations() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_telemetryEnabledGroupDurations")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_telemetryEnabledGroupDurations"}
		return nil, err
	}
	return s._telemetryEnabledGroupDurations(), nil
}

// CanTelemetryEnabledGroupDurations reports whether the receiver responds to the private selector _telemetryEnabledGroupDurations.
func (s SignpostAggregationGroup) CanTelemetryEnabledGroupDurations() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_telemetryEnabledGroupDurations"))
}
func (s SignpostAggregationGroup) _addGroup(group objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_addGroup:"), group)
	return objectivec.Object{ID: rv}
}

// AddGroup is an exported wrapper for the private method _addGroup.
func (s SignpostAggregationGroup) AddGroup(group objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addGroup:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addGroup:"}
		return nil, err
	}
	return s._addGroup(group), nil
}

// CanAddGroup reports whether the receiver responds to the private selector _addGroup:.
func (s SignpostAggregationGroup) CanAddGroup() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addGroup:"))
}
func (s SignpostAggregationGroup) _coreAnalyticsFieldName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_coreAnalyticsFieldName"))
	return objectivec.Object{ID: rv}
}

// CoreAnalyticsFieldName is an exported wrapper for the private method _coreAnalyticsFieldName.
func (s SignpostAggregationGroup) CoreAnalyticsFieldName() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsFieldName")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_coreAnalyticsFieldName"}
		return nil, err
	}
	return s._coreAnalyticsFieldName(), nil
}

// CanCoreAnalyticsFieldName reports whether the receiver responds to the private selector _coreAnalyticsFieldName.
func (s SignpostAggregationGroup) CanCoreAnalyticsFieldName() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_coreAnalyticsFieldName"))
}
func (s SignpostAggregationGroup) _initWithMetadataSegmentErrorOut(segment objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithMetadataSegment:errorOut:"), segment, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}

// InitWithMetadataSegmentErrorOut is an exported wrapper for the private method _initWithMetadataSegmentErrorOut.
func (s SignpostAggregationGroup) InitWithMetadataSegmentErrorOut(segment objectivec.IObject, out []objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithMetadataSegment:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithMetadataSegment:errorOut:"}
		return nil, err
	}
	return s._initWithMetadataSegmentErrorOut(segment, out), nil
}

// CanInitWithMetadataSegmentErrorOut reports whether the receiver responds to the private selector _initWithMetadataSegment:errorOut:.
func (s SignpostAggregationGroup) CanInitWithMetadataSegmentErrorOut() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithMetadataSegment:errorOut:"))
}
func (s SignpostAggregationGroup) _initWithNameCountCountUnitTelemetryEnabled(name objectivec.IObject, count uint64, unit objectivec.IObject, enabled bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithName:count:countUnit:telemetryEnabled:"), name, count, unit, enabled)
	return objectivec.Object{ID: rv}
}

// InitWithNameCountCountUnitTelemetryEnabled is an exported wrapper for the private method _initWithNameCountCountUnitTelemetryEnabled.
func (s SignpostAggregationGroup) InitWithNameCountCountUnitTelemetryEnabled(name objectivec.IObject, count uint64, unit objectivec.IObject, enabled bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithName:count:countUnit:telemetryEnabled:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithName:count:countUnit:telemetryEnabled:"}
		return nil, err
	}
	return s._initWithNameCountCountUnitTelemetryEnabled(name, count, unit, enabled), nil
}

// CanInitWithNameCountCountUnitTelemetryEnabled reports whether the receiver responds to the private selector _initWithName:count:countUnit:telemetryEnabled:.
func (s SignpostAggregationGroup) CanInitWithNameCountCountUnitTelemetryEnabled() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithName:count:countUnit:telemetryEnabled:"))
}
func (s SignpostAggregationGroup) AddToPayloadDictionary(dictionary objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("addToPayloadDictionary:"), dictionary)
}

func (_SignpostAggregationGroupClass SignpostAggregationGroupClass) _sumOfGroup0Group1ErrorOut(group0 objectivec.IObject, group1 objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAggregationGroupClass.class), objc.Sel("_sumOfGroup0:group1:errorOut:"), group0, group1, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}

// SumOfGroup0Group1ErrorOut is an exported wrapper for the private method _sumOfGroup0Group1ErrorOut.
func (_SignpostAggregationGroupClass SignpostAggregationGroupClass) SumOfGroup0Group1ErrorOut(group0 objectivec.IObject, group1 objectivec.IObject, out []objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_SignpostAggregationGroupClass.class), objc.Sel("_sumOfGroup0:group1:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sumOfGroup0:group1:errorOut:"}
		return nil, err
	}
	return _SignpostAggregationGroupClass._sumOfGroup0Group1ErrorOut(group0, group1, out), nil
}

// CanSumOfGroup0Group1ErrorOut reports whether the receiver responds to the private selector _sumOfGroup0:group1:errorOut:.
func (_SignpostAggregationGroupClass SignpostAggregationGroupClass) CanSumOfGroup0Group1ErrorOut() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAggregationGroupClass.class), objc.Sel("_sumOfGroup0:group1:errorOut:"))
}

func (s SignpostAggregationGroup) ParentAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("parentAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SignpostAggregationGroup) SetParentAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setParentAggregation:"), value)
}
func (s SignpostAggregationGroup) DurationTypeToDurationDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("durationTypeToDurationDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregationGroup) SetDurationTypeToDurationDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDurationTypeToDurationDict:"), value)
}
func (s SignpostAggregationGroup) MeasuredValueTypeToMeasuredValueDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("measuredValueTypeToMeasuredValueDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregationGroup) SetMeasuredValueTypeToMeasuredValueDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMeasuredValueTypeToMeasuredValueDict:"), value)
}
func (s SignpostAggregationGroup) Count() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("count"))
	return rv
}
func (s SignpostAggregationGroup) CountUnit() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("countUnit"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroup) CountPerNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("countPerNs"))
	return rv
}
func (s SignpostAggregationGroup) CountPerMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("countPerMs"))
	return rv
}
func (s SignpostAggregationGroup) CountPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("countPerSecond"))
	return rv
}
func (s SignpostAggregationGroup) Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationGroup) TelemetryEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("telemetryEnabled"))
	return rv
}

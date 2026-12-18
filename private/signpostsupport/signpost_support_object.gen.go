// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportObject] class.
var (
	_SignpostSupportObjectClass     SignpostSupportObjectClass
	_SignpostSupportObjectClassOnce sync.Once
)

func getSignpostSupportObjectClass() SignpostSupportObjectClass {
	_SignpostSupportObjectClassOnce.Do(func() {
		_SignpostSupportObjectClass = SignpostSupportObjectClass{class: objc.GetClass("SignpostSupportObject")}
	})
	return _SignpostSupportObjectClass
}

// GetSignpostSupportObjectClass returns the class object for SignpostSupportObject.
func GetSignpostSupportObjectClass() SignpostSupportObjectClass {
	return getSignpostSupportObjectClass()
}

type SignpostSupportObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportObjectClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportObjectClass) Alloc() SignpostSupportObject {
	rv := objc.SendIfResponds[SignpostSupportObject](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportObject._adjustBeginTimeVal]
//   - [SignpostSupportObject._adjustEndTimeVal]
//   - [SignpostSupportObject._containedObjectsFromArray]
//   - [SignpostSupportObject._containsMCT]
//   - [SignpostSupportObject._containsTimeObject]
//   - [SignpostSupportObject._descriptionStringForColumnTimeFormatAsBegin]
//   - [SignpostSupportObject._descriptionWithTimeFormatVerbosityAsBegin]
//   - [SignpostSupportObject._dictionaryRepresentationWithIsHumanReadableShouldRedact]
//   - [SignpostSupportObject._hasBeginTimeval]
//   - [SignpostSupportObject._hasEndTimeval]
//   - [SignpostSupportObject._populateTimeStructWithTimevalWithTZString]
//   - [SignpostSupportObject._wallTimeStringWithTimeZoneIsBegin]
//   - [SignpostSupportObject.BeginDate]
//   - [SignpostSupportObject.BeginTimeval]
//   - [SignpostSupportObject.BeginTimezone]
//   - [SignpostSupportObject.BeginWallTimeStringWithTimeZoneName]
//   - [SignpostSupportObject.Category]
//   - [SignpostSupportObject.SetCategory]
//   - [SignpostSupportObject.DescriptionWithTimeFormatVerbosity]
//   - [SignpostSupportObject.DurationMachContinuousTime]
//   - [SignpostSupportObject.DurationMs]
//   - [SignpostSupportObject.DurationNanoseconds]
//   - [SignpostSupportObject.DurationSeconds]
//   - [SignpostSupportObject.EndDate]
//   - [SignpostSupportObject.EndMachContinuousTime]
//   - [SignpostSupportObject.EndMs]
//   - [SignpostSupportObject.EndNanoseconds]
//   - [SignpostSupportObject.EndSeconds]
//   - [SignpostSupportObject.EndTimeval]
//   - [SignpostSupportObject.EndTimezone]
//   - [SignpostSupportObject.EndWallTimeStringWithTimeZoneName]
//   - [SignpostSupportObject.HumanReadableDictionaryRepresentation]
//   - [SignpostSupportObject.HumanReadableType]
//   - [SignpostSupportObject.SerializeableDictionaryWithShouldRedact]
//   - [SignpostSupportObject.StartMachContinuousTime]
//   - [SignpostSupportObject.StartMs]
//   - [SignpostSupportObject.StartNanoseconds]
//   - [SignpostSupportObject.StartSeconds]
//   - [SignpostSupportObject.Subsystem]
//   - [SignpostSupportObject.SetSubsystem]
//   - [SignpostSupportObject.TimebaseRatio]
//   - [SignpostSupportObject.SetTimebaseRatio]
//   - [SignpostSupportObject.Tv_sec]
//   - [SignpostSupportObject.Tv_usec]
//   - [SignpostSupportObject.Tz_dsttime]
//   - [SignpostSupportObject.Tz_minuteswest]
//   - [SignpostSupportObject.InitWithDictionary]
//   - [SignpostSupportObject.InitWithSubsystemCategoryTimebaseRatio]
//   - [SignpostSupportObject.DebugDescription]
//   - [SignpostSupportObject.Description]
//   - [SignpostSupportObject.Hash]
//   - [SignpostSupportObject.Superclass]
type SignpostSupportObject struct {
	objectivec.Object
}

// SignpostSupportObjectFromID constructs a [SignpostSupportObject] from an objc.ID.
func SignpostSupportObjectFromID(id objc.ID) SignpostSupportObject {
	return SignpostSupportObject{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportObject implements ISignpostSupportObject.
var _ ISignpostSupportObject = SignpostSupportObject{}

// An interface definition for the [SignpostSupportObject] class.
//
// # Methods
//
//   - [ISignpostSupportObject._adjustBeginTimeVal]
//   - [ISignpostSupportObject._adjustEndTimeVal]
//   - [ISignpostSupportObject._containedObjectsFromArray]
//   - [ISignpostSupportObject._containsMCT]
//   - [ISignpostSupportObject._containsTimeObject]
//   - [ISignpostSupportObject._descriptionStringForColumnTimeFormatAsBegin]
//   - [ISignpostSupportObject._descriptionWithTimeFormatVerbosityAsBegin]
//   - [ISignpostSupportObject._dictionaryRepresentationWithIsHumanReadableShouldRedact]
//   - [ISignpostSupportObject._hasBeginTimeval]
//   - [ISignpostSupportObject._hasEndTimeval]
//   - [ISignpostSupportObject._populateTimeStructWithTimevalWithTZString]
//   - [ISignpostSupportObject._wallTimeStringWithTimeZoneIsBegin]
//   - [ISignpostSupportObject.BeginDate]
//   - [ISignpostSupportObject.BeginTimeval]
//   - [ISignpostSupportObject.BeginTimezone]
//   - [ISignpostSupportObject.BeginWallTimeStringWithTimeZoneName]
//   - [ISignpostSupportObject.Category]
//   - [ISignpostSupportObject.SetCategory]
//   - [ISignpostSupportObject.DescriptionWithTimeFormatVerbosity]
//   - [ISignpostSupportObject.DurationMachContinuousTime]
//   - [ISignpostSupportObject.DurationMs]
//   - [ISignpostSupportObject.DurationNanoseconds]
//   - [ISignpostSupportObject.DurationSeconds]
//   - [ISignpostSupportObject.EndDate]
//   - [ISignpostSupportObject.EndMachContinuousTime]
//   - [ISignpostSupportObject.EndMs]
//   - [ISignpostSupportObject.EndNanoseconds]
//   - [ISignpostSupportObject.EndSeconds]
//   - [ISignpostSupportObject.EndTimeval]
//   - [ISignpostSupportObject.EndTimezone]
//   - [ISignpostSupportObject.EndWallTimeStringWithTimeZoneName]
//   - [ISignpostSupportObject.HumanReadableDictionaryRepresentation]
//   - [ISignpostSupportObject.HumanReadableType]
//   - [ISignpostSupportObject.SerializeableDictionaryWithShouldRedact]
//   - [ISignpostSupportObject.StartMachContinuousTime]
//   - [ISignpostSupportObject.StartMs]
//   - [ISignpostSupportObject.StartNanoseconds]
//   - [ISignpostSupportObject.StartSeconds]
//   - [ISignpostSupportObject.Subsystem]
//   - [ISignpostSupportObject.SetSubsystem]
//   - [ISignpostSupportObject.TimebaseRatio]
//   - [ISignpostSupportObject.SetTimebaseRatio]
//   - [ISignpostSupportObject.Tv_sec]
//   - [ISignpostSupportObject.Tv_usec]
//   - [ISignpostSupportObject.Tz_dsttime]
//   - [ISignpostSupportObject.Tz_minuteswest]
//   - [ISignpostSupportObject.InitWithDictionary]
//   - [ISignpostSupportObject.InitWithSubsystemCategoryTimebaseRatio]
//   - [ISignpostSupportObject.DebugDescription]
//   - [ISignpostSupportObject.Description]
//   - [ISignpostSupportObject.Hash]
//   - [ISignpostSupportObject.Superclass]
type ISignpostSupportObject interface {
	objectivec.IObject

	// Topic: Methods

	_adjustBeginTimeVal(val *kernel.Timeval)
	_adjustEndTimeVal(val *kernel.Timeval)
	_containedObjectsFromArray(array objectivec.IObject) objectivec.IObject
	_containsMCT(mct uint64) bool
	_containsTimeObject(object objectivec.IObject) bool
	_descriptionStringForColumnTimeFormatAsBegin(column uint64, format uint64, begin bool) objectivec.IObject
	_descriptionWithTimeFormatVerbosityAsBegin(format uint64, verbosity byte, begin bool) objectivec.IObject
	_dictionaryRepresentationWithIsHumanReadableShouldRedact(readable bool, redact bool) objectivec.IObject
	_hasBeginTimeval() bool
	_hasEndTimeval() bool
	_populateTimeStructWithTimevalWithTZString(struct_ *Time, timeval *kernel.Timeval, tZString objectivec.IObject) bool
	_wallTimeStringWithTimeZoneIsBegin(zone objectivec.IObject, begin bool) objectivec.IObject
	BeginDate() foundation.NSDate
	BeginTimeval(timeval *kernel.Timeval) bool
	BeginTimezone(timezone *kernel.Timezone) bool
	BeginWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject
	Category() string
	SetCategory(value string)
	DescriptionWithTimeFormatVerbosity(format uint64, verbosity byte) objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	EndTimeval(timeval *kernel.Timeval) bool
	EndTimezone(timezone *kernel.Timezone) bool
	EndWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject
	HumanReadableDictionaryRepresentation() objectivec.IObject
	HumanReadableType() objectivec.IObject
	SerializeableDictionaryWithShouldRedact(redact bool) objectivec.IObject
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	Subsystem() string
	SetSubsystem(value string)
	TimebaseRatio() float64
	SetTimebaseRatio(value float64)
	Tv_sec() int64
	Tv_usec() int32
	Tz_dsttime() int32
	Tz_minuteswest() int32
	InitWithDictionary(dictionary objectivec.IObject) SignpostSupportObject
	InitWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostSupportObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SignpostSupportObject) Init() SignpostSupportObject {
	rv := objc.SendIfResponds[SignpostSupportObject](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportObject) Autorelease() SignpostSupportObject {
	rv := objc.SendIfResponds[SignpostSupportObject](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportObject creates a new SignpostSupportObject instance.
func NewSignpostSupportObject() SignpostSupportObject {
	class := getSignpostSupportObjectClass()
	rv := objc.SendIfResponds[SignpostSupportObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportObjectWithDictionary(dictionary objectivec.IObject) SignpostSupportObject {
	instance := getSignpostSupportObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostSupportObjectFromID(rv)
}

func NewSignpostSupportObjectWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostSupportObject {
	instance := getSignpostSupportObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostSupportObjectFromID(rv)
}

func (s SignpostSupportObject) _adjustBeginTimeVal(val *kernel.Timeval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_adjustBeginTimeVal:"), unsafe.Pointer(val))
}

// AdjustBeginTimeVal is an exported wrapper for the private method _adjustBeginTimeVal.
func (s SignpostSupportObject) AdjustBeginTimeVal(val *kernel.Timeval) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_adjustBeginTimeVal:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_adjustBeginTimeVal:"}
		return err
	}
	s._adjustBeginTimeVal(val)
	return nil
}

// CanAdjustBeginTimeVal reports whether the receiver responds to the private selector _adjustBeginTimeVal:.
func (s SignpostSupportObject) CanAdjustBeginTimeVal() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_adjustBeginTimeVal:"))
}
func (s SignpostSupportObject) _adjustEndTimeVal(val *kernel.Timeval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_adjustEndTimeVal:"), unsafe.Pointer(val))
}

// AdjustEndTimeVal is an exported wrapper for the private method _adjustEndTimeVal.
func (s SignpostSupportObject) AdjustEndTimeVal(val *kernel.Timeval) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_adjustEndTimeVal:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_adjustEndTimeVal:"}
		return err
	}
	s._adjustEndTimeVal(val)
	return nil
}

// CanAdjustEndTimeVal reports whether the receiver responds to the private selector _adjustEndTimeVal:.
func (s SignpostSupportObject) CanAdjustEndTimeVal() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_adjustEndTimeVal:"))
}
func (s SignpostSupportObject) _containedObjectsFromArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_containedObjectsFromArray:"), array)
	return objectivec.Object{ID: rv}
}

// ContainedObjectsFromArray is an exported wrapper for the private method _containedObjectsFromArray.
func (s SignpostSupportObject) ContainedObjectsFromArray(array objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_containedObjectsFromArray:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_containedObjectsFromArray:"}
		return nil, err
	}
	return s._containedObjectsFromArray(array), nil
}

// CanContainedObjectsFromArray reports whether the receiver responds to the private selector _containedObjectsFromArray:.
func (s SignpostSupportObject) CanContainedObjectsFromArray() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_containedObjectsFromArray:"))
}
func (s SignpostSupportObject) _containsMCT(mct uint64) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_containsMCT:"), mct)
	return rv
}

// ContainsMCT is an exported wrapper for the private method _containsMCT.
func (s SignpostSupportObject) ContainsMCT(mct uint64) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_containsMCT:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_containsMCT:"}
		return false, err
	}
	return s._containsMCT(mct), nil
}

// CanContainsMCT reports whether the receiver responds to the private selector _containsMCT:.
func (s SignpostSupportObject) CanContainsMCT() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_containsMCT:"))
}
func (s SignpostSupportObject) _containsTimeObject(object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_containsTimeObject:"), object)
	return rv
}

// ContainsTimeObject is an exported wrapper for the private method _containsTimeObject.
func (s SignpostSupportObject) ContainsTimeObject(object objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_containsTimeObject:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_containsTimeObject:"}
		return false, err
	}
	return s._containsTimeObject(object), nil
}

// CanContainsTimeObject reports whether the receiver responds to the private selector _containsTimeObject:.
func (s SignpostSupportObject) CanContainsTimeObject() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_containsTimeObject:"))
}
func (s SignpostSupportObject) _descriptionStringForColumnTimeFormatAsBegin(column uint64, format uint64, begin bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_descriptionStringForColumn:timeFormat:asBegin:"), column, format, begin)
	return objectivec.Object{ID: rv}
}

// DescriptionStringForColumnTimeFormatAsBegin is an exported wrapper for the private method _descriptionStringForColumnTimeFormatAsBegin.
func (s SignpostSupportObject) DescriptionStringForColumnTimeFormatAsBegin(column uint64, format uint64, begin bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_descriptionStringForColumn:timeFormat:asBegin:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_descriptionStringForColumn:timeFormat:asBegin:"}
		return nil, err
	}
	return s._descriptionStringForColumnTimeFormatAsBegin(column, format, begin), nil
}

// CanDescriptionStringForColumnTimeFormatAsBegin reports whether the receiver responds to the private selector _descriptionStringForColumn:timeFormat:asBegin:.
func (s SignpostSupportObject) CanDescriptionStringForColumnTimeFormatAsBegin() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_descriptionStringForColumn:timeFormat:asBegin:"))
}
func (s SignpostSupportObject) _descriptionWithTimeFormatVerbosityAsBegin(format uint64, verbosity byte, begin bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_descriptionWithTimeFormat:verbosity:asBegin:"), format, verbosity, begin)
	return objectivec.Object{ID: rv}
}

// DescriptionWithTimeFormatVerbosityAsBegin is an exported wrapper for the private method _descriptionWithTimeFormatVerbosityAsBegin.
func (s SignpostSupportObject) DescriptionWithTimeFormatVerbosityAsBegin(format uint64, verbosity byte, begin bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_descriptionWithTimeFormat:verbosity:asBegin:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_descriptionWithTimeFormat:verbosity:asBegin:"}
		return nil, err
	}
	return s._descriptionWithTimeFormatVerbosityAsBegin(format, verbosity, begin), nil
}

// CanDescriptionWithTimeFormatVerbosityAsBegin reports whether the receiver responds to the private selector _descriptionWithTimeFormat:verbosity:asBegin:.
func (s SignpostSupportObject) CanDescriptionWithTimeFormatVerbosityAsBegin() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_descriptionWithTimeFormat:verbosity:asBegin:"))
}
func (s SignpostSupportObject) _dictionaryRepresentationWithIsHumanReadableShouldRedact(readable bool, redact bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictionaryRepresentationWithIsHumanReadable:shouldRedact:"), readable, redact)
	return objectivec.Object{ID: rv}
}

// DictionaryRepresentationWithIsHumanReadableShouldRedact is an exported wrapper for the private method _dictionaryRepresentationWithIsHumanReadableShouldRedact.
func (s SignpostSupportObject) DictionaryRepresentationWithIsHumanReadableShouldRedact(readable bool, redact bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentationWithIsHumanReadable:shouldRedact:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dictionaryRepresentationWithIsHumanReadable:shouldRedact:"}
		return nil, err
	}
	return s._dictionaryRepresentationWithIsHumanReadableShouldRedact(readable, redact), nil
}

// CanDictionaryRepresentationWithIsHumanReadableShouldRedact reports whether the receiver responds to the private selector _dictionaryRepresentationWithIsHumanReadable:shouldRedact:.
func (s SignpostSupportObject) CanDictionaryRepresentationWithIsHumanReadableShouldRedact() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentationWithIsHumanReadable:shouldRedact:"))
}
func (s SignpostSupportObject) _hasBeginTimeval() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasBeginTimeval"))
	return rv
}

// HasBeginTimeval is an exported wrapper for the private method _hasBeginTimeval.
func (s SignpostSupportObject) HasBeginTimeval() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasBeginTimeval")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasBeginTimeval"}
		return false, err
	}
	return s._hasBeginTimeval(), nil
}

// CanHasBeginTimeval reports whether the receiver responds to the private selector _hasBeginTimeval.
func (s SignpostSupportObject) CanHasBeginTimeval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasBeginTimeval"))
}
func (s SignpostSupportObject) _hasEndTimeval() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasEndTimeval"))
	return rv
}

// HasEndTimeval is an exported wrapper for the private method _hasEndTimeval.
func (s SignpostSupportObject) HasEndTimeval() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasEndTimeval")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasEndTimeval"}
		return false, err
	}
	return s._hasEndTimeval(), nil
}

// CanHasEndTimeval reports whether the receiver responds to the private selector _hasEndTimeval.
func (s SignpostSupportObject) CanHasEndTimeval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasEndTimeval"))
}
func (s SignpostSupportObject) _populateTimeStructWithTimevalWithTZString(struct_ *Time, timeval *kernel.Timeval, tZString objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_populateTimeStruct:withTimeval:withTZString:"), unsafe.Pointer(struct_), unsafe.Pointer(timeval), tZString)
	return rv
}

// PopulateTimeStructWithTimevalWithTZString is an exported wrapper for the private method _populateTimeStructWithTimevalWithTZString.
func (s SignpostSupportObject) PopulateTimeStructWithTimevalWithTZString(struct_ *Time, timeval *kernel.Timeval, tZString objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_populateTimeStruct:withTimeval:withTZString:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_populateTimeStruct:withTimeval:withTZString:"}
		return false, err
	}
	return s._populateTimeStructWithTimevalWithTZString(struct_, timeval, tZString), nil
}

// CanPopulateTimeStructWithTimevalWithTZString reports whether the receiver responds to the private selector _populateTimeStruct:withTimeval:withTZString:.
func (s SignpostSupportObject) CanPopulateTimeStructWithTimevalWithTZString() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_populateTimeStruct:withTimeval:withTZString:"))
}
func (s SignpostSupportObject) _wallTimeStringWithTimeZoneIsBegin(zone objectivec.IObject, begin bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_wallTimeStringWithTimeZone:isBegin:"), zone, begin)
	return objectivec.Object{ID: rv}
}

// WallTimeStringWithTimeZoneIsBegin is an exported wrapper for the private method _wallTimeStringWithTimeZoneIsBegin.
func (s SignpostSupportObject) WallTimeStringWithTimeZoneIsBegin(zone objectivec.IObject, begin bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_wallTimeStringWithTimeZone:isBegin:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_wallTimeStringWithTimeZone:isBegin:"}
		return nil, err
	}
	return s._wallTimeStringWithTimeZoneIsBegin(zone, begin), nil
}

// CanWallTimeStringWithTimeZoneIsBegin reports whether the receiver responds to the private selector _wallTimeStringWithTimeZone:isBegin:.
func (s SignpostSupportObject) CanWallTimeStringWithTimeZoneIsBegin() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_wallTimeStringWithTimeZone:isBegin:"))
}
func (s SignpostSupportObject) BeginTimeval(timeval *kernel.Timeval) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("beginTimeval:"), unsafe.Pointer(timeval))
	return rv
}
func (s SignpostSupportObject) BeginTimezone(timezone *kernel.Timezone) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("beginTimezone:"), unsafe.Pointer(timezone))
	return rv
}
func (s SignpostSupportObject) BeginWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("beginWallTimeStringWithTimeZoneName:"), name)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportObject) DescriptionWithTimeFormatVerbosity(format uint64, verbosity byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("descriptionWithTimeFormat:verbosity:"), format, verbosity)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportObject) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SignpostSupportObject) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SignpostSupportObject) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SignpostSupportObject) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SignpostSupportObject) EndTimeval(timeval *kernel.Timeval) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("endTimeval:"), unsafe.Pointer(timeval))
	return rv
}
func (s SignpostSupportObject) EndTimezone(timezone *kernel.Timezone) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("endTimezone:"), unsafe.Pointer(timezone))
	return rv
}
func (s SignpostSupportObject) EndWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endWallTimeStringWithTimeZoneName:"), name)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportObject) HumanReadableDictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("humanReadableDictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportObject) HumanReadableType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("humanReadableType"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportObject) SerializeableDictionaryWithShouldRedact(redact bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("serializeableDictionaryWithShouldRedact:"), redact)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportObject) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SignpostSupportObject) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SignpostSupportObject) InitWithDictionary(dictionary objectivec.IObject) SignpostSupportObject {
	rv := objc.SendIfResponds[SignpostSupportObject](s.ID, objc.Sel("initWithDictionary:"), dictionary)
	return rv
}
func (s SignpostSupportObject) InitWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostSupportObject {
	rv := objc.SendIfResponds[SignpostSupportObject](s.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return rv
}

func (_SignpostSupportObjectClass SignpostSupportObjectClass) HeaderWithTimeFormatVerbosity(format uint64, verbosity byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostSupportObjectClass.class), objc.Sel("headerWithTimeFormat:verbosity:"), format, verbosity)
	return objectivec.Object{ID: rv}
}
func (_SignpostSupportObjectClass SignpostSupportObjectClass) SerializationTypeNumber() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostSupportObjectClass.class), objc.Sel("serializationTypeNumber"))
	return objectivec.Object{ID: rv}
}

func (s SignpostSupportObject) BeginDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("beginDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SignpostSupportObject) Category() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("category"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObject) SetCategory(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCategory:"), objc.String(value))
}
func (s SignpostSupportObject) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObject) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObject) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SignpostSupportObject) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SignpostSupportObject) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SignpostSupportObject) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SignpostSupportObject) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SignpostSupportObject) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostSupportObject) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SignpostSupportObject) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SignpostSupportObject) Subsystem() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystem"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportObject) SetSubsystem(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSubsystem:"), objc.String(value))
}
func (s SignpostSupportObject) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SignpostSupportObject) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SignpostSupportObject) SetTimebaseRatio(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTimebaseRatio:"), value)
}
func (s SignpostSupportObject) Tv_sec() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("tv_sec"))
	return rv
}
func (s SignpostSupportObject) Tv_usec() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("tv_usec"))
	return rv
}
func (s SignpostSupportObject) Tz_dsttime() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("tz_dsttime"))
	return rv
}
func (s SignpostSupportObject) Tz_minuteswest() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("tz_minuteswest"))
	return rv
}

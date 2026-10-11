// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMLTimeInterval] class.
var (
	_SSCAMLTimeIntervalClass     SSCAMLTimeIntervalClass
	_SSCAMLTimeIntervalClassOnce sync.Once
)

func getSSCAMLTimeIntervalClass() SSCAMLTimeIntervalClass {
	_SSCAMLTimeIntervalClassOnce.Do(func() {
		_SSCAMLTimeIntervalClass = SSCAMLTimeIntervalClass{class: objc.GetClass("_SSCAMLTimeInterval")}
	})
	return _SSCAMLTimeIntervalClass
}

// GetSSCAMLTimeIntervalClass returns the class object for _SSCAMLTimeInterval.
func GetSSCAMLTimeIntervalClass() SSCAMLTimeIntervalClass {
	return getSSCAMLTimeIntervalClass()
}

type SSCAMLTimeIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMLTimeIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMLTimeIntervalClass) Alloc() SSCAMLTimeInterval {
	rv := objc.SendIfResponds[SSCAMLTimeInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMLTimeInterval.DurationSeconds]
//   - [SSCAMLTimeInterval.DurationMachContinuousTime]
//   - [SSCAMLTimeInterval.DictionaryRepresentation]
//   - [SSCAMLTimeInterval.DurationMs]
//   - [SSCAMLTimeInterval.JsonDescription]
//   - [SSCAMLTimeInterval.StartMs]
//   - [SSCAMLTimeInterval.DurationNanoseconds]
//   - [SSCAMLTimeInterval.EndMs]
//   - [SSCAMLTimeInterval.EndNanoseconds]
//   - [SSCAMLTimeInterval.EndSeconds]
//   - [SSCAMLTimeInterval.StartNanoseconds]
//   - [SSCAMLTimeInterval.StartSeconds]
//   - [SSCAMLTimeInterval.InitWithStartMCTEndMCTStartDateEndDateTimebaseRatio]
//   - [SSCAMLTimeInterval.StartMachContinuousTime]
//   - [SSCAMLTimeInterval.EndMachContinuousTime]
//   - [SSCAMLTimeInterval.TimebaseRatio]
//   - [SSCAMLTimeInterval.StartDate]
//   - [SSCAMLTimeInterval.EndDate]
//   - [SSCAMLTimeInterval.Hash]
//   - [SSCAMLTimeInterval.Superclass]
//   - [SSCAMLTimeInterval.Description]
//   - [SSCAMLTimeInterval.DebugDescription]
type SSCAMLTimeInterval struct {
	objectivec.Object
}

// SSCAMLTimeIntervalFromID constructs a [SSCAMLTimeInterval] from an objc.ID.
func SSCAMLTimeIntervalFromID(id objc.ID) SSCAMLTimeInterval {
	return SSCAMLTimeInterval{objectivec.Object{ID: id}}
}

// Ensure SSCAMLTimeInterval implements ISSCAMLTimeInterval.
var _ ISSCAMLTimeInterval = SSCAMLTimeInterval{}

// An interface definition for the [SSCAMLTimeInterval] class.
//
// # Methods
//
//   - [ISSCAMLTimeInterval.DurationSeconds]
//   - [ISSCAMLTimeInterval.DurationMachContinuousTime]
//   - [ISSCAMLTimeInterval.DictionaryRepresentation]
//   - [ISSCAMLTimeInterval.DurationMs]
//   - [ISSCAMLTimeInterval.JsonDescription]
//   - [ISSCAMLTimeInterval.StartMs]
//   - [ISSCAMLTimeInterval.DurationNanoseconds]
//   - [ISSCAMLTimeInterval.EndMs]
//   - [ISSCAMLTimeInterval.EndNanoseconds]
//   - [ISSCAMLTimeInterval.EndSeconds]
//   - [ISSCAMLTimeInterval.StartNanoseconds]
//   - [ISSCAMLTimeInterval.StartSeconds]
//   - [ISSCAMLTimeInterval.InitWithStartMCTEndMCTStartDateEndDateTimebaseRatio]
//   - [ISSCAMLTimeInterval.StartMachContinuousTime]
//   - [ISSCAMLTimeInterval.EndMachContinuousTime]
//   - [ISSCAMLTimeInterval.TimebaseRatio]
//   - [ISSCAMLTimeInterval.StartDate]
//   - [ISSCAMLTimeInterval.EndDate]
//   - [ISSCAMLTimeInterval.Hash]
//   - [ISSCAMLTimeInterval.Superclass]
//   - [ISSCAMLTimeInterval.Description]
//   - [ISSCAMLTimeInterval.DebugDescription]
type ISSCAMLTimeInterval interface {
	objectivec.IObject

	// Topic: Methods

	DurationSeconds() float32
	DurationMachContinuousTime() uint64
	DictionaryRepresentation() objectivec.IObject
	DurationMs() float64
	JsonDescription(description uint64) objectivec.IObject
	StartMs() float64
	DurationNanoseconds() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	InitWithStartMCTEndMCTStartDateEndDateTimebaseRatio(mct uint64, mct2 uint64, date objectivec.IObject, date2 objectivec.IObject, ratio float64) SSCAMLTimeInterval
	StartMachContinuousTime() uint64
	EndMachContinuousTime() uint64
	TimebaseRatio() float64
	StartDate() foundation.NSDate
	EndDate() foundation.NSDate
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SSCAMLTimeInterval) Init() SSCAMLTimeInterval {
	rv := objc.SendIfResponds[SSCAMLTimeInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMLTimeInterval) Autorelease() SSCAMLTimeInterval {
	rv := objc.SendIfResponds[SSCAMLTimeInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMLTimeInterval creates a new SSCAMLTimeInterval instance.
func NewSSCAMLTimeInterval() SSCAMLTimeInterval {
	class := getSSCAMLTimeIntervalClass()
	rv := objc.SendIfResponds[SSCAMLTimeInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMLTimeIntervalWithStartMCTEndMCTStartDateEndDateTimebaseRatio(mct uint64, mct2 uint64, date objectivec.IObject, date2 objectivec.IObject, ratio float64) SSCAMLTimeInterval {
	instance := getSSCAMLTimeIntervalClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:startDate:endDate:timebaseRatio:"), mct, mct2, date, date2, ratio)
	return SSCAMLTimeIntervalFromID(rv)
}

func (s SSCAMLTimeInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMLTimeInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMLTimeInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMLTimeInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMLTimeInterval) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMLTimeInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCAMLTimeInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMLTimeInterval) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCAMLTimeInterval) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCAMLTimeInterval) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCAMLTimeInterval) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCAMLTimeInterval) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCAMLTimeInterval) InitWithStartMCTEndMCTStartDateEndDateTimebaseRatio(mct uint64, mct2 uint64, date objectivec.IObject, date2 objectivec.IObject, ratio float64) SSCAMLTimeInterval {
	rv := objc.SendIfResponds[SSCAMLTimeInterval](s.ID, objc.Sel("initWithStartMCT:endMCT:startDate:endDate:timebaseRatio:"), mct, mct2, date, date2, ratio)
	return rv
}

func (s SSCAMLTimeInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMLTimeInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMLTimeInterval) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMLTimeInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMLTimeInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMLTimeInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMLTimeInterval) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMLTimeInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMLTimeInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

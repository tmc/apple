// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSGameSessionInterval] class.
var (
	_SSGameSessionIntervalClass     SSGameSessionIntervalClass
	_SSGameSessionIntervalClassOnce sync.Once
)

func getSSGameSessionIntervalClass() SSGameSessionIntervalClass {
	_SSGameSessionIntervalClassOnce.Do(func() {
		_SSGameSessionIntervalClass = SSGameSessionIntervalClass{class: objc.GetClass("SSGameSessionInterval")}
	})
	return _SSGameSessionIntervalClass
}

// GetSSGameSessionIntervalClass returns the class object for SSGameSessionInterval.
func GetSSGameSessionIntervalClass() SSGameSessionIntervalClass {
	return getSSGameSessionIntervalClass()
}

type SSGameSessionIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSGameSessionIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSGameSessionIntervalClass) Alloc() SSGameSessionInterval {
	rv := objc.SendIfResponds[SSGameSessionInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSGameSessionInterval.DictionaryRepresentation]
//   - [SSGameSessionInterval.DurationMachContinuousTime]
//   - [SSGameSessionInterval.DurationMs]
//   - [SSGameSessionInterval.DurationNanoseconds]
//   - [SSGameSessionInterval.DurationSeconds]
//   - [SSGameSessionInterval.EarliestDate]
//   - [SSGameSessionInterval.SetEarliestDate]
//   - [SSGameSessionInterval.EarliestMCT]
//   - [SSGameSessionInterval.SetEarliestMCT]
//   - [SSGameSessionInterval.EndDate]
//   - [SSGameSessionInterval.SetEndDate]
//   - [SSGameSessionInterval.EndMachContinuousTime]
//   - [SSGameSessionInterval.SetEndMachContinuousTime]
//   - [SSGameSessionInterval.EndMs]
//   - [SSGameSessionInterval.EndNanoseconds]
//   - [SSGameSessionInterval.EndSeconds]
//   - [SSGameSessionInterval.IncludeTimelines]
//   - [SSGameSessionInterval.JsonDescription]
//   - [SSGameSessionInterval.LatestDate]
//   - [SSGameSessionInterval.SetLatestDate]
//   - [SSGameSessionInterval.LatestMCT]
//   - [SSGameSessionInterval.SetLatestMCT]
//   - [SSGameSessionInterval.StartDate]
//   - [SSGameSessionInterval.SetStartDate]
//   - [SSGameSessionInterval.StartMachContinuousTime]
//   - [SSGameSessionInterval.SetStartMachContinuousTime]
//   - [SSGameSessionInterval.StartMs]
//   - [SSGameSessionInterval.StartNanoseconds]
//   - [SSGameSessionInterval.StartSeconds]
//   - [SSGameSessionInterval.SupportsSEM]
//   - [SSGameSessionInterval.TimebaseRatio]
//   - [SSGameSessionInterval.TriggeringGameModeIntervals]
//   - [SSGameSessionInterval.TriggeringSEMIntervals]
//   - [SSGameSessionInterval.InitWithIncludeTimelinesTimebaseRatio]
//   - [SSGameSessionInterval.DebugDescription]
//   - [SSGameSessionInterval.Description]
//   - [SSGameSessionInterval.Hash]
//   - [SSGameSessionInterval.Superclass]
type SSGameSessionInterval struct {
	objectivec.Object
}

// SSGameSessionIntervalFromID constructs a [SSGameSessionInterval] from an objc.ID.
func SSGameSessionIntervalFromID(id objc.ID) SSGameSessionInterval {
	return SSGameSessionInterval{objectivec.Object{ID: id}}
}

// Ensure SSGameSessionInterval implements ISSGameSessionInterval.
var _ ISSGameSessionInterval = SSGameSessionInterval{}

// An interface definition for the [SSGameSessionInterval] class.
//
// # Methods
//
//   - [ISSGameSessionInterval.DictionaryRepresentation]
//   - [ISSGameSessionInterval.DurationMachContinuousTime]
//   - [ISSGameSessionInterval.DurationMs]
//   - [ISSGameSessionInterval.DurationNanoseconds]
//   - [ISSGameSessionInterval.DurationSeconds]
//   - [ISSGameSessionInterval.EarliestDate]
//   - [ISSGameSessionInterval.SetEarliestDate]
//   - [ISSGameSessionInterval.EarliestMCT]
//   - [ISSGameSessionInterval.SetEarliestMCT]
//   - [ISSGameSessionInterval.EndDate]
//   - [ISSGameSessionInterval.SetEndDate]
//   - [ISSGameSessionInterval.EndMachContinuousTime]
//   - [ISSGameSessionInterval.SetEndMachContinuousTime]
//   - [ISSGameSessionInterval.EndMs]
//   - [ISSGameSessionInterval.EndNanoseconds]
//   - [ISSGameSessionInterval.EndSeconds]
//   - [ISSGameSessionInterval.IncludeTimelines]
//   - [ISSGameSessionInterval.JsonDescription]
//   - [ISSGameSessionInterval.LatestDate]
//   - [ISSGameSessionInterval.SetLatestDate]
//   - [ISSGameSessionInterval.LatestMCT]
//   - [ISSGameSessionInterval.SetLatestMCT]
//   - [ISSGameSessionInterval.StartDate]
//   - [ISSGameSessionInterval.SetStartDate]
//   - [ISSGameSessionInterval.StartMachContinuousTime]
//   - [ISSGameSessionInterval.SetStartMachContinuousTime]
//   - [ISSGameSessionInterval.StartMs]
//   - [ISSGameSessionInterval.StartNanoseconds]
//   - [ISSGameSessionInterval.StartSeconds]
//   - [ISSGameSessionInterval.SupportsSEM]
//   - [ISSGameSessionInterval.TimebaseRatio]
//   - [ISSGameSessionInterval.TriggeringGameModeIntervals]
//   - [ISSGameSessionInterval.TriggeringSEMIntervals]
//   - [ISSGameSessionInterval.InitWithIncludeTimelinesTimebaseRatio]
//   - [ISSGameSessionInterval.DebugDescription]
//   - [ISSGameSessionInterval.Description]
//   - [ISSGameSessionInterval.Hash]
//   - [ISSGameSessionInterval.Superclass]
type ISSGameSessionInterval interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EarliestDate() foundation.NSDate
	SetEarliestDate(value foundation.NSDate)
	EarliestMCT() uint64
	SetEarliestMCT(value uint64)
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	EndMachContinuousTime() uint64
	SetEndMachContinuousTime(value uint64)
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	IncludeTimelines() bool
	JsonDescription(description uint64) objectivec.IObject
	LatestDate() foundation.NSDate
	SetLatestDate(value foundation.NSDate)
	LatestMCT() uint64
	SetLatestMCT(value uint64)
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	StartMachContinuousTime() uint64
	SetStartMachContinuousTime(value uint64)
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	SupportsSEM() bool
	TimebaseRatio() float64
	TriggeringGameModeIntervals() foundation.INSArray
	TriggeringSEMIntervals() foundation.INSArray
	InitWithIncludeTimelinesTimebaseRatio(timelines bool, ratio float64) SSGameSessionInterval
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSGameSessionInterval) Init() SSGameSessionInterval {
	rv := objc.SendIfResponds[SSGameSessionInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSGameSessionInterval) Autorelease() SSGameSessionInterval {
	rv := objc.SendIfResponds[SSGameSessionInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSGameSessionInterval creates a new SSGameSessionInterval instance.
func NewSSGameSessionInterval() SSGameSessionInterval {
	class := getSSGameSessionIntervalClass()
	rv := objc.SendIfResponds[SSGameSessionInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSGameSessionIntervalWithIncludeTimelinesTimebaseRatio(timelines bool, ratio float64) SSGameSessionInterval {
	instance := getSSGameSessionIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIncludeTimelines:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSGameSessionInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIncludeTimelines:timebaseRatio:"), timelines, ratio)
	return SSGameSessionIntervalFromID(rv)
}

func (s SSGameSessionInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSGameSessionInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSGameSessionInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSGameSessionInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSGameSessionInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSGameSessionInterval) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSGameSessionInterval) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSGameSessionInterval) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSGameSessionInterval) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSGameSessionInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSGameSessionInterval) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSGameSessionInterval) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSGameSessionInterval) InitWithIncludeTimelinesTimebaseRatio(timelines bool, ratio float64) SSGameSessionInterval {
	rv := objc.SendIfResponds[SSGameSessionInterval](s.ID, objc.Sel("initWithIncludeTimelines:timebaseRatio:"), timelines, ratio)
	return rv
}

func (s SSGameSessionInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSGameSessionInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSGameSessionInterval) EarliestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetEarliestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestDate:"), value)
}
func (s SSGameSessionInterval) EarliestMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("earliestMCT"))
	return rv
}
func (s SSGameSessionInterval) SetEarliestMCT(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestMCT:"), value)
}
func (s SSGameSessionInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndDate:"), value)
}
func (s SSGameSessionInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSGameSessionInterval) SetEndMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndMachContinuousTime:"), value)
}
func (s SSGameSessionInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSGameSessionInterval) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSGameSessionInterval) LatestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetLatestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestDate:"), value)
}
func (s SSGameSessionInterval) LatestMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("latestMCT"))
	return rv
}
func (s SSGameSessionInterval) SetLatestMCT(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestMCT:"), value)
}
func (s SSGameSessionInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartDate:"), value)
}
func (s SSGameSessionInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSGameSessionInterval) SetStartMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartMachContinuousTime:"), value)
}
func (s SSGameSessionInterval) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSGameSessionInterval) SupportsSEM() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("supportsSEM"))
	return rv
}
func (s SSGameSessionInterval) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSGameSessionInterval) TriggeringGameModeIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("triggeringGameModeIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) TriggeringSEMIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("triggeringSEMIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

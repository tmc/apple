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
//   - [SSGameSessionInterval.DurationSeconds]
//   - [SSGameSessionInterval.DurationMachContinuousTime]
//   - [SSGameSessionInterval.DictionaryRepresentation]
//   - [SSGameSessionInterval.DurationMs]
//   - [SSGameSessionInterval.JsonDescription]
//   - [SSGameSessionInterval.StartMs]
//   - [SSGameSessionInterval.DurationNanoseconds]
//   - [SSGameSessionInterval.EndMs]
//   - [SSGameSessionInterval.EndNanoseconds]
//   - [SSGameSessionInterval.EndSeconds]
//   - [SSGameSessionInterval.StartNanoseconds]
//   - [SSGameSessionInterval.StartSeconds]
//   - [SSGameSessionInterval.InitWithIncludeTimelinesTimebaseRatio]
//   - [SSGameSessionInterval.EarliestMCT]
//   - [SSGameSessionInterval.SetEarliestMCT]
//   - [SSGameSessionInterval.LatestMCT]
//   - [SSGameSessionInterval.SetLatestMCT]
//   - [SSGameSessionInterval.EarliestDate]
//   - [SSGameSessionInterval.SetEarliestDate]
//   - [SSGameSessionInterval.LatestDate]
//   - [SSGameSessionInterval.SetLatestDate]
//   - [SSGameSessionInterval.TimebaseRatio]
//   - [SSGameSessionInterval.StartDate]
//   - [SSGameSessionInterval.SetStartDate]
//   - [SSGameSessionInterval.EndDate]
//   - [SSGameSessionInterval.SetEndDate]
//   - [SSGameSessionInterval.StartMachContinuousTime]
//   - [SSGameSessionInterval.SetStartMachContinuousTime]
//   - [SSGameSessionInterval.EndMachContinuousTime]
//   - [SSGameSessionInterval.SetEndMachContinuousTime]
//   - [SSGameSessionInterval.IncludeTimelines]
//   - [SSGameSessionInterval.SupportsSEM]
//   - [SSGameSessionInterval.TriggeringSEMIntervals]
//   - [SSGameSessionInterval.TriggeringGameModeIntervals]
//   - [SSGameSessionInterval.Hash]
//   - [SSGameSessionInterval.Superclass]
//   - [SSGameSessionInterval.Description]
//   - [SSGameSessionInterval.DebugDescription]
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
//   - [ISSGameSessionInterval.DurationSeconds]
//   - [ISSGameSessionInterval.DurationMachContinuousTime]
//   - [ISSGameSessionInterval.DictionaryRepresentation]
//   - [ISSGameSessionInterval.DurationMs]
//   - [ISSGameSessionInterval.JsonDescription]
//   - [ISSGameSessionInterval.StartMs]
//   - [ISSGameSessionInterval.DurationNanoseconds]
//   - [ISSGameSessionInterval.EndMs]
//   - [ISSGameSessionInterval.EndNanoseconds]
//   - [ISSGameSessionInterval.EndSeconds]
//   - [ISSGameSessionInterval.StartNanoseconds]
//   - [ISSGameSessionInterval.StartSeconds]
//   - [ISSGameSessionInterval.InitWithIncludeTimelinesTimebaseRatio]
//   - [ISSGameSessionInterval.EarliestMCT]
//   - [ISSGameSessionInterval.SetEarliestMCT]
//   - [ISSGameSessionInterval.LatestMCT]
//   - [ISSGameSessionInterval.SetLatestMCT]
//   - [ISSGameSessionInterval.EarliestDate]
//   - [ISSGameSessionInterval.SetEarliestDate]
//   - [ISSGameSessionInterval.LatestDate]
//   - [ISSGameSessionInterval.SetLatestDate]
//   - [ISSGameSessionInterval.TimebaseRatio]
//   - [ISSGameSessionInterval.StartDate]
//   - [ISSGameSessionInterval.SetStartDate]
//   - [ISSGameSessionInterval.EndDate]
//   - [ISSGameSessionInterval.SetEndDate]
//   - [ISSGameSessionInterval.StartMachContinuousTime]
//   - [ISSGameSessionInterval.SetStartMachContinuousTime]
//   - [ISSGameSessionInterval.EndMachContinuousTime]
//   - [ISSGameSessionInterval.SetEndMachContinuousTime]
//   - [ISSGameSessionInterval.IncludeTimelines]
//   - [ISSGameSessionInterval.SupportsSEM]
//   - [ISSGameSessionInterval.TriggeringSEMIntervals]
//   - [ISSGameSessionInterval.TriggeringGameModeIntervals]
//   - [ISSGameSessionInterval.Hash]
//   - [ISSGameSessionInterval.Superclass]
//   - [ISSGameSessionInterval.Description]
//   - [ISSGameSessionInterval.DebugDescription]
type ISSGameSessionInterval interface {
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
	InitWithIncludeTimelinesTimebaseRatio(timelines bool, ratio float64) SSGameSessionInterval
	EarliestMCT() uint64
	SetEarliestMCT(value uint64)
	LatestMCT() uint64
	SetLatestMCT(value uint64)
	EarliestDate() foundation.NSDate
	SetEarliestDate(value foundation.NSDate)
	LatestDate() foundation.NSDate
	SetLatestDate(value foundation.NSDate)
	TimebaseRatio() float64
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	StartMachContinuousTime() uint64
	SetStartMachContinuousTime(value uint64)
	EndMachContinuousTime() uint64
	SetEndMachContinuousTime(value uint64)
	IncludeTimelines() bool
	SupportsSEM() bool
	TriggeringSEMIntervals() foundation.INSArray
	TriggeringGameModeIntervals() foundation.INSArray
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIncludeTimelines:timebaseRatio:"), timelines, ratio)
	return SSGameSessionIntervalFromID(rv)
}

func (s SSGameSessionInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSGameSessionInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSGameSessionInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSGameSessionInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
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
func (s SSGameSessionInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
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

func (s SSGameSessionInterval) EarliestMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("earliestMCT"))
	return rv
}
func (s SSGameSessionInterval) SetEarliestMCT(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestMCT:"), value)
}
func (s SSGameSessionInterval) LatestMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("latestMCT"))
	return rv
}
func (s SSGameSessionInterval) SetLatestMCT(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestMCT:"), value)
}
func (s SSGameSessionInterval) EarliestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("earliestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetEarliestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEarliestDate:"), value)
}
func (s SSGameSessionInterval) LatestDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latestDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetLatestDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatestDate:"), value)
}
func (s SSGameSessionInterval) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSGameSessionInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartDate:"), value)
}
func (s SSGameSessionInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndDate:"), value)
}
func (s SSGameSessionInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSGameSessionInterval) SetStartMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartMachContinuousTime:"), value)
}
func (s SSGameSessionInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSGameSessionInterval) SetEndMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndMachContinuousTime:"), value)
}
func (s SSGameSessionInterval) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSGameSessionInterval) SupportsSEM() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("supportsSEM"))
	return rv
}
func (s SSGameSessionInterval) TriggeringSEMIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("triggeringSEMIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) TriggeringGameModeIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("triggeringGameModeIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSGameSessionInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSGameSessionInterval) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSGameSessionInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSGameSessionInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSReportedStateEvent] class.
var (
	_SSReportedStateEventClass     SSReportedStateEventClass
	_SSReportedStateEventClassOnce sync.Once
)

func getSSReportedStateEventClass() SSReportedStateEventClass {
	_SSReportedStateEventClassOnce.Do(func() {
		_SSReportedStateEventClass = SSReportedStateEventClass{class: objc.GetClass("SSReportedStateEvent")}
	})
	return _SSReportedStateEventClass
}

// GetSSReportedStateEventClass returns the class object for SSReportedStateEvent.
func GetSSReportedStateEventClass() SSReportedStateEventClass {
	return getSSReportedStateEventClass()
}

type SSReportedStateEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSReportedStateEventClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSReportedStateEventClass) Alloc() SSReportedStateEvent {
	rv := objc.SendIfResponds[SSReportedStateEvent](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSReportedStateEvent.Date]
//   - [SSReportedStateEvent.DurationMachContinuousTime]
//   - [SSReportedStateEvent.DurationMs]
//   - [SSReportedStateEvent.DurationNanoseconds]
//   - [SSReportedStateEvent.DurationSeconds]
//   - [SSReportedStateEvent.EndMachContinuousTime]
//   - [SSReportedStateEvent.EndMs]
//   - [SSReportedStateEvent.EndNanoseconds]
//   - [SSReportedStateEvent.EndSeconds]
//   - [SSReportedStateEvent.IsInferred]
//   - [SSReportedStateEvent.StartMachContinuousTime]
//   - [SSReportedStateEvent.StartMs]
//   - [SSReportedStateEvent.StartNanoseconds]
//   - [SSReportedStateEvent.StartSeconds]
//   - [SSReportedStateEvent.TimebaseRatio]
//   - [SSReportedStateEvent.InitWithMCTDateTimebaseRatioIsInferred]
//   - [SSReportedStateEvent.InitWithSignpostIsInferred]
//   - [SSReportedStateEvent.DebugDescription]
//   - [SSReportedStateEvent.Description]
//   - [SSReportedStateEvent.Hash]
//   - [SSReportedStateEvent.Superclass]
type SSReportedStateEvent struct {
	objectivec.Object
}

// SSReportedStateEventFromID constructs a [SSReportedStateEvent] from an objc.ID.
func SSReportedStateEventFromID(id objc.ID) SSReportedStateEvent {
	return SSReportedStateEvent{objectivec.Object{ID: id}}
}

// Ensure SSReportedStateEvent implements ISSReportedStateEvent.
var _ ISSReportedStateEvent = SSReportedStateEvent{}

// An interface definition for the [SSReportedStateEvent] class.
//
// # Methods
//
//   - [ISSReportedStateEvent.Date]
//   - [ISSReportedStateEvent.DurationMachContinuousTime]
//   - [ISSReportedStateEvent.DurationMs]
//   - [ISSReportedStateEvent.DurationNanoseconds]
//   - [ISSReportedStateEvent.DurationSeconds]
//   - [ISSReportedStateEvent.EndMachContinuousTime]
//   - [ISSReportedStateEvent.EndMs]
//   - [ISSReportedStateEvent.EndNanoseconds]
//   - [ISSReportedStateEvent.EndSeconds]
//   - [ISSReportedStateEvent.IsInferred]
//   - [ISSReportedStateEvent.StartMachContinuousTime]
//   - [ISSReportedStateEvent.StartMs]
//   - [ISSReportedStateEvent.StartNanoseconds]
//   - [ISSReportedStateEvent.StartSeconds]
//   - [ISSReportedStateEvent.TimebaseRatio]
//   - [ISSReportedStateEvent.InitWithMCTDateTimebaseRatioIsInferred]
//   - [ISSReportedStateEvent.InitWithSignpostIsInferred]
//   - [ISSReportedStateEvent.DebugDescription]
//   - [ISSReportedStateEvent.Description]
//   - [ISSReportedStateEvent.Hash]
//   - [ISSReportedStateEvent.Superclass]
type ISSReportedStateEvent interface {
	objectivec.IObject

	// Topic: Methods

	Date() foundation.NSDate
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	IsInferred() bool
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithMCTDateTimebaseRatioIsInferred(mct uint64, date objectivec.IObject, ratio float64, inferred bool) SSReportedStateEvent
	InitWithSignpostIsInferred(signpost objectivec.IObject, inferred bool) SSReportedStateEvent
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSReportedStateEvent) Init() SSReportedStateEvent {
	rv := objc.SendIfResponds[SSReportedStateEvent](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSReportedStateEvent) Autorelease() SSReportedStateEvent {
	rv := objc.SendIfResponds[SSReportedStateEvent](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSReportedStateEvent creates a new SSReportedStateEvent instance.
func NewSSReportedStateEvent() SSReportedStateEvent {
	class := getSSReportedStateEventClass()
	rv := objc.SendIfResponds[SSReportedStateEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSReportedStateEventWithMCTDateTimebaseRatioIsInferred(mct uint64, date objectivec.IObject, ratio float64, inferred bool) SSReportedStateEvent {
	instance := getSSReportedStateEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMCT:date:timebaseRatio:isInferred:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedStateEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMCT:date:timebaseRatio:isInferred:"), mct, date, ratio, inferred)
	return SSReportedStateEventFromID(rv)
}

func NewSSReportedStateEventWithSignpostIsInferred(signpost objectivec.IObject, inferred bool) SSReportedStateEvent {
	instance := getSSReportedStateEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpost:isInferred:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedStateEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpost:isInferred:"), signpost, inferred)
	return SSReportedStateEventFromID(rv)
}

func (s SSReportedStateEvent) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSReportedStateEvent) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSReportedStateEvent) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSReportedStateEvent) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSReportedStateEvent) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSReportedStateEvent) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSReportedStateEvent) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSReportedStateEvent) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSReportedStateEvent) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSReportedStateEvent) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSReportedStateEvent) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSReportedStateEvent) InitWithMCTDateTimebaseRatioIsInferred(mct uint64, date objectivec.IObject, ratio float64, inferred bool) SSReportedStateEvent {
	rv := objc.SendIfResponds[SSReportedStateEvent](s.ID, objc.Sel("initWithMCT:date:timebaseRatio:isInferred:"), mct, date, ratio, inferred)
	return rv
}
func (s SSReportedStateEvent) InitWithSignpostIsInferred(signpost objectivec.IObject, inferred bool) SSReportedStateEvent {
	rv := objc.SendIfResponds[SSReportedStateEvent](s.ID, objc.Sel("initWithSignpost:isInferred:"), signpost, inferred)
	return rv
}

func (s SSReportedStateEvent) Date() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("date"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSReportedStateEvent) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateEvent) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateEvent) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSReportedStateEvent) IsInferred() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isInferred"))
	return rv
}
func (s SSReportedStateEvent) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSReportedStateEvent) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSReportedStateEvent) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
